package workspaces

import (
	"encoding/base64"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i + 1)
	}
	_ = os.Setenv("GATRA_USER_DB_MASTER_KEY", base64.StdEncoding.EncodeToString(key))
	os.Exit(m.Run())
}
