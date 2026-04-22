package handler

import (
	"job_platform_back/internal/auth"
	"job_platform_back/internal/common/response"
	"job_platform_back/internal/mapper"
	"job_platform_back/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type NotificationHandler struct {
	service *service.NotificationService
}

func NewNotificationHandler(service *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{service: service}
}

// GetMyList godoc
// @Summary      Список моих уведомлений
// @Description  Возвращает список уведомлений текущего пользователя
// @Tags         notifications
// @Security     BearerAuth
// @Produce      json
// @Param        isRead    query     string  false  "Фильтр по прочитанности"
// @Param        page      query     string  false  "Страница"
// @Param        pageSize  query     string  false  "Размер страницы"
// @Success      200       {object}  dto.NotificationListEnvelope
// @Failure      401       {object}  dto.ErrorEnvelope
// @Router       /notifications/me [get]
func (h *NotificationHandler) GetMyList(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	filter := service.NotificationListFilter{
		IsRead:   c.Query("isRead"),
		Page:     c.Query("page"),
		PageSize: c.Query("pageSize"),
	}

	items, meta, err := h.service.GetMyList(c.Request.Context(), identity.UserID, filter)
	if err != nil {
		handleServiceError(c, err, "list_failed", "failed to list notifications")
		return
	}

	result := make([]interface{}, 0, len(items))
	for _, item := range items {
		result = append(result, mapper.ToNotificationResponse(item))
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  result,
		"meta":  meta,
		"error": nil,
	})
}

// GetByID godoc
// @Summary      Получить уведомление
// @Description  Возвращает уведомление по ID с учетом прав доступа
// @Tags         notifications
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID уведомления"
// @Success      200  {object}  dto.NotificationEnvelope
// @Failure      400  {object}  dto.ErrorEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Failure      403  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /notifications/{id} [get]
func (h *NotificationHandler) GetByID(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	identity := auth.MustGetIdentity(c)

	model, err := h.service.GetByID(c.Request.Context(), identity.UserID, identity.Role, id)
	if err != nil {
		handleServiceError(c, err, "get_failed", "failed to get notification")
		return
	}

	response.OK(c, mapper.ToNotificationResponse(*model))
}

// MarkRead godoc
// @Summary      Пометить уведомление как прочитанное
// @Description  Помечает выбранное уведомление как прочитанное
// @Tags         notifications
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ID уведомления"
// @Success      200  {object}  dto.NotificationEnvelope
// @Failure      400  {object}  dto.ErrorEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Failure      404  {object}  dto.ErrorEnvelope
// @Router       /notifications/{id}/read [post]
func (h *NotificationHandler) MarkRead(c *gin.Context) {
	id, ok := ParseIDParam(c, "id")
	if !ok {
		return
	}

	identity := auth.MustGetIdentity(c)

	model, err := h.service.MarkRead(c.Request.Context(), identity.UserID, id)
	if err != nil {
		handleServiceError(c, err, "mark_read_failed", "failed to mark notification as read")
		return
	}

	response.OK(c, mapper.ToNotificationResponse(*model))
}

// MarkAllRead godoc
// @Summary      Пометить все уведомления как прочитанные
// @Description  Помечает все уведомления текущего пользователя как прочитанные
// @Tags         notifications
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  dto.CounterEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Router       /notifications/read-all [post]
func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	updatedCount, err := h.service.MarkAllRead(c.Request.Context(), identity.UserID)
	if err != nil {
		handleServiceError(c, err, "mark_all_read_failed", "failed to mark all notifications as read")
		return
	}

	response.OK(c, gin.H{
		"updatedCount": updatedCount,
	})
}
