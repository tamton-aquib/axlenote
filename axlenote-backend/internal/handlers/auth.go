package handlers

import (
	"crypto/subtle"
	"os"
	"strings"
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

const (
	// loginMaxPerIP is the number of login attempts allowed per client IP per window.
	loginMaxPerIP = 5
	// loginMaxGlobal caps attempts across all clients so a distributed attack
	// cannot burn CPU, while staying generous enough not to lock out real users.
	loginMaxGlobal = 100
	loginWindow    = time.Minute
)

// trustedProxies are addresses whose X-Forwarded-For header is believed.
// nginx runs in the same container as the backend, so it connects over loopback.
var trustedProxies = map[string]bool{
	"127.0.0.1": true,
	"::1":       true,
}

// clientIP returns the real client address, unwrapping X-Forwarded-For when the
// request came from our reverse proxy. It walks the header from right to left so
// a client-supplied fake entry cannot spoof its identity: nginx appends the true
// remote address last, so the rightmost untrusted hop is the real client.
func clientIP(c *fiber.Ctx) string {
	peer := c.IP()
	if !trustedProxies[peer] {
		return peer
	}

	xff := c.Get("X-Forwarded-For")
	if xff == "" {
		return peer
	}

	hops := strings.Split(xff, ",")
	for i := len(hops) - 1; i >= 0; i-- {
		ip := strings.TrimSpace(hops[i])
		if ip == "" || trustedProxies[ip] {
			continue
		}
		return ip
	}

	return peer
}

// loginLimiter is a simple in-memory sliding-window limiter.
type loginLimiter struct {
	mu       sync.Mutex
	attempts map[string][]time.Time
	max      int
	window   time.Duration
}

func newLoginLimiter(max int, window time.Duration) *loginLimiter {
	l := &loginLimiter{
		attempts: make(map[string][]time.Time),
		max:      max,
		window:   window,
	}
	go l.janitor()
	return l
}

// janitor evicts keys with no recent attempts so the map does not grow forever.
func (l *loginLimiter) janitor() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		l.mu.Lock()
		cutoff := time.Now().Add(-l.window)
		for key, times := range l.attempts {
			recent := times[:0]
			for _, ts := range times {
				if ts.After(cutoff) {
					recent = append(recent, ts)
				}
			}
			if len(recent) == 0 {
				delete(l.attempts, key)
			} else {
				l.attempts[key] = recent
			}
		}
		l.mu.Unlock()
	}
}

// allow reports whether key may attempt a login now.
func (l *loginLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-l.window)
	recent := l.attempts[key][:0]
	for _, t := range l.attempts[key] {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	if len(recent) >= l.max {
		l.attempts[key] = recent
		return false
	}
	l.attempts[key] = append(recent, now)
	return true
}

// reset clears the counter for key, e.g. after a successful login.
func (l *loginLimiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}

var (
	loginPerIP  = newLoginLimiter(loginMaxPerIP, loginWindow)
	loginGlobal = newLoginLimiter(loginMaxGlobal, loginWindow)
)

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
	ip := clientIP(c)
	if !loginPerIP.allow(ip) {
		c.Set("Retry-After", "60")
		return c.Status(429).JSON(fiber.Map{"error": "Too many login attempts from this address, try again later"})
	}
	if !loginGlobal.allow("global") {
		c.Set("Retry-After", "60")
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

	// Successful login clears the counter so a legitimate user is never locked
	// out after fixing a typo.
	loginPerIP.reset(ip)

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
