package middleware

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"user-service/internal/dto"

	"github.com/gofiber/fiber/v2"
)

func AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		fmt.Printf("Headers: %v\n", c.GetReqHeaders())

		claimsHeader := c.Get("X-Auth-User-Claims")
		if claimsHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Unauthorized: Missing user claims",
			})
		}

		// Try to decode base64 claims
		var claims dto.UserClaims

		// First try base64 decoding
		if decoded, err := base64.StdEncoding.DecodeString(claimsHeader); err == nil {
			if err := json.Unmarshal(decoded, &claims); err != nil {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error": "Invalid claims format",
				})
			}
		} else {
			// If not base64, try direct JSON parsing
			if err := json.Unmarshal([]byte(claimsHeader), &claims); err != nil {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error": "Invalid claims data",
				})
			}
		}

		// Validate required fields
		if claims.Sub == "" || claims.Email == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid claims: missing required fields",
			})
		}

		// Generate username if not provided
		if claims.Username == "" {
			claims.Username = strings.Split(claims.Email, "@")[0]
		}

		// Store claims in context
		c.Locals("userClaims", claims)
		return c.Next()
	}
}

func GetUserClaims(c *fiber.Ctx) (*dto.UserClaims, error) {
	claims, ok := c.Locals("userClaims").(dto.UserClaims)
	if !ok {
		return nil, fiber.NewError(fiber.StatusUnauthorized, "User claims not found")
	}
	return &claims, nil
}
