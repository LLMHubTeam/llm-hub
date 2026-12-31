package router

import (
	"embed"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"                  // -- LLM Hub
	"github.com/QuantumNous/new-api/service"                // -- LLM Hub
	"github.com/QuantumNous/new-api/setting/system_setting" // -- LLM Hub
	"github.com/QuantumNous/new-api/web/seo"                // -- LLM Hub
	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

// WebAssets holds the embedded dashboard frontend assets.
type WebAssets struct {
	BuildFS   embed.FS
	IndexPage []byte
}

func SetWebRouter(router *gin.Engine, assets WebAssets, pluginDispatcher gin.HandlerFunc) {
	frontendFS := common.EmbedFolder(assets.BuildFS, "web/dist")
	compress := gzip.Gzip(gzip.DefaultCompression)

	// [LLM Hub BEGIN: SEO 页面元数据、robots 和 sitemap] -- LLM Hub
	// Anonymous visitors and crawlers see the same models as the public pricing page.
	seo.ModelSource = func() []seo.Model {
		usableGroup := service.GetUserUsableGroups("")
		vendors := map[int]string{}
		for _, vendor := range model.GetVendors() {
			vendors[vendor.ID] = vendor.Name
		}
		var models []seo.Model
		for _, item := range model.GetPricing() {
			visible := common.StringsContains(item.EnableGroup, "all")
			for _, group := range item.EnableGroup {
				if _, ok := usableGroup[group]; ok {
					visible = true
				}
			}
			if !visible || item.ModelName == "" {
				continue
			}
			endpoints := make([]string, 0, len(item.SupportedEndpointTypes))
			for _, endpoint := range item.SupportedEndpointTypes {
				endpoints = append(endpoints, string(endpoint))
			}
			models = append(models, seo.Model{Name: item.ModelName, Description: item.Description, Vendor: vendors[item.VendorID], Endpoints: endpoints})
		}
		return models
	}

	// Public pages count as open only when anonymous visitors can see real
	// content there; closed or empty pages stay out of indexes and sitemaps.
	seo.PageAvailable = func(path string) bool {
		switch {
		case path == "/pricing" || strings.HasPrefix(path, "/pricing/"):
			return middleware.HeaderNavOpen("pricing")
		case path == "/rankings":
			return middleware.HeaderNavOpen("rankings")
		case path == "/about":
			common.OptionMapRWMutex.RLock()
			about := common.OptionMap["About"]
			common.OptionMapRWMutex.RUnlock()
			return middleware.HeaderNavOpen("about") && strings.TrimSpace(about) != ""
		case path == "/privacy-policy":
			return strings.TrimSpace(system_setting.GetLegalSettings().PrivacyPolicy) != ""
		case path == "/user-agreement":
			return strings.TrimSpace(system_setting.GetLegalSettings().UserAgreement) != ""
		}
		return true
	}

	discoveryMethods := []string{http.MethodGet, http.MethodHead}
	router.Match(discoveryMethods, "/robots.txt", func(c *gin.Context) {
		c.Header("Cache-Control", "public, max-age=86400")
		c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(seo.Robots(c.Request.Host)))
	})

	router.Match(discoveryMethods, "/sitemap.xml", func(c *gin.Context) {
		c.Header("Cache-Control", "public, max-age=86400")
		c.Data(http.StatusOK, "application/xml; charset=utf-8", []byte(seo.Sitemap(c.Request.Host)))
	})

	servePage := func(c *gin.Context) {
		page, err := seo.Render(assets.IndexPage, c.Request.Host, c.Request.URL.EscapedPath())
		if err != nil {
			common.SysError(common.LogText("render website metadata: %s", err.Error()))
			c.Status(http.StatusInternalServerError)
			return
		}
		c.Header("Cache-Control", "no-store")
		c.Data(http.StatusOK, "text/html; charset=utf-8", page)
	}
	// [LLM Hub END: SEO 页面元数据、robots 和 sitemap] -- LLM Hub

	router.NoRoute(
		pluginDispatcher,
		middleware.RouteTag("web"),
		func(c *gin.Context) {
			// ServeFrontendFiles sends build files already compressed.
			if !frontendFS.Exists("/", c.Request.URL.Path) {
				compress(c)
			}
		},
		middleware.AccessTokenAudit(),
		middleware.GlobalWebRateLimit(frontendFS),
		middleware.Cache(),
		// [LLM Hub BEGIN: SEO 页面元数据、robots 和 sitemap] -- LLM Hub
		// Serve the homepage through the same metadata renderer as SPA routes;
		// ServeFrontendFiles would otherwise return the embedded index unchanged.
		func(c *gin.Context) {
			if c.Request.URL.Path == "/" || c.Request.URL.Path == "/index.html" {
				servePage(c)
				c.Abort()
				return
			}
			c.Next()
		},
		// [LLM Hub END: SEO 页面元数据、robots 和 sitemap] -- LLM Hub
		middleware.ServeFrontendFiles(frontendFS),
		func(c *gin.Context) {
			requestPath := c.Request.URL.Path
			if strings.HasPrefix(requestPath, "/v1") || strings.HasPrefix(requestPath, "/api") || strings.HasPrefix(requestPath, "/assets") {
				controller.RelayNotFound(c)
				return
			}
			// [LLM Hub BEGIN: SEO 页面元数据、robots 和 sitemap] -- LLM Hub
			// 原上游代码:
			// c.Header("Cache-Control", "no-store")
			// c.Data(http.StatusOK, "text/html; charset=utf-8", assets.IndexPage)
			servePage(c)
			// [LLM Hub END: SEO 页面元数据、robots 和 sitemap] -- LLM Hub
		},
	)
}
