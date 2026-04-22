package handler

import (
	"job_platform_back/internal/auth"
	"job_platform_back/internal/common/response"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/mapper"
	"job_platform_back/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CandidateProfileHandler struct {
	service *service.CandidateProfileService
}

func NewCandidateProfileHandler(service *service.CandidateProfileService) *CandidateProfileHandler {
	return &CandidateProfileHandler{service: service}
}

// Create godoc
// @Summary      Создать профиль кандидата
// @Description  Создает профиль кандидата для текущего пользователя
// @Tags         candidate-profiles
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateCandidateProfileRequest  true  "Данные профиля кандидата"
// @Success      201      {object}  dto.CandidateProfileEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      401      {object}  dto.ErrorEnvelope
// @Failure      409      {object}  dto.ErrorEnvelope
// @Router       /candidate-profiles/me [post]
func (h *CandidateProfileHandler) Create(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	var req dto.CreateCandidateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	model, err := h.service.Create(c.Request.Context(), identity.UserID, req)
	if err != nil {
		handleServiceError(c, err, "create_failed", "failed to create candidate profile")
		return
	}

	response.Created(c, mapper.ToCandidateProfileResponse(*model))
}

// GetMe godoc
// @Summary      Получить свой профиль кандидата
// @Description  Возвращает профиль кандидата текущего пользователя
// @Tags         candidate-profiles
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  dto.CandidateProfileEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /candidate-profiles/me [get]
func (h *CandidateProfileHandler) GetMe(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	model, err := h.service.GetMe(c.Request.Context(), identity.UserID)
	if err != nil {
		handleServiceError(c, err, "get_failed", "failed to get candidate profile")
		return
	}

	response.OK(c, mapper.ToCandidateProfileResponse(*model))
}

// UpdateMe godoc
// @Summary      Обновить свой профиль кандидата
// @Description  Обновляет профиль кандидата текущего пользователя
// @Tags         candidate-profiles
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.UpdateCandidateProfileRequest  true  "Данные профиля кандидата"
// @Success      200      {object}  dto.CandidateProfileEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      401      {object}  dto.ErrorEnvelope
// @Failure      404      {object}  dto.ErrorEnvelope
// @Router       /candidate-profiles/me [put]
func (h *CandidateProfileHandler) UpdateMe(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	var req dto.UpdateCandidateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	model, err := h.service.UpdateMe(c.Request.Context(), identity.UserID, req)
	if err != nil {
		handleServiceError(c, err, "update_failed", "failed to update candidate profile")
		return
	}

	response.OK(c, mapper.ToCandidateProfileResponse(*model))
}

// GetByUserID godoc
// @Summary      Получить профиль кандидата по user ID
// @Description  Возвращает профиль кандидата по ID пользователя
// @Tags         candidate-profiles
// @Produce      json
// @Param        userId  path      int  true  "ID пользователя"
// @Success      200     {object}  dto.CandidateProfileEnvelope
// @Failure      400     {object}  dto.ErrorEnvelope
// @Failure      404     {object}  dto.ErrorEnvelope
// @Router       /candidate-profiles/user/{userId} [get]
func (h *CandidateProfileHandler) GetByUserID(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("userId"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid_id", "invalid userId", nil)
		return
	}

	model, err := h.service.GetByUserID(c.Request.Context(), userID)
	if err != nil {
		handleServiceError(c, err, "get_failed", "failed to get candidate profile")
		return
	}

	response.OK(c, mapper.ToCandidateProfileResponse(*model))
}

// Search godoc
// @Summary      Поиск кандидатов
// @Description  Возвращает список профилей кандидатов с фильтрацией и пагинацией
// @Tags         candidate-profiles
// @Produce      json
// @Param        q                query     string  false  "Поисковый запрос"
// @Param        city             query     string  false  "Город"
// @Param        desiredPosition  query     string  false  "Желаемая должность"
// @Param        experienceFrom   query     string  false  "Опыт от"
// @Param        salaryFrom       query     string  false  "Зарплата от"
// @Param        salaryTo         query     string  false  "Зарплата до"
// @Param        page             query     string  false  "Страница"
// @Param        pageSize         query     string  false  "Размер страницы"
// @Success      200              {object}  dto.CandidateProfileListEnvelope
// @Failure      400              {object}  dto.ErrorEnvelope
// @Router       /candidate-profiles/search [get]
func (h *CandidateProfileHandler) Search(c *gin.Context) {
	filter := dto.CandidateProfileSearchFilter{
		Query:           c.Query("q"),
		City:            c.Query("city"),
		DesiredPosition: c.Query("desiredPosition"),
		ExperienceFrom:  c.Query("experienceFrom"),
		SalaryFrom:      c.Query("salaryFrom"),
		SalaryTo:        c.Query("salaryTo"),
		Page:            c.Query("page"),
		PageSize:        c.Query("pageSize"),
	}

	items, meta, err := h.service.Search(c.Request.Context(), filter)
	if err != nil {
		handleServiceError(c, err, "search_failed", "failed to search candidate profiles")
		return
	}

	result := make([]dto.CandidateProfileResponse, 0, len(items))
	for _, item := range items {
		result = append(result, mapper.ToCandidateProfileResponse(item))
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  result,
		"meta":  meta,
		"error": nil,
	})
}
