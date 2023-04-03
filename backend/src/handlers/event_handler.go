package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"schedulii/src/models"
)

type EventHandler struct {
	s EventServicer
}

type EventServicer interface {
	CreateEvent(event models.Event) error
	ReadEvent(event models.Event) (models.Event, error)
}

func NewEventHandler(s EventServicer) EventHandler {
	return EventHandler{
		s: s,
	}
}

func (h *EventHandler) HandleReadEvent() gin.HandlerFunc {
	return func(c *gin.Context) {
		var e models.Event
		err := c.ShouldBindQuery(&e)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"query error": err.Error()})
			return
		}
		event, err := h.s.ReadEvent(e)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"read error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, event)
	}
}

func (h *EventHandler) HandleCreateEvent() gin.HandlerFunc {
	return func(c *gin.Context) {
		var e models.Event
		err := c.ShouldBindJSON(&e)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"request body invalid": err.Error()})
			return
		}
		err = h.s.CreateEvent(e)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"create error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, e)
	}
}
