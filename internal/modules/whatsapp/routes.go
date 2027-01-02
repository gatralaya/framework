package whatsapp

import "github.com/gatralaya/framework/internal/framework/core"

func Routes(h *Handler) []framework.Route {
	return []framework.Route{
		{Method: "GET", Path: "/api/whatsapp/status", Handler: h.status, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/whatsapp/status/stream", Handler: h.statusStream, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/whatsapp/qr", Handler: h.qr, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/whatsapp/otp/send", Handler: h.sendOTP, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/whatsapp/send", Handler: h.send, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/whatsapp/token", Handler: h.token, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/whatsapp/greeting", Handler: h.getGreeting, Access: framework.AccessPrivate},
		{Method: "PUT", Path: "/api/whatsapp/greeting", Handler: h.setGreeting, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/whatsapp/otp/verify", Handler: h.verifyOTP, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/whatsapp/logout", Handler: h.logout, Access: framework.AccessPrivate},

		{Method: "GET", Path: "/api/whatsapp/devices", Handler: h.listDevices, Access: framework.AccessPrivate},
		{Method: "POST", Path: "/api/whatsapp/devices", Handler: h.createDevice, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/whatsapp/devices/{id}/status", Handler: h.deviceStatus, Access: framework.AccessPrivate},
		{Method: "GET", Path: "/api/whatsapp/devices/{id}/qr", Handler: h.deviceQR, Access: framework.AccessPrivate},
		{Method: "DELETE", Path: "/api/whatsapp/devices/{id}", Handler: h.deleteDevice, Access: framework.AccessPrivate},
	}
}
