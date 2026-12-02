package handler

import (
	"strconv"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/middleware"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/response"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func userIDParam(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		response.Error(c, apperror.BadRequest("ID pengguna tidak valid"))
		return 0, false
	}
	return uint(id), true
}

func (h *UserHandler) Create(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.BadRequest("Format request tidak valid"))
		return
	}
	user, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Pengguna berhasil dibuat", dto.NewUserResponse(user))
}

func (h *UserHandler) GetAll(c *gin.Context) {
	users, err := h.svc.List(c.Request.Context(), c.Query("role"), c.Query("status"), c.Query("q"))
	if err != nil {
		response.Error(c, err)
		return
	}
	out := make([]dto.UserResponse, 0, len(users))
	for i := range users {
		out = append(out, dto.NewUserResponse(&users[i]))
	}
	response.OK(c, "Daftar pengguna", out)
}

func (h *UserHandler) GetByID(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	user, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Data pengguna", dto.NewUserResponse(user))
}

func (h *UserHandler) Update(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized(""))
		return
	}
	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.BadRequest("Format request tidak valid"))
		return
	}
	user, err := h.svc.Update(c.Request.Context(), actor.UserID, id, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Pengguna berhasil diperbarui", dto.NewUserResponse(user))
}

func (h *UserHandler) SetStatus(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized(""))
		return
	}
	var req dto.UpdateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.BadRequest("Format request tidak valid"))
		return
	}
	user, err := h.svc.SetStatus(c.Request.Context(), actor.UserID, id, req.Status)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Status pengguna berhasil diubah", dto.NewUserResponse(user))
}

func (h *UserHandler) ResetPassword(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	var req dto.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.BadRequest("Format request tidak valid"))
		return
	}
	if err := h.svc.ResetPassword(c.Request.Context(), id, req.Password); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Password berhasil direset", nil)
}

func (h *UserHandler) ChangePassword(c *gin.Context) {
	actor, ok := middleware.CurrentUser(c)
	if !ok {
		response.Error(c, apperror.Unauthorized(""))
		return
	}
	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperror.BadRequest("Format request tidak valid"))
		return
	}
	if err := h.svc.ChangePassword(c.Request.Context(), actor.UserID, req.OldPassword, req.NewPassword); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, "Password berhasil diubah", nil)
}
