package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"

	"schedulii/src/models"
)

var eventHandler EventHandler
var mockEventService MockEventService
var router *gin.Engine
var responseRecorder *httptest.ResponseRecorder
var dummyEvent models.Event
var dummyEventJson []byte
var dummyInvalidJson []byte

type MockEventService struct{}

var mockCreateEvent func(event models.Event) error
var mockReadEvent func(event models.Event) (models.Event, error)
var mockUpdateEvent func(event models.Event) error

func (mock *MockEventService) Create(event models.Event) error {
	return mockCreateEvent(event)
}
func (mock *MockEventService) Read(event models.Event) (models.Event, error) {
	return mockReadEvent(event)
}
func (mock *MockEventService) Update(event models.Event) error {
	return mockUpdateEvent(event)
}

func initEventHandlerTest() {
	mockEventService = MockEventService{}
	eventHandler = NewEventHandler(&mockEventService)

	router = gin.Default()
	router.GET("/readEvent", eventHandler.HandleReadEvent())
	router.POST("/createEvent", eventHandler.HandleCreateEvent())

	dummyEvent = models.Event{
		EventId:   1234,
		GroupId:   1234,
		EventName: "Sample",
		StartTime: time.Date(2023, time.January, 1, 0, 0, 0, 0, time.UTC),
		EndTime:   time.Date(2023, time.January, 1, 1, 20, 0, 0, time.UTC),
	}

	eventJson, _ := json.Marshal(dummyEvent)
	invalidJson, _ := json.Marshal(models.Event{GroupId: 123})
	dummyEventJson = eventJson
	dummyInvalidJson = invalidJson
}

func TestEventHandler(t *testing.T) {
	initEventHandlerTest()

	t.Run(
		"Read new event returns ok response",
		func(t *testing.T) {
			mockReadEvent = func(event models.Event) (models.Event, error) {
				return dummyEvent, nil
			}

			req, _ := http.NewRequest("GET", "/readEvent?eventId=1234", nil)
			responseRecorder = httptest.NewRecorder()
			router.ServeHTTP(responseRecorder, req)

			assert.Equal(t, 200, responseRecorder.Code)
			assert.Equal(t, string(dummyEventJson), responseRecorder.Body.String())
		},
	)

	t.Run(
		"Read new event returns bad request",
		func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/readEvent?event=1235", nil)
			responseRecorder = httptest.NewRecorder()
			router.ServeHTTP(responseRecorder, req)

			assert.Equal(t, http.StatusBadRequest, responseRecorder.Code)
		},
	)

	t.Run(
		"Read new event returns error with reading database",
		func(t *testing.T) {
			mockReadEvent = func(event models.Event) (models.Event, error) {
				return event, pgx.ErrNoRows
			}

			req, _ := http.NewRequest("GET", "/readEvent?eventId=1235", nil)
			responseRecorder = httptest.NewRecorder()
			router.ServeHTTP(responseRecorder, req)

			assert.Equal(t, http.StatusInternalServerError, responseRecorder.Code)
		},
	)

	t.Run(
		"Create new event, returns status ok",
		func(t *testing.T) {
			mockCreateEvent = func(event models.Event) error {
				return nil
			}

			req, _ := http.NewRequest(
				"POST",
				"/createEvent?eventId=1235",
				io.NopCloser(bytes.NewBuffer(dummyEventJson)),
			)
			responseRecorder = httptest.NewRecorder()
			router.ServeHTTP(responseRecorder, req)

			assert.Equal(t, http.StatusOK, responseRecorder.Code)
			assert.Equal(t, string(dummyEventJson), responseRecorder.Body.String())
		},
	)

	t.Run(
		"Create new event, malformed request",
		func(t *testing.T) {
			req, _ := http.NewRequest(
				"POST",
				"/createEvent",
				io.NopCloser(bytes.NewBuffer(dummyInvalidJson)),
			)
			responseRecorder = httptest.NewRecorder()
			router.ServeHTTP(responseRecorder, req)

			assert.Equal(t, http.StatusBadRequest, responseRecorder.Code)
		},
	)

	t.Run(
		"Create new event, cannot create new event",
		func(t *testing.T) {
			mockCreateEvent = func(event models.Event) error {
				return pgx.ErrTxCommitRollback
			}

			req, _ := http.NewRequest(
				"POST",
				"/createEvent?event=1235",
				io.NopCloser(bytes.NewBuffer(dummyInvalidJson)),
			)
			responseRecorder = httptest.NewRecorder()
			router.ServeHTTP(responseRecorder, req)

			assert.Equal(t, http.StatusBadRequest, responseRecorder.Code)
		},
	)
}
