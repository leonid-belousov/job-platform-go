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

type VacancyHandler struct {
	service *service.VacancyService
}

func NewVacancyHandler(service *service.VacancyService) *VacancyHandler {
	return &VacancyHandler{service: service}
}

// Create godoc
// @Summary      Создать вакансию
// @Description  Создает новую вакансию от лица работодателя или рекрутера
// @Tags         vacancies
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateVacancyRequest  true  "Вакансия"
// @Success      201      {object}  map[string]interface{}
// @Failure      400      {object}  map[string]interface{}
// @Failure      403      {object}  map[string]interface{}
// @Router       /vacancies [post]
func (h *VacancyHandler) Create(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	var req dto.CreateVacancyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	model, err := h.service.Create(c.Request.Context(), identity.UserID, req)
	if err != nil {
		handleServiceError(c, err, "create_failed", "failed to create vacancy")
		return
	}

	response.Created(c, mapper.ToVacancyResponse(*model))
}

// GetByID godoc
// @Summary      Получить вакансию
// @Description  Возвращает опубликованную вакансию по ID
// @Tags         vacancies
// @Produce      json
// @Param        id   path      int  true  "ID вакансии"
// @Success      200  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Router       /vacancies/{id} [get]
func (h *VacancyHandler) GetByID(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	model, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err, "get_failed", "failed to get vacancy")
		return
	}

	response.OK(c, mapper.ToVacancyResponse(*model))
}

// GetManageByID godoc
// @Summary      Получить вакансию для управления
// @Description  Возвращает вакансию по ID с учетом прав работодателя, рекрутера или администратора
// @Tags         vacancies
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID вакансии"
// @Success      200  {object}  dto.VacancyEnvelope
// @Failure      400  {object}  dto.ErrorEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Failure      403  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /vacancies/manage/{id} [get]
func (h *VacancyHandler) GetManageByID(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	identity := auth.MustGetIdentity(c)

	model, err := h.service.GetManageByID(c.Request.Context(), identity.UserID, identity.Role, id)
	if err != nil {
		handleServiceError(c, err, "get_failed", "failed to get vacancy")
		return
	}

	response.OK(c, mapper.ToVacancyResponse(*model))
}

// Update godoc
// @Summary      Обновить вакансию
// @Description  Обновляет вакансию работодателя или рекрутера
// @Tags         vacancies
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id       path      int                       true  "ID вакансии"
// @Param        request  body      dto.UpdateVacancyRequest  true  "Данные вакансии"
// @Success      200      {object}  dto.VacancyEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      401      {object}  dto.ErrorEnvelope
// @Failure      403      {object}  dto.ErrorEnvelope
// @Failure      404      {object}  dto.ErrorEnvelope
// @Router       /vacancies/{id} [put]
func (h *VacancyHandler) Update(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	identity := auth.MustGetIdentity(c)

	var req dto.UpdateVacancyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	model, err := h.service.Update(c.Request.Context(), identity.UserID, identity.Role, id, req)
	if err != nil {
		handleServiceError(c, err, "update_failed", "failed to update vacancy")
		return
	}

	response.OK(c, mapper.ToVacancyResponse(*model))
}

// SendToModeration godoc
// @Summary      Отправить вакансию на модерацию
// @Description  Переводит вакансию в статус модерации
// @Tags         vacancies
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID вакансии"
// @Success      200  {object}  dto.VacancyEnvelope
// @Failure      400  {object}  dto.ErrorEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Failure      403  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /vacancies/{id}/moderation [post]
func (h *VacancyHandler) SendToModeration(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	identity := auth.MustGetIdentity(c)

	model, err := h.service.SendToModeration(c.Request.Context(), identity.UserID, id)
	if err != nil {
		handleServiceError(c, err, "moderation_failed", "failed to send vacancy to moderation")
		return
	}

	response.OK(c, mapper.ToVacancyResponse(*model))
}

// Publish godoc
// @Summary      Опубликовать вакансию
// @Description  Публикует вакансию
// @Tags         vacancies
// @Produce      json
// @Param        id   path      int  true  "ID вакансии"
// @Success      200  {object}  dto.VacancyEnvelope
// @Failure      400  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /vacancies/{id}/publish [post]
func (h *VacancyHandler) Publish(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	model, err := h.service.Publish(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err, "publish_failed", "failed to publish vacancy")
		return
	}

	response.OK(c, mapper.ToVacancyResponse(*model))
}

