// Package seo provides the public websites' shared metadata and discovery files.
package seo

import (
	"bytes"
	_ "embed"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"golang.org/x/net/html"
)

//go:embed config.json
var configJSON []byte

type site struct {
	Origin   string
	Hosts    []string
	Name     string
	Language string
	OGLocale string
	// Image is the site's share image path; empty leaves og:image, the Twitter
	// image and the organization logo out rather than show another brand.
	Image string
}

type copyText struct {
	Title       string
	Description string
	// Content holds the paragraphs rendered into the initial HTML for crawlers
	// that do not execute JavaScript.
	Content []string
}

// Model is the public catalog entry used for model landing pages.
type Model struct {
	Name        string
	Description string
	Vendor      string
	Endpoints   []string
}

// ModelSource lists the models visible to anonymous visitors. It is set once at
// startup; while nil, any model path is treated as a valid landing page.
var ModelSource func() []Model

// PageAvailable reports whether a public path is open to anonymous visitors
// with real content: a page whose module is off, needs sign-in or has nothing
// configured must not be indexed or listed. Model paths ask with their own
// path. It is set once at startup; while nil, every configured page counts.
var PageAvailable func(path string) bool

func pageAvailable(path string) bool {
	return PageAvailable == nil || PageAvailable(path)
}

// availablePagesElementID marks the JSON list of open public pages that the
// frontend reads, so client-side navigation follows the same rules.
const availablePagesElementID = "seo-pages"

const (
	maxSitemapModels = 1000
	maxLinkedModels  = 30
)

type page struct {
	Path string
	// ModelPrefix marks a model family page: it links the catalog models whose
	// lowercase names start with this prefix, as the page itself lists them.
	ModelPrefix string
	Zh          copyText
	En          copyText
}

type siteConfig struct {
	Sites map[string]site
	Pages []page
	Model struct {
		Zh copyText
		En copyText
	}
}

var config = func() siteConfig {
	var value siteConfig
	if err := common.Unmarshal(configJSON, &value); err != nil {
		panic(fmt.Errorf("invalid embedded SEO configuration: %w", err))
	}
	return value
}()

func website(host string) (site, bool) {
	if hostname, _, err := net.SplitHostPort(host); err == nil {
		host = hostname
	}
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	for _, candidate := range config.Sites {
		for _, alias := range candidate.Hosts {
			if alias == host {
				return candidate, true
			}
		}
	}
	// Unrecognised hosts must not acquire indexable URLs from the Host header.
	return config.Sites["zh"], false
}

func publicPage(path string, chinese bool) (copyText, string, bool) {
	path = strings.TrimRight(path, "/")
	if path == "" || path == "/index.html" {
		path = "/"
	}
	for _, candidate := range config.Pages {
		if path == candidate.Path {
			if !pageAvailable(path) {
				return copyText{}, path, false
			}
			if chinese {
				return candidate.Zh, path, true
			}
			return candidate.En, path, true
		}
	}
	if segment, ok := strings.CutPrefix(path, "/pricing/"); ok && segment != "" && !strings.Contains(segment, "/") {
		modelID, err := url.PathUnescape(segment)
		if err != nil || modelID == "." || modelID == ".." || strings.ContainsFunc(modelID, func(r rune) bool { return r < 32 || r == 127 }) {
			return copyText{}, path, false
		}
		canonical := modelPath(modelID)
		if !pageAvailable(canonical) {
			return copyText{}, path, false
		}
		text := config.Model.En
		if chinese {
			text = config.Model.Zh
		}
		text.Title = strings.ReplaceAll(text.Title, "{model}", modelID)
		text.Description = strings.ReplaceAll(text.Description, "{model}", modelID)
		return text, canonical, true
	}
	return copyText{}, path, false
}

func metadataElement(tag string, attrs ...string) *html.Node {
	node := &html.Node{Type: html.ElementNode, Data: tag}
	for i := 0; i < len(attrs); i += 2 {
		node.Attr = append(node.Attr, html.Attribute{Key: attrs[i], Val: attrs[i+1]})
	}
	return node
}

func textElement(tag, text string) *html.Node {
	node := metadataElement(tag)
	node.AppendChild(&html.Node{Type: html.TextNode, Data: text})
	return node
}

