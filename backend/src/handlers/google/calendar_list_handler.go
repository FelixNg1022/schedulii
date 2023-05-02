package google

import (
	"net/http"

	"schedulii/src/services/google_srv"
	"schedulii/src/utils"

	"github.com/gin-gonic/gin"
)

type GoogleCalendarHandler struct {
	s google_srv.CalendarService
}

func NewGoogleCalendarHandler() GoogleCalendarHandler {
	return GoogleCalendarHandler{
		s: google_srv.NewCalendarService(),
	}
}
func (h *GoogleCalendarHandler) UserCalendarListHandler(c *gin.Context) {
	client, ok := utils.GetGoogleClient(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, "No google client or credentials found (login)")
	} else {
		calendars := h.s.GetUserCalendarList(client)
		c.JSON(http.StatusOK, calendars)
	}

}
