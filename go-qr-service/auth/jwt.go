package auth

import (
	"os"

	jwtware "github.com/gofiber/jwt/v3"
	"github.com/gofiber/fiber/v2"
)

func Protected() fiber.Handler {
    secret := os.Getenv("JWT_SECRET")
    if secret == "" {
        secret = "supersecret123"
    }

    // IMPRIMIR EL SECRET EXACTO
    println("JWT SECRET => [" + secret + "] len:", len(secret))

    return jwtware.New(jwtware.Config{
        SigningKey:   []byte(secret),
        TokenLookup:  "header:Authorization",
        AuthScheme:   "Bearer",
        ErrorHandler: jwtError,
    })
}

func jwtError(c *fiber.Ctx, err error) error {
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"error": "invalid or missing token",
		"detail": err.Error(), // <-- para depuración temporal
	})
}
