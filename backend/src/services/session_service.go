package services

import (
	"encoding/json"
	"time"

	"schedulii/src/models"

	"github.com/go-redis/redis"
	"golang.org/x/oauth2"
)

type SessionService struct {
	rdb *redis.Client
}

func NewSessionService(rdb *redis.Client) *SessionService {
	return &SessionService{
		rdb: rdb,
	}
}

func (ss *SessionService) CreateSession(sessionId string, userId string, token *oauth2.Token) (string, error) {
	session := models.Session{
		SessionId:  sessionId,
		UserId:     userId,
		OauthToken: token,
	}

	sessionJson, err := json.Marshal(session)
	if err != nil {
		return "", err
	}
	return session.SessionId, ss.rdb.Set(session.SessionId, sessionJson, time.Hour).Err()
}

func (ss *SessionService) DeleteSession(sessionId string) error {
	return ss.rdb.Del(sessionId).Err()
}

func (ss *SessionService) ValidateSession(sessionId string) bool {
	_, err := ss.rdb.Get(sessionId).Result()
	if err == redis.Nil {
		return false
	} else if err != nil {
		return false
	} else {
		return true
	}
}

func (ss *SessionService) GetSession(sessionId string) (models.Session, error) {
	var session models.Session
	val, err := ss.rdb.Get(sessionId).Result()
	if err != nil {
		return session, err
	}
	err = json.Unmarshal([]byte(val), &session)
	if err != nil {
		return session, err
	}
	return session, nil
}
