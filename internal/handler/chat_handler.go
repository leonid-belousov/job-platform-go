package handler

import (
	"job_platform_back/internal/auth"
	"job_platform_back/internal/common/response"
	"job_platform_back/internal/domain/dto"
	"job_platform_back/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ChatHandler struct {
	service *service.ChatService
}

func NewChatHandler(service *service.ChatService) *ChatHandler {
	return &ChatHandler{service: service}
}

// Create godoc
// @Summary      Создать чат
// @Description  Создает чат по отклику application_id или возвращает существующий
// @Tags         chat
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateChatRequest  true  "Данные для создания чата"
// @Success      201      {object}  dto.ChatEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      401      {object}  dto.ErrorEnvelope
// @Failure      403      {object}  dto.ErrorEnvelope
// @Router       /chat [post]
func (h *ChatHandler) Create(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	var req dto.CreateChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	chat, err := h.service.CreateChat(c.Request.Context(), identity.UserID, req)
	if err != nil {
		handleServiceError(c, err, "create_chat_failed", "failed to create chat")
		return
	}

	response.Created(c, chat)
}

// GetMyList godoc
// @Summary      Список чатов пользователя
// @Description  Возвращает список чатов текущего авторизованного пользователя
// @Tags         chat
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  dto.ChatListEnvelope
// @Failure      401  {object}  dto.ErrorEnvelope
// @Router       /chat/my [get]
func (h *ChatHandler) GetMyList(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	items, err := h.service.GetUserChats(c.Request.Context(), identity.UserID)
	if err != nil {
		handleServiceError(c, err, "get_chats_failed", "failed to get chat")
		return
	}

	response.OK(c, items)
}

// GetMessages godoc
// @Summary      Сообщения чата
// @Description  Возвращает историю сообщений чата
// @Tags         chat
// @Security     BearerAuth
// @Produce      json
// @Param        id      path      int  true  "ID чата"
// @Param        limit   query     int  false "Лимит"
// @Param        offset  query     int  false "Смещение"
// @Success      200     {object}  dto.ChatMessagesEnvelope
// @Failure      400     {object}  dto.ErrorEnvelope
// @Failure      401     {object}  dto.ErrorEnvelope
// @Failure      403     {object}  dto.ErrorEnvelope
// @Failure      404     {object}  dto.ErrorEnvelope
// @Router       /chat/{id}/messages [get]
func (h *ChatHandler) GetMessages(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	chatID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid chat id", err.Error())
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	items, err := h.service.GetMessages(c.Request.Context(), identity.UserID, chatID, limit, offset)
	if err != nil {
		handleServiceError(c, err, "get_messages_failed", "failed to get chat messages")
		return
	}

	response.OK(c, items)
}

// MarkRead godoc
// @Summary      Отметить чат как прочитанный
// @Description  Обновляет last_read_message_id для текущего пользователя
// @Tags         chat
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id       path      int                      true  "ID чата"
// @Param        request  body      dto.MarkChatReadRequest true  "Данные прочтения"
// @Success      200      {object}  dto.MessageEnvelope
// @Failure      400      {object}  dto.ErrorEnvelope
// @Failure      401      {object}  dto.ErrorEnvelope
// @Failure      403      {object}  dto.ErrorEnvelope
// @Router       /chat/{id}/read [patch]
func (h *ChatHandler) MarkRead(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	chatID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid chat id", err.Error())
		return
	}

	var req dto.MarkChatReadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "validation_error", "invalid request body", err.Error())
		return
	}

	if err := h.service.MarkRead(c.Request.Context(), identity.UserID, chatID, req.LastReadMessageID); err != nil {
		handleServiceError(c, err, "mark_read_failed", "failed to mark chat as read")
		return
	}

	response.OK(c, gin.H{"success": true})
}
