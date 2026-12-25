package workspaces

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
)

func TestWorkspaceHandlerRoutesInvitationAndValidatesMembershipInOwnerTenant(t *testing.T) {
	root := t.TempDir()
	control, err := framework.Open(filepath.Join(root, "control.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := control.Close(); err != nil {
			t.Errorf("close control database: %v", err)
		}
	})
	controlStore := collectionstore.New(control.DB)
	for _, spec := range collectionstore.GlobalCollectionSpecs() {
		if _, err := controlStore.EnsureCollection(context.Background(), spec); err != nil {
			t.Fatal(err)
		}
	}
	for _, user := range []struct {
		id    string
		email string
	}{
		{id: "owner", email: "owner@example.test"},
		{id: "member", email: "member@example.test"},
	} {
		if _, err := controlStore.Insert(context.Background(), collectionstore.UsersCollection, collectionstore.Document{
			ID: user.id, Payload: []byte(user.email), ContentType: "text/plain",
			Metadata: map[string]any{"email": user.email, "email_norm": user.email},
		}); err != nil {
			t.Fatal(err)
		}
	}

	resolver := framework.NewTenantDatabaseResolver(
		filepath.Join(root, "control.db"),
		filepath.Join(root, "tenants"),
	)
	t.Cleanup(func() {
		if err := resolver.Close(t.Context()); err != nil {
			t.Errorf("close tenant databases: %v", err)
		}
	})
	ownerDB, err := resolver.Open("owner")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ownerDB.Release() })
	ownerRepo := NewRepository(ownerDB.DB).WithStore(ownerDB.Store).WithUserDB(control.DB)
	ownerService := NewService(ownerRepo)
	workspace, err := ownerService.CreateWorkspace("owner", "Shared")
	if err != nil {
		t.Fatal(err)
	}
	invitation, err := ownerService.InviteWorkspaceMember("owner", workspace.ID, "member@example.test")
	if err != nil {
		t.Fatal(err)
	}

	handler := NewHandler(
		NewService(NewRepository(control.DB)),
		"",
		resolver,
	).WithControlDB(control.DB)
	oldCurrentUser := framework.CurrentUser
	currentUser := "member"
	framework.CurrentUser = func(*http.Request) (string, bool) { return currentUser, true }
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })

	body, err := json.Marshal(AcceptInvitationRequest{Token: invitation.Token})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(
		http.MethodPost,
		"/@member@example.test/api/workspaces/invitations/"+invitation.ID+"/accept",
		bytes.NewReader(body),
	)
	request.SetPathValue("username", "@member@example.test")
	request.SetPathValue("id", invitation.ID)
	response := httptest.NewRecorder()
	handler.acceptInvitation(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("accept status = %d, body=%s", response.Code, response.Body)
	}

	list := func() []Workspace {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/@member@example.test/api/workspaces", nil)
		req.SetPathValue("username", "@member@example.test")
		rec := httptest.NewRecorder()
		handler.listWorkspaces(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("list workspaces status = %d, body=%s", rec.Code, rec.Body)
		}
		var result struct {
			Workspaces []Workspace `json:"workspaces"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result.Workspaces
	}
	workspaces := list()
	if len(workspaces) != 2 || workspaces[1].ID != workspace.ID || workspaces[1].Role != RoleMember {
		t.Fatalf("member workspace discovery = %+v", workspaces)
	}

	if err := ownerService.RemoveWorkspaceMember("owner", workspace.ID, "member"); err != nil {
		t.Fatal(err)
	}
	workspaces = list()
	for _, listed := range workspaces {
		if listed.ID == workspace.ID {
			t.Fatalf("stale discovery ref bypassed owner-tenant membership: %+v", workspaces)
		}
	}
}
