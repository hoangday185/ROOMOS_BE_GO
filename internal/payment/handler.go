package payment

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

// RegisterRoutes đăng ký các routes cho payment.
// publicRg: router group không cần auth (dùng cho endpoint public).
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, publicRg *gin.RouterGroup) {
	rg.POST("/invoices/:id/payments", h.createPayment)
	publicRg.GET("/invoices/:token", h.getPublicInvoice)

	payments := rg.Group("/payments")
	payments.GET("", h.list)
	payments.DELETE("/:id", h.deletePayment)
}

// @Summary      Ghi nhận thanh toán
// @Tags         payment
// @Accept       json
// @Produce      json
// @Param        id   path      string           true  "ID hóa đơn"
// @Param        body body CreatePaymentReq true "Thông tin thanh toán"
// @Success      201  {object}  response.Response{data=PaymentResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/invoices/{id}/payments [post]
func (h *Handler) createPayment(c *gin.Context) {
	var req CreatePaymentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	p, err := h.svc.CreatePayment(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Ghi nhận thanh toán thành công", p)
}

// @Summary      Xem hóa đơn công khai (không cần đăng nhập)
// @Tags         payment
// @Produce      json
// @Param        token  path      string  true  "Public token của hóa đơn"
// @Success      200  {object}  response.Response{data=PublicInvoiceResp}
// @Failure      404  {object}  response.Problem
// @Router       /api/public/invoices/{token} [get]
func (h *Handler) getPublicInvoice(c *gin.Context) {
	inv, err := h.svc.GetPublicInvoice(c.Request.Context(), c.Param("token"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", inv)
}

// @Summary      Danh sách thanh toán của một hóa đơn
// @Tags         payment
// @Produce      json
// @Param        invoiceId  query     string  true  "ID hóa đơn"
// @Success      200  {object}  response.Response{data=[]PaymentResp}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/payments [get]
func (h *Handler) list(c *gin.Context) {
	invoiceID := c.Query("invoiceId")
	if invoiceID == "" {
		response.Error(c, apperror.New(apperror.ErrBadRequest, "invoiceId là bắt buộc"))
		return
	}
	payments, err := h.svc.ListByInvoice(c.Request.Context(), invoiceID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Thành công", payments)
}

// @Summary      Xóa một thanh toán
// @Tags         payment
// @Produce      json
// @Param        id   path      string  true  "ID thanh toán"
// @Success      200  {object}  response.Response
// @Failure      401  {object}  response.Problem
// @Failure      404  {object}  response.Problem
// @Security     BearerAuth
// @Router       /api/payments/{id} [delete]
func (h *Handler) deletePayment(c *gin.Context) {
	if err := h.svc.DeletePayment(c.Request.Context(), c.Param("id")); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Xóa thanh toán thành công", nil)
}
