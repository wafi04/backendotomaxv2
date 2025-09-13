package paymenthandler

import (
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v2"
	paymentmodules "github.com/wafi04/backendotomaxv2/modules/payment/modules"
	paymentservice "github.com/wafi04/backendotomaxv2/modules/payment/services"
	"github.com/wafi04/backendotomaxv2/pkg/utils/response"
)

type MethodHandler struct {
	service *paymentservice.PaymentServices
}

func NewMethodHandler(s *paymentservice.PaymentServices) *MethodHandler {
	return &MethodHandler{
		service: s,
	}
}

func (h *MethodHandler) Create(c *fiber.Ctx) error {
	var req paymentmodules.CreateMethodData
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid Body Request", err.Error())
	}

	err := h.service.Create(c.Context(), req)
	if err != nil {
		return response.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
	}

	return response.SuccessResponse(c, http.StatusCreated, "Create Method Successfully", nil)
}

func (h *MethodHandler) GetAllByType(c *fiber.Ctx) error {
	roleId := c.Locals("roleID").(int)
	data, err := h.service.GetAllGroupedByType(c.Context(), roleId)
	if err != nil {
		return response.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
	}

	return response.SuccessResponse(c, http.StatusCreated, "Create Method Successfully", data)
}

func (h *MethodHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid ID", "ID must be an integer")
	}
	if id <= 0 {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid ID", "ID must be greater than 0")
	}
	var req paymentmodules.UpdateMethodData
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid Body Request", err.Error())
	}

	err = h.service.Update(c.Context(), id, req)
	if err != nil {
		return response.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
	}

	return response.SuccessResponse(c, http.StatusCreated, "Create Method Successfully", nil)
}

func (h *MethodHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid ID", "ID must be an integer")
	}
	if id <= 0 {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid ID", "ID must be greater than 0")
	}

	err = h.service.Delete(c.Context(), id)
	if err != nil {
		return response.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
	}

	return response.SuccessResponse(c, http.StatusOK, "Delected Method Successfully", nil)
}

func (h *MethodHandler) GetAll(c *fiber.Ctx) error {
	page := c.Query("page", "1")
	limit := c.Query("limit", "10")
	search := c.Query("search")
	filterType := c.Query("type", "")
	active := c.Query("status", "")

	if active != "" && active != "active" && active != "inactive" {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid status parameter", "status must be 'active' or 'inactive'")

	}

	// Hitung pagination
	paginationResult := response.CalculatePagination(&page, &limit)

	// Panggil service
	data, totalCount, err := h.service.GetAll(
		c.Context(),
		paginationResult.Skip,
		paginationResult.Take,
		search,
		filterType,
		active,
	)
	if err != nil {
		return response.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch method", err.Error())

	}

	// Buat paginated response
	responses := response.CreatePaginatedResponse(
		data,
		paginationResult.CurrentPage,
		paginationResult.ItemsPerPage,
		totalCount,
	)

	return response.SuccessResponse(c, http.StatusOK, "Method retrieved successfully", responses)
}
