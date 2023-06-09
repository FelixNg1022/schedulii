package utils

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

func ReadGoogleAPICredentials() *oauth2.Config {
	credentials, ok := os.LookupEnv("GOOGLE_APP_CREDENTIALS")
	if !ok {
		log.Fatalf("unable to get credentials")
	}

	config, err := google.ConfigFromJSON([]byte(credentials),
		"https://www.googleapis.com/auth/calendar.readonly",
		"https://www.googleapis.com/auth/userinfo.profile",
		"openid email profile",
	)
	if err != nil {
		log.Fatalf("Unable to parse client secret file to config: %v", err)
	}

	return config
}

func OauthTokenFromSession(s sessions.Session) (*oauth2.Token, bool) {
	// TODO: replace this function's usages with
	// session_service.go's GetOauthToken function
	tok, ok := s.Get("token").(oauth2.Token)
	if !ok {
		return nil, false
	}

	return &tok, tok.Valid()
}

func GetGoogleClient(c *gin.Context) (*http.Client, bool) {
	// TODO: replace lines 58-62 with a call to session_service.go's GetOauthToken
	config := ReadGoogleAPICredentials()
	session := sessions.Default(c)
	tok, valid := OauthTokenFromSession(session)
	if !valid {
		return nil, false
	}

	return config.Client(c, tok), true
}
