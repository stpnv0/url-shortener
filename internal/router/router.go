package router

import (
	"net/http"

	"github.com/wb-go/wbf/ginext"
)

type LinkHandler interface {
	Shorten(c *ginext.Context)
}
type RedirectHandler interface {
	Redirect(c *ginext.Context)
}
type AnalyticsHandler interface {
	GetAnalytics(c *ginext.Context)
}

func InitRouter(
	mode string,
	linkHandler LinkHandler,
	redirectHandler RedirectHandler,
	analyticsHandler AnalyticsHandler,
) *ginext.Engine {
	router := ginext.New(mode)
	router.Use(ginext.Logger())
	router.Use(ginext.Recovery())

	router.GET("/health", func(c *ginext.Context) {
		c.JSON(http.StatusOK, ginext.H{"status": "ok"})
	})

	router.POST("/shorten", linkHandler.Shorten)
	router.GET("/s/:short_url", redirectHandler.Redirect)
	router.GET("/analytics/:short_url", analyticsHandler.GetAnalytics)

	router.LoadHTMLGlob("web/*.html")
	router.GET("/", func(c *ginext.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})
	router.Static("/static", "./web/static")

	return router
}
