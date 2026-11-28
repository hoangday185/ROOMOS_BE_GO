package auth

import (
	"net/http"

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
	auth := rg.Group("/auth")
	auth.POST("/register", h.register)
	auth.POST("/login", h.login)
	auth.POST("/refresh", h.refresh)
	auth.POST("/logout", h.logout)
}

// @Summary      Đăng ký tài khoản
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body RegisterReq true "Thông tin đăng ký"
// @Success      201  {object}  response.Response{data=AccountResp}
// @Failure      400  {object}  response.Problem
// @Failure      409  {object}  response.Problem
// @Router       /api/auth/register [post]
func (h *Handler) register(c *gin.Context) {
	var req RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	account, err := h.svc.Register(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"statusCode": 201,
		"message":    "Đăng ký thành công",
		"data":       account,
	})
}

// @Summary      Đăng nhập
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body LoginReq true "Thông tin đăng nhập"
// @Success      200  {object}  response.Response{data=TokenPair}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Router       /api/auth/login [post]
func (h *Handler) login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	tokens, err := h.svc.Login(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Đăng nhập thành công", tokens)
}

// @Summary      Làm mới access token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body RefreshReq true "Refresh token"
// @Success      200  {object}  response.Response{data=TokenPair}
// @Failure      400  {object}  response.Problem
// @Failure      401  {object}  response.Problem
// @Router       /api/auth/refresh [post]
func (h *Handler) refresh(c *gin.Context) {
	var req RefreshReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	tokens, err := h.svc.Refresh(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Làm mới token thành công", tokens)
}

// @Summary      Đăng xuất
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body LogoutReq true "Refresh token cần thu hồi"
// @Success      200  {object}  response.Response
// @Failure      400  {object}  response.Problem
// @Router       /api/auth/logout [post]
func (h *Handler) logout(c *gin.Context) {
	var req LogoutReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	if err := h.svc.Logout(c.Request.Context(), req); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Đăng xuất thành công", nil)
}
