package contract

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
	contracts := rg.Group("/contracts")
	contracts.GET("", h.list)
	contracts.POST("", h.create)
	contracts.GET("/:id", h.getByID)
	contracts.PATCH("/:id", h.update)
	contracts.POST("/:id/terminate", h.terminate)

	contracts.GET("/:id/occupants", h.listOccupants)
	contracts.POST("/:id/occupants", h.addOccupant)
	contracts.PATCH("/:id/occupants/:occupantId", h.updateOccupant)
	contracts.PATCH("/:id/occupants/:occupantId/temp-residence", h.updateTempResidence)

	contracts.GET("/:id/services", h.listServices)
	contracts.POST("/:id/services", h.addService)
	contracts.PATCH("/:id/services/:serviceId", h.closeService)
}

// @Summary      Danh sách hợp đồng theo khu nhà
// @Tags         contract
// @Produce      json
// @Param        propertyId  query     string  true   "ID khu nhà"
// @Param        status      query     string  false  "Trạng thái hợp đồng (ACTIVE, ENDED, ...)"
// @Success      200  {object}  response.Response{data=[]ContractListResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/contracts [get]
func (h *Handler) list(c *gin.Context) {
	propertyID := c.Query("propertyId")
	if propertyID == "" {
		response.Error(c, apperror.New(apperror.ErrBadRequest, "propertyId là bắt buộc"))
		return
	}
	status := c.Query("status") // optional
	list, err := h.svc.List(c.Request.Context(), propertyID, status)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", list)
}

// @Summary      Tạo hợp đồng thuê
// @Tags         contract
// @Accept       json
// @Produce      json
// @Param        body body CreateContractReq true "Thông tin hợp đồng"
// @Success      201  {object}  response.Response{data=ContractResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/contracts [post]
func (h *Handler) create(c *gin.Context) {
	var req CreateContractReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	ct, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Tạo hợp đồng thành công", ct)
}

// @Summary      Chi tiết hợp đồng
// @Tags         contract
// @Produce      json
// @Param        id  path      string  true  "ID hợp đồng"
// @Success      200  {object}  response.Response{data=ContractResp}
// @Failure      401  {object}  response.Problem
// @Failure      404  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/contracts/{id} [get]
func (h *Handler) getByID(c *gin.Context) {
	ct, err := h.svc.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", ct)
}

// @Summary      Cập nhật hợp đồng
// @Tags         contract
// @Accept       json
// @Produce      json
// @Param        id   path      string            true  "ID hợp đồng"
// @Param        body body UpdateContractReq true "Thông tin cần cập nhật"
// @Success      200  {object}  response.Response{data=ContractResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/contracts/{id} [patch]
func (h *Handler) update(c *gin.Context) {
	var req UpdateContractReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	ct, err := h.svc.Update(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Cập nhật hợp đồng thành công", ct)
}

// @Summary      Chấm dứt hợp đồng
// @Tags         contract
// @Accept       json
// @Produce      json
// @Param        id   path      string               true  "ID hợp đồng"
// @Param        body body TerminateContractReq true "Thông tin chấm dứt"
// @Success      200  {object}  response.Response{data=ContractResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/contracts/{id}/terminate [post]
func (h *Handler) terminate(c *gin.Context) {
	var req TerminateContractReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	ct, err := h.svc.Terminate(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Chấm dứt hợp đồng thành công", ct)
}

// @Summary      Danh sách nhân khẩu hợp đồng
// @Tags         contract
// @Produce      json
// @Param        id  path      string  true  "ID hợp đồng"
// @Success      200  {object}  response.Response{data=[]OccupantResp}
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/contracts/{id}/occupants [get]
func (h *Handler) listOccupants(c *gin.Context) {
	list, err := h.svc.ListOccupants(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", list)
}

// @Summary      Thêm nhân khẩu vào hợp đồng
// @Tags         contract
// @Accept       json
// @Produce      json
// @Param        id   path      string            true  "ID hợp đồng"
// @Param        body body CreateOccupantReq true "Thông tin nhân khẩu"
// @Success      201  {object}  response.Response{data=OccupantResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/contracts/{id}/occupants [post]
func (h *Handler) addOccupant(c *gin.Context) {
	var req CreateOccupantReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	o, err := h.svc.AddOccupant(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Thêm nhân khẩu thành công", o)
}

// @Summary      Cập nhật nhân khẩu hợp đồng
// @Tags         contract
// @Accept       json
// @Produce      json
// @Param        id          path      string            true  "ID hợp đồng"
// @Param        occupantId  path      string            true  "ID nhân khẩu"
// @Param        body        body UpdateOccupantReq true "Thông tin cần cập nhật"
// @Success      200  {object}  response.Response{data=OccupantResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/contracts/{id}/occupants/{occupantId} [patch]
func (h *Handler) updateOccupant(c *gin.Context) {
	var req UpdateOccupantReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	o, err := h.svc.UpdateOccupant(c.Request.Context(), c.Param("occupantId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Cập nhật nhân khẩu thành công", o)
}

// @Summary      Cập nhật trạng thái tạm trú
// @Tags         contract
// @Accept       json
// @Produce      json
// @Param        id          path  string                   true  "ID hợp đồng"
// @Param        occupantId  path  string                   true  "ID nhân khẩu"
// @Param        body        body  UpdateTempResidenceReq   true  "Thông tin tạm trú"
// @Success      200  {object}  response.Response{data=OccupantResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Failure      404  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/contracts/{id}/occupants/{occupantId}/temp-residence [patch]
func (h *Handler) updateTempResidence(c *gin.Context) {
	var req UpdateTempResidenceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	o, err := h.svc.UpdateTempResidence(c.Request.Context(), c.Param("occupantId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Cập nhật thông tin tạm trú thành công", o)
}

// @Summary      Danh sách dịch vụ hợp đồng
// @Tags         contract
// @Produce      json
// @Param        id  path      string  true  "ID hợp đồng"
// @Success      200  {object}  response.Response{data=[]ContractServiceResp}
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/contracts/{id}/services [get]
func (h *Handler) listServices(c *gin.Context) {
	list, err := h.svc.ListServices(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", list)
}

// @Summary      Thêm dịch vụ vào hợp đồng
// @Tags         contract
// @Accept       json
// @Produce      json
// @Param        id   path      string                   true  "ID hợp đồng"
// @Param        body body CreateContractServiceReq true "Thông tin dịch vụ"
// @Success      201  {object}  response.Response{data=ContractServiceResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/contracts/{id}/services [post]
func (h *Handler) addService(c *gin.Context) {
	var req CreateContractServiceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	cs, err := h.svc.AddService(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Thêm dịch vụ hợp đồng thành công", cs)
}

// @Summary      Đóng dịch vụ hợp đồng
// @Tags         contract
// @Accept       json
// @Produce      json
// @Param        id         path      string                  true  "ID hợp đồng"
// @Param        serviceId  path      string                  true  "ID dịch vụ hợp đồng"
// @Param        body       body CloseContractServiceReq true "Ngày kết thúc"
// @Success      200  {object}  response.Response{data=ContractServiceResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/contracts/{id}/services/{serviceId} [patch]
func (h *Handler) closeService(c *gin.Context) {
	var req CloseContractServiceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	cs, err := h.svc.CloseService(c.Request.Context(), c.Param("serviceId"), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Đóng dịch vụ hợp đồng thành công", cs)
}
