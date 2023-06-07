package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"schedulii/src/models"
)

var groupHandler GroupHandler
var mockGroupService MockGroupService
var dummyGroup models.Group
var dummyGroupJson []byte
var dummyInvalidGroupJson []byte

type MockGroupService struct{}

var mockCreateGroup func(group models.Group) error
var mockReadGroup func(group models.Group) (models.Group, error)

func (mock *MockGroupService) CreateGroup(group models.Group) error {
	return mockCreateGroup(group)
}

func (mock *MockGroupService) ReadGroup(group models.Group) (models.Group, error) {
	return mockReadGroup(group)
}

func initGroupHandlerTest() {
	mockGroupService = MockGroupService{}
	groupHandler = NewGroupHandler(&mockGroupService)

	router = gin.Default()
	router.GET("/readGroup", groupHandler.HandleReadGroup())
	router.POST("/createGroup", groupHandler.HandleCreateGroup())

	dummyGroup = models.Group{
		GroupID:   1234,
		GroupName: "Party",
		GroupURL:  "test.com",
	}

	dummyGroupJson, _ = json.Marshal(dummyGroup)
	dummyInvalidGroupJson, _ = json.Marshal(models.Group{})
}

func TestGroupHandler(t *testing.T) {
	initGroupHandlerTest()

	var readGroupTests = []struct {
		description  string
		outGroup     models.Group
		outError     error
		responseCode int
	}{
		{"ReadGroup returns ok response", dummyGroup, nil, http.StatusOK},
		{"ReadGroup returns error", models.Group{}, errors.New("fail"), http.StatusBadRequest},
	}

	for _, tc := range readGroupTests {
		t.Run(
			tc.description,
			func(t *testing.T) {
				mockReadGroup = func(group models.Group) (models.Group, error) {
					return tc.outGroup, tc.outError
				}

				req, _ := http.NewRequest("GET", "/readGroup?groupId=1234", nil)
				responseRecorder = httptest.NewRecorder()
				router.ServeHTTP(responseRecorder, req)

				assert.Equal(t, tc.responseCode, responseRecorder.Code)
				if tc.responseCode == http.StatusOK {
					assert.Equal(t, string(dummyGroupJson), responseRecorder.Body.String())
				}
			},
		)
	}

	var createGroupTests = []struct {
		description  string
		inGroup      models.Group
		outError     error
		responseCode int
	}{
		{"Create group success", dummyGroup, nil, http.StatusOK},
		{"Create group failure", models.Group{}, errors.New("fail"), http.StatusBadRequest},
	}

	for _, tc := range createGroupTests {
		t.Run(
			tc.description,
			func(t *testing.T) {
				mockCreateGroup = func(group models.Group) error {
					return tc.outError
				}

				req, _ := http.NewRequest("POST", "/createGroup", io.NopCloser(bytes.NewBuffer(dummyGroupJson)))
				responseRecorder = httptest.NewRecorder()
				router.ServeHTTP(responseRecorder, req)

				assert.Equal(t, tc.responseCode, responseRecorder.Code)
			},
		)
	}

}
