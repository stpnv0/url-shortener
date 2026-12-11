package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/wb-go/wbf/ginext"
)

type UserHandler interface {
	Register(c *ginext.Context)
	Login(c *ginext.Context)
	GetProfile(c *ginext.Context)
	UpdateProfile(c *ginext.Context)
	DeleteProfile(c *ginext.Context)
}

type FolderHandler interface {
	Create(c *ginext.Context)
	List(c *ginext.Context)
	Get(c *ginext.Context)
	Update(c *ginext.Context)
	Delete(c *ginext.Context)
}

type LinkHandler interface {
	Shorten(c *ginext.Context)
	List(c *ginext.Context)
	Get(c *ginext.Context)
	Update(c *ginext.Context)
	Delete(c *ginext.Context)
}

type AnalyticsHandler interface {
	GetAnalytics(c *ginext.Context)
}

type RedirectHandler interface {
	Redirect(c *ginext.Context)
}

func InitRouter(
	mode string,
	users UserHandler,
	folders FolderHandler,
	links LinkHandler,
	analytics AnalyticsHandler,
	redirect RedirectHandler,
	auth ginext.HandlerFunc,
	mw ...ginext.HandlerFunc,
) *ginext.Engine {
	router := ginext.New(mode)
	router.Use(gin.Recovery())
	router.Use(mw...)

	router.GET("/health", func(c *ginext.Context) {
		c.JSON(http.StatusOK, ginext.H{"status": "ok"})
	})

	router.GET("/s/:short_url", redirect.Redirect)

	publicAuth := router.Group("/api/v1/auth")
	publicAuth.POST("/register", users.Register)
	publicAuth.POST("/login", users.Login)

	private := router.Group("")
	private.Use(auth)
	{
		private.GET("/analytics/:short_url", analytics.GetAnalytics)

		api := private.Group("/api/v1")
		api.GET("/users/me", users.GetProfile)
		api.PATCH("/users/me", users.UpdateProfile)
		api.DELETE("/users/me", users.DeleteProfile)
		api.POST("/folders", folders.Create)
		api.GET("/folders", folders.List)
		api.GET("/folders/:id", folders.Get)
		api.PATCH("/folders/:id", folders.Update)
		api.DELETE("/folders/:id", folders.Delete)
		api.POST("/links", links.Shorten)
		api.GET("/links", links.List)
		api.GET("/links/:id", links.Get)
		api.PATCH("/links/:id", links.Update)
		api.DELETE("/links/:id", links.Delete)
	}

	router.LoadHTMLGlob("web/*.html")
	router.GET("/", func(c *ginext.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})
	router.Static("/static", "./web/static")

	return router
}
