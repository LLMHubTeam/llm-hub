package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/web/seo"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/net/html"
)

func TestPublicWebsiteSEO(t *testing.T) {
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
			if tc.indexable {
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
				assert.Equal(t, 2, scripts, "only the application and JSON-LD scripts may exist")
			} else {
				assert.Equal(t, 1, scripts)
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
					assert.Equal(t, 8, strings.Count(response.Body.String(), "<loc>"), "six static pages and two catalog models")
					assert.Contains(t, response.Body.String(), "/pricing/openai%2Fgpt-4o")
					assert.NotContains(t, response.Body.String(), "/dashboard")
				}
			}
		})
	}
}
