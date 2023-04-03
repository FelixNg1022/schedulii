package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"schedulii/src/models"
)

type UserHandler struct {
	us UserServicer
}

type UserServicer interface {
	CreateUser(user models.User) error
	ReadUser(user models.User) (models.User, error)
}

func NewUserHandler(us UserServicer) UserHandler {
	return UserHandler{
		us: us,
	}
}

func (uh *UserHandler) HandleReadUser() gin.HandlerFunc {
	fn := func(c *gin.Context) {
		var u models.User
		err := c.ShouldBindQuery(&u)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		user, err := uh.us.ReadUser(u)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}
		c.JSON(200, user)
	}
	return gin.HandlerFunc(fn)
}
