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

type ApplicationHandler struct {
	service *service.ApplicationService
}

func NewApplicationHandler(service *service.ApplicationService) *ApplicationHandler {
	return &ApplicationHandler{service: service}
}

// Create godoc
// @Summary      Откликнуться на вакансию
// @Description  Создает отклик кандидата на вакансию
// @Tags         applications
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateApplicationRequest  true  "Отклик"
// @Success      201      {object}  dto.ApplicationEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      403      {object}  dto.ErrorEnvelope
// @Failure      404      {object}  dto.ErrorEnvelope
// @Router       /applications [post]
func (h *ApplicationHandler) Create(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	var req dto.CreateApplicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	model, err := h.service.Create(c.Request.Context(), identity.UserID, req)
	if err != nil {
		handleServiceError(c, err, "create_failed", "failed to create application")
		return
	}

	response.Created(c, mapper.ToApplicationResponse(*model))
}

// GetMyList godoc
// @Summary      Мои отклики
// @Description  Возвращает список откликов текущего кандидата
// @Tags         applications
// @Security     BearerAuth
// @Produce      json
// @Param        status    query     string  false  "Статус отклика"
// @Param        page      query     string  false  "Страница"
// @Param        pageSize  query     string  false  "Размер страницы"
// @Success      200       {object}  dto.ApplicationListEnvelope
// @Failure      401       {object}  dto.ErrorEnvelope
// @Router       /applications/me [get]
func (h *ApplicationHandler) GetMyList(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	filter := dto.ApplicationListFilter{
		Status:   c.Query("status"),
		Page:     c.Query("page"),
		PageSize: c.Query("pageSize"),
	}

	items, meta, err := h.service.GetMyList(c.Request.Context(), identity.UserID, filter)
	if err != nil {
		handleServiceError(c, err, "list_failed", "failed to list applications")
		return
	}

	result := make([]dto.ApplicationResponse, 0, len(items))
	for _, item := range items {
		result = append(result, mapper.ToApplicationResponse(item))
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  result,
		"meta":  meta,
		"error": nil,
	})
}

// GetByID godoc
// @Summary      Получить отклик
// @Description  Возвращает отклик по ID с учетом прав доступа
// @Tags         applications
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID отклика"
// @Success      200  {object}  dto.ApplicationEnvelope
// @Failure      403  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /applications/{id} [get]
func (h *ApplicationHandler) GetByID(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	identity := auth.MustGetIdentity(c)

	model, err := h.service.GetByID(c.Request.Context(), identity.UserID, identity.Role, id)
	if err != nil {
		handleServiceError(c, err, "get_failed", "failed to get application")
		return
	}

	response.OK(c, mapper.ToApplicationResponse(*model))
}

// GetByVacancy godoc
// @Summary      Отклики по вакансии
// @Description  Возвращает список откликов по вакансии с учетом прав доступа
// @Tags         applications
// @Security     BearerAuth
// @Produce      json
// @Param        vacancyId  path      int     true   "ID вакансии"
// @Param        status     query     string  false  "Статус отклика"
// @Param        page       query     string  false  "Страница"
// @Param        pageSize   query     string  false  "Размер страницы"
// @Success      200        {object}  dto.ApplicationListEnvelope
// @Failure      400        {object}  dto.ErrorEnvelope
// @Failure      401        {object}  dto.ErrorEnvelope
// @Failure      403        {object}  dto.ErrorEnvelope
// @Failure      404        {object}  dto.ErrorEnvelope
// @Router       /vacancies/{vacancyId}/applications [get]
func (h *ApplicationHandler) GetByVacancy(c *gin.Context) {
	vacancyID, ok := ParseIDParam(c, "vacancyId")
	if !ok {
		return
	}

	identity := auth.MustGetIdentity(c)

	filter := dto.ApplicationListFilter{
		Status:   c.Query("status"),
		Page:     c.Query("page"),
		PageSize: c.Query("pageSize"),
	}

	items, meta, err := h.service.GetByVacancy(c.Request.Context(), identity.UserID, identity.Role, vacancyID, filter)
	if err != nil {
		handleServiceError(c, err, "list_failed", "failed to list applications")
		return
	}

	result := make([]dto.ApplicationResponse, 0, len(items))
	for _, item := range items {
		result = append(result, mapper.ToApplicationResponse(item))
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  result,
		"meta":  meta,
		"error": nil,
	})
}

// UpdateStatus godoc
// @Summary      Обновить статус отклика
// @Description  Обновляет статус отклика работодателем или рекрутером
// @Tags         applications
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id       path      int                               true  "ID отклика"
// @Param        request  body      dto.UpdateApplicationStatusRequest true  "Новый статус"
// @Success      200      {object}  dto.ApplicationEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      401      {object}  dto.ErrorEnvelope
// @Failure      403      {object}  dto.ErrorEnvelope
// @Failure      404      {object}  dto.ErrorEnvelope
// @Router       /applications/{id}/status [patch]
func (h *ApplicationHandler) UpdateStatus(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	identity := auth.MustGetIdentity(c)

	var req dto.UpdateApplicationStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	model, err := h.service.UpdateStatus(c.Request.Context(), identity.UserID, identity.Role, id, req)
	if err != nil {
		handleServiceError(c, err, "update_failed", "failed to update application status")
		return
	}

	response.OK(c, mapper.ToApplicationResponse(*model))
}

// Cancel godoc
// @Summary      Отменить отклик
// @Description  Отменяет отклик текущего кандидата
// @Tags         applications
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID отклика"
// @Success      200  {object}  dto.ApplicationEnvelope
// @Failure      400  {object}  dto.ErrorEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Failure      403  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /applications/{id}/cancel [post]
func (h *ApplicationHandler) Cancel(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	identity := auth.MustGetIdentity(c)

	model, err := h.service.Cancel(c.Request.Context(), identity.UserID, id)
	if err != nil {
		handleServiceError(c, err, "cancel_failed", "failed to cancel application")
		return
	}

	response.OK(c, mapper.ToApplicationResponse(*model))
}
