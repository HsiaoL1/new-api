package router

import (
	"fmt"
	"github.com/QuantumNous/new-api/service/assetgw"
	"net/http"
	"os"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/middleware"

	"github.com/gin-gonic/gin"
)

func SetRouter(router *gin.Engine, assets WebAssets) {
	if err := assetgw.Init(); err != nil {
		panic(err)
	}
	router.POST("/", middleware.GlobalAPIRateLimit(), assetgw.Signed, middleware.TokenAuth(), assetgw.Handle)
	credentials := router.Group("/api/me/aicc-credentials", middleware.CriticalRateLimit(), middleware.TokenAuth())
	credentials.POST("", assetgw.Credentials)
	credentials.GET("", assetgw.Credentials)
	credentials.DELETE("/:ak", assetgw.Credentials)
	video := router.Group("/api/v3/contents/generations/tasks", middleware.GlobalAPIRateLimit(), middleware.TokenAuth())
	video.GET("", controller.ListSeedance)
	video.DELETE("/:task_id", controller.CancelSeedance)
	SetApiRouter(router)
	SetDashboardRouter(router)
	SetRelayRouter(router)
	SetTaskPluginProtocolRouter(router)
	SetVideoRouter(router)
	SetTaskRouter(router)
	pluginDispatcher := SetPluginRouter(router)
	frontendBaseUrl := os.Getenv("FRONTEND_BASE_URL")
	if common.IsMasterNode && frontendBaseUrl != "" {
		frontendBaseUrl = ""
		common.SysLog(common.LogText("FRONTEND_BASE_URL is ignored on master node"))
	}
	if frontendBaseUrl == "" {
		SetWebRouter(router, assets, pluginDispatcher)
	} else {
		frontendBaseUrl = strings.TrimSuffix(frontendBaseUrl, "/")
		router.NoRoute(
			pluginDispatcher,
			middleware.RouteTag("web"),
			middleware.AccessTokenAudit(),
			func(c *gin.Context) {
				c.Redirect(http.StatusMovedPermanently, fmt.Sprintf("%s%s", frontendBaseUrl, c.Request.RequestURI))
			},
		)
	}
}
