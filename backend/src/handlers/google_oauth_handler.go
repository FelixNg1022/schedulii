package handlers

import (
	"log"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"

	"schedulii/src/services/google_srv"
	"schedulii/src/utils"
)

type GoogleOauthHandler struct{}

func NewGoogleOauthHandler() GoogleOauthHandler {
	return GoogleOauthHandler{}
}

func (goh *GoogleOauthHandler) HandleLogin(c *gin.Context) {
	config := utils.ReadGoogleAPICredentials()

	authURL := config.AuthCodeURL("state-unknown", oauth2.AccessTypeOffline, oauth2.ApprovalForce)
	c.JSON(http.StatusOK, authURL)
}

func (goh *GoogleOauthHandler) HandleCallback(c *gin.Context) {
	session := sessions.Default(c)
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
	// TODO: tok is the token, here we just need to save it into the session

	utils.SaveOauthTokenToSession(session, tok)

	user := google_srv.GetGoogleUserData(tok)
	// TODO: instead of generating a jwt, modify the session
	jwtToken, err := utils.GenerateUserJWT(user.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	c.Redirect(http.StatusSeeOther, "/?token="+jwtToken)
}
