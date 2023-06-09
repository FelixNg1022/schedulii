package models

import "golang.org/x/oauth2"

type Session struct {
	SessionId  string
	UserId     string
	OauthToken *oauth2.Token
}
