package messages

import "github.com/gatralaya/framework/internal/framework/core"

func routes(h *Handler) []framework.Route {
	return []framework.Route{
		{Method: "GET", Path: "/messages", Handler: h.messagesPage, Access: framework.AccessPublic},
		{Method: "GET", Path: "/api/messages/sent", Handler: h.listSent, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/messages/users", Handler: h.searchUsers, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/messages/received", Handler: h.listReceived, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/messages/search", Handler: h.searchMessages, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/messages/unread-count", Handler: h.unreadCount, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/messages", Handler: h.send, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/messages/{id}/read", Handler: h.markRead, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/messages/{id}/retry", Handler: h.retry, Access: framework.AccessPrivate},
	}
}
