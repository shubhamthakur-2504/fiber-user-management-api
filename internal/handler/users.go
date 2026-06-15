package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/shubhamthakur-2504/fiber-user-management-api/internal/models"
	"github.com/shubhamthakur-2504/fiber-user-management-api/internal/service"
	"go.uber.org/zap"
)

type UserHandler struct {
	svc      *service.UserService
	validate *validator.Validate
	logger   *zap.SugaredLogger
}

func NewUserHandler(svc *service.UserService, logger *zap.SugaredLogger) *UserHandler {
	return &UserHandler{
		svc:      svc,
		validate: validator.New(),
		logger:   logger,
	}
}

type createUserRequest struct {
	Name string `json:"name" validate:"required,min=1"`
	DOB  string `json:"dob" validate:"required,datetime=2006-01-02"` // expect YYYY-MM-DD
}

type userResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	DOB  string `json:"dob"`
	Age  int    `json:"age,omitempty"`
}

func (h *UserHandler) Create(c fiber.Ctx) error {
	var req createUserRequest
	var body = c.Body()
	if err := json.Unmarshal(body, &req); err != nil {
		return HandleError(c, h.logger, fmt.Errorf("%w: invalid request", models.ErrInvalidInput))
	}
	if err := h.validate.Struct(&req); err != nil {
		return HandleError(c, h.logger, fmt.Errorf("%w: %s", models.ErrInvalidInput, err.Error()))
	}
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return HandleError(c, h.logger, fmt.Errorf("%w: dob must be YYYY-MM-DD", models.ErrInvalidInput))
	}
	if dob.After(time.Now()) {
		return HandleError(c, h.logger, fmt.Errorf("%w: dob cannot be in the future", models.ErrInvalidInput))
	}
	u, err := h.svc.Create(context.Background(), req.Name, dob)
	if err != nil {
		return HandleError(c, h.logger, err)
	}
	resp := userResponse{ID: u.ID, Name: u.Name, DOB: u.DOB.Format("2006-01-02")}
	return c.Status(http.StatusCreated).JSON(resp)
}

func (h *UserHandler) GetByID(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return HandleError(c, h.logger, fmt.Errorf("%w: invalid id", models.ErrInvalidInput))
	}
	u, age, err := h.svc.GetByID(context.Background(), id)
	if err != nil {
		return HandleError(c, h.logger, err)
	}
	if u == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "not found"})
	}
	resp := userResponse{ID: u.ID, Name: u.Name, DOB: u.DOB.Format("2006-01-02"), Age: age}
	return c.JSON(resp)
}

func (h *UserHandler) Update(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	var req createUserRequest
	var body = c.Body()
	if err := json.Unmarshal(body, &req); err != nil {
		return HandleError(c, h.logger, fmt.Errorf("%w: invalid request", models.ErrInvalidInput))
	}
	if err := h.validate.Struct(&req); err != nil {
		return HandleError(c, h.logger, fmt.Errorf("%w: %s", models.ErrInvalidInput, err.Error()))
	}
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return HandleError(c, h.logger, fmt.Errorf("%w: dob must be YYYY-MM-DD", models.ErrInvalidInput))
	}
	if dob.After(time.Now()) {
		return HandleError(c, h.logger, fmt.Errorf("%w: dob cannot be in the future", models.ErrInvalidInput))
	}
	u, err := h.svc.Update(context.Background(), id, req.Name, dob)
	if err != nil {
		return HandleError(c, h.logger, err)
	}
	resp := userResponse{ID: u.ID, Name: u.Name, DOB: u.DOB.Format("2006-01-02")}
	return c.JSON(resp)
}

func (h *UserHandler) Delete(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	if err := h.svc.Delete(context.Background(), id); err != nil {
		return HandleError(c, h.logger, err)
	}
	return c.SendStatus(http.StatusNoContent)
}

func (h *UserHandler) List(c fiber.Ctx) error {
	// parse pagination params: ?page=1&size=10
	pageStr := c.Query("page", "1")
	sizeStr := c.Query("size", "10")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}
	size, err := strconv.Atoi(sizeStr)
	if err != nil || size <= 0 {
		size = 10
	}
	res, err := h.svc.ListPaged(context.Background(), page, size)
	if err != nil {
		return HandleError(c, h.logger, err)
	}
	var out []userResponse
	for _, u := range res.Users {
		age := service.CalculateAge(u.DOB)
		out = append(out, userResponse{ID: u.ID, Name: u.Name, DOB: u.DOB.Format("2006-01-02"), Age: age})
	}
	if out == nil {
		out = []userResponse{}
	}
	c.Set("X-Page", strconv.Itoa(res.Page))
	c.Set("X-Size", strconv.Itoa(res.Size))
	c.Set("X-Total-Count", strconv.Itoa(res.Total))
	c.Set("X-Total-Pages", strconv.Itoa(res.TotalPages))
	return c.JSON(out)
}
