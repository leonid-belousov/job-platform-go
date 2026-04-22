package handler

import (
	"job_platform_back/internal/common/response"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/mapper"
	"job_platform_back/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	userService     *service.UserService
	vacancyService  *service.VacancyService
	companyService  *service.CompanyService
	auditLogService *service.AdminAuditLogService
}

func NewAdminHandler(
	userService *service.UserService,
	vacancyService *service.VacancyService,
	companyService *service.CompanyService,
	auditLogService *service.AdminAuditLogService,
) *AdminHandler {
	return &AdminHandler{
		userService:     userService,
		vacancyService:  vacancyService,
		companyService:  companyService,
		auditLogService: auditLogService,
	}
}

// ListUsers godoc
// @Summary      Список пользователей
// @Description  Возвращает список пользователей для администратора
// @Tags         admin
// @Security     BearerAuth
// @Produce      json
// @Param        role      query     string  false  "Роль пользователя"
// @Param        status    query     string  false  "Статус пользователя"
// @Param        q         query     string  false  "Поиск"
// @Param        page      query     string  false  "Страница"
// @Param        pageSize  query     string  false  "Размер страницы"
// @Success      200       {object}  dto.UserListEnvelope
// @Failure      401       {object}  dto.ErrorEnvelope
// @Failure      403       {object}  dto.ErrorEnvelope
// @Router       /admin/users [get]
func (h *AdminHandler) ListUsers(c *gin.Context) {
	filter := dto.AdminUserListFilter{
		Role:     c.Query("role"),
		Status:   c.Query("status"),
		Query:    c.Query("q"),
		Page:     c.Query("page"),
		PageSize: c.Query("pageSize"),
	}

	items, meta, err := h.userService.AdminList(c.Request.Context(), filter)
	if err != nil {
		handleServiceError(c, err, "list_failed", "failed to list users")
		return
	}

	result := make([]dto.UserResponse, 0, len(items))
	for _, item := range items {
		result = append(result, mapper.ToUserResponse(item))
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  result,
		"meta":  meta,
		"error": nil,
	})
}

// BlockUser godoc
// @Summary      Заблокировать пользователя
// @Description  Блокирует пользователя по ID
// @Tags         admin
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID пользователя"
// @Success      200  {object}  dto.UserEnvelope
// @Failure      400  {object}  dto.ErrorEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Failure      403  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /admin/users/{id}/block [post]
func (h *AdminHandler) BlockUser(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	user, err := h.userService.AdminBlock(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err, "block_failed", "failed to block user")
		return
	}

	response.OK(c, mapper.ToUserResponse(*user))
}

// UnblockUser godoc
// @Summary      Разблокировать пользователя
// @Description  Снимает блокировку с пользователя по ID
// @Tags         admin
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID пользователя"
// @Success      200  {object}  dto.UserEnvelope
// @Failure      400  {object}  dto.ErrorEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Failure      403  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /admin/users/{id}/unblock [post]
func (h *AdminHandler) UnblockUser(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	user, err := h.userService.AdminUnblock(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err, "unblock_failed", "failed to unblock user")
		return
	}

	response.OK(c, mapper.ToUserResponse(*user))
}

