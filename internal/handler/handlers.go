package handler

import (
	"errors"
	"net/http"
	"projectexpensive4/internal/models"
	"projectexpensive4/internal/service"
	"projectexpensive4/internal/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type ExpenseHandler struct {
	service *service.ExpenseService
}

func NewExpenseHandler(service *service.ExpenseService) *ExpenseHandler {
	return &ExpenseHandler{service: service}
}

func (h *ExpenseHandler) CreateUserHandler(c *fiber.Ctx) error {
	var user models.CreateUserReq
	err := c.BodyParser(&user)

	if err != nil {
		c.Status(http.StatusInternalServerError)

		data := &models.Response{
			Error:  err,
			Status: http.StatusInternalServerError,
			Data:   nil,
		}

		return utils.FiberResponse(c, data)
	}
	data := h.service.CreateUser(user)
	return utils.FiberResponse(c, &data)
}

func (h *ExpenseHandler) LoginUserHandler(c *fiber.Ctx) error {
	req := models.LoginUser{}
	err := c.BodyParser(&req)

	if err != nil {
		c.Status(http.StatusInternalServerError)

		data := &models.Response{
			Error:  err,
			Status: http.StatusInternalServerError,
			Data:   nil,
		}
		return utils.FiberResponse(c, data)
	}

	data := h.service.CreateLogin(req)
	return utils.FiberResponse(c, data)
}

func (h *ExpenseHandler) UserRefreshToken(c *fiber.Ctx) error {
	authorization := c.Get("Authorization")

	data := h.service.UserRefreshToken(authorization)

	return utils.FiberResponse(c, data)
}

func (h *ExpenseHandler) GetUserHandler(c *fiber.Ctx) error {
	data := h.service.GetUsers()

	return utils.FiberResponse(c, &data)
}

func (h *ExpenseHandler) UpdateUserHandler(c *fiber.Ctx) error {
	var user models.User

	if err := c.BodyParser(&user); err != nil {
		data := &models.Response{
			Error:  err,
			Status: http.StatusInternalServerError,
			Data:   nil,
		}
		return utils.FiberResponse(c, data)
	}

	if user.Id == 0 {
		data := &models.Response{
			Error:  errors.New("user id is required"),
			Status: http.StatusBadRequest,
			Data:   nil,
		}
		return utils.FiberResponse(c, data)
	}

	data := h.service.UpdateUsers(user)

	return utils.FiberResponse(c, &data)
}

func (h *ExpenseHandler) DeleteUserHandler(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		data := &models.Response{
			Error:  err,
			Status: http.StatusBadRequest,
			Data:   nil,
		}
		return utils.FiberResponse(c, data)
	}

	data := h.service.DeleteUsers(id)

	return utils.FiberResponse(c, &data)
}

func (h *ExpenseHandler) GetCategoriesHandler(c *fiber.Ctx) error {
	data := h.service.GetCategories()

	return utils.FiberResponse(c, &data)
}

func (h *ExpenseHandler) GetCategoriesByIdHandler(c *fiber.Ctx) error {
	id := c.Params("id")
	idInt, err := strconv.Atoi(id)

	if err != nil {
		data := &models.Response{
			Error:  err,
			Status: http.StatusBadRequest,
		}

		return utils.FiberResponse(c, data)
	}

	data := h.service.GetCategoriesById(idInt)

	return utils.FiberResponse(c, &data)
}

func (h *ExpenseHandler) CreateCategoriesHandler(c *fiber.Ctx) error {
	var category models.CreateCategoriesReq
	err := c.BodyParser(category)

	if err != nil {
		c.Status(http.StatusInternalServerError)

		data := &models.Response{
			Error:  err,
			Status: http.StatusInternalServerError,
			Data:   nil,
		}

		return utils.FiberResponse(c, data)
	}

	data := h.service.CreateCategories(category)
	return utils.FiberResponse(c, &data)
}

func (h *ExpenseHandler) UpdateCategoriesHandler(c *fiber.Ctx) error {
	var category models.Category

	if err := c.BodyParser(&category); err != nil {
		data := &models.Response{
			Error:  err,
			Status: http.StatusInternalServerError,
			Data:   nil,
		}
		return utils.FiberResponse(c, data)
	}

	if category.Id == 0 {
		data := &models.Response{
			Error:  errors.New("user id is required"),
			Status: http.StatusBadRequest,
			Data:   nil,
		}
		return utils.FiberResponse(c, data)
	}

	data := h.service.UpdateCategories(category)

	return utils.FiberResponse(c, &data)
}

func (h *ExpenseHandler) DeleteCategoriesHandler(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		data := &models.Response{
			Error:  err,
			Status: http.StatusBadRequest,
			Data:   nil,
		}
		return utils.FiberResponse(c, data)
	}

	data := h.service.DeleteCategories(id)

	return utils.FiberResponse(c, &data)
}

func (h *ExpenseHandler) GetReportsHandler(c *fiber.Ctx) error {
	var ctgName string
	err := c.BodyParser(&ctgName)
	if err != nil {
		return utils.FiberResponse(c, &models.Response{
			Error:  err,
			Status: http.StatusBadRequest,
		})
	}

	data := h.service.GetReports(ctgName)

	return utils.FiberResponse(c, &data)

}
