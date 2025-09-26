package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"supplier-api/internal/dto"
	"supplier-api/internal/service"
)

type SupplierController struct {
	svc service.SupplierService
}

func NewSupplierController(s service.SupplierService) *SupplierController {
	return &SupplierController{svc: s}
}

// GetSuppliers godoc
// @Summary Get suppliers list
// @Description Get paginated list of suppliers with filters
// @Tags Suppliers
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Limit per page" default(20)
// @Param name query string false "Name filter"
// @Param address query string false "Address filter"
// @Param contact query string false "Contact filter"
// @Param status query string false "Status filter"
// @Success 200 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/suppliers [get]
func (c *SupplierController) GetSuppliers(ctx *gin.Context) {
	var filter dto.SupplierFilter
	if err := ctx.ShouldBindQuery(&filter); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.APIResponse{
			Message: "Invalid query parameters",
			Error:   err.Error(),
		})
		return
	}

	res, err := c.svc.ListSuppliers(ctx.Request.Context(), filter)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{
			Message: "Failed to retrieve suppliers",
			Error:   err.Error(),
		})
		return
	}

	if len(res.Data) == 0 {
		ctx.JSON(http.StatusNotFound, dto.APIResponse{
			Message: "Data supplier not found",
			Result:  nil,
		})
		return
	}

	ctx.JSON(http.StatusOK, dto.APIResponse{
		Message: "Suppliers retrieved successfully",
		Result:  res,
	})
}

// GetSuppliersSummary godoc
// @Summary Get suppliers summary
// @Description Totals and KPIs for suppliers (1 year window for some metrics)
// @Tags Suppliers
// @Accept json
// @Produce json
// @Success 200 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Failure 500 {object} dto.APIResponse
// @Router /api/v1/suppliers/summary [get]
func (c *SupplierController) GetSuppliersSummary(ctx *gin.Context) {
	res, err := c.svc.GetSummary(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, dto.APIResponse{
			Message: "Failed to retrieve supplier summary",
			Error:   err.Error(),
		})
		return
	}

	if res.TotalSuppliers == 0 {
		ctx.JSON(http.StatusNotFound, dto.APIResponse{
			Message: "No summary data found",
			Result:  res,
		})
		return
	}

	ctx.JSON(http.StatusOK, dto.APIResponse{
		Message: "Supplier summary retrieved successfully",
		Result:  res,
	})
}
