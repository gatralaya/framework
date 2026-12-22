package whatsapp

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	// Jangan biarkan tes menyentuh WhatsApp nyata.
	// Pakai mock saat tes memerlukan pengiriman OTP WhatsApp.
	DefaultService = nil
	os.Exit(m.Run())
}
