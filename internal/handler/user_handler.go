package handler

import (
	"job_platform_back/internal/auth"
	"job_platform_back/internal/common/response"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/mapper"
	"job_platform_back/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service *service.UserService
}

func NewUserHandler(service *service.UserService) *UserHandler {
	return &UserHandler{service: service}
}

// Register godoc
// @Summary      Регистрация пользователя
// @Description  Создает нового пользователя с выбранной ролью и базовыми учетными данными
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateUserRequest  true  "Данные регистрации"
// @Success      201      {object}  dto.UserEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      409      {object}  dto.ErrorEnvelope
// @Router       /auth/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	user, err := h.service.Register(c.Request.Context(), req)
	if err != nil {
		handleServiceError(c, err, "register_failed", "failed to register user")
		return
	}

	response.Created(c, mapper.ToUserResponse(*user))
}

// GetMe godoc
// @Summary      Текущий пользователь
// @Description  Возвращает профиль текущего авторизованного пользователя
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  dto.UserEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /users/me [get]
func (h *UserHandler) GetMe(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	user, err := h.service.GetMe(c.Request.Context(), identity.UserID)
	if err != nil {
		handleServiceError(c, err, "get_me_failed", "failed to get current user")
		return
	}

	response.OK(c, mapper.ToUserResponse(*user))
}

// UpdateMe godoc
// @Summary      Обновить текущего пользователя
// @Description  Обновляет данные текущего авторизованного пользователя
// @Tags         users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.UpdateUserRequest  true  "Данные пользователя"
// @Success      200      {object}  dto.UserEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      401      {object}  dto.ErrorEnvelope
// @Failure      404      {object}  dto.ErrorEnvelope
// @Router       /users/me [put]
func (h *UserHandler) UpdateMe(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	user, err := h.service.UpdateMe(c.Request.Context(), identity.UserID, req)
	if err != nil {
		handleServiceError(c, err, "update_failed", "failed to update user")
		return
	}

	response.OK(c, mapper.ToUserResponse(*user))
}
