package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"github.com/QuantumNous/new-api/web/seo"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"
)

// setPublicPageContent gives every optional public page content and opens all
// header modules, as on a configured site; cleanup restores the previous state.
func setPublicPageContent(t *testing.T, headerNavModules, about string) {
	t.Helper()
	legal := system_setting.GetLegalSettings()
	savedLegal := *legal
	common.OptionMapRWMutex.Lock()
	if common.OptionMap == nil {
		common.OptionMap = map[string]string{}
	}
	savedNav, hadNav := common.OptionMap["HeaderNavModules"]
	savedAbout, hadAbout := common.OptionMap["About"]
	common.OptionMap["HeaderNavModules"] = headerNavModules
	common.OptionMap["About"] = about
	common.OptionMapRWMutex.Unlock()
	legal.PrivacyPolicy, legal.UserAgreement = "privacy", "terms"
	t.Cleanup(func() {
		*legal = savedLegal
		common.OptionMapRWMutex.Lock()
		defer common.OptionMapRWMutex.Unlock()
		if hadNav {
			common.OptionMap["HeaderNavModules"] = savedNav
		} else {
			delete(common.OptionMap, "HeaderNavModules")
		}
		if hadAbout {
			common.OptionMap["About"] = savedAbout
		} else {
			delete(common.OptionMap, "About")
		}
	})
}

