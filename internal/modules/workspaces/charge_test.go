package workspaces

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
)

type recordingCharger struct {
	err         error
	calls       int
	userID      string
	workspaceID string
}

func (c *recordingCharger) ChargeWorkspace(_ context.Context, userID, workspaceID string) error {
	c.calls++
	c.userID = userID
	c.workspaceID = workspaceID
	return c.err
}

func TestWorkspaceEndpointChargesBeforeBusinessHandler(t *testing.T) {
	previousUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "user-1", true }
	t.Cleanup(func() { framework.CurrentUser = previousUser })

	charger := &recordingCharger{err: framework.ErrInsufficientCredits}
	framework.SetWorkspaceCharger(charger)
	t.Cleanup(func() { framework.SetWorkspaceCharger(nil) })

	handler := NewHandler(nil, "")
	request := httptest.NewRequest(http.MethodGet, "/api/workspaces/WS-1", nil)
	request.SetPathValue("id", "WS-1")
	recorder := httptest.NewRecorder()
	handler.getWorkspace(recorder, request)

	if recorder.Code != http.StatusPaymentRequired {
		t.Fatalf("status = %d body=%s, want 402", recorder.Code, recorder.Body)
	}
	if charger.calls != 1 || charger.userID != "user-1" || charger.workspaceID != "WS-1" {
		t.Fatalf("charger call = %+v", charger)
	}
}