// VacanciesForModeration godoc
// @Summary      Вакансии на модерации
// @Description  Возвращает список вакансий, ожидающих решения администратора
// @Tags         admin
// @Security     BearerAuth
// @Produce      json
// @Param        page      query     string  false  "Страница"
// @Param        pageSize  query     string  false  "Размер страницы"
// @Success      200       {object}  dto.VacancyListEnvelope
// @Failure      401       {object}  dto.ErrorEnvelope
// @Failure      403       {object}  dto.ErrorEnvelope
// @Router       /admin/vacancies/moderation [get]
func (h *AdminHandler) VacanciesForModeration(c *gin.Context) {
	filter := dto.AdminModerationVacancyFilter{
		Page:     c.Query("page"),
		PageSize: c.Query("pageSize"),
	}

	items, meta, err := h.vacancyService.AdminModerationList(c.Request.Context(), filter)
	if err != nil {
		handleServiceError(c, err, "list_failed", "failed to list moderation vacancies")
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

// ApproveVacancy godoc
// @Summary      Одобрить вакансию
// @Description  Подтверждает публикацию вакансии
// @Tags         admin
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID вакансии"
// @Success      200  {object}  dto.VacancyEnvelope
// @Failure      400  {object}  dto.ErrorEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Failure      403  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /admin/vacancies/{id}/approve [post]
func (h *AdminHandler) ApproveVacancy(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	model, err := h.vacancyService.AdminApprove(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err, "approve_failed", "failed to approve vacancy")
		return
	}

	response.OK(c, mapper.ToVacancyResponse(*model))
}

// RejectVacancy godoc
// @Summary      Отклонить вакансию
// @Description  Отклоняет вакансию по результатам модерации
// @Tags         admin
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id       path      int                            true  "ID вакансии"
// @Param        request  body      dto.AdminRejectVacancyRequest  true  "Причина отклонения"
// @Success      200      {object}  dto.VacancyEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      401      {object}  dto.ErrorEnvelope
// @Failure      403      {object}  dto.ErrorEnvelope
// @Failure      404      {object}  dto.ErrorEnvelope
// @Router       /admin/vacancies/{id}/reject [post]
func (h *AdminHandler) RejectVacancy(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	var req dto.AdminRejectVacancyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	model, err := h.vacancyService.AdminReject(c.Request.Context(), id, req)
	if err != nil {
		handleServiceError(c, err, "reject_failed", "failed to reject vacancy")
		return
	}

	response.OK(c, mapper.ToVacancyResponse(*model))
}

// ListCompanies godoc
// @Summary      Список компаний
// @Description  Возвращает список компаний для администратора
// @Tags         admin
// @Security     BearerAuth
// @Produce      json
// @Param        q                   query     string  false  "Поиск"
// @Param        verificationStatus  query     string  false  "Статус верификации"
// @Param        page                query     string  false  "Страница"
// @Param        pageSize            query     string  false  "Размер страницы"
// @Success      200                 {object}  dto.CompanyListEnvelope
// @Failure      401                 {object}  dto.ErrorEnvelope
// @Failure      403                 {object}  dto.ErrorEnvelope
// @Router       /admin/companies [get]
func (h *AdminHandler) ListCompanies(c *gin.Context) {
	filter := dto.CompanyListFilter{
		Query:              c.Query("q"),
		VerificationStatus: c.Query("verificationStatus"),
		Page:               c.Query("page"),
		PageSize:           c.Query("pageSize"),
	}

	items, meta, err := h.companyService.List(c.Request.Context(), filter)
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

// VerifyCompany godoc
// @Summary      Верифицировать компанию
// @Description  Подтверждает верификацию компании
// @Tags         admin
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID компании"
// @Success      200  {object}  dto.CompanyEnvelope
// @Failure      400  {object}  dto.ErrorEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Failure      403  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /admin/companies/{id}/verify [post]
func (h *AdminHandler) VerifyCompany(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	model, err := h.companyService.Verify(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err, "verify_failed", "failed to verify company")
		return
	}

	response.OK(c, mapper.ToCompanyResponse(*model))
}

// RejectCompanyVerification godoc
// @Summary      Отклонить верификацию компании
// @Description  Отклоняет запрос на верификацию компании
// @Tags         admin
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID компании"
// @Success      200  {object}  dto.CompanyEnvelope
// @Failure      400  {object}  dto.ErrorEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Failure      403  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /admin/companies/{id}/reject-verification [post]
func (h *AdminHandler) RejectCompanyVerification(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	model, err := h.companyService.RejectVerification(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err, "reject_verification_failed", "failed to reject company verification")
		return
	}

	response.OK(c, mapper.ToCompanyResponse(*model))
}

// AuditLogs godoc
// @Summary      Журнал аудита
// @Description  Возвращает список событий административного аудита
// @Tags         admin
// @Security     BearerAuth
// @Produce      json
// @Param        adminUserId  query     string  false  "ID администратора"
// @Param        entityType   query     string  false  "Тип сущности"
// @Param        entityId     query     string  false  "ID сущности"
// @Param        actionType   query     string  false  "Тип действия"
// @Param        page         query     string  false  "Страница"
// @Param        pageSize     query     string  false  "Размер страницы"
// @Success      200          {object}  dto.AdminAuditLogListEnvelope
// @Failure      401          {object}  dto.ErrorEnvelope
// @Failure      403          {object}  dto.ErrorEnvelope
// @Router       /admin/audit-logs [get]
func (h *AdminHandler) AuditLogs(c *gin.Context) {
	filter := dto.AdminAuditLogFilter{
		AdminUserID: c.Query("adminUserId"),
		EntityType:  c.Query("entityType"),
		EntityID:    c.Query("entityId"),
		ActionType:  c.Query("actionType"),
		Page:        c.Query("page"),
		PageSize:    c.Query("pageSize"),
	}

	items, meta, err := h.auditLogService.List(c.Request.Context(), filter)
	if err != nil {
		handleServiceError(c, err, "list_failed", "failed to list audit logs")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  items,
		"meta":  meta,
		"error": nil,
	})
}
