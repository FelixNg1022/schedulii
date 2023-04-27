package models

import (
	"golang.org/x/oauth2"
)

type Session struct {
	SessionId  string
	OauthToken *oauth2.Token
	UserId     string
	Expiry     int
}
