package handler

import (
	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	jwt *jwt.GinJWTMiddleware
}

func NewAuthHandler(jwt *jwt.GinJWTMiddleware) *AuthHandler {
	return &AuthHandler{jwt: jwt}
}

// Login godoc
// @Summary      Вход в систему
// @Description  Аутентифицирует пользователя по email/логину и паролю, возвращает JWT access token и при наличии refresh token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.LoginRequest       true  "Данные для входа"
// @Success      200      {object}  dto.AuthTokenEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      401      {object}  dto.ErrorEnvelope
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	h.jwt.LoginHandler(
		c)
}

// Refresh godoc
// @Summary      Обновить токен
// @Description  Обновляет JWT access token по refresh token или текущей auth-сессии
// @Tags         auth
// @Produce      json
// @Success      200  {object}  dto.AuthTokenEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Router       /auth/refresh [get]
func (h *AuthHandler) Refresh(c *gin.Context) {
	h.jwt.RefreshHandler(c)
}

// Logout godoc
// @Summary      Выход из системы
// @Description  Завершает пользовательскую сессию и инвалидирует токен, если это поддерживается middleware
// @Tags         auth
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  dto.EmptyEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	h.jwt.LogoutHandler(c)
}