func TestPublicWebsiteSEO(t *testing.T) {
	setPublicPageContent(t, "", "about us")
	engine := gin.New()
	SetWebRouter(engine, WebAssets{IndexPage: []byte(`<!doctype html><html lang="zh-CN"><head><title>Old title</title><meta name="robots" content="noindex, follow"><meta name="description" content="old"><script src="/static/app.js"></script></head><body><div id="root"></div></body></html>`)}, func(c *gin.Context) { c.Next() })

	seo.ModelSource = func() []seo.Model {
		return []seo.Model{
			{Name: "openai/gpt-4o", Vendor: "OpenAI", Endpoints: []string{"openai", "openai-response"}},
			{Name: "</script><script>alert(1)</script>"},
		}
	}
	t.Cleanup(func() { seo.ModelSource = nil })

	for _, tc := range []struct {
		name, host, path, title, canonical, language string
		indexable                                    bool
	}{
		{"Chinese homepage", "www.llmhub.com.cn", "/?aff=campaign", "大模型 API 中转站", "https://www.llmhub.com.cn/", "zh-CN", true},
		{"English homepage", "api.omninodetech.com", "/", "AI API Gateway", "https://api.omninodetech.com/", "en", true},
		{"Chinese pricing", "llmhub.com.cn", "/pricing/?vendor=OpenAI", "API 价格表", "https://www.llmhub.com.cn/pricing", "zh-CN", true},
		{"English pricing", "api.omninodetech.com", "/pricing", "AI Model API Pricing", "https://api.omninodetech.com/pricing", "en", true},
		{"zh /claude-api", "www.llmhub.com.cn", "/claude-api", "Claude API 中转与价格", "https://www.llmhub.com.cn/claude-api", "zh-CN", true},
		{"en /claude-api", "api.omninodetech.com", "/claude-api", "Claude API Pricing & Access", "https://api.omninodetech.com/claude-api", "en", true},
		{"zh /gpt-api", "www.llmhub.com.cn", "/gpt-api", "GPT API 中转与价格", "https://www.llmhub.com.cn/gpt-api", "zh-CN", true},
		{"en /gpt-api", "api.omninodetech.com", "/gpt-api", "GPT API Pricing & Access", "https://api.omninodetech.com/gpt-api", "en", true},
		{"zh /gemini-api", "www.llmhub.com.cn", "/gemini-api", "Gemini API 中转与价格", "https://www.llmhub.com.cn/gemini-api", "zh-CN", true},
		{"en /gemini-api", "api.omninodetech.com", "/gemini-api", "Gemini API Pricing & Access", "https://api.omninodetech.com/gemini-api", "en", true},
		{"Encoded model", "api.omninodetech.com", "/pricing/openai%2Fgpt-4o?group=default", "openai/gpt-4o API", "https://api.omninodetech.com/pricing/openai%2Fgpt-4o", "en", true},
		{"HTML characters in model", "api.omninodetech.com", "/pricing/%3C%2Fscript%3E%3Cscript%3Ealert(1)%3C%2Fscript%3E", "</script><script>alert(1)</script> API", "https://api.omninodetech.com/pricing/%3C%2Fscript%3E%3Cscript%3Ealert%281%29%3C%2Fscript%3E", "en", true},
		{"Unlisted model", "api.omninodetech.com", "/pricing/not-in-catalog", "OmniNode Tech", "", "en", false},
		{"Private route", "www.llmhub.com.cn", "/dashboard", "LLM Hub", "", "zh-CN", false},
		{"Unknown route", "api.omninodetech.com", "/not-a-public-page", "OmniNode Tech", "", "en", false},
		{"Unrecognised host", "api.omninodetech.com.attacker.invalid", "/pricing", "API 价格表", "https://www.llmhub.com.cn/pricing", "zh-CN", false},
		{"Index alias", "api.omninodetech.com", "/index.html", "AI API Gateway", "https://api.omninodetech.com/", "en", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "https://"+tc.host+tc.path, nil)
			response := httptest.NewRecorder()
			engine.ServeHTTP(response, request)
			require.Equal(t, http.StatusOK, response.Code)
			assert.Equal(t, "no-cache", response.Header().Get("Cache-Control"))
			doc, err := html.Parse(strings.NewReader(response.Body.String()))
			require.NoError(t, err)
			var titles, descriptions, scripts, headings int
			var canonical, robots, language string
			alternates := map[string]string{}
			for node := range doc.Descendants() {
				if node.Type != html.ElementNode {
					continue
				}
				attrs := map[string]string{}
				for _, attr := range node.Attr {
					attrs[attr.Key] = attr.Val
				}
				switch node.Data {
				case "html":
					language = attrs["lang"]
				case "title":
					titles++
					require.NotNil(t, node.FirstChild)
					assert.Contains(t, node.FirstChild.Data, tc.title)
				case "meta":
					if attrs["name"] == "description" {
						descriptions++
					}
					if attrs["name"] == "robots" {
						robots = attrs["content"]
					}
				case "link":
					if attrs["rel"] == "canonical" {
						canonical = attrs["href"]
					}
					if attrs["hreflang"] != "" {
						alternates[attrs["hreflang"]] = attrs["href"]
					}
				case "h1":
					headings++
				case "script":
					scripts++
					if attrs["type"] == "application/ld+json" {
						require.NotNil(t, node.FirstChild)
						var structured map[string]any
						require.NoError(t, common.UnmarshalJsonStr(node.FirstChild.Data, &structured))
						assert.NotContains(t, node.FirstChild.Data, "</script>")
					}
				}
			}
			assert.Equal(t, 1, titles)
			assert.Equal(t, 1, descriptions)
			assert.Equal(t, tc.canonical, canonical)
			assert.Equal(t, tc.language, language)
			if tc.indexable && strings.Contains(tc.canonical, "/pricing/") {
				assert.Equal(t, "index, follow", robots)
				assert.Empty(t, alternates, "the two sites have separate model catalogs")
			} else if tc.indexable {
				assert.Equal(t, "index, follow", robots)
				assert.Len(t, alternates, 3)
				assert.Contains(t, alternates["en"], "https://api.omninodetech.com/")
				assert.Contains(t, alternates["zh-CN"], "https://www.llmhub.com.cn/")
				assert.Equal(t, alternates["en"], alternates["x-default"])
			} else {
				assert.Equal(t, "noindex, follow", robots)
				assert.Empty(t, alternates)
			}
			if tc.canonical != "" {
				assert.Equal(t, 1, headings, "crawler-readable content is present without running JavaScript")
				assert.Equal(t, 3, scripts, "only the application, open-pages and JSON-LD scripts may exist")
			} else {
				assert.Equal(t, 2, scripts, "only the application and open-pages scripts may exist")
			}
		})
	}

	for _, host := range []string{"www.llmhub.com.cn", "api.omninodetech.com"} {
		t.Run(host+" discovery", func(t *testing.T) {
			for _, path := range []string{"/robots.txt", "/sitemap.xml"} {
				response := httptest.NewRecorder()
				engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "https://"+host+path, nil))
				require.Equal(t, http.StatusOK, response.Code)
				head := httptest.NewRecorder()
				engine.ServeHTTP(head, httptest.NewRequest(http.MethodHead, "https://"+host+path, nil))
				require.Equal(t, http.StatusOK, head.Code)
				assert.Equal(t, response.Header().Get("Content-Type"), head.Header().Get("Content-Type"))
				assert.Equal(t, response.Header().Get("Cache-Control"), head.Header().Get("Cache-Control"))
				assert.Contains(t, response.Body.String(), "https://"+host+"/")
				assert.NotContains(t, response.Body.String(), "https://www.omninodetech.com/")
				if path == "/sitemap.xml" {
					assert.Equal(t, 11, strings.Count(response.Body.String(), "<loc>"), "nine static pages and two catalog models")
					assert.Contains(t, response.Body.String(), "/pricing/openai%2Fgpt-4o")
					assert.Equal(t, 9*3, strings.Count(response.Body.String(), "hreflang="), "only static pages name the other site")
					assert.NotContains(t, response.Body.String(), "/dashboard")
					origin := "https://" + host
					urls := seo.URLs()[origin]
					for _, path := range []string{"/claude-api", "/gpt-api", "/gemini-api"} {
						assert.Contains(t, response.Body.String(), "<loc>"+origin+path+"</loc>")
						assert.Contains(t, urls, origin+path)
					}
					for _, path := range []string{"/guides/claude-code", "/guides/codex"} {
						assert.NotContains(t, response.Body.String(), origin+path)
						assert.NotContains(t, urls, origin+path)
					}
				}
			}
		})
	}
}

