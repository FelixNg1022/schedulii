package repositories

import (
	"encoding/json"
	"schedulii/src/models"

	"github.com/go-redis/redis"
	uuid "github.com/satori/go.uuid"
	"golang.org/x/oauth2"
)

type SessionRepository struct {
	rdb *redis.Client
}

func NewSessionRepository(rdb *redis.Client) *SessionRepository {
	return &SessionRepository{
		rdb: rdb,
	}
}

func (ss *SessionRepository) CreateSession(token *oauth2.Token, email string) (string, error) {
	session := models.Session {
		SessionId: uuid.NewV4().String(),
		OauthToken: token,
		UserId: email,
		Expiry: 3600,
	}

	json, err := json.Marshal(session)
	if err != nil {
		return "", err
	}
	// TODO: potentially set expiry here instead of in struct
	return session.SessionId, ss.rdb.Set(session.SessionId, json, 0).Err()
}

func (ss *SessionRepository) DeleteSession(sessionId string) error {
	return ss.rdb.Del(sessionId).Err()
}

func (ss *SessionRepository) ValidateSession(sessionId string) (bool, error) {
	_, err := ss.rdb.Get(sessionId).Result()
	if err == redis.Nil {
		return false, err
	} else if err != nil {
		panic(err)
	} else {
		return true, nil
	}
}

func (ss *SessionRepository) GetSession(sessionId string) (models.Session, error) {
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

func (ss *SessionRepository) GetOauthToken(sessionId string) (*oauth2.Token, error) {
	var session models.Session
	val, err := ss.rdb.Get(sessionId).Result()
	if err != nil {
		return session.OauthToken, err
	}
	err = json.Unmarshal([]byte(val), &session)
	if err != nil {
		return session.OauthToken, err
	}
	return session.OauthToken, nil
}
