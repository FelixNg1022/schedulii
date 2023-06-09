//go:build integration
// +build integration

package services

import (
	"log"
	"testing"

	"github.com/go-redis/redis"
	"github.com/stretchr/testify/assert"
	"golang.org/x/oauth2"

	"schedulii/src/db"
	"schedulii/src/models"
)

var redisClient *redis.Client
var sessionService SessionService

var testSessionId = "1234"
var testSessionUserId = "1235"
var testSessionOauthToken = &oauth2.Token{}
var testSession models.Session

func initSessionTest() {
	var err error

	redisClient, err = db.NewRedisConnection()
	if err != nil {
		log.Fatalf("Error initializing redis client for integration test: %s", err)
	}

	sessionService = SessionService{
		rdb: redisClient,
	}

	testSession = models.Session{
		SessionId:  testSessionId,
		UserId:     testSessionUserId,
		OauthToken: testSessionOauthToken,
	}
}

func afterEachSessionTest() {
	_, err := redisClient.FlushDB().Result()
	if err != nil {
		log.Fatalf("Error on redis teardown: %s", err)
	}
}

func TestSessionService(t *testing.T) {
	initSessionTest()

	t.Run("Test create session returns nil on valid session",
		func(t *testing.T) {
			actualSessionId, err := sessionService.CreateSession(testSessionId, testSessionUserId, testSessionOauthToken)
			if err != nil {
				t.Errorf("Expected nil error, got %s", err)
			}
			assert.Equal(t, testSessionId, actualSessionId)

			returnedSession, err := sessionService.GetSession(testSessionId)
			assert.Equal(t, returnedSession.UserId, testSessionUserId)
			assert.Equal(t, returnedSession.SessionId, testSessionId)
			assert.Equal(t, returnedSession.OauthToken, testSessionOauthToken)
			assert.Nil(t, err)
			assert.Equal(t, redisClient.DBSize().Val(), int64(1))
		})

	t.Run("Test delete session returns nil on valid session", func(t *testing.T) {
		_, err := sessionService.CreateSession(testSessionId, testSessionUserId, testSessionOauthToken)
		if err != nil {
			t.Errorf("Expected nil error, got %s", err)
		}

		err = sessionService.DeleteSession(testSessionId)
		assert.Nil(t, err)
		assert.Equal(t, redisClient.DBSize().Val(), int64(0))
	})

	t.Run("Test delete session returns nil on session key not found", func(t *testing.T) {
		err := sessionService.DeleteSession("invalid")
		assert.Nil(t, err)
	})

	t.Run("Test validate valid sessions returns true", func(t *testing.T) {
		_, err := sessionService.CreateSession(testSessionId, testSessionUserId, testSessionOauthToken)
		if err != nil {
			t.Errorf("Expected nil error, got %s", err)
		}

		assert.True(t, sessionService.ValidateSession(testSessionId))
	})

	t.Run("Test validate invalid sessions returns false", func(t *testing.T) {
		assert.False(t, sessionService.ValidateSession("invalid"))
	})

	t.Cleanup(func() {
		afterEachSessionTest()
		redisClient.Close()
	})
}