// renderSEOPage returns the head metadata and open-pages list of one page.
func renderSEOPage(t *testing.T, engine *gin.Engine, host, path string) (robots string, meta map[string]string, openPages []string) {
	t.Helper()
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "https://"+host+path, nil))
	require.Equal(t, http.StatusOK, response.Code)
	doc, err := html.Parse(strings.NewReader(response.Body.String()))
	require.NoError(t, err)
	meta = map[string]string{}
	for node := range doc.Descendants() {
		if node.Type != html.ElementNode {
			continue
		}
		attrs := map[string]string{}
		for _, attr := range node.Attr {
			attrs[attr.Key] = attr.Val
		}
		switch {
		case node.Data == "meta" && attrs["name"] == "robots":
			robots = attrs["content"]
		case node.Data == "meta" && attrs["property"] != "":
			meta[attrs["property"]] = attrs["content"]
		case node.Data == "meta" && attrs["name"] != "":
			meta[attrs["name"]] = attrs["content"]
		case node.Data == "script" && attrs["id"] == "seo-pages":
			require.NotNil(t, node.FirstChild)
			require.NoError(t, common.UnmarshalJsonStr(node.FirstChild.Data, &openPages))
		}
	}
	return robots, meta, openPages
}

func TestPublicWebsiteSEOClosedPages(t *testing.T) {
	setPublicPageContent(t, `{"pricing":{"enabled":true,"requireAuth":true},"rankings":{"enabled":false},"about":true}`, "")
	engine := gin.New()
	SetWebRouter(engine, WebAssets{IndexPage: []byte(`<!doctype html><html><head></head><body><div id="root"></div></body></html>`)}, func(c *gin.Context) { c.Next() })
	seo.ModelSource = func() []seo.Model { return []seo.Model{{Name: "gpt-4o"}} }
	t.Cleanup(func() { seo.ModelSource = nil })

	for _, tc := range []struct {
		name, path string
		indexable  bool
	}{
		{"pricing that needs sign-in", "/pricing", false},
		{"model page of a closed pricing page", "/pricing/gpt-4o", false},
		{"disabled rankings", "/rankings", false},
		{"about without content", "/about", false},
		{"configured privacy policy", "/privacy-policy", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			robots, _, openPages := renderSEOPage(t, engine, "www.llmhub.com.cn", tc.path)
			if tc.indexable {
				assert.Equal(t, "index, follow", robots)
			} else {
				assert.Equal(t, "noindex, follow", robots)
			}
			assert.Equal(t, []string{"/", "/claude-api", "/gpt-api", "/gemini-api", "/privacy-policy", "/user-agreement"}, openPages)
		})
	}

	response := httptest.NewRecorder()
	engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "https://www.llmhub.com.cn/sitemap.xml", nil))
	require.Equal(t, http.StatusOK, response.Code)
	body := response.Body.String()
	assert.Equal(t, 6, strings.Count(body, "<loc>"), "only the open static pages")
	for _, closed := range []string{"/pricing", "/rankings", "/about"} {
		assert.NotContains(t, body, "https://www.llmhub.com.cn"+closed+"<")
	}

	familyPage := httptest.NewRecorder()
	engine.ServeHTTP(familyPage, httptest.NewRequest(http.MethodGet, "https://www.llmhub.com.cn/gpt-api", nil))
	require.Equal(t, http.StatusOK, familyPage.Code)
	assert.NotContains(t, familyPage.Body.String(), `href="/pricing/`, "model pages close with the pricing page")
}

