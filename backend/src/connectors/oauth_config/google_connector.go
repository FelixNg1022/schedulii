package oauth_config

import (
	"context"
	"log"
	"net/http"
	"os"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type GoogleConnector struct {
	config *oauth2.Config
}

func NewGoogleConnector() GoogleConnector {
	return GoogleConnector{
		config: initOauthConfiguration(),
	}
}

func initOauthConfiguration() *oauth2.Config {
	credentials, ok := os.LookupEnv("GOOGLE_APP_CREDENTIALS")
	if !ok {
		log.Fatalf("unable to retrieve google credentials")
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

func (c *GoogleConnector) GetGoogleClient(token *oauth2.Token) *http.Client {
	return c.config.Client(context.Background(), token)
}
