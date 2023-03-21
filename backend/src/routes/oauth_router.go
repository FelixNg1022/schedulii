package routes

import (
	"github.com/gin-gonic/gin"

	"schedulii/src/handlers"
)

type OauthRouter struct {
	ginEngine    *gin.Engine
	oauthHandler handlers.GoogleOauthHandler
}

func NewOauthRouter(
	engine *gin.Engine,
	oauthHandler handlers.GoogleOauthHandler,
) OauthRouter {
	return OauthRouter{
		ginEngine:    engine,
		oauthHandler: oauthHandler,
	}
}

func (r *OauthRouter) SetupOauthRoutes() {
	routerGroup := r.ginEngine.Group("/google")
	routerGroup.GET("/auth", r.oauthHandler.HandleLogin)
	routerGroup.GET("/callback", r.oauthHandler.HandleCallback)
}
