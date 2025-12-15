package handler

import (
	"strconv"
	"time"

	"github.com/example/user-api/internal/logger"
	"github.com/example/user-api/internal/models"
	"github.com/example/user-api/internal/repository"
	"github.com/example/user-api/internal/service"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type UserHandler struct {
	repo      *repository.UserRepository
	validator *validator.Validate
}

func New(repo *repository.UserRepository) *UserHandler {
	return &UserHandler{
		repo:      repo,
		validator: validator.New(),
	}
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	l := logger.Logger().With(zap.String("request_id", c.Get("X-Request-ID")))
	
	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		l.Error("failed to parse request body", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if err := h.validator.Struct(req); err != nil {
		l.Error("validation failed", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "validation failed",
		})
	}

	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		l.Error("invalid date format", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid date format, use YYYY-MM-DD",
		})
	}

	user, err := h.repo.CreateUser(c.Context(), req.Name, dob)
	if err != nil {
		l.Error("failed to create user", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to create user",
		})
	}

	age := service.CalculateAge(user.Dob)
	return c.Status(fiber.StatusCreated).JSON(models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format("2006-01-02"),
		Age:  age,
	})
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	l := logger.Logger().With(zap.String("request_id", c.Get("X-Request-ID")))
	
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		l.Error("invalid user id", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user id",
		})
	}

	user, err := h.repo.GetUserByID(c.Context(), int32(id))
	if err != nil {
		l.Error("user not found", zap.Error(err))
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "user not found",
		})
	}

	age := service.CalculateAge(user.Dob)
	return c.Status(fiber.StatusOK).JSON(models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format("2006-01-02"),
		Age:  age,
	})
}

func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	l := logger.Logger().With(zap.String("request_id", c.Get("X-Request-ID")))
	
	users, err := h.repo.ListUsers(c.Context())
	if err != nil {
		l.Error("failed to list users", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to list users",
		})
	}

	responses := make([]models.UserResponse, 0, len(users))
	for _, user := range users {
		age := service.CalculateAge(user.Dob)
		responses = append(responses, models.UserResponse{
			ID:   user.ID,
			Name: user.Name,
			DOB:  user.Dob.Format("2006-01-02"),
			Age:  age,
		})
	}

	return c.Status(fiber.StatusOK).JSON(models.ListUsersResponse{
		Users: responses,
	})
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	l := logger.Logger().With(zap.String("request_id", c.Get("X-Request-ID")))
	
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		l.Error("invalid user id", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user id",
		})
	}

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		l.Error("failed to parse request body", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if err := h.validator.Struct(req); err != nil {
		l.Error("validation failed", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "validation failed",
		})
	}

	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		l.Error("invalid date format", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid date format, use YYYY-MM-DD",
		})
	}

	user, err := h.repo.UpdateUser(c.Context(), int32(id), req.Name, dob)
	if err != nil {
		l.Error("failed to update user", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to update user",
		})
	}

	age := service.CalculateAge(user.Dob)
	return c.Status(fiber.StatusOK).JSON(models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format("2006-01-02"),
		Age:  age,
	})
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	l := logger.Logger().With(zap.String("request_id", c.Get("X-Request-ID")))
	
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		l.Error("invalid user id", zap.Error(err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user id",
		})
	}

	if err := h.repo.DeleteUser(c.Context(), int32(id)); err != nil {
		l.Error("failed to delete user", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to delete user",
		})
	}

	return c.Status(fiber.StatusNoContent).Send(nil)
}
