package account

import (
	apphttp "feedsystem_new/internal/response"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apphttp.BadRequest(c, "INVALID_REQUEST", "invalid request body")
		return
	}
	if err := h.service.Register(c.Request.Context(), req.Username, req.Password); err != nil {
		apphttp.BadRequest(c, "REGISTER_FAILED", err.Error())
		return
	}
	apphttp.OK(c, "Registration successful")

}

func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apphttp.BadRequest(c, "INVALID_REQUEST", "invalid request body")
		return
	}
	token, account, err := h.service.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		apphttp.Unauthorized(c, "ACCOUNT_LOGIN_FAILED", err.Error())
		return
	}
	apphttp.OK(c, LoginResponse{
		Token:     token,
		AccountID: account.ID,
		Username:  account.Username,
	})
}

func (h *Handler) GetProfile(c *gin.Context) {
	accountID := c.GetUint("account_id")
	account, err := h.service.FindByID(c.Request.Context(), accountID)
	if err != nil {
		apphttp.BadRequest(c, "ACCOUNT_NOT_FOUND", err.Error())
		return
	}
	apphttp.OK(c, account)
}

func (h *Handler) Logout(c *gin.Context) {
	accountID := c.GetUint("account_id")
	if err := h.service.Logout(c.Request.Context(), accountID); err != nil {
		apphttp.BadRequest(c, "ACCOUNT_LOGOUT_FAILED", err.Error())
		return
	}
	apphttp.OK(c, "Logout successful")
}
