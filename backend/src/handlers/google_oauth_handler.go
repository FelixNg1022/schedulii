package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"

	"schedulii/src/services"
	"schedulii/src/services/google_srv"
	"schedulii/src/utils"
)

type GoogleOauthHandler struct{}

var sessionService *services.SessionService

func NewGoogleOauthHandler() GoogleOauthHandler {
	return GoogleOauthHandler{}
}

func (goh *GoogleOauthHandler) HandleLogin(c *gin.Context) {
	config := utils.ReadGoogleAPICredentials()

	authURL := config.AuthCodeURL("state-unknown", oauth2.AccessTypeOffline, oauth2.ApprovalForce)
	c.JSON(http.StatusOK, authURL)
}

func (goh *GoogleOauthHandler) HandleCallback(c *gin.Context) {
	// session := sessions.Default(c)
	status := c.Writer.Status()
	if status != http.StatusOK {
		log.Fatalf("Error on OAUTH redirect.")
	}

	config := utils.ReadGoogleAPICredentials()

	authCode := c.Request.URL.Query().Get("code")
	// email := c.Request.URL.Query().Get("")
	tok, err := config.Exchange(c, authCode)
	if err != nil {
		log.Fatalf("Unable to retrieve token from web.")
	}
	user := google_srv.GetGoogleUserData(tok)
	uuid, err := sessionService.CreateSession(tok, user.Email);
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error creating session": err.Error()})
	}
	// utils.SaveOauthTokenToSession(session, tok)

	// jwtToken, err := utils.GenerateUserJWT(user.Email)
	// if err != nil {
	// 	c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	// }
	c.Redirect(http.StatusSeeOther, "/?token="+uuid)
}
