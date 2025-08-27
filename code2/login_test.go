package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/redis/go-redis/v9"
)

func TestRegisterAndLogin(t *testing.T) {
	// Initialize Redis client for testing
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	// Test user registration
	registerUser := map[string]string{
		"realname": "Aberto Doni Sianturi",
		"email":    "adss@gmail.com",
		"password": "password123",
	}

	registerBody, _ := json.Marshal(registerUser)
	req := httptest.NewRequest("POST", "/register", bytes.NewBuffer(registerBody))
	w := httptest.NewRecorder()

	// Call the register handler
	registerHandler(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("User registration failed: %s", w.Body.String())
	}

	// Test successful login
	loginUser := map[string]string{
		"email":    "adss@gmail.com",
		"password": "password123",
	}

	loginBody, _ := json.Marshal(loginUser)
	req = httptest.NewRequest("POST", "/login", bytes.NewBuffer(loginBody))
	w = httptest.NewRecorder()

	// Call the login handler
	loginHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Login failed: %s", w.Body.String())
	}

	// Test failed login (wrong password)
	failedLoginUser := map[string]string{
		"email":    "adss@gmail.com",
		"password": "wrongpassword",
	}

	failedLoginBody, _ := json.Marshal(failedLoginUser)
	req = httptest.NewRequest("POST", "/login", bytes.NewBuffer(failedLoginBody))
	w = httptest.NewRecorder()

	// Call the login handler
	loginHandler(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Failed login test failed: %s", w.Body.String())
	}
}
