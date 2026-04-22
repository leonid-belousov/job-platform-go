package handler

import (
	"job_platform_back/internal/common/response"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/mapper"
	"job_platform_back/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ContentPageHandler struct {
	service *service.ContentPageService
}

func NewContentPageHandler(service *service.ContentPageService) *ContentPageHandler {
	return &ContentPageHandler{service: service}
}

// Create godoc
// @Summary      Создать контентную страницу
// @Description  Создает новую контентную страницу
// @Tags         content-pages
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateContentPageRequest  true  "Данные страницы"
// @Success      201      {object}  dto.ContentPageEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      409      {object}  dto.ErrorEnvelope
// @Router       /content-pages [post]
func (h *ContentPageHandler) Create(c *gin.Context) {
	var req dto.CreateContentPageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	model, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		handleServiceError(c, err, "create_failed", "failed to create content page")
		return
	}

	response.Created(c, mapper.ToContentPageResponse(*model))
}

// GetBySlug godoc
// @Summary      Получить контентную страницу
// @Description  Возвращает опубликованную страницу по slug и языку
// @Tags         content-pages
// @Produce      json
// @Param        slug  path      string  true   "Slug страницы"
// @Param        lang  query     string  false  "Язык"
// @Success      200   {object}  dto.ContentPageEnvelope
// @Failure      404   {object}  dto.ErrorEnvelope
// @Router       /content-pages/{slug} [get]
func (h *ContentPageHandler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")
	lang := c.Query("lang")

	model, err := h.service.GetBySlug(c.Request.Context(), slug, lang)
	if err != nil {
		handleServiceError(c, err, "get_failed", "failed to get content page")
		return
	}

	response.OK(c, mapper.ToContentPageResponse(*model))
}

// GetByID godoc
// @Summary      Получить контентную страницу по ID
// @Description  Возвращает страницу по идентификатору
// @Tags         content-pages
// @Produce      json
// @Param        id   path      int  true  "ID страницы"
// @Success      200  {object}  dto.ContentPageEnvelope
// @Failure      400  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /content-pages/id/{id} [get]
func (h *ContentPageHandler) GetByID(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	model, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err, "get_failed", "failed to get content page")
		return
	}

	response.OK(c, mapper.ToContentPageResponse(*model))
}

// Update godoc
// @Summary      Обновить контентную страницу
// @Description  Обновляет данные контентной страницы
// @Tags         content-pages
// @Accept       json
// @Produce      json
// @Param        id       path      int                           true  "ID страницы"
// @Param        request  body      dto.UpdateContentPageRequest  true  "Данные страницы"
// @Success      200      {object}  dto.ContentPageEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      404      {object}  dto.ErrorEnvelope
// @Router       /content-pages/{id} [put]
func (h *ContentPageHandler) Update(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	var req dto.UpdateContentPageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	model, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		handleServiceError(c, err, "update_failed", "failed to update content page")
		return
	}

	response.OK(c, mapper.ToContentPageResponse(*model))
}

// Publish godoc
// @Summary      Опубликовать контентную страницу
// @Description  Публикует страницу
// @Tags         content-pages
// @Produce      json
// @Param        id   path      int  true  "ID страницы"
// @Success      200  {object}  dto.ContentPageEnvelope
// @Failure      400  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /content-pages/{id}/publish [post]
func (h *ContentPageHandler) Publish(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	model, err := h.service.Publish(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err, "publish_failed", "failed to publish content page")
		return
	}

	response.OK(c, mapper.ToContentPageResponse(*model))
}

// List godoc
// @Summary      Список контентных страниц
// @Description  Возвращает список контентных страниц с фильтрацией
// @Tags         content-pages
// @Produce      json
// @Param        status    query     string  false  "Статус страницы"
// @Param        lang      query     string  false  "Язык"
// @Param        page      query     string  false  "Страница"
// @Param        pageSize  query     string  false  "Размер страницы"
// @Success      200       {object}  dto.ContentPageListEnvelope
// @Failure      400       {object}  dto.ErrorEnvelope
// @Router       /content-pages [get]
func (h *ContentPageHandler) List(c *gin.Context) {
	filter := dto.ContentPageListFilter{
		Status:   c.Query("status"),
		Lang:     c.Query("lang"),
		Page:     c.Query("page"),
		PageSize: c.Query("pageSize"),
	}

	items, meta, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		handleServiceError(c, err, "list_failed", "failed to list content pages")
		return
	}

	result := make([]dto.ContentPageResponse, 0, len(items))
	for _, item := range items {
		result = append(result, mapper.ToContentPageResponse(item))
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  result,
		"meta":  meta,
		"error": nil,
	})
}
