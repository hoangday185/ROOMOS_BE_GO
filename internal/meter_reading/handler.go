package meter_reading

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
	mr := rg.Group("/meter-readings")
	mr.GET("", h.list)
	mr.POST("", h.upsert)
	mr.PATCH("/:id", h.update)
}

// @Summary      Danh sách chỉ số công tơ
// @Tags         meter-reading
// @Produce      json
// @Param        roomId          query     string  true  "ID phòng"
// @Param        billingPeriodId query     string  true  "ID kỳ thanh toán"
// @Success      200  {object}  response.Response{data=[]MeterReadingResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/meter-readings [get]
func (h *Handler) list(c *gin.Context) {
	roomID := c.Query("roomId")
	billingPeriodID := c.Query("billingPeriodId")
	if roomID == "" || billingPeriodID == "" {
		response.Error(c, apperror.New(apperror.ErrBadRequest, "Thiếu tham số roomId hoặc billingPeriodId"))
		return
	}
	list, err := h.svc.List(c.Request.Context(), roomID, billingPeriodID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", list)
}

// @Summary      Lưu chỉ số công tơ (tạo mới hoặc cập nhật)
// @Tags         meter-reading
// @Accept       json
// @Produce      json
// @Param        body body CreateMeterReadingReq true "Chỉ số công tơ"
// @Success      201  {object}  response.Response{data=MeterReadingResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/meter-readings [post]
func (h *Handler) upsert(c *gin.Context) {
	var req CreateMeterReadingReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	mr, err := h.svc.Upsert(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Lưu chỉ số công tơ thành công", mr)
}

// @Summary      Cập nhật chỉ số công tơ
// @Tags         meter-reading
// @Accept       json
// @Produce      json
// @Param        id   path      string                 true  "ID bản ghi"
// @Param        body body UpdateMeterReadingReq true "Thông tin cần cập nhật"
// @Success      200  {object}  response.Response{data=MeterReadingResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/meter-readings/{id} [patch]
func (h *Handler) update(c *gin.Context) {
	var req UpdateMeterReadingReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	mr, err := h.svc.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Cập nhật chỉ số công tơ thành công", mr)
}