// Archive godoc
// @Summary      Архивировать вакансию
// @Description  Переводит вакансию в архив
// @Tags         vacancies
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID вакансии"
// @Success      200  {object}  dto.VacancyEnvelope
// @Failure      400  {object}  dto.ErrorEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Failure      403  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /vacancies/{id}/archive [post]
func (h *VacancyHandler) Archive(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	identity := auth.MustGetIdentity(c)

	model, err := h.service.Archive(c.Request.Context(), identity.UserID, identity.Role, id)
	if err != nil {
		handleServiceError(c, err, "archive_failed", "failed to archive vacancy")
		return
	}

	response.OK(c, mapper.ToVacancyResponse(*model))
}

// GetMyList godoc
// @Summary      Мои вакансии
// @Description  Возвращает список вакансий текущего работодателя или рекрутера
// @Tags         vacancies
// @Security     BearerAuth
// @Produce      json
// @Param        status    query     string  false  "Статус вакансии"
// @Param        page      query     string  false  "Страница"
// @Param        pageSize  query     string  false  "Размер страницы"
// @Success      200       {object}  dto.VacancyListEnvelope
// @Failure      401       {object}  dto.ErrorEnvelope
// @Failure      403       {object}  dto.ErrorEnvelope
// @Router       /vacancies/me [get]
func (h *VacancyHandler) GetMyList(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	filter := dto.VacancyOwnerListFilter{
		Status:   c.Query("status"),
		Page:     c.Query("page"),
		PageSize: c.Query("pageSize"),
	}

	items, meta, err := h.service.GetMyList(c.Request.Context(), identity.UserID, identity.Role, filter)
	if err != nil {
		handleServiceError(c, err, "list_failed", "failed to list vacancies")
		return
	}

	result := make([]dto.VacancyResponse, 0, len(items))
	for _, item := range items {
		result = append(result, mapper.ToVacancyResponse(item))
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  result,
		"meta":  meta,
		"error": nil,
	})
}

// List godoc
// @Summary      Список вакансий
// @Description  Возвращает публичный список опубликованных вакансий
// @Tags         vacancies
// @Produce      json
// @Param        q                query     string  false  "Поисковый запрос"
// @Param        city             query     string  false  "Город"
// @Param        country          query     string  false  "Страна"
// @Param        employmentType   query     string  false  "Тип занятости"
// @Param        workFormat       query     string  false  "Формат работы"
// @Param        experienceLevel  query     string  false  "Уровень опыта"
// @Param        salaryFrom       query     string  false  "Зарплата от"
// @Param        salaryTo         query     string  false  "Зарплата до"
// @Param        sortBy           query     string  false  "Поле сортировки"
// @Param        sortOrder        query     string  false  "Порядок сортировки"
// @Param        page             query     string  false  "Страница"
// @Param        pageSize         query     string  false  "Размер страницы"
// @Success      200              {object}  dto.VacancyListEnvelope
// @Failure      400              {object}  dto.ErrorEnvelope
// @Router       /vacancies [get]
func (h *VacancyHandler) List(c *gin.Context) {
	filter := dto.VacancyListFilter{
		Query:           c.Query("q"),
		City:            c.Query("city"),
		Country:         c.Query("country"),
		EmploymentType:  c.Query("employmentType"),
		WorkFormat:      c.Query("workFormat"),
		ExperienceLevel: c.Query("experienceLevel"),
		SalaryFrom:      c.Query("salaryFrom"),
		SalaryTo:        c.Query("salaryTo"),
		Page:            c.Query("page"),
		PageSize:        c.Query("pageSize"),
		SortBy:          c.Query("sortBy"),
		SortOrder:       c.Query("sortOrder"),
	}

	items, meta, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		handleServiceError(c, err, "list_failed", "failed to list vacancies")
		return
	}

	result := make([]dto.VacancyResponse, 0, len(items))
	for _, item := range items {
		result = append(result, mapper.ToVacancyResponse(item))
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  result,
		"meta":  meta,
		"error": nil,
	})
}