// Render returns metadata in the initial response, before any browser scripts
// execute. The frontend uses the same configuration for client-side navigation.
func Render(index []byte, host, path string) ([]byte, error) {
	if !bytes.Contains(index, []byte("<html")) {
		return index, nil
	}
	current, recognised := website(host)
	text, canonicalPath, public := publicPage(path, current.Language == "zh-CN")
	indexable := recognised && public
	var listedModel *Model
	if modelID, ok := strings.CutPrefix(canonicalPath, "/pricing/"); ok && public && ModelSource != nil {
		modelID, _ = url.PathUnescape(modelID)
		for _, candidate := range ModelSource() {
			if candidate.Name == modelID {
				listedModel = &candidate
				break
			}
		}
		// Unknown model IDs would be soft-404 pages, so treat them as private routes.
		if listedModel == nil {
			public, indexable = false, false
		}
	}
	if !public {
		text = copyText{Title: current.Name}
	}
	title := text.Title
	if public {
		title += " | " + current.Name
	}
	doc, err := html.Parse(bytes.NewReader(index))
	if err != nil {
		return nil, err
	}
	var head, root, body *html.Node
	for node := range doc.Descendants() {
		if node.Type != html.ElementNode {
			continue
		}
		if node.Data == "html" {
			for i := range node.Attr {
				if node.Attr[i].Key == "lang" {
					node.Attr[i].Val = current.Language
				}
			}
		}
		if node.Data == "head" {
			head = node
		}
		if node.Data == "body" {
			body = node
		}
		for _, attr := range node.Attr {
			if node.Data == "div" && attr.Key == "id" && attr.Val == "root" {
				root = node
			}
		}
	}
	if head == nil {
		return index, nil
	}
	if body == nil && root != nil && root.Parent != nil {
		body = root.Parent
	}
	for node := head.FirstChild; node != nil; {
		next := node.NextSibling
		remove := node.Data == "title"
		for _, attr := range node.Attr {
			if node.Data == "meta" && (attr.Key == "name" || attr.Key == "property") {
				remove = remove || attr.Val == "title" || attr.Val == "description" || attr.Val == "keywords" || attr.Val == "robots" || strings.HasPrefix(attr.Val, "og:") || strings.HasPrefix(attr.Val, "twitter:")
			}
			if node.Data == "link" && (attr.Key == "hreflang" || (attr.Key == "rel" && attr.Val == "canonical")) {
				remove = true
			}
			if attr.Key == "id" && (attr.Val == "site-structured-data" || attr.Val == availablePagesElementID) {
				remove = true
			}
		}
		if remove {
			head.RemoveChild(node)
		}
		node = next
	}
	head.AppendChild(textElement("title", title))
	head.AppendChild(metadataElement("meta", "name", "description", "content", text.Description))
	robots := "noindex, follow"
	if indexable {
		robots = "index, follow"
	}
	head.AppendChild(metadataElement("meta", "name", "robots", "content", robots))
	openPages := make([]string, 0, len(config.Pages))
	for _, candidate := range config.Pages {
		if pageAvailable(candidate.Path) {
			openPages = append(openPages, candidate.Path)
		}
	}
	pagesJSON, err := common.Marshal(openPages)
	if err != nil {
		return nil, err
	}
	pagesScript := textElement("script", string(pagesJSON))
	pagesScript.Attr = []html.Attribute{{Key: "id", Val: availablePagesElementID}, {Key: "type", Val: "application/json"}}
	head.AppendChild(pagesScript)
	if public {
		canonical := current.Origin + canonicalPath
		head.AppendChild(metadataElement("link", "rel", "canonical", "href", canonical))
		// The Chinese and English sites are separate deployments with their own
		// model catalogs, so only the shared static pages name the other site.
		if recognised && !strings.HasPrefix(canonicalPath, "/pricing/") {
			for _, lang := range []string{"zh", "en"} {
				other := config.Sites[lang]
				head.AppendChild(metadataElement("link", "rel", "alternate", "hreflang", other.Language, "href", other.Origin+canonicalPath))
			}
			head.AppendChild(metadataElement("link", "rel", "alternate", "hreflang", "x-default", "href", config.Sites["en"].Origin+canonicalPath))
		}
		openGraph := [][2]string{{"og:type", "website"}, {"og:locale", current.OGLocale}, {"og:site_name", current.Name}, {"og:title", title}, {"og:description", text.Description}, {"og:url", canonical}}
		twitter := [][2]string{{"twitter:card", "summary"}, {"twitter:title", title}, {"twitter:description", text.Description}}
		organization := map[string]any{"@type": "Organization", "@id": current.Origin + "/#organization", "name": current.Name, "url": current.Origin + "/"}
		if current.Image != "" {
			image := current.Origin + current.Image
			openGraph = append(openGraph, [2]string{"og:image", image})
			twitter = append(twitter, [2]string{"twitter:image", image})
			organization["logo"] = image
		}
		for _, pair := range openGraph {
			head.AppendChild(metadataElement("meta", "property", pair[0], "content", pair[1]))
		}
		for _, pair := range twitter {
			head.AppendChild(metadataElement("meta", "name", pair[0], "content", pair[1]))
		}
		structured, marshalErr := common.Marshal(map[string]any{
			"@context": "https://schema.org",
			"@graph": []any{
				organization,
				map[string]any{"@type": "WebSite", "@id": current.Origin + "/#website", "name": current.Name, "url": current.Origin + "/", "inLanguage": current.Language, "publisher": map[string]any{"@id": current.Origin + "/#organization"}},
				map[string]any{"@type": "WebPage", "@id": canonical + "#webpage", "url": canonical, "name": title, "description": text.Description, "inLanguage": current.Language, "isPartOf": map[string]any{"@id": current.Origin + "/#website"}},
			},
		})
		if marshalErr != nil {
			return nil, marshalErr
		}
		// JSON encoders may leave HTML characters intact. Script contents need
		// explicit escaping so model IDs can never close the JSON-LD element.
		jsonText := strings.NewReplacer("<", `\u003c`, ">", `\u003e`, "&", `\u0026`).Replace(string(structured))
		script := textElement("script", jsonText)
		script.Attr = []html.Attribute{{Key: "id", Val: "site-structured-data"}, {Key: "type", Val: "application/ld+json"}}
		head.AppendChild(script)
	}
	if root != nil {
		for root.FirstChild != nil {
			root.RemoveChild(root.FirstChild)
		}
	}
	if body != nil {
		for node := body.FirstChild; node != nil; {
			next := node.NextSibling
			if node.Type == html.ElementNode && node.Data == "noscript" {
				body.RemoveChild(node)
			}
			node = next
		}
	}
	// Crawler-readable content lives inside #root: React replaces it on first
	// render, while crawlers that skip JavaScript still see real text and links.
	// The text is visually hidden (not display:none) so users never see an
	// unstyled flash; a skeleton fills the gap until the bundle loads.
	if public && root != nil {
		skeleton, err := html.ParseFragment(strings.NewReader(loadingSkeleton), root)
		if err != nil {
			return nil, err
		}
		for _, node := range skeleton {
			root.AppendChild(node)
		}
		main := metadataElement("main", "style", visuallyHiddenStyle)
		main.AppendChild(textElement("h1", text.Title))
		main.AppendChild(textElement("p", text.Description))
		for _, paragraph := range text.Content {
			main.AppendChild(textElement("p", paragraph))
		}
		if listedModel != nil {
			details := metadataElement("ul")
			if listedModel.Vendor != "" {
				details.AppendChild(textElement("li", localized(current, "供应商：", "Provider: ")+listedModel.Vendor))
			}
			if len(listedModel.Endpoints) > 0 {
				details.AppendChild(textElement("li", localized(current, "支持的接口：", "Supported endpoints: ")+strings.Join(listedModel.Endpoints, ", ")))
			}
			if listedModel.Description != "" {
				details.AppendChild(textElement("li", listedModel.Description))
			}
			main.AppendChild(details)
		}
		nav := metadataElement("nav")
		for _, candidate := range config.Pages {
			if !pageAvailable(candidate.Path) {
				continue
			}
			label := candidate.En.Title
			if current.Language == "zh-CN" {
				label = candidate.Zh.Title
			}
			nav.AppendChild(linkElement(candidate.Path, label))
		}
		main.AppendChild(nav)
		prefix, linked := "", canonicalPath == "/" || canonicalPath == "/pricing"
		for _, candidate := range config.Pages {
			if candidate.Path == canonicalPath && candidate.ModelPrefix != "" {
				prefix, linked = candidate.ModelPrefix, true
			}
		}
		if linked {
			models := listModels(prefix, maxLinkedModels)
			if len(models) > 0 {
				main.AppendChild(textElement("h2", localized(current, "热门模型", "Popular models")))
				list := metadataElement("ul")
				for _, item := range models {
					entry := metadataElement("li")
					entry.AppendChild(linkElement(modelPath(item.Name), item.Name+" API"))
					list.AppendChild(entry)
				}
				main.AppendChild(list)
			}
		}
		root.AppendChild(main)
	}
	var output bytes.Buffer
	err = html.Render(&output, doc)
	return output.Bytes(), err
}

