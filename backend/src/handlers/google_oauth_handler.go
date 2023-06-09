package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	uuid2 "github.com/google/uuid"
	"golang.org/x/oauth2"

	"schedulii/src/models"
	"schedulii/src/services/google_srv"
	"schedulii/src/utils"
)

type GoogleOauthHandler struct {
	ss SessionServicer
}

type SessionServicer interface {
	CreateSession(sessionId string, userId string, token *oauth2.Token) (string, error)
	GetSession(sessionId string) (models.Session, error)
}

func NewGoogleOauthHandler(ss SessionServicer) GoogleOauthHandler {
	return GoogleOauthHandler{
		ss: ss,
	}
}

func (goh *GoogleOauthHandler) HandleLogin(c *gin.Context) {
	config := utils.ReadGoogleAPICredentials()

	authURL := config.AuthCodeURL("state-unknown", oauth2.AccessTypeOffline, oauth2.ApprovalForce)
	c.JSON(http.StatusOK, authURL)
}

func (goh *GoogleOauthHandler) HandleCallback(c *gin.Context) {
	status := c.Writer.Status()
	if status != http.StatusOK {
		log.Fatalf("Error on OAUTH redirect.")
	}

	config := utils.ReadGoogleAPICredentials()

	authCode := c.Request.URL.Query().Get("code")
	tok, err := config.Exchange(c, authCode)
	if err != nil {
		log.Fatalf("Unable to retrieve token from web.")
	}

	user := google_srv.GetGoogleUserData(tok)
	if user == nil || user.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error retrieving user data": "nil user or email"})
	}

	uuid, err := goh.ss.CreateSession(uuid2.New().String(), user.Email, tok)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error creating session": err.Error()})
	}

	c.Redirect(http.StatusSeeOther, "/?token="+uuid)
}
