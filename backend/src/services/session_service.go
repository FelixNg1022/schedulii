package services

import (
	"schedulii/src/models"
	uuid "github.com/satori/go.uuid"
)

type SessionService struct {
	redis sessionRedis
}

type sessionRedis interface {
	CreateSession(session models.Session) error
	DeleteSession(session models.Session) error
	ValidateSession(session models.Session) (bool, error)
}

func (ss *SessionService) CreateSession(session models.Session) error {
	session.SessionId = uuid.NewV4().String()
	err := ss.redis.CreateSession(session)
	if err != nil {
		return err
	}
	return nil
}
