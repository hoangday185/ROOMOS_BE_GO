package property

import (
	"github.com/gin-gonic/gin"

	"github.com/roomos/api/pkg/apperror"
	"github.com/roomos/api/pkg/middleware"
	"github.com/roomos/api/pkg/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	props := rg.Group("/properties")
	props.GET("", h.list)
	props.POST("", h.create)
	props.GET("/:id", h.getByID)
	props.PATCH("/:id", h.update)
	props.GET("/:id/occupants", h.listOccupants)
	props.GET("/:id/dashboard", h.getDashboard)
}

// @Summary      Danh sách nhà trọ
// @Tags         property
// @Produce      json
// @Success      200  {object}  response.Response{data=[]PropertyResp}
// @Security     BearerAuth
// @Router       /api/properties [get]
func (h *Handler) list(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		response.Error(c, apperror.New(apperror.ErrUnauthorized, "Chưa đăng nhập"))
		return
	}
	list, err := h.svc.List(c.Request.Context(), ListPropertiesQuery{OwnerID: claims.AccountID})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", list)
}

// @Summary      Chi tiết nhà trọ
// @Tags         property
// @Produce      json
// @Param        id   path      string  true  "ID nhà trọ"
// @Success      200  {object}  response.Response{data=PropertyResp}
// @Security     BearerAuth
// @Router       /api/properties/{id} [get]
func (h *Handler) getByID(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		response.Error(c, apperror.New(apperror.ErrUnauthorized, "Chưa đăng nhập"))
		return
	}
	prop, err := h.svc.GetByID(c.Request.Context(), GetPropertyQuery{
		ID:      c.Param("id"),
		OwnerID: claims.AccountID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", prop)
}

// @Summary      Tạo nhà trọ
// @Tags         property
// @Accept       json
// @Produce      json
// @Param        body body CreatePropertyReq true "Thông tin nhà trọ"
// @Success      201  {object}  response.Response{data=PropertyResp}
// @Security     BearerAuth
// @Router       /api/properties [post]
func (h *Handler) create(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		response.Error(c, apperror.New(apperror.ErrUnauthorized, "Chưa đăng nhập"))
		return
	}
	var req CreatePropertyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	prop, err := h.svc.Create(c.Request.Context(), CreatePropertyCommand{
		OwnerID:              claims.AccountID,
		Name:                 req.Name,
		Address:              req.Address,
		ElectricUnitPrice:    req.ElectricUnitPrice,
		WaterUnitPriceMeter:  req.WaterUnitPriceMeter,
		WaterUnitPricePerson: req.WaterUnitPricePerson,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Tạo nhà trọ thành công", prop)
}

// @Summary      Cập nhật nhà trọ
// @Tags         property
// @Accept       json
// @Produce      json
// @Param        id   path      string            true  "ID nhà trọ"
// @Param        body body UpdatePropertyReq true "Thông tin cần cập nhật"
// @Success      200  {object}  response.Response{data=PropertyResp}
// @Security     BearerAuth
// @Router       /api/properties/{id} [patch]
func (h *Handler) update(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		response.Error(c, apperror.New(apperror.ErrUnauthorized, "Chưa đăng nhập"))
		return
	}
	var req UpdatePropertyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	prop, err := h.svc.Update(c.Request.Context(), UpdatePropertyCommand{
		ID:                   c.Param("id"),
		OwnerID:              claims.AccountID,
		Name:                 req.Name,
		Address:              req.Address,
		ElectricUnitPrice:    req.ElectricUnitPrice,
		WaterUnitPriceMeter:  req.WaterUnitPriceMeter,
		WaterUnitPricePerson: req.WaterUnitPricePerson,
		BankBin:              req.BankBin,
		BankAccountNumber:    req.BankAccountNumber,
		BankAccountName:      req.BankAccountName,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Cập nhật nhà trọ thành công", prop)
}

// @Summary      Dashboard nhà trọ
// @Tags         property
// @Produce      json
// @Param        id   path      string  true  "ID nhà trọ"
// @Success      200  {object}  response.Response{data=DashboardResp}
// @Security     BearerAuth
// @Router       /api/properties/{id}/dashboard [get]
func (h *Handler) getDashboard(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		response.Error(c, apperror.New(apperror.ErrUnauthorized, "Chưa đăng nhập"))
		return
	}
	resp, err := h.svc.GetDashboard(c.Request.Context(), GetDashboardQuery{
		PropertyID: c.Param("id"),
		OwnerID:    claims.AccountID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", resp)
}

// @Summary      Danh sách nhân khẩu tại ngày khai báo
// @Description  Trả về danh sách những người đang ở tại asOfDate: move_in_date <= asOfDate AND (move_out_date IS NULL OR move_out_date >= asOfDate). Dùng để xuất danh sách khai báo tạm trú.
// @Tags         property
// @Produce      json
// @Param        id        path      string  true   "ID nhà trọ"
// @Param        asOfDate  query     string  true   "Ngày khai báo (YYYY-MM-DD)"
// @Param        roomId    query     string  false  "Lọc theo phòng (tuỳ chọn)"
// @Success      200  {object}  response.Response{data=[]OccupantExportResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Failure      403  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/properties/{id}/occupants [get]
func (h *Handler) listOccupants(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		response.Error(c, apperror.New(apperror.ErrUnauthorized, "Chưa đăng nhập"))
		return
	}
	asOfDate := c.Query("asOfDate")
	if asOfDate == "" {
		response.Error(c, apperror.New(apperror.ErrBadRequest, "Thiếu tham số asOfDate (định dạng YYYY-MM-DD)"))
		return
	}
	list, err := h.svc.ListOccupantsAsOf(c.Request.Context(), ListOccupantsAsOfQuery{
		PropertyID: c.Param("id"),
		OwnerID:    claims.AccountID,
		AsOfDate:   asOfDate,
		RoomID:     c.Query("roomId"),
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", list)
}
