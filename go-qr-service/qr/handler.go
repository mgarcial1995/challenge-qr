package qr

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v2"
)

func HandleQROnly(c *fiber.Ctx) error {
	var req QRRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}

	Q, R, err := QRDecomposition(req.Matrix)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	return c.Status(fiber.StatusOK).JSON(QRResponse{Q: Q, R: R})
}

func HandleQRWithStats(c *fiber.Ctx) error {
	var req QRRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid JSON body")
	}

	Q, R, err := QRDecomposition(req.Matrix)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	// URL del microservicio Node
	statsServiceURL := os.Getenv("STATS_SERVICE_URL")
	if statsServiceURL == "" {
		return fiber.NewError(fiber.StatusInternalServerError, "STATS_SERVICE_URL not configured")
	}

	// Payload para Node (en minúsculas)
	payload := map[string]interface{}{
		"q": Q,
		"r": R,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "error marshaling data for stats")
	}

	// Crear request a Node
	client := &http.Client{}
	reqNode, err := http.NewRequest("POST", statsServiceURL, bytes.NewBuffer(body))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "error creating request to stats service")
	}

	reqNode.Header.Set("Content-Type", "application/json")

	// Pasar el mismo JWT al Node service
	token := c.Get("Authorization")
	if token != "" {
		reqNode.Header.Set("Authorization", token)
	}

	// Ejecutar request
	httpResp, err := client.Do(reqNode)
	if err != nil {
		return fiber.NewError(fiber.StatusBadGateway, "error calling stats service")
	}
	defer httpResp.Body.Close()

	// Si Node devuelve error
	if httpResp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(httpResp.Body)
		return fiber.NewError(
			fiber.StatusBadGateway,
			"stats service returned non-200: "+string(b),
		)
	}

	// Decodificar respuesta
	var stats StatsResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&stats); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "error decoding stats response")
	}

	// Combinar QR + Stats
	return c.JSON(fiber.Map{
		"qr": fiber.Map{"Q": Q, "R": R},
		"stats": stats,
	})
}