const visuallyHiddenStyle = "position:absolute;width:1px;height:1px;margin:-1px;padding:0;overflow:hidden;clip:rect(0,0,0,0);clip-path:inset(50%);white-space:nowrap;border:0"

// loadingSkeleton is styled inline because the CSS bundle has not loaded yet.
// It follows the theme class that index.html sets on <html> before first paint.
const loadingSkeleton = `<style>
#seo-skeleton{--sk:#ececf0;--bg:#fff;min-height:100vh;box-sizing:border-box;padding:1.5rem;background:var(--bg)}
.dark #seo-skeleton{--sk:#26262b;--bg:#0a0a0a}
#seo-skeleton .sk{background:var(--sk);border-radius:.5rem;animation:seo-sk-pulse 1.4s ease-in-out infinite}
#seo-skeleton .wrap{max-width:72rem;margin:0 auto}
#seo-skeleton .bar{display:flex;justify-content:space-between;align-items:center;margin-bottom:5rem}
#seo-skeleton .hero{display:flex;gap:3rem;flex-wrap:wrap}
#seo-skeleton .hero>*{flex:1 1 20rem}
@keyframes seo-sk-pulse{50%{opacity:.5}}
@media (prefers-reduced-motion:reduce){#seo-skeleton .sk{animation:none}}
</style>
<div id="seo-skeleton" aria-hidden="true"><div class="wrap">
<div class="bar"><div class="sk" style="width:8rem;height:2rem"></div><div class="sk" style="width:16rem;height:1.5rem"></div></div>
<div class="hero"><div>
<div class="sk" style="width:7rem;height:1.5rem;margin-bottom:1.5rem"></div>
<div class="sk" style="width:80%;height:3.5rem;margin-bottom:1rem"></div>
<div class="sk" style="width:60%;height:3.5rem;margin-bottom:2rem"></div>
<div class="sk" style="width:100%;height:1rem;margin-bottom:.75rem"></div>
<div class="sk" style="width:85%;height:1rem;margin-bottom:2rem"></div>
<div class="sk" style="width:9rem;height:2.75rem"></div>
</div><div class="sk" style="height:20rem;border-radius:1.5rem"></div></div>
</div></div>`

