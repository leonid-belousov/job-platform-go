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

type ResumeHandler struct {
	service *service.ResumeService
}

func NewResumeHandler(service *service.ResumeService) *ResumeHandler {
	return &ResumeHandler{service: service}
}

// Create godoc
// @Summary      Создать резюме
// @Description  Создает новое резюме текущего кандидата
// @Tags         resumes
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateResumeRequest  true  "Данные резюме"
// @Success      201      {object}  dto.ResumeEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      401      {object}  dto.ErrorEnvelope
// @Failure      409      {object}  dto.ErrorEnvelope
// @Router       /resumes [post]
func (h *ResumeHandler) Create(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	var req dto.CreateResumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	model, err := h.service.Create(c.Request.Context(), identity.UserID, req)
	if err != nil {
		handleServiceError(c, err, "create_failed", "failed to create resume")
		return
	}

	response.Created(c, mapper.ToResumeResponse(*model))
}

// GetMyList godoc
// @Summary      Список моих резюме
// @Description  Возвращает список резюме текущего пользователя
// @Tags         resumes
// @Security     BearerAuth
// @Produce      json
// @Param        status    query     string  false  "Статус"
// @Param        page      query     string  false  "Страница"
// @Param        pageSize  query     string  false  "Размер страницы"
// @Success      200       {object}  dto.ResumeListEnvelope
// @Failure      401       {object}  dto.ErrorEnvelope
// @Router       /resumes/me [get]
func (h *ResumeHandler) GetMyList(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	filter := dto.ResumeListFilter{
		Status:   c.Query("status"),
		Page:     c.Query("page"),
		PageSize: c.Query("pageSize"),
	}

	items, meta, err := h.service.GetMyList(c.Request.Context(), identity.UserID, filter)
	if err != nil {
		handleServiceError(c, err, "list_failed", "failed to list resumes")
		return
	}

	result := make([]dto.ResumeResponse, 0, len(items))
	for _, item := range items {
		result = append(result, mapper.ToResumeResponse(item))
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  result,
		"meta":  meta,
		"error": nil,
	})
}

// GetByID godoc
// @Summary      Получить резюме
// @Description  Возвращает резюме по ID с учетом прав доступа
// @Tags         resumes
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID резюме"
// @Success      200  {object}  dto.ResumeEnvelope
// @Failure      400  {object}  dto.ErrorEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Failure      403  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /resumes/{id} [get]
func (h *ResumeHandler) GetByID(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	identity := auth.MustGetIdentity(c)

	model, err := h.service.GetByID(c.Request.Context(), identity.UserID, identity.Role, id)
	if err != nil {
		handleServiceError(c, err, "get_failed", "failed to get resume")
		return
	}

	response.OK(c, mapper.ToResumeResponse(*model))
}

// Update godoc
// @Summary      Обновить резюме
// @Description  Обновляет резюме текущего пользователя
// @Tags         resumes
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id       path      int                      true  "ID резюме"
// @Param        request  body      dto.UpdateResumeRequest  true  "Данные резюме"
// @Success      200      {object}  dto.ResumeEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      401      {object}  dto.ErrorEnvelope
// @Failure      403      {object}  dto.ErrorEnvelope
// @Failure      404      {object}  dto.ErrorEnvelope
// @Router       /resumes/{id} [put]
func (h *ResumeHandler) Update(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	identity := auth.MustGetIdentity(c)

	var req dto.UpdateResumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	model, err := h.service.Update(c.Request.Context(), identity.UserID, id, req)
	if err != nil {
		handleServiceError(c, err, "update_failed", "failed to update resume")
		return
	}

	response.OK(c, mapper.ToResumeResponse(*model))
}

// Archive godoc
// @Summary      Архивировать резюме
// @Description  Переводит резюме в архив
// @Tags         resumes
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID резюме"
// @Success      200  {object}  dto.ResumeEnvelope
// @Failure      400  {object}  dto.ErrorEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Failure      403  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /resumes/{id}/archive [post]
func (h *ResumeHandler) Archive(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	identity := auth.MustGetIdentity(c)

	model, err := h.service.Archive(c.Request.Context(), identity.UserID, id)
	if err != nil {
		handleServiceError(c, err, "archive_failed", "failed to archive resume")
		return
	}

	response.OK(c, mapper.ToResumeResponse(*model))
}
