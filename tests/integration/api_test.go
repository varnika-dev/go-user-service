// +build integration

package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ecommerce-backend/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type APITestSuite struct {
	suite.Suite
	server *httptest.Server
	client *http.Client
}

func (suite *APITestSuite) SetupSuite() {
	// Setup test server
	// This would typically involve setting up a test database and server
	suite.client = &http.Client{}
}

func (suite *APITestSuite) TearDownSuite() {
	if suite.server != nil {
		suite.server.Close()
	}
}

func (suite *APITestSuite) TestHealthEndpoint() {
	req, err := http.NewRequest("GET", suite.server.URL+"/health", nil)
	suite.NoError(err)

	resp, err := suite.client.Do(req)
	suite.NoError(err)
	defer resp.Body.Close()

	suite.Equal(http.StatusOK, resp.StatusCode)
}

func (suite *APITestSuite) TestUserRegistration() {
	user := models.CreateUserRequest{
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
		Phone:     "+1234567890",
	}

	jsonData, err := json.Marshal(user)
	suite.NoError(err)

	req, err := http.NewRequest("POST", suite.server.URL+"/api/v1/auth/register", bytes.NewBuffer(jsonData))
	suite.NoError(err)
	req.Header.Set("Content-Type", "application/json")

	resp, err := suite.client.Do(req)
	suite.NoError(err)
	defer resp.Body.Close()

	suite.Equal(http.StatusCreated, resp.StatusCode)

	var response models.UserProfile
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.Equal(user.Email, response.Email)
	suite.Equal(user.FirstName, response.FirstName)
	suite.Equal(user.LastName, response.LastName)
}

func (suite *APITestSuite) TestUserLogin() {
	// First register a user
	suite.TestUserRegistration()

	loginReq := models.LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	jsonData, err := json.Marshal(loginReq)
	suite.NoError(err)

	req, err := http.NewRequest("POST", suite.server.URL+"/api/v1/auth/login", bytes.NewBuffer(jsonData))
	suite.NoError(err)
	req.Header.Set("Content-Type", "application/json")

	resp, err := suite.client.Do(req)
	suite.NoError(err)
	defer resp.Body.Close()

	suite.Equal(http.StatusOK, resp.StatusCode)

	var response models.LoginResponse
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.NotEmpty(response.Token)
	suite.Equal(loginReq.Email, response.User.Email)
}

func (suite *APITestSuite) TestProductListing() {
	req, err := http.NewRequest("GET", suite.server.URL+"/api/v1/products", nil)
	suite.NoError(err)

	resp, err := suite.client.Do(req)
	suite.NoError(err)
	defer resp.Body.Close()

	suite.Equal(http.StatusOK, resp.StatusCode)

	var response models.ProductListResponse
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.GreaterOrEqual(response.Total, 0)
	suite.GreaterOrEqual(response.Page, 1)
	suite.GreaterOrEqual(response.PerPage, 1)
}

func TestAPITestSuite(t *testing.T) {
	suite.Run(t, new(APITestSuite))
}

// Helper functions for testing

func createTestUser(t *testing.T, server *httptest.Server) (models.UserProfile, string) {
	user := models.CreateUserRequest{
		Email:     "testuser@example.com",
		Password:  "password123",
		FirstName: "Test",
		LastName:  "User",
		Phone:     "+1234567890",
	}

	// Register user
	jsonData, _ := json.Marshal(user)
	req, _ := http.NewRequest("POST", server.URL+"/api/v1/auth/register", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()

	var userProfile models.UserProfile
	json.NewDecoder(resp.Body).Decode(&userProfile)

	// Login to get token
	loginReq := models.LoginRequest{
		Email:    user.Email,
		Password: user.Password,
	}

	jsonData, _ = json.Marshal(loginReq)
	req, _ = http.NewRequest("POST", server.URL+"/api/v1/auth/login", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	resp, err = client.Do(req)
	assert.NoError(t, err)
	defer resp.Body.Close()

	var loginResp models.LoginResponse
	json.NewDecoder(resp.Body).Decode(&loginResp)

	return userProfile, loginResp.Token
}

func createAuthenticatedRequest(method, url, token string, body []byte) *http.Request {
	var req *http.Request
	if body != nil {
		req, _ = http.NewRequest(method, url, bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req, _ = http.NewRequest(method, url, nil)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	return req
}