package utils

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// ExtractBearerUsername validates the Authorization Bearer header and returns the normalized username.
func ExtractBearerUsername(c *fiber.Ctx) (string, int, error) {
	authHeader := strings.TrimSpace(c.Get("Authorization"))
	if len(authHeader) < 8 || !strings.EqualFold(authHeader[:7], "Bearer ") {
		return "", fiber.StatusUnauthorized, fmt.Errorf("authorization header missing or improperly formatted")
	}
	token := strings.TrimSpace(authHeader[7:])
	if token == "" {
		return "", fiber.StatusUnauthorized, fmt.Errorf("missing bearer token")
	}

	username, err := DeserialiseUser(token)
	if err != nil {
		return "", fiber.StatusUnauthorized, fmt.Errorf("invalid or expired token")
	}
	return strings.ToLower(strings.TrimSpace(username)), fiber.StatusOK, nil
}
