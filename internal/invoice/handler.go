package invoice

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
	invoices := rg.Group("/invoices")
	invoices.POST("", h.create)
	invoices.GET("", h.list)
	invoices.GET("/:id", h.getByID)
	invoices.POST("/:id/issue", h.issue)
	invoices.POST("/:id/void", h.void)
	invoices.POST("/:id/issue-link", h.issueLink)
	invoices.DELETE("/:id", h.deleteDraft)
	invoices.POST("/:id/line-items", h.addLineItem)
	invoices.DELETE("/:id/line-items/:lineId", h.removeLineItem)
}

// @Summary      Tạo hóa đơn
// @Tags         invoice
// @Accept       json
// @Produce      json
// @Param        body body CreateInvoiceReq true "Thông tin hóa đơn + billing input"
// @Success      201  {object}  response.Response{data=InvoiceResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/invoices [post]
func (h *Handler) create(c *gin.Context) {
	var req CreateInvoiceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	inv, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Tạo hóa đơn thành công", inv)
}

// @Summary      Chi tiết hóa đơn
// @Tags         invoice
// @Produce      json
// @Param        id  path      string  true  "ID hóa đơn"
// @Success      200  {object}  response.Response{data=InvoiceResp}
// @Failure      401  {object}  response.Problem
// @Failure      404  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/invoices/{id} [get]
func (h *Handler) getByID(c *gin.Context) {
	inv, err := h.svc.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", inv)
}

// @Summary      Phát hành hóa đơn
// @Tags         invoice
// @Accept       json
// @Produce      json
// @Param        id    path  string          true   "ID hóa đơn"
// @Param        body  body  IssueInvoiceReq false  "Ngày đến hạn (tuỳ chọn)"
// @Success      200  {object}  response.Response{data=InvoiceResp}
// @Failure      401  {object}  response.Problem
// @Failure      404  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/invoices/{id}/issue [post]
func (h *Handler) issue(c *gin.Context) {
	var req IssueInvoiceReq
	// ShouldBindJSON không lỗi khi body rỗng vì IssueInvoiceReq không có trường bắt buộc.
	_ = c.ShouldBindJSON(&req)

	dueDate := ""
	if req.DueDate != nil {
		dueDate = *req.DueDate
	}

	inv, err := h.svc.Issue(c.Request.Context(), c.Param("id"), dueDate)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Phát hành hóa đơn thành công", inv)
}

// @Summary      Hủy hóa đơn
// @Tags         invoice
// @Produce      json
// @Param        id  path      string  true  "ID hóa đơn"
// @Success      200  {object}  response.Response{data=InvoiceResp}
// @Failure      401  {object}  response.Problem
// @Failure      404  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/invoices/{id}/void [post]
func (h *Handler) void(c *gin.Context) {
	var req VoidInvoiceReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.New(apperror.ErrBadRequest, "Lý do hủy là bắt buộc"))
		return
	}
	inv, err := h.svc.Void(c.Request.Context(), c.Param("id"), req.Reason)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Hủy hóa đơn thành công", inv)
}

// @Summary      Sinh link thanh toán công khai
// @Tags         invoice
// @Produce      json
// @Param        id  path      string  true  "ID hóa đơn"
// @Success      200  {object}  response.Response{data=InvoiceResp}
// @Failure      401  {object}  response.Problem
// @Failure      404  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/invoices/{id}/issue-link [post]
func (h *Handler) issueLink(c *gin.Context) {
	inv, err := h.svc.IssueLink(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Sinh link thanh toán thành công", inv)
}

// @Summary      Danh sách hóa đơn theo hợp đồng hoặc kỳ thanh toán
// @Tags         invoice
// @Produce      json
// @Param        contractId       query  string  false  "ID hợp đồng"
// @Param        billingPeriodId  query  string  false  "ID kỳ thanh toán"
// @Success      200  {object}  response.Response{data=[]InvoiceResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/invoices [get]
func (h *Handler) list(c *gin.Context) {
	contractID := c.Query("contractId")
	billingPeriodID := c.Query("billingPeriodId")

	if contractID == "" && billingPeriodID == "" {
		response.Error(c, apperror.New(apperror.ErrBadRequest, "Vui lòng cung cấp contractId hoặc billingPeriodId"))
		return
	}

	if contractID != "" {
		invs, err := h.svc.ListByContract(c.Request.Context(), contractID)
		if err != nil {
			response.Error(c, err)
			return
		}
		response.OK(c, "Thành công", invs)
		return
	}

	invs, err := h.svc.ListByBillingPeriod(c.Request.Context(), billingPeriodID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", invs)
}

// @Summary      Xóa hóa đơn DRAFT
// @Tags         invoice
// @Produce      json
// @Param        id  path      string  true  "ID hóa đơn"
// @Success      200  {object}  response.Response
// @Failure      401  {object}  response.Problem
// @Failure      404  {object}  response.Problem
// @Failure      409  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/invoices/{id} [delete]
func (h *Handler) deleteDraft(c *gin.Context) {
	if err := h.svc.DeleteDraft(c.Request.Context(), c.Param("id")); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Xóa hóa đơn thành công", nil)
}

// @Summary      Thêm dòng thủ công vào hóa đơn DRAFT
// @Description  Chỉ chấp nhận loại ADJUSTMENT, DISCOUNT, DAMAGE. Recalculate total_amount và remaining_amount sau khi thêm.
// @Tags         invoice
// @Accept       json
// @Produce      json
// @Param        id    path      string         true  "ID hóa đơn"
// @Param        body  body      AddLineItemReq true  "Thông tin dòng cần thêm"
// @Success      200   {object}  response.Response{data=InvoiceResp}
// @Failure      400   {object}  response.Problem
// @Failure      401   {object}  response.Problem
// @Failure      404   {object}  response.Problem
// @Failure      409   {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/invoices/{id}/line-items [post]
func (h *Handler) addLineItem(c *gin.Context) {
	var req AddLineItemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	inv, err := h.svc.AddLineItem(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thêm dòng hóa đơn thành công", inv)
}

// @Summary      Xóa dòng line item của hóa đơn DRAFT
// @Description  Recalculate total_amount và remaining_amount sau khi xóa.
// @Tags         invoice
// @Produce      json
// @Param        id      path      string  true  "ID hóa đơn"
// @Param        lineId  path      string  true  "ID dòng line item"
// @Success      200     {object}  response.Response{data=InvoiceResp}
// @Failure      401     {object}  response.Problem
// @Failure      404     {object}  response.Problem
// @Failure      409     {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/invoices/{id}/line-items/{lineId} [delete]
func (h *Handler) removeLineItem(c *gin.Context) {
	inv, err := h.svc.RemoveLineItem(c.Request.Context(), c.Param("id"), c.Param("lineId"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Xóa dòng hóa đơn thành công", inv)
}
