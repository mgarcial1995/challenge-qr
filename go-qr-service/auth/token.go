package auth

import (
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
)

type TokenRequest struct {
	User string `json:"user"`
}

func GenerateToken(c *fiber.Ctx) error {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "supersecret123"
	}

	var body TokenRequest
	user := "guest" // default

	// Intentar leer JSON { "user": "algo" }
	if err := c.BodyParser(&body); err == nil && body.User != "" {
		user = body.User
	} else {
		// También permitimos GET /token?user=martin
		queryUser := c.Query("user")
		if queryUser != "" {
			user = queryUser
		}
	}

	claims := jwt.MapClaims{
		"user": user,
		"exp":  time.Now().Add(time.Hour * 24).Unix(), // expira en 24 horas
		"iat":  time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "could not sign token",
		})
	}

	return c.JSON(fiber.Map{
		"user":  user,
		"token": signed,
		"exp":   claims["exp"],
	})
}
