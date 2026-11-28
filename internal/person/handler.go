package person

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
	persons := rg.Group("/persons")
	persons.GET("", h.list)
	persons.POST("", h.create)
	persons.GET("/:id", h.getByID)
	persons.PATCH("/:id", h.update)
}

// @Summary      Danh sách nhân khẩu theo nhà trọ
// @Tags         person
// @Produce      json
// @Param        propertyId   query     string  true   "ID nhà trọ"
// @Param        phone        query     string  false  "Lọc theo số điện thoại"
// @Param        idCardNumber query     string  false  "Lọc theo số CCCD"
// @Success      200  {object}  response.Response{data=[]PersonResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/persons [get]
func (h *Handler) list(c *gin.Context) {
	propertyID := c.Query("propertyId")
	if propertyID == "" {
		response.Error(c, apperror.New(apperror.ErrBadRequest, "Thiếu tham số propertyId"))
		return
	}
	phone := c.Query("phone")
	idCard := c.Query("idCardNumber")
	list, err := h.svc.ListByProperty(c.Request.Context(), propertyID, phone, idCard)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", list)
}

// @Summary      Chi tiết nhân khẩu
// @Tags         person
// @Produce      json
// @Param        id  path      string  true  "ID nhân khẩu"
// @Success      200  {object}  response.Response{data=PersonResp}
// @Failure      401  {object}  response.Problem
// @Failure      404  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/persons/{id} [get]
func (h *Handler) getByID(c *gin.Context) {
	p, err := h.svc.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", p)
}

// @Summary      Tạo hồ sơ nhân khẩu
// @Tags         person
// @Accept       json
// @Produce      json
// @Param        body body CreatePersonReq true "Thông tin nhân khẩu"
// @Success      201  {object}  response.Response{data=PersonResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/persons [post]
func (h *Handler) create(c *gin.Context) {
	var req CreatePersonReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	p, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Tạo hồ sơ nhân khẩu thành công", p)
}

// @Summary      Cập nhật thông tin nhân khẩu
// @Tags         person
// @Accept       json
// @Produce      json
// @Param        id   path      string          true  "ID nhân khẩu"
// @Param        body body UpdatePersonReq true "Thông tin cần cập nhật"
// @Success      200  {object}  response.Response{data=PersonResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Failure      404  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/persons/{id} [patch]
func (h *Handler) update(c *gin.Context) {
	var req UpdatePersonReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	p, err := h.svc.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Cập nhật thông tin nhân khẩu thành công", p)
}