func localized(current site, zh, en string) string {
	if current.Language == "zh-CN" {
		return zh
	}
	return en
}

func linkElement(href, label string) *html.Node {
	link := textElement("a", label)
	link.Attr = []html.Attribute{{Key: "href", Val: href}, {Key: "style", Val: "display:inline-block;margin:0 1rem 1rem 0"}}
	return link
}

func modelPath(name string) string {
	return "/pricing/" + strings.ReplaceAll(url.QueryEscape(name), "+", "%20")
}

// listModels returns up to limit models whose lowercase names start with
// prefix, and none while the pricing page is closed to anonymous visitors,
// because their landing pages are closed with it.
func listModels(prefix string, limit int) []Model {
	if ModelSource == nil || !pageAvailable("/pricing") {
		return nil
	}
	var models []Model
	for _, item := range ModelSource() {
		if len(models) == limit {
			break
		}
		if strings.HasPrefix(strings.ToLower(item.Name), prefix) {
			models = append(models, item)
		}
	}
	return models
}

// Robots advertises the canonical deployment origin, never an arbitrary Host.
func Robots(host string) string {
	current, recognised := website(host)
	if !recognised {
		return "User-agent: *\nDisallow: /\n"
	}
	return "User-agent: *\nAllow: /\nDisallow: /api/\nDisallow: /v1/\n\nSitemap: " + current.Origin + "/sitemap.xml\n"
}

// Sitemap lists the public routes and the catalog models visible to anonymous visitors.
func Sitemap(host string) string {
	current, recognised := website(host)
	var output strings.Builder
	output.WriteString(`<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">`)
	if recognised {
		for _, candidate := range config.Pages {
			if !pageAvailable(candidate.Path) {
				continue
			}
			fmt.Fprintf(&output, "<url><loc>%s%s</loc>", current.Origin, candidate.Path)
			for _, lang := range []string{"zh", "en"} {
				other := config.Sites[lang]
				fmt.Fprintf(&output, `<xhtml:link rel="alternate" hreflang="%s" href="%s%s"/>`, other.Language, other.Origin, candidate.Path)
			}
			fmt.Fprintf(&output, `<xhtml:link rel="alternate" hreflang="x-default" href="%s%s"/></url>`, config.Sites["en"].Origin, candidate.Path)
		}
		// Model pages carry no alternates: each site lists only its own catalog.
		for _, item := range listModels("", maxSitemapModels) {
			fmt.Fprintf(&output, "<url><loc>%s%s</loc></url>", current.Origin, html.EscapeString(modelPath(item.Name)))
		}
	}
	output.WriteString("</urlset>")
	return output.String()
}

// URLs returns the canonical public URLs of every site, keyed by site origin.
func URLs() map[string][]string {
	urls := map[string][]string{}
	for _, current := range config.Sites {
		for _, candidate := range config.Pages {
			if pageAvailable(candidate.Path) {
				urls[current.Origin] = append(urls[current.Origin], current.Origin+candidate.Path)
			}
		}
		for _, item := range listModels("", maxSitemapModels) {
			urls[current.Origin] = append(urls[current.Origin], current.Origin+modelPath(item.Name))
		}
	}
	return urls
}
