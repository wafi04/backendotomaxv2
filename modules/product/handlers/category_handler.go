package handlers

import (
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/wafi04/backendotomaxv2/modules/product/models"
	"github.com/wafi04/backendotomaxv2/modules/product/services"
	"github.com/wafi04/backendotomaxv2/pkg/utils/response"
)

type CategoryHandler struct {
	categoryservices *services.CategoryService
}

func NewCategoriesHandler(categoryservices *services.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryservices: categoryservices}
}

func (h *CategoryHandler) Create(c *fiber.Ctx) error {
	var req models.UpsertCategory
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid Body Request", err.Error())
	}

	id, err := h.categoryservices.CreateCategory(c.Context(), &req)
	if err != nil {
		return response.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
	}

	return response.SuccessResponse(c, http.StatusCreated, "Create Category Successfully", id)
}

func (h *CategoryHandler) GetAll(c *fiber.Ctx) error {
	page := c.Query("page", "1")
	limit := c.Query("limit", "10")
	search := c.Query("search", "")
	status := c.Query("status")

	paginationResult := response.CalculatePagination(&page, &limit)

	data, err := h.categoryservices.GetAllCategories(c.Context(), paginationResult.Take, paginationResult.Skip, search, status == "active")
	if err != nil {
		return response.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
	}

	responses := response.CreatePaginatedResponse(
		data,
		paginationResult.CurrentPage,
		paginationResult.ItemsPerPage,
		len(data),
	)
	return response.SuccessResponse(c, http.StatusOK, "Category Retrieved Successfully", responses)
}

func (h *CategoryHandler) Update(c *fiber.Ctx) error {
	var req models.UpsertCategory
	id := c.Params("id")
	if id == "" {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid ID", "ID is required")
	}

	var err error
	ids, err := strconv.Atoi(id)
	if err != nil {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid ID", "ID must be a number")
	}
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid Body Request", err.Error())
	}
	err = h.categoryservices.UpdateCategory(c.Context(), ids, &req)
	if err != nil {
		return response.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
	}

	return response.SuccessResponse(c, http.StatusOK, "Update Category Successfully", nil)
}

func (h *CategoryHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid ID", "ID is required")
	}

	var err error
	ids, err := strconv.Atoi(id)
	if err != nil {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid ID", "ID must be a number")
	}

	err = h.categoryservices.DeleteCategory(c.Context(), ids)
	if err != nil {
		return response.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
	}

	return response.SuccessResponse(c, http.StatusOK, "Delete Category Successfully", nil)
}

func (h *CategoryHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("brand")
	if id == "" {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid ID", "ID is required")
	}

	category, err := h.categoryservices.GetCategoryByBrand(c.Context(), id)
	if err != nil {
		return response.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
	}

	if category == nil {
		return response.ErrorResponse(c, http.StatusNotFound, "Category Not Found", "Category not found")
	}

	return response.SuccessResponse(c, http.StatusOK, "Category Retrieved Successfully", category)
}
