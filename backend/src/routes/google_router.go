package routes

import (
	"github.com/gin-gonic/gin"

	"schedulii/src/handlers/google"
)

type GoogleRouter struct {
	ginEngine             *gin.Engine
	googleEventHandler    google.GoogleEventHandler
	googleCalendarHandler google.GoogleCalendarHandler
}

func NewGoogleRouter(
	engine *gin.Engine,
	googleEventHandler google.GoogleEventHandler,
) GoogleRouter {
	return GoogleRouter{
		ginEngine:          engine,
		googleEventHandler: googleEventHandler,
	}
}

func (r *GoogleRouter) SetupGoogleRoutes() {
	routerGroup := r.ginEngine.Group("/google")
	routerGroup.GET("/userEventJson", r.googleEventHandler.UserCalendarEventsHandler)
	routerGroup.GET("/userCalendarList", r.googleCalendarHandler.UserCalendarListHandler)
}
