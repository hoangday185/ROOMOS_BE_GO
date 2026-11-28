package service_item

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
	items := rg.Group("/service-items")
	items.GET("", h.list)
	items.POST("", h.create)
	items.PATCH("/:id", h.update)
	items.DELETE("/:id", h.delete)
}

// @Summary      Danh sách dịch vụ theo nhà trọ
// @Tags         service-item
// @Produce      json
// @Param        propertyId  query     string  true  "ID nhà trọ"
// @Success      200  {object}  response.Response{data=[]ServiceItemResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/service-items [get]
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

// @Summary      Tạo dịch vụ
// @Tags         service-item
// @Accept       json
// @Produce      json
// @Param        body body CreateServiceItemReq true "Thông tin dịch vụ"
// @Success      201  {object}  response.Response{data=ServiceItemResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/service-items [post]
func (h *Handler) create(c *gin.Context) {
	var req CreateServiceItemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	si, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Tạo dịch vụ thành công", si)
}

// @Summary      Cập nhật dịch vụ
// @Tags         service-item
// @Accept       json
// @Produce      json
// @Param        id   path      string               true  "ID dịch vụ"
// @Param        body body UpdateServiceItemReq true "Thông tin cần cập nhật"
// @Success      200  {object}  response.Response{data=ServiceItemResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/service-items/{id} [patch]
func (h *Handler) update(c *gin.Context) {
	var req UpdateServiceItemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	si, err := h.svc.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Cập nhật dịch vụ thành công", si)
}

// @Summary      Xóa dịch vụ
// @Tags         service-item
// @Produce      json
// @Param        id  path      string  true  "ID dịch vụ"
// @Success      200  {object}  response.Response
// @Failure      401  {object}  response.Problem
// @Failure      404  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/service-items/{id} [delete]
func (h *Handler) delete(c *gin.Context) {
	if err := h.svc.Delete(c.Request.Context(), c.Param("id")); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Xóa dịch vụ thành công", nil)
}
