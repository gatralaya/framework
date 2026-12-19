package auth

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	sendOTPEmail = func(string, string, string) error {
		panic("OTP email sender invoked without a test mock")
	}
	os.Exit(m.Run())
}
