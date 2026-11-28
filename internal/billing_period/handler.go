package billing_period

import (
	"github.com/gin-gonic/gin"

	"github.com/roomos/api/pkg/apperror"
	"github.com/roomos/api/pkg/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	bp := rg.Group("/billing-periods")
	bp.GET("", h.list)
	bp.POST("", h.create)
	bp.POST("/:id/close", h.close)
	bp.POST("/:id/bulk-generate", h.bulkGenerate)
	bp.GET("/:id/meter-reading-status", h.meterReadingStatus)
}

// @Summary      Danh sách kỳ thanh toán theo nhà trọ
// @Tags         billing-period
// @Produce      json
// @Param        propertyId  query     string  true  "ID nhà trọ"
// @Success      200  {object}  response.Response{data=[]BillingPeriodResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/billing-periods [get]
func (h *Handler) list(c *gin.Context) {
	propertyID := c.Query("propertyId")
	if propertyID == "" {
		response.Error(c, apperror.New(apperror.ErrBadRequest, "Thiếu tham số propertyId"))
		return
	}
	list, err := h.svc.ListByProperty(c.Request.Context(), propertyID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", list)
}

// @Summary      Tạo kỳ thanh toán
// @Tags         billing-period
// @Accept       json
// @Produce      json
// @Param        body body CreateBillingPeriodReq true "Thông tin kỳ thanh toán"
// @Success      201  {object}  response.Response{data=BillingPeriodResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/billing-periods [post]
func (h *Handler) create(c *gin.Context) {
	var req CreateBillingPeriodReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	bp, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Tạo kỳ thanh toán thành công", bp)
}

// @Summary      Đóng kỳ thanh toán
// @Tags         billing-period
// @Produce      json
// @Param        id  path      string  true  "ID kỳ thanh toán"
// @Success      200  {object}  response.Response{data=BillingPeriodResp}
// @Failure      401  {object}  response.Problem
// @Failure      404  {object}  response.Problem
// @Failure      409  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/billing-periods/{id}/close [post]
func (h *Handler) close(c *gin.Context) {
	bp, err := h.svc.Close(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Đóng kỳ thanh toán thành công", bp)
}

// @Summary      Trạng thái ghi chỉ số công tơ trong kỳ
// @Description  Danh sách phòng có hợp đồng ACTIVE, kèm trạng thái đã ghi điện/nước chưa
// @Tags         billing-period
// @Produce      json
// @Param        id  path      string  true  "ID kỳ thanh toán"
// @Success      200  {object}  response.Response{data=[]RoomMeterStatusResp}
// @Failure      401  {object}  response.Problem
// @Failure      404  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/billing-periods/{id}/meter-reading-status [get]
func (h *Handler) meterReadingStatus(c *gin.Context) {
	list, err := h.svc.GetMeterReadingStatus(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", list)
}

// @Summary      Sinh hóa đơn hàng loạt cho kỳ
// @Description  Tạo DRAFT invoices cho tất cả phòng đang thuê còn chưa có hóa đơn trong kỳ này.
// @Tags         billing-period
// @Produce      json
// @Param        id  path  string  true  "ID kỳ hóa đơn"
// @Success      200  {object}  response.Response{data=BulkGenerateResult}
// @Security     BearerAuth
// @Router       /api/billing-periods/{id}/bulk-generate [post]
func (h *Handler) bulkGenerate(c *gin.Context) {
	result, err := h.svc.BulkGenerate(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Sinh hóa đơn hoàn tất", result)
}
