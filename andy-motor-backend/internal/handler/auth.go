package handler

import (
	"context"
	"strings"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/middleware"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/response"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/service"

	"github.com/gin-gonic/gin"
)

// AuthService dipenuhi oleh service.AuthService.
type AuthService interface {
	Login(ctx context.Context, username, password string) (service.LoginResult, error)
	Me(ctx context.Context, id uint) (*model.User, error)
}

type AuthHandler struct {
	svc AuthService
}

func NewAuthHandler(svc AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.BadRequest("Format request tidak valid"))
		return
	}

	details := map[string]string{}
	if strings.TrimSpace(req.Username) == "" {
		details["username"] = "Username wajib diisi"
	}
	if req.Password == "" {
		details["password"] = "Password wajib diisi"
	}
	if len(details) > 0 {
		response.Error(c, apperror.Validation("Data login tidak valid", details))
		return
	}

	result, err := h.svc.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Login berhasil", dto.LoginResponse{
		Token:     result.Token,
		TokenType: "Bearer",
		ExpiresAt: result.ExpiresAt,
		User:      dto.NewUserResponse(result.User),
	})
}

func (h *AuthHandler) Me(c *gin.Context) {
	principal, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized(""))
		return
	}

	user, err := h.svc.Me(c.Request.Context(), principal.UserID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.OK(c, "Data pengguna", dto.NewUserResponse(user))
}
