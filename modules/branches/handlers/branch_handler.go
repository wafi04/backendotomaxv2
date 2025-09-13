package branchhandlers

import (
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v2"
	branchmodels "github.com/wafi04/backendotomaxv2/modules/branches/models"
	branchservices "github.com/wafi04/backendotomaxv2/modules/branches/services"
	"github.com/wafi04/backendotomaxv2/pkg/utils/response"
)

type BranchHandler struct {
	service *branchservices.BranchServices
}

func NewBranchHandler(service *branchservices.BranchServices) *BranchHandler {
	return &BranchHandler{
		service: service,
	}
}

func (h *BranchHandler) Create(c *fiber.Ctx) error {
	var req branchmodels.CreateBranch
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid Body Request", err.Error())
	}

	data, err := h.service.CreateBranch(c.Context(), &req)
	if err != nil {
		return response.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
	}

	return response.SuccessResponse(c, http.StatusCreated, "Created Branch Successfully", data)
}

func (h *BranchHandler) Update(c *fiber.Ctx) error {

	userID := c.Params("id")
	id, err := strconv.Atoi(userID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid User-ID",
		})
	}

	var req branchmodels.BranchDomain
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid Body Request", err.Error())
	}

	err = h.service.UpdateBranch(c.Context(), req.Domain, id)
	if err != nil {
		return response.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
	}

	return response.SuccessResponse(c, http.StatusOK, "Update Branch Successfully", nil)
}

func (h *BranchHandler) Delete(c *fiber.Ctx) error {

	userID := c.Params("id")
	id, err := strconv.Atoi(userID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid User-ID",
		})
	}

	err = h.service.Delete(c.Context(), id)
	if err != nil {
		return response.ErrorResponse(c, http.StatusInternalServerError, "Internal Server Error", err.Error())
	}

	return response.SuccessResponse(c, http.StatusOK, "Delete Branch Successfully", nil)
}

func (h *BranchHandler) GetAll(c *fiber.Ctx) error {
	page := c.Query("page", "1")
	limit := c.Query("limit", "10")
	search := c.Query("search", "")

	if search != "" && len(search) < 3 {
		return response.ErrorResponse(c, http.StatusBadRequest, "Invalid status parameter", "status must be 'active' or 'inactive'")

	}

	paginationResult := response.CalculatePagination(&page, &limit)

	data, totalCount, err := h.service.GetAllBranch(
		c.Context(),
		paginationResult.Take,
		paginationResult.Skip,
		&search,
	)
	if err != nil {
		return response.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch subcategories", err.Error())

	}

	responses := response.CreatePaginatedResponse(
		data,
		paginationResult.CurrentPage,
		paginationResult.ItemsPerPage,
		totalCount,
	)

	return response.SuccessResponse(c, http.StatusOK, "SubCategories retrieved successfully", responses)
}
