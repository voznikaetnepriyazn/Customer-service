package handlers

import (
	"errors"
	"log/slog"

	api "github.com/voznikaetnepriyazn/Customer-service/internal/http-server/middleware/api"
	"github.com/voznikaetnepriyazn/Customer-service/internal/http-server/middleware/logger"
	response "github.com/voznikaetnepriyazn/Customer-service/internal/lib/api/response"
	decodejson "github.com/voznikaetnepriyazn/Customer-service/internal/lib/decode"
	"github.com/voznikaetnepriyazn/Customer-service/internal/lib/logger/sl"
	valid "github.com/voznikaetnepriyazn/Customer-service/internal/lib/validate"
	"github.com/voznikaetnepriyazn/Customer-service/internal/models/customer"
	"github.com/voznikaetnepriyazn/Customer-service/internal/storage"

	"github.com/gofiber/fiber/v3"
)

type Response struct {
	URL string `json:"url" validate:"required, url"`
}

type RequestFullStruct struct {
	Customer customer.CustomerJSON `json:"customer"`
}

type Request struct {
	response.Response
	URL string `json:"url" validate:"required, url"`
}

type Crud interface {
	NewAdd(log *slog.Logger, adder storage.CustomerService) fiber.Handler
	NewDelete(log *slog.Logger, deleter storage.CustomerService) fiber.Handler
	NewGetAll(log *slog.Logger, get storage.CustomerService) fiber.Handler
	NewGetById(log *slog.Logger, get storage.CustomerService) fiber.Handler
	NewUpdate(log *slog.Logger, update storage.CustomerService) fiber.Handler
	NewIsOrderCreated(log *slog.Logger, ord storage.CustomerService) fiber.Handler
}

func NewAdd(log *slog.Logger, adder storage.CustomerService) fiber.Handler {
	return func(c fiber.Ctx) error {
		var req RequestFullStruct
		if !decodejson.DecodeJSON(c, &req, log) {
			return nil
		}

		// convert DTO in db model
		custForDB := req.Customer.ToDomain()

		id, err := adder.AddURL(custForDB)
		if errors.Is(err, storage.ErrUrlExist) {
			log.Info("url already exists", slog.Any("url", req.Customer))

			c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "url already exists",
			})

			return nil
		}

		if err != nil {
			log.Error("failed to add url", sl.Err(err))

			c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to add url",
			})

			return nil
		}

		log.Info("url added", slog.Any("id", id))

		responseOK(c)

		return nil
	}
}

func responseOK(c fiber.Ctx) error {
	c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"status": "OK",
	})

	return nil
}

func NewDelete(log *slog.Logger, deleter storage.CustomerService) fiber.Handler {
	return func(c fiber.Ctx) error {
		// Используем хелпер вместо мидлвара - этот хелпер перенести в нужную папку!!!
		id, err := api.GetUUIDFromParams(c, "id")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}

		err = deleter.DeleteURL(id)
		if errors.Is(err, storage.ErrUrlNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not found"})
		}

		if err != nil {
			log.Error("failed to delete url", sl.Err(err))
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
		}

		log.Info("deleted url", "id", id)
		return responseOK(c)
	}
}

func NewGetAll(log *slog.Logger, get storage.CustomerService) fiber.Handler {
	return func(c fiber.Ctx) error {
		customers, err := get.GetAllURL()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
		}

		// convert array of db models to DTO array
		response := make([]customer.CustomerJSON, len(customers))
		for i, cust := range customers {
			response[i] = cust.ToJSON()
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"urls": response})
	}
}

func NewGetById(log *slog.Logger, get storage.CustomerService) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := api.GetUUIDFromParams(c, "id")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}

		resURL, err := get.GetByIdURL(id)
		if errors.Is(err, storage.ErrUrlNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not found"})
		}

		if err != nil {
			log.Error("failed to get url", sl.Err(err))
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"customer": resURL.ToJSON()})
	}
}

func NewUpdate(log *slog.Logger, storage storage.CustomerService) fiber.Handler {
	return func(c fiber.Ctx) error {
		l := logger.FromCtx(c)

		id, err := api.GetUUIDFromParams(c, "id")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}

		var req RequestFullStruct
		if !decodejson.DecodeJSON(c, &req, l) {
			return nil
		}

		if !valid.Validate(c, &req, l) {
			return nil
		}

		custForDB := req.Customer.ToDomain()
		custForDB.Id = id // link ID from URL with object

		err = storage.UpdateURL(custForDB)
		if err != nil {
			l.Error("failed to update customer", "id", id, sl.Err(err))
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
		}

		return responseOK(c)
	}
}

func NewIscustomerCreated(log *slog.Logger, ord storage.CustomerService) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := api.GetUUIDFromParams(c, "id")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}

		exists, err := ord.IsCustomerCreatedURL(id)
		if err != nil {
			log.Error("failed to check url", sl.Err(err))
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
		}

		if !exists {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"created": false})
		}

		return responseOK(c)
	}
}
