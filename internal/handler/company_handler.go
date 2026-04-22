package handler

import (
	"job_platform_back/internal/common/response"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/mapper"
	"job_platform_back/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CompanyHandler struct {
	service *service.CompanyService
}

func NewCompanyHandler(service *service.CompanyService) *CompanyHandler {
	return &CompanyHandler{service: service}
}

// Create godoc
// @Summary      Создать компанию
// @Description  Создает карточку компании
// @Tags         companies
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateCompanyRequest  true  "Данные компании"
// @Success      201      {object}  dto.CompanyEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      409      {object}  dto.ErrorEnvelope
// @Router       /companies [post]
func (h *CompanyHandler) Create(c *gin.Context) {
	var req dto.CreateCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	model, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		handleServiceError(c, err, "create_failed", "failed to create company")
		return
	}

	response.Created(c, mapper.ToCompanyResponse(*model))
}

// GetByID godoc
// @Summary      Получить компанию по ID
// @Description  Возвращает карточку компании по идентификатору
// @Tags         companies
// @Produce      json
// @Param        id   path      int  true  "ID компании"
// @Success      200  {object}  dto.CompanyEnvelope
// @Failure      400  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /companies/{id} [get]
func (h *CompanyHandler) GetByID(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	model, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err, "get_failed", "failed to get company")
		return
	}

	response.OK(c, mapper.ToCompanyResponse(*model))
}

// GetBySlug godoc
// @Summary      Получить компанию по slug
// @Description  Возвращает карточку компании по slug
// @Tags         companies
// @Produce      json
// @Param        slug  path      string  true  "Slug компании"
// @Success      200   {object}  dto.CompanyEnvelope
// @Failure      404   {object}  dto.ErrorEnvelope
// @Router       /companies/slug/{slug} [get]
func (h *CompanyHandler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")

	model, err := h.service.GetBySlug(c.Request.Context(), slug)
	if err != nil {
		handleServiceError(c, err, "get_failed", "failed to get company")
		return
	}

	response.OK(c, mapper.ToCompanyResponse(*model))
}

// Update godoc
// @Summary      Обновить компанию
// @Description  Обновляет данные компании
// @Tags         companies
// @Accept       json
// @Produce      json
// @Param        id       path      int                       true  "ID компании"
// @Param        request  body      dto.UpdateCompanyRequest  true  "Данные компании"
// @Success      200      {object}  dto.CompanyEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      404      {object}  dto.ErrorEnvelope
// @Router       /companies/{id} [put]
func (h *CompanyHandler) Update(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	var req dto.UpdateCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	model, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		handleServiceError(c, err, "update_failed", "failed to update company")
		return
	}

	response.OK(c, mapper.ToCompanyResponse(*model))
}

// List godoc
// @Summary      Список компаний
// @Description  Возвращает список компаний с фильтрацией и пагинацией
// @Tags         companies
// @Produce      json
// @Param        q                   query     string  false  "Поиск"
// @Param        city                query     string  false  "Город"
// @Param        verificationStatus  query     string  false  "Статус верификации"
// @Param        page                query     string  false  "Страница"
// @Param        pageSize            query     string  false  "Размер страницы"
// @Success      200                 {object}  dto.CompanyListEnvelope
// @Failure      400                 {object}  dto.ErrorEnvelope
// @Router       /companies [get]
func (h *CompanyHandler) List(c *gin.Context) {
	filter := dto.CompanyListFilter{
		Query:              c.Query("q"),
		City:               c.Query("city"),
		VerificationStatus: c.Query("verificationStatus"),
		Page:               c.Query("page"),
		PageSize:           c.Query("pageSize"),
	}

	items, meta, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		handleServiceError(c, err, "list_failed", "failed to list companies")
		return
	}

	result := make([]dto.CompanyResponse, 0, len(items))
	for _, item := range items {
		result = append(result, mapper.ToCompanyResponse(item))
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  result,
		"meta":  meta,
		"error": nil,
	})
}
