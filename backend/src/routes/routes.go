package routes

import (
	"github.com/gin-gonic/contrib/static"
	"github.com/gin-gonic/gin"

	"schedulii/src/handlers"
)

type Router struct {
	ginEngine *gin.Engine
}

func NewRouter(
	ginEngine *gin.Engine,
) Router {
	return Router{
		ginEngine: ginEngine,
	}
}

func (r *Router) SetupRoutes() {
	// Serve frontend build
	r.ginEngine.Use(static.Serve("/", static.LocalFile("../../frontend/build", true)))

	r.ginEngine.GET("/health", handlers.HealthCheck)

	r.ginEngine.Group("/data")
}
