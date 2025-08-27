package main

import (
	"context"
	"crypto/sha1"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()
var rdb *redis.Client

func main() {
	// Initialize Redis client
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379", // Redis server address
	})

	http.HandleFunc("/register", registerHandler)
	http.HandleFunc("/login", loginHandler)

	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// User structure
type User struct {
	Realname string `json:"realname"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Register handler
func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// Hash the password
	hashedPassword := fmt.Sprintf("%x", sha1.Sum([]byte(user.Password)))

	// Marshal user data to JSON
	userData, err := json.Marshal(User{
		Realname: user.Realname,
		Email:    user.Email,
		Password: hashedPassword,
	})
	if err != nil {
		http.Error(w, "Error marshaling user data", http.StatusInternalServerError)
		return
	}

	// Store user data in Redis
	err = rdb.Set(ctx, "login_"+user.Email, userData, 0).Err()
	if err != nil {
		http.Error(w, "Error storing user data", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, "User registered successfully")
}

// Login handler
func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// Fetch user data from Redis
	data, err := rdb.Get(ctx, "login_"+user.Email).Result()
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	var storedUser User
	if err := json.Unmarshal([]byte(data), &storedUser); err != nil {
		http.Error(w, "Error retrieving user data", http.StatusInternalServerError)
		return
	}

	// Hash the input password
	hashedInput := fmt.Sprintf("%x", sha1.Sum([]byte(user.Password)))

	if hashedInput == storedUser.Password {
		fmt.Fprintln(w, "Login successful!")
	} else {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
	}
}
