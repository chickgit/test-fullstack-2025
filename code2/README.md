# Redis Login System

A simple login system using Redis as the data store, implemented in Go.

## Features

- User registration with SHA1 password hashing
- User authentication
- Redis-based data storage
- HTTP API endpoints

## Data Format

Redis stores user data with the following format:

**Key:** `login_<email>`
**Value:** JSON object containing:
```json
{
  "realname": "User's full name",
  "email": "user@example.com",
  "password": "sha1_hashed_password"
}
```

## API Endpoints

### POST /register
Register a new user.

**Request Body:**
```json
{
  "realname": "Aberto Doni Sianturi",
  "email": "adss@gmail.com",
  "password": "password123"
}
```

**Response:**
- `201 Created` - User registered successfully
- `400 Bad Request` - Invalid input
- `405 Method Not Allowed` - Invalid HTTP method
- `500 Internal Server Error` - Server error

### POST /login
Authenticate a user.

**Request Body:**
```json
{
  "email": "adss@gmail.com",
  "password": "password123"
}
```

**Response:**
- `200 OK` - Login successful
- `400 Bad Request` - Invalid input
- `401 Unauthorized` - Invalid credentials
- `404 Not Found` - User not found
- `405 Method Not Allowed` - Invalid HTTP method
- `500 Internal Server Error` - Server error

## Setup

1. **Install Redis**
   ```bash
   # Ubuntu/Debian
   sudo apt-get install redis-server
   
   # macOS with Homebrew
   brew install redis
   
   # Start Redis server
   redis-server
   ```

2. **Run the application**
   ```bash
   cd code2
   go run login.go
   ```

3. **Test the API**
   ```bash
   # Register a user
   curl -X POST http://localhost:8080/register \
     -H "Content-Type: application/json" \
     -d '{"realname":"Aberto Doni Sianturi","email":"adss@gmail.com","password":"password123"}'
   
   # Login
   curl -X POST http://localhost:8080/login \
     -H "Content-Type: application/json" \
     -d '{"email":"adss@gmail.com","password":"password123"}'
   ```

## Security Notes

⚠️ **Important Security Warning:** This implementation uses SHA1 for password hashing, which is considered insecure for production use. In a real-world application, you should use:

- **bcrypt**
- **argon2** 
- **scrypt**

Additionally:
- Always use HTTPS in production
- Implement rate limiting
- Use secure session management (JWT, sessions)
- Validate and sanitize all inputs

## Running Tests

```bash
cd code2
go test -v
```

## Dependencies

- Go 1.25.0+
- Redis server
- `github.com/redis/go-redis/v9` - Redis client for Go
