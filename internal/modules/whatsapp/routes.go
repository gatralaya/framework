package whatsapp

import "github.com/gatralaya/framework/internal/framework/core"

func Routes(h *Handler) []framework.Route {
	return []framework.Route{
		{Method: "GET", Path: "/api/whatsapp/status", Handler: h.status, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/whatsapp/status/stream", Handler: h.statusStream, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/whatsapp/qr", Handler: h.qr, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/whatsapp/otp/send", Handler: h.sendOTP, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/whatsapp/otp/verify", Handler: h.verifyOTP, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/whatsapp/logout", Handler: h.logout, Access: framework.AccessPrivate},
	}
}
