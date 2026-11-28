package room

import (
	"github.com/gin-gonic/gin"

	"github.com/roomos/api/pkg/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rooms := rg.Group("/rooms")
	rooms.GET("/map/:propertyId", h.listByProperty)
	rooms.GET("/:id", h.getByID)
	rooms.POST("", h.create)
	rooms.PATCH("/:id", h.update)
	rooms.PATCH("/:id/maintenance", h.setMaintenance)
}

// @Summary      Danh sách phòng theo nhà trọ
// @Tags         room
// @Produce      json
// @Param        propertyId  path      string  true  "ID nhà trọ"
// @Success      200  {object}  response.Response{data=[]RoomResp}
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/rooms/map/{propertyId} [get]
func (h *Handler) listByProperty(c *gin.Context) {
	list, err := h.svc.ListByProperty(c.Request.Context(), c.Param("propertyId"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", list)
}

// @Summary      Chi tiết phòng
// @Tags         room
// @Produce      json
// @Param        id  path      string  true  "ID phòng"
// @Success      200  {object}  response.Response{data=RoomResp}
// @Failure      401  {object}  response.Problem
// @Failure      404  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/rooms/{id} [get]
func (h *Handler) getByID(c *gin.Context) {
	rm, err := h.svc.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", rm)
}

// @Summary      Tạo phòng
// @Tags         room
// @Accept       json
// @Produce      json
// @Param        body body CreateRoomReq true "Thông tin phòng"
// @Success      201  {object}  response.Response{data=RoomResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/rooms [post]
func (h *Handler) create(c *gin.Context) {
	var req CreateRoomReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	rm, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Tạo phòng thành công", rm)
}

// @Summary      Cập nhật thông tin phòng
// @Tags         room
// @Accept       json
// @Produce      json
// @Param        id   path      string        true  "ID phòng"
// @Param        body body UpdateRoomReq true "Thông tin cần cập nhật"
// @Success      200  {object}  response.Response{data=RoomResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Failure      404  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/rooms/{id} [patch]
func (h *Handler) update(c *gin.Context) {
	var req UpdateRoomReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	rm, err := h.svc.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Cập nhật phòng thành công", rm)
}

// @Summary      Bật/tắt trạng thái bảo trì phòng
// @Tags         room
// @Accept       json
// @Produce      json
// @Param        id   path      string         true  "ID phòng"
// @Param        body body MaintenanceReq true "Trạng thái bảo trì"
// @Success      200  {object}  response.Response{data=RoomResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/rooms/{id}/maintenance [patch]
func (h *Handler) setMaintenance(c *gin.Context) {
	var req MaintenanceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	rm, err := h.svc.SetMaintenance(c.Request.Context(), c.Param("id"), req.IsUnderMaintenance)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Cập nhật thành công", rm)
}
