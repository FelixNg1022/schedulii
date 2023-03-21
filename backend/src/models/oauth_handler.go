package models

import (
	"github.com/gin-gonic/gin"
)

type OAuthHandler interface {
	HandleLogin(c *gin.Context)
	HandleCallBack(c *gin.Context)
}
