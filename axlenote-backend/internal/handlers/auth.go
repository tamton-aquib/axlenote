package handlers

import (
	"crypto/subtle"
	"os"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type LoginRequest struct {
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

// loginLimiter is a simple in-memory sliding-window limiter for login attempts.
type loginLimiter struct {
	mu       sync.Mutex
	attempts map[string][]time.Time
	max      int
	window   time.Duration
}

func newLoginLimiter(max int, window time.Duration) *loginLimiter {
	return &loginLimiter{
		attempts: make(map[string][]time.Time),
		max:      max,
		window:   window,
	}
}

// allow reports whether the IP may attempt a login now.
func (l *loginLimiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-l.window)
	recent := l.attempts[ip][:0]
	for _, t := range l.attempts[ip] {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	if len(recent) >= l.max {
		l.attempts[ip] = recent
		return false
	}
	l.attempts[ip] = append(recent, now)
	return true
}

var loginRateLimit = newLoginLimiter(5, time.Minute)

func getJWTSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = os.Getenv("APP_PASSWORD")
	}
	return []byte(secret)
}

func isAuthEnabled() bool {
	return os.Getenv("APP_PASSWORD") != ""
}

func (h *Handler) Login(c *fiber.Ctx) error {
	if !loginRateLimit.allow(c.IP()) {
		return c.Status(429).JSON(fiber.Map{"error": "Too many login attempts, try again later"})
	}

	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	password := os.Getenv("APP_PASSWORD")
	if password == "" {
		return c.Status(403).JSON(fiber.Map{"error": "Authentication not configured"})
	}

	if subtle.ConstantTimeCompare([]byte(req.Password), []byte(password)) != 1 {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid password"})
	}

	secret := getJWTSecret()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "user",
		"exp": time.Now().Add(7 * 24 * time.Hour).Unix(),
		"iat": time.Now().Unix(),
	})

	tokenString, err := token.SignedString(secret)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate token"})
	}

	return c.JSON(fiber.Map{"data": LoginResponse{Token: tokenString}})
}

func AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !isAuthEnabled() {
			return c.Next()
		}

		if c.Method() == "OPTIONS" {
			return c.Next()
		}

		path := c.Path()
		if path == "/health" || path == "/api/v1/login" || path == "/api/v1/config" {
			return c.Next()
		}

		auth := c.Get("Authorization")
		if auth == "" {
			return c.Status(401).JSON(fiber.Map{"error": "Missing authorization header"})
		}

		if len(auth) < 7 || auth[:7] != "Bearer " {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid authorization format"})
		}

		tokenString := auth[7:]
		secret := getJWTSecret()

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.ErrUnauthorized
			}
			return secret, nil
		})

		if err != nil || !token.Valid {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid or expired token"})
		}

		return c.Next()
	}
}
