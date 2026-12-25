package auth

import (
	"encoding/base64"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	sendOTPEmail = func(string, string, string) error {
		panic("OTP email sender invoked without a test mock")
	}
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i + 1)
	}
	_ = os.Setenv("GATRA_USER_DB_MASTER_KEY", base64.StdEncoding.EncodeToString(key))
	os.Exit(m.Run())
}
