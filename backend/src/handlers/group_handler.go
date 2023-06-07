package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"schedulii/src/models"
)

type GroupHandler struct {
	gs GroupServicer
}

type GroupServicer interface {
	ReadGroup(group models.Group) (models.Group, error)
	CreateGroup(group models.Group) error
}

func NewGroupHandler(gs GroupServicer) GroupHandler {
	return GroupHandler{
		gs: gs,
	}
}

func (gh *GroupHandler) HandleReadGroup() gin.HandlerFunc {
	fn := func(c *gin.Context) {
		var g models.Group
		err := c.ShouldBindQuery(&g)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		group, err := gh.gs.ReadGroup(g)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}
		c.JSON(200, group)
	}
	return fn
}

func (gh *GroupHandler) HandleCreateGroup() gin.HandlerFunc {
	fn := func(c *gin.Context) {
		var g models.Group
		err := c.ShouldBindJSON(&g)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"request body invalid": err.Error()})
			return
		}
		err = gh.gs.CreateGroup(g)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"create error": err.Error()})
			return
		}
	}
	return fn
}
