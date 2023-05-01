package services

import (
	"schedulii/src/models"

	"golang.org/x/oauth2"
)

type SessionService struct {
	repository SessionRepositor
}

type SessionRepositor interface {
	CreateSession(token *oauth2.Token, email string) (string, error)
	DeleteSession(sessionId string) error
	ValidateSession(sessionId string) (bool, error)
	GetSession(sessionId string) (models.Session, error)
	GetOauthToken(sessionId string) (*oauth2.Token, error)
}

func NewSessionService(repository SessionRepositor) *SessionService {
	return &SessionService{
		repository: repository,
	}
}

func (ss *SessionService) CreateSession(token *oauth2.Token, email string) (string, error) {
	uuid, err := ss.repository.CreateSession(token, email)
	if err != nil {
		return uuid, err
	}
	return uuid, nil
}

func (ss *SessionService) DeleteSession(sessionId string) error {
	err := ss.repository.DeleteSession(sessionId)
	if err != nil {
		return err
	}
	return nil
}

func (ss *SessionService) ValidateSession(sessionId string) (bool, error) {
	result, err := ss.repository.ValidateSession(sessionId)
	if err != nil {
		return false, err
	}
	return result, nil
}

func (ss *SessionService) GetSession(sessionId string) (models.Session, error) {
	session, err := ss.repository.GetSession(sessionId)
	if err != nil {
		return session, err
	}
	return session, nil
}

func (ss *SessionService) GetOauthToken(sessionId string) (*oauth2.Token, error) {
	token, err := ss.repository.GetOauthToken(sessionId)
	if err != nil {
		return token, err
	}
	return token, nil
}
