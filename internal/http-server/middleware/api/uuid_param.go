package api

import (
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

// GetUUIDFromParams takes and parses UUID from URL params
func GetUUIDFromParams(c fiber.Ctx, paramName string) (uuid.UUID, error) {
	val := c.Params(paramName)
	if val == "" {
		return uuid.Nil, fiber.NewError(fiber.StatusBadRequest, "id is required")
	}

	id, err := uuid.Parse(val)
	if err != nil {
		return uuid.Nil, fiber.NewError(fiber.StatusBadRequest, "invalid id format")
	}

	return id, nil
}
