package google

import (
	"net/http"

	"schedulii/src/utils"

	"github.com/gin-gonic/gin"
	"schedulii/src/services/google_srv"
)

type GoogleEventHandler struct {
	s google_srv.EventService
}

func NewGoogleEventHandler() GoogleEventHandler {
	return GoogleEventHandler{
		s: google_srv.NewEventService(),
	}
}

// Gets a User's Calendar Events as a JSON file
func (geh GoogleEventHandler) UserCalendarEventsHandler(c *gin.Context) {
	client, ok := utils.GetGoogleClient(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, "No google client or credentials found (login)")

	} else {
		calendarEvents := geh.s.GetCalendarEvents(client)
		c.JSON(http.StatusOK, calendarEvents)
	}

}