// Model family pages link their own models in the initial HTML, so crawlers
// that skip JavaScript still reach the model pages the family page lists.
func TestPublicWebsiteSEOModelFamilyLinks(t *testing.T) {
	setPublicPageContent(t, "", "about us")
	engine := gin.New()
	SetWebRouter(engine, WebAssets{IndexPage: []byte(`<!doctype html><html><head></head><body><div id="root"></div></body></html>`)}, func(c *gin.Context) { c.Next() })
	seo.ModelSource = func() []seo.Model {
		return []seo.Model{{Name: "claude-sonnet"}, {Name: "GPT-5"}, {Name: "gpt-4o"}, {Name: "chatgpt-4o-latest"}, {Name: "gemini-pro"}}
	}
	t.Cleanup(func() { seo.ModelSource = nil })

	for path, want := range map[string][]string{
		"/claude-api": {"/pricing/claude-sonnet"},
		"/gpt-api":    {"/pricing/GPT-5", "/pricing/gpt-4o"},
		"/gemini-api": {"/pricing/gemini-pro"},
	} {
		t.Run(path, func(t *testing.T) {
			response := httptest.NewRecorder()
			engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "https://www.llmhub.com.cn"+path, nil))
			require.Equal(t, http.StatusOK, response.Code)
			doc, err := html.Parse(strings.NewReader(response.Body.String()))
			require.NoError(t, err)
			var links []string
			for node := range doc.Descendants() {
				for _, attr := range node.Attr {
					if node.Data == "a" && attr.Key == "href" && strings.HasPrefix(attr.Val, "/pricing/") {
						links = append(links, attr.Val)
					}
				}
			}
			assert.Equal(t, want, links)
		})
	}
}

func TestPublicWebsiteSEOShareImagePerSite(t *testing.T) {
	setPublicPageContent(t, "", "about us")
	engine := gin.New()
	SetWebRouter(engine, WebAssets{IndexPage: []byte(`<!doctype html><html><head></head><body><div id="root"></div></body></html>`)}, func(c *gin.Context) { c.Next() })
	seo.ModelSource = func() []seo.Model { return nil }
	t.Cleanup(func() { seo.ModelSource = nil })

	_, chinese, _ := renderSEOPage(t, engine, "www.llmhub.com.cn", "/")
	assert.Equal(t, "https://www.llmhub.com.cn/logo.png", chinese["og:image"])
	assert.Equal(t, "https://www.llmhub.com.cn/logo.png", chinese["twitter:image"])

	_, english, _ := renderSEOPage(t, engine, "api.omninodetech.com", "/")
	assert.NotContains(t, english, "og:image", "the English site has no share image of its own")
	assert.NotContains(t, english, "twitter:image")
}
