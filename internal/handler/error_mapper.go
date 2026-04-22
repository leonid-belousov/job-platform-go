package handler

import (
	"errors"
	"job_platform_back/internal/common/response"
	"job_platform_back/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func handleServiceError(c *gin.Context, err error, fallbackCode string, fallbackMessage string) {
	switch {
	case err == nil:
		return

	case errors.Is(err, service.ErrNotFound):
		response.Error(c, http.StatusNotFound, "not_found", "resource not found", nil)

	case errors.Is(err, service.ErrForbidden):
		response.Error(c, http.StatusForbidden, "forbidden", "access denied", nil)

	case errors.Is(err, service.ErrAlreadyExists):
		response.Error(c, http.StatusConflict, "already_exists", "resource already exists", nil)

	case errors.Is(err, service.ErrConflict):
		response.Error(c, http.StatusConflict, "conflict", "conflict", nil)

	case errors.Is(err, service.ErrValidation):
		response.Error(c, http.StatusUnprocessableEntity, "validation_error", "validation failed", nil)

	case errors.Is(err, service.ErrUnauthorized):
		response.Error(c, http.StatusUnauthorized, "unauthorized", "unauthorized", nil)

	case errors.Is(err, service.ErrInvalidCredentials):
		response.Error(c, http.StatusUnauthorized, "invalid_credentials", "invalid credentials", nil)

	default:
		response.Error(c, http.StatusBadRequest, fallbackCode, fallbackMessage, err.Error())
	}
}
