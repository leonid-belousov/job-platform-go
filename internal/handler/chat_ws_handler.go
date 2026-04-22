package handler

import (
	"encoding/json"
	"job_platform_back/internal/domain/dto"
	"net/http"
	"time"

	"job_platform_back/internal/auth"
	chatrt "job_platform_back/internal/chat"
	"job_platform_back/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type ChatWSHandler struct {
	service *service.ChatService
	hub     *chatrt.Hub
}

func NewChatWSHandler(service *service.ChatService, hub *chatrt.Hub) *ChatWSHandler {
	return &ChatWSHandler{
		service: service,
		hub:     hub,
	}
}

var chatUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 8192
)

// Handle godoc
// @Summary      WebSocket чат
// @Description  WebSocket endpoint для realtime-сообщений чата
// @Tags         chats
// @Security     BearerAuth
// @Produce      json
// @Router       /ws/chat [get]
func (h *ChatWSHandler) Handle(c *gin.Context) {
	identity := auth.MustGetIdentity(c)

	conn, err := chatUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	client := &chatrt.Client{
		UserID: identity.UserID,
		Conn:   conn,
		Send:   make(chan []byte, 256),
	}

	h.hub.Register(client)

	go h.writePump(client)
	h.readPump(c, client)
}

func (h *ChatWSHandler) readPump(c *gin.Context, client *chatrt.Client) {
	defer func() {
		h.hub.Unregister(client)
		_ = client.Conn.Close()
	}()

	client.Conn.SetReadLimit(maxMessageSize)
	_ = client.Conn.SetReadDeadline(time.Now().Add(pongWait))
	client.Conn.SetPongHandler(func(string) error {
		return client.Conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, rawMessage, err := client.Conn.ReadMessage()
		if err != nil {
			break
		}

		var event chatrt.IncomingEvent
		if err := json.Unmarshal(rawMessage, &event); err != nil {
			h.sendErrorToClient(client, "invalid_event", "invalid websocket event")
			continue
		}

		switch event.Type {
		case "message.send":
			h.handleMessageSend(c, client, event.Data)
		case "chat.read":
			h.handleChatRead(c, client, event.Data)
		case "typing.start":
			h.handleTyping(c, client, event.Data, "start")
		case "typing.stop":
			h.handleTyping(c, client, event.Data, "stop")
		default:
			h.sendErrorToClient(client, "unsupported_event", "unsupported event type")
		}
	}
}

func (h *ChatWSHandler) writePump(client *chatrt.Client) {
	ticker := time.NewTicker(pingPeriod)

	defer func() {
		ticker.Stop()
		_ = client.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			_ = client.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := client.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			_ = client.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (h *ChatWSHandler) handleMessageSend(c *gin.Context, client *chatrt.Client, raw json.RawMessage) {
	var payload chatrt.SendMessagePayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		h.sendErrorToClient(client, "validation_error", "invalid message.send payload")
		return
	}

	message, err := h.service.SendMessage(c.Request.Context(), client.UserID, dto.SendChatMessageRequest{
		ChatID:      payload.ChatID,
		MessageText: payload.MessageText,
	})
	if err != nil {
		h.sendErrorToClient(client, "send_message_failed", err.Error())
		return
	}

	participants, err := h.service.GetParticipants(c.Request.Context(), client.UserID, payload.ChatID)
	if err != nil {
		h.sendErrorToClient(client, "participants_failed", err.Error())
		return
	}

	for _, participant := range participants {
		h.hub.SendToUser(participant.UserID, chatrt.OutgoingEvent{
			Type: "message.new",
			Data: message,
		})
	}
}

func (h *ChatWSHandler) handleChatRead(c *gin.Context, client *chatrt.Client, raw json.RawMessage) {
	var payload chatrt.ReadPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		h.sendErrorToClient(client, "validation_error", "invalid chat.read payload")
		return
	}

	if err := h.service.MarkRead(c.Request.Context(), client.UserID, payload.ChatID, payload.LastReadMessageID); err != nil {
		h.sendErrorToClient(client, "mark_read_failed", err.Error())
		return
	}

	participants, err := h.service.GetParticipants(c.Request.Context(), client.UserID, payload.ChatID)
	if err != nil {
		h.sendErrorToClient(client, "participants_failed", err.Error())
		return
	}

	event := chatrt.OutgoingEvent{
		Type: "chat.read.updated",
		Data: chatrt.ReadBroadcast{
			ChatID:            payload.ChatID,
			UserID:            client.UserID,
			LastReadMessageID: payload.LastReadMessageID,
		},
	}

	for _, participant := range participants {
		h.hub.SendToUser(participant.UserID, event)
	}
}

func (h *ChatWSHandler) handleTyping(c *gin.Context, client *chatrt.Client, raw json.RawMessage, status string) {
	var payload chatrt.TypingPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		h.sendErrorToClient(client, "validation_error", "invalid typing payload")
		return
	}

	if err := h.service.CheckAccess(c.Request.Context(), client.UserID, payload.ChatID); err != nil {
		h.sendErrorToClient(client, "typing_failed", err.Error())
		return
	}

	participants, err := h.service.GetParticipants(c.Request.Context(), client.UserID, payload.ChatID)
	if err != nil {
		h.sendErrorToClient(client, "participants_failed", err.Error())
		return
	}

	event := chatrt.OutgoingEvent{
		Type: "typing.updated",
		Data: chatrt.TypingBroadcast{
			ChatID: payload.ChatID,
			UserID: client.UserID,
			Status: status,
		},
	}

	for _, participant := range participants {
		if participant.UserID == client.UserID {
			continue
		}
		h.hub.SendToUser(participant.UserID, event)
	}
}

func (h *ChatWSHandler) sendErrorToClient(client *chatrt.Client, code, message string) {
	h.hub.SendToUser(client.UserID, chatrt.OutgoingEvent{
		Type: "error",
		Data: gin.H{
			"code":    code,
			"message": message,
		},
	})
}
