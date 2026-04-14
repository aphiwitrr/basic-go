package auth

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"sync"

	"github.com/gofiber/fiber/v2"
)

var sessions sync.Map // token -> userID

func StoreSession(token string, userID int64) {
	sessions.Store(token, userID)
}

func DeleteSession(token string) {
	sessions.Delete(token)
}

func GetUserID(token string) (int64, bool) {
	value, found := sessions.Load(token)
	if !found {
		return 0, false
	}
	userID, ok := value.(int64)
	return userID, ok
}

func ExtractBearerToken(header string) (string, bool) {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", false
	}
	return strings.TrimSpace(header[len(prefix):]), true
}

func GenerateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		token, ok := ExtractBearerToken(c.Get("Authorization"))
		if !ok {
			return c.Status(401).JSON(fiber.Map{"error": "missing or invalid authorization header"})
		}

		userID, ok := GetUserID(token)
		if !ok {
			return c.Status(401).JSON(fiber.Map{"error": "invalid or expired token"})
		}

		c.Locals("userID", userID)
		return c.Next()
	}
}
