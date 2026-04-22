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

type EmployerProfileHandler struct {
	service *service.EmployerProfileService
}

func NewEmployerProfileHandler(service *service.EmployerProfileService) *EmployerProfileHandler {
	return &EmployerProfileHandler{service: service}
}

// Create godoc
// @Summary      Создать профиль работодателя
// @Description  Создает профиль работодателя для текущего авторизованного пользователя. При необходимости также связывает или создает компанию
// @Tags         employer-profile
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateEmployerProfileRequest  true  "Данные профиля работодателя"
// @Success      201      {object}  dto.EmployerProfileEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      401      {object}  dto.ErrorEnvelope
// @Failure      403      {object}  dto.ErrorEnvelope
// @Failure      409      {object}  dto.ErrorEnvelope
// @Router       /employer-profile/me [post]
func (h *EmployerProfileHandler) Create(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	var req dto.CreateEmployerProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	model, company, err := h.service.Create(c.Request.Context(), identity.UserID, req)
	if err != nil {
		handleServiceError(c, err, "create_failed", "failed to create employer profile")
		return
	}

	var companyResp *dto.CompanyResponse
	if company != nil {
		tmp := mapper.ToCompanyResponse(*company)
		companyResp = &tmp
	}

	response.Created(c, mapper.ToEmployerProfileResponse(*model, companyResp))
}

// GetMe godoc
// @Summary      Получить профиль работодателя
// @Description  Возвращает профиль работодателя текущего пользователя
// @Tags         employer-profile
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  dto.EmployerProfileEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /employer-profile/me [get]
func (h *EmployerProfileHandler) GetMe(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	model, company, err := h.service.GetMe(c.Request.Context(), identity.UserID)
	if err != nil {
		handleServiceError(c, err, "get_failed", "failed to get employer profile")
		return
	}

	var companyResp *dto.CompanyResponse
	if company != nil {
		tmp := mapper.ToCompanyResponse(*company)
		companyResp = &tmp
	}

	response.OK(c, mapper.ToEmployerProfileResponse(*model, companyResp))
}

// UpdateMe godoc
// @Summary      Обновить профиль работодателя
// @Description  Обновляет профиль работодателя текущего пользователя
// @Tags         employer-profile
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.UpdateEmployerProfileRequest  true  "Данные профиля работодателя"
// @Success      200      {object}  dto.EmployerProfileEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      401      {object}  dto.ErrorEnvelope
// @Failure      404      {object}  dto.ErrorEnvelope
// @Router       /employer-profile/me [put]
func (h *EmployerProfileHandler) UpdateMe(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	var req dto.UpdateEmployerProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	model, company, err := h.service.UpdateMe(c.Request.Context(), identity.UserID, req)
	if err != nil {
		handleServiceError(c, err, "update_failed", "failed to update employer profile")
		return
	}

	var companyResp *dto.CompanyResponse
	if company != nil {
		tmp := mapper.ToCompanyResponse(*company)
		companyResp = &tmp
	}

	response.OK(c, mapper.ToEmployerProfileResponse(*model, companyResp))
}
