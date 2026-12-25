package workspaces

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/mailer"
	_ "modernc.org/sqlite"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	dir := t.TempDir()
	db, err := sql.Open("sqlite", filepath.Join(dir, "app.db"))
	if err != nil {
		t.Fatalf("buka db: %v", err)
	}
	store := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	if _, err := store.EnsureCollection(context.Background(), collectionstore.GlobalCollectionSpecs()[0]); err != nil {
		t.Fatalf("buat koleksi users: %v", err)
	}
	if err := NewRepository(db).EnsureCollections(); err != nil {
		t.Fatalf("migrasi: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func testServiceWithUsers(t *testing.T, users ...UserRef) (*sql.DB, *Service) {
	t.Helper()
	db := testDB(t)
	if len(users) == 0 {
		return db, NewService(NewRepository(db))
	}
	store := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	for _, user := range users {
		if _, err := store.Insert(context.Background(), collectionstore.UsersCollection, collectionstore.Document{
			ID: user.ID, Payload: []byte(user.Email), ContentType: "text/plain",
			Metadata: map[string]any{"email": user.Email, "email_norm": strings.ToLower(strings.TrimSpace(user.Email))},
		}); err != nil {
			t.Fatalf("isi users: %v", err)
		}
	}
	return db, NewService(NewRepository(db))
}

func joinWorkspace(t *testing.T, service *Service, ownerID, workspaceID, email, userID string) *Workspace {
	t.Helper()
	invitation, err := service.InviteWorkspaceMember(ownerID, workspaceID, email)
	if err != nil {
		t.Fatalf("undang anggota: %v", err)
	}
	workspace, err := service.AcceptWorkspaceInvitation(userID, invitation.ID, invitation.Token)
	if err != nil {
		t.Fatalf("terima undangan: %v", err)
	}
	return workspace
}

func TestWorkspaceLifecycleMembershipAndRoles(t *testing.T) {
	_, service := testServiceWithUsers(t,
		UserRef{ID: "owner", Email: "owner@example.com"},
		UserRef{ID: "member", Email: "member@example.com"},
		UserRef{ID: "outsider", Email: "outsider@example.com"},
	)

	personal, err := service.PersonalWorkspace("owner")
	if err != nil {
		t.Fatalf("personal workspace: %v", err)
	}
	if personal.Type != WorkspaceTypePersonal || personal.Role != RoleOwner {
		t.Fatalf("personal workspace salah: %+v", personal)
	}
	again, err := service.PersonalWorkspace("owner")
	if err != nil || again.ID != personal.ID {
		t.Fatalf("personal workspace tidak idempoten: %+v err=%v", again, err)
	}

	shared, err := service.CreateWorkspace("owner", "  Tim Produk  ")
	if err != nil {
		t.Fatalf("buat workspace: %v", err)
	}
	if shared.Name != "Tim Produk" || shared.Type != WorkspaceTypeShared || shared.Role != RoleOwner {
		t.Fatalf("workspace bersama salah: %+v", shared)
	}
	sharedMembers, err := service.ListWorkspaceMembers("owner", shared.ID)
	if err != nil {
		t.Fatalf("list member workspace baru: %v", err)
	}
	if len(sharedMembers) != 1 || sharedMembers[0].ID != "owner" || sharedMembers[0].Role != RoleOwner {
		t.Fatalf("member default workspace baru = %+v; want owner saja", sharedMembers)
	}
	if _, err := service.CreateWorkspace("owner", "   "); !errors.Is(err, ErrEmptyWorkspaceName) {
		t.Fatalf("nama kosong = %v; want ErrEmptyWorkspaceName", err)
	}
	if _, err := service.CreateWorkspace("owner", strings.Repeat("a", 81)); !errors.Is(err, ErrWorkspaceNameTooLong) {
		t.Fatalf("nama terlalu panjang = %v; want ErrWorkspaceNameTooLong", err)
	}

	list, err := service.ListWorkspaces("owner")
	if err != nil || len(list) != 2 {
		t.Fatalf("daftar workspace = %+v err=%v", list, err)
	}
	if list[0].Type != WorkspaceTypePersonal {
		t.Fatalf("workspace personal harus pertama: %+v", list)
	}

	if _, err := service.GetWorkspace("outsider", shared.ID); !errors.Is(err, ErrWorkspaceNotFound) {
		t.Fatalf("bukan anggota baca workspace = %v; want ErrWorkspaceNotFound", err)
	}
	if _, err := service.ListWorkspaceMembers("outsider", shared.ID); !errors.Is(err, ErrWorkspaceNotFound) {
		t.Fatalf("bukan anggota list member = %v; want ErrWorkspaceNotFound", err)
	}
	if _, err := service.ListWorkspaceInvitations("outsider", shared.ID); !errors.Is(err, ErrWorkspaceNotFound) {
		t.Fatalf("bukan anggota list undangan = %v; want ErrWorkspaceNotFound", err)
	}

	personalMembers, err := service.ListWorkspaceMembers("owner", personal.ID)
	if err != nil || len(personalMembers) != 1 || personalMembers[0].ID != "owner" {
		t.Fatalf("anggota workspace personal = %+v err=%v", personalMembers, err)
	}

	joined := joinWorkspace(t, service, "owner", shared.ID, "member@example.com", "member")
	if joined.Role != RoleMember {
		t.Fatalf("role setelah menerima undangan = %q; want member", joined.Role)
	}
	if role, ok, err := service.Membership(shared.ID, "member"); err != nil || !ok || role != RoleMember {
		t.Fatalf("membership member = %q ok=%v err=%v", role, ok, err)
	}

	if _, err := service.ListWorkspaceInvitations("member", shared.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("member list undangan = %v; want ErrForbidden", err)
	}
	if _, err := service.InviteWorkspaceMember("member", shared.ID, "baru@example.com"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("member undang = %v; want ErrForbidden", err)
	}
	if err := service.RemoveWorkspaceMember("member", shared.ID, "owner"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("member keluarkan owner = %v; want ErrForbidden", err)
	}

	if _, err := service.UpdateWorkspace("member", shared.ID, "Diambil alih"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("member rename workspace = %v; want ErrForbidden", err)
	}
	renamed, err := service.UpdateWorkspace("owner", shared.ID, "Tim Baru")
	if err != nil || renamed.Name != "Tim Baru" {
		t.Fatalf("owner rename workspace = %+v err=%v", renamed, err)
	}

	if err := service.DeleteWorkspace("owner", personal.ID); !errors.Is(err, ErrPersonalWorkspaceLocked) {
		t.Fatalf("hapus workspace personal = %v; want ErrPersonalWorkspaceLocked", err)
	}
	if _, err := service.InviteWorkspaceMember("owner", personal.ID, "x@example.com"); !errors.Is(err, ErrPersonalWorkspaceLocked) {
		t.Fatalf("undang ke personal = %v; want ErrPersonalWorkspaceLocked", err)
	}

	if err := service.RemoveWorkspaceMember("owner", shared.ID, "member"); err != nil {
		t.Fatalf("keluarkan anggota: %v", err)
	}
	if _, ok, err := service.Membership(shared.ID, "member"); err != nil || ok {
		t.Fatalf("membership setelah keluar ok=%v err=%v", ok, err)
	}

	if err := service.DeleteWorkspace("owner", shared.ID); err != nil {
		t.Fatalf("hapus workspace bersama: %v", err)
	}
	if _, err := service.GetWorkspace("owner", shared.ID); !errors.Is(err, ErrWorkspaceNotFound) {
		t.Fatalf("workspace terhapus masih ada: %v", err)
	}
	deleted, err := service.repo.GetWorkspace(shared.ID)
	if err != nil || deleted != nil {
		t.Fatalf("workspace terhapus = %+v, err=%v", deleted, err)
	}
}

func TestWorkspaceInvitationLifecycle(t *testing.T) {
	_, service := testServiceWithUsers(t,
		UserRef{ID: "owner", Email: "owner@example.com"},
		UserRef{ID: "member", Email: "member@example.com"},
		UserRef{ID: "other", Email: "other@example.com"},
	)
	shared, err := service.CreateWorkspace("owner", "Kolaborasi")
	if err != nil {
		t.Fatal(err)
	}

	clock := "2026-12-07T03:00:00Z"
	oldNow := Now
	Now = func() string { return clock }
	t.Cleanup(func() { Now = oldNow })

	if _, err := service.InviteWorkspaceMember("owner", shared.ID, "bukan-email"); !errors.Is(err, ErrInvalidInviteEmail) {
		t.Fatalf("email salah = %v; want ErrInvalidInviteEmail", err)
	}

	first, err := service.InviteWorkspaceMember("owner", shared.ID, "Member@Example.com")
	if err != nil || first.Token == "" {
		t.Fatalf("undang pertama = %+v err=%v", first, err)
	}
	if first.Email != "member@example.com" {
		t.Fatalf("email undangan tidak dinormalisasi: %q", first.Email)
	}
	if _, err := service.InviteWorkspaceMember("owner", shared.ID, "member@example.com"); !errors.Is(err, ErrInvitationCooldown) {
		t.Fatalf("undangan terlalu cepat = %v; want ErrInvitationCooldown", err)
	}
	if _, err := service.ResendWorkspaceInvitation("owner", shared.ID, first.ID); !errors.Is(err, ErrInvitationCooldown) {
		t.Fatalf("kirim ulang terlalu cepat = %v; want ErrInvitationCooldown", err)
	}
	clock = "2026-12-07T03:02:00Z"
	second, err := service.InviteWorkspaceMember("owner", shared.ID, "member@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if second.ID != first.ID {
		t.Fatalf("undangan duplikat membuat ID baru: %s vs %s", second.ID, first.ID)
	}
	if second.Token == first.Token {
		t.Fatalf("token undangan duplikat tidak diperbarui")
	}
	if _, err := service.AcceptWorkspaceInvitation("member", first.ID, first.Token); !errors.Is(err, ErrInvitationNotFound) {
		t.Fatalf("token lama = %v; want ErrInvitationNotFound", err)
	}

	if _, err := service.GetInvitationDetails("other", second.ID, second.Token); !errors.Is(err, ErrInvitationNotFound) {
		t.Fatalf("pratinjau email salah = %v; want ErrInvitationNotFound", err)
	}
	details, err := service.GetInvitationDetails("member", second.ID, second.Token)
	if err != nil || details.WorkspaceName != "Kolaborasi" {
		t.Fatalf("pratinjau undangan = %+v err=%v", details, err)
	}
	if details.InvitedBy == nil || details.InvitedBy.Email != "owner@example.com" {
		t.Fatalf("inviter pratinjau = %+v", details.InvitedBy)
	}

	if _, err := service.AcceptWorkspaceInvitation("other", second.ID, second.Token); !errors.Is(err, ErrInvitationNotFound) {
		t.Fatalf("terima email salah = %v; want ErrInvitationNotFound", err)
	}
	workspace, err := service.AcceptWorkspaceInvitation("member", second.ID, second.Token)
	if err != nil || workspace.Role != RoleMember {
		t.Fatalf("terima undangan = %+v err=%v", workspace, err)
	}
	if _, err := service.InviteWorkspaceMember("owner", shared.ID, "member@example.com"); !errors.Is(err, ErrAlreadyMember) {
		t.Fatalf("undang anggota aktif = %v; want ErrAlreadyMember", err)
	}
	if _, err := service.AcceptWorkspaceInvitation("member", second.ID, second.Token); !errors.Is(err, ErrInvitationNotPending) {
		t.Fatalf("pakai ulang token = %v; want ErrInvitationNotPending", err)
	}

	revoked, err := service.InviteWorkspaceMember("owner", shared.ID, "other@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if err := service.RevokeWorkspaceInvitation("owner", shared.ID, revoked.ID); err != nil {
		t.Fatalf("batalkan undangan: %v", err)
	}
	if _, err := service.AcceptWorkspaceInvitation("other", revoked.ID, revoked.Token); !errors.Is(err, ErrInvitationNotPending) {
		t.Fatalf("terima undangan dibatalkan = %v; want ErrInvitationNotPending", err)
	}
	if _, err := service.ResendWorkspaceInvitation("owner", shared.ID, revoked.ID); !errors.Is(err, ErrInvitationNotPending) {
		t.Fatalf("kirim ulang undangan dibatalkan = %v; want ErrInvitationNotPending", err)
	}

	expired, err := service.InviteWorkspaceMember("owner", shared.ID, "other@example.com")
	if err != nil {
		t.Fatal(err)
	}
	clock = "2026-12-15T03:00:00Z"
	if _, err := service.AcceptWorkspaceInvitation("other", expired.ID, expired.Token); !errors.Is(err, ErrInvitationExpired) {
		t.Fatalf("terima undangan kedaluwarsa = %v; want ErrInvitationExpired", err)
	}
	expiredRecord, err := service.repo.GetWorkspaceInvitation(shared.ID, expired.ID)
	if err != nil || expiredRecord == nil || expiredRecord.Status != InvitationExpired {
		t.Fatalf("status undangan kedaluwarsa = %+v err=%v", expiredRecord, err)
	}
	if _, err := service.ResendWorkspaceInvitation("owner", shared.ID, expired.ID); !errors.Is(err, ErrInvitationNotPending) {
		t.Fatalf("kirim ulang undangan kedaluwarsa = %v; want ErrInvitationNotPending", err)
	}

	pending, err := service.ListWorkspaceInvitations("owner", shared.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 0 {
		t.Fatalf("undangan pending setelah accept/revoke/expired = %+v", pending)
	}
}

func runWorkspaceRequest(
	t *testing.T,
	handler http.HandlerFunc,
	method, target, body string,
	pathValues map[string]string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	for key, value := range pathValues {
		req.SetPathValue(key, value)
	}
	rec := httptest.NewRecorder()
	handler(rec, req)
	return rec
}

func TestWorkspaceHandlersEnforceMembership(t *testing.T) {
	_, service := testServiceWithUsers(t,
		UserRef{ID: "owner", Email: "owner@example.com"},
		UserRef{ID: "member", Email: "member@example.com"},
		UserRef{ID: "outsider", Email: "outsider@example.com"},
	)
	handler := NewHandler(service, "http://localhost:3000")

	if err := framework.Load("../../../locales"); err != nil {
		t.Fatalf("muat locale: %v", err)
	}

	var sentEmails []mailer.Email
	oldSendInvitationEmail := sendInvitationEmail
	sendInvitationEmail = func(_ context.Context, msg mailer.Email) error {
		sentEmails = append(sentEmails, msg)
		return nil
	}
	t.Cleanup(func() { sendInvitationEmail = oldSendInvitationEmail })

	current := "owner"
	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return current, true }
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })

	created := runWorkspaceRequest(t, handler.createWorkspace, http.MethodPost, "/api/workspaces", `{"name":"Rapat"}`, nil)
	if created.Code != http.StatusCreated {
		t.Fatalf("buat workspace = %d: %s", created.Code, created.Body.String())
	}
	var createdBody struct {
		Workspace Workspace `json:"workspace"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &createdBody); err != nil {
		t.Fatal(err)
	}
	sharedID := createdBody.Workspace.ID

	list := runWorkspaceRequest(t, handler.listWorkspaces, http.MethodGet, "/api/workspaces", "", nil)
	if list.Code != http.StatusOK {
		t.Fatalf("list workspace = %d: %s", list.Code, list.Body.String())
	}

	current = "outsider"
	denied := runWorkspaceRequest(t, handler.getWorkspace, http.MethodGet, "/api/workspaces/"+sharedID, "", map[string]string{"id": sharedID})
	if denied.Code != http.StatusNotFound {
		t.Fatalf("bukan anggota detail workspace = %d; want 404", denied.Code)
	}
	deniedMembers := runWorkspaceRequest(t, handler.listMembers, http.MethodGet, "/api/workspaces/"+sharedID+"/members", "", map[string]string{"id": sharedID})
	if deniedMembers.Code != http.StatusNotFound {
		t.Fatalf("bukan anggota list member = %d; want 404", deniedMembers.Code)
	}

	current = "owner"
	invalidInvite := runWorkspaceRequest(t, handler.inviteMember, http.MethodPost, "/api/workspaces/"+sharedID+"/invitations", `{"email":"bukan-email"}`, map[string]string{"id": sharedID})
	if invalidInvite.Code != http.StatusBadRequest {
		t.Fatalf("undangan email salah = %d; want 400", invalidInvite.Code)
	}
	invited := runWorkspaceRequest(t, handler.inviteMember, http.MethodPost, "/api/workspaces/"+sharedID+"/invitations", `{"email":"member@example.com"}`, map[string]string{"id": sharedID})
	if invited.Code != http.StatusCreated {
		t.Fatalf("undang member = %d: %s", invited.Code, invited.Body.String())
	}
	var inviteBody struct {
		Invitation WorkspaceInvitation `json:"invitation"`
	}
	if err := json.Unmarshal(invited.Body.Bytes(), &inviteBody); err != nil {
		t.Fatal(err)
	}
	if inviteBody.Invitation.Token == "" {
		t.Fatal("token undangan tidak dikembalikan")
	}
	if len(sentEmails) != 1 {
		t.Fatalf("email undangan terkirim = %d; want 1", len(sentEmails))
	}
	if sentEmails[0].To != "member@example.com" {
		t.Fatalf("email undangan dikirim ke %q", sentEmails[0].To)
	}
	if !strings.Contains(sentEmails[0].Text, "/workspaces?invitation=") ||
		!strings.Contains(sentEmails[0].Text, inviteBody.Invitation.Token) {
		t.Fatalf("email undangan tidak memuat tautan: %q", sentEmails[0].Text)
	}
	tooSoon := runWorkspaceRequest(t, handler.inviteMember, http.MethodPost, "/api/workspaces/"+sharedID+"/invitations", `{"email":"member@example.com"}`, map[string]string{"id": sharedID})
	if tooSoon.Code != http.StatusTooManyRequests {
		t.Fatalf("undangan terlalu cepat = %d; want 429", tooSoon.Code)
	}

	pending := runWorkspaceRequest(t, handler.listInvitations, http.MethodGet, "/api/workspaces/"+sharedID+"/invitations", "", map[string]string{"id": sharedID})
	if pending.Code != http.StatusOK || !strings.Contains(pending.Body.String(), "member@example.com") {
		t.Fatalf("list undangan = %d: %s", pending.Code, pending.Body.String())
	}

	current = "member"
	preview := runWorkspaceRequest(t, handler.previewInvitation, http.MethodGet,
		"/api/workspace-invitations/"+inviteBody.Invitation.ID+"?token="+inviteBody.Invitation.Token,
		"", map[string]string{"id": inviteBody.Invitation.ID})
	if preview.Code != http.StatusOK || !strings.Contains(preview.Body.String(), "Rapat") {
		t.Fatalf("pratinjau undangan = %d: %s", preview.Code, preview.Body.String())
	}
	accepted := runWorkspaceRequest(t, handler.acceptInvitation, http.MethodPost,
		"/api/workspace-invitations/"+inviteBody.Invitation.ID+"/accept",
		`{"token":"`+inviteBody.Invitation.Token+`"}`,
		map[string]string{"id": inviteBody.Invitation.ID})
	if accepted.Code != http.StatusOK {
		t.Fatalf("terima undangan = %d: %s", accepted.Code, accepted.Body.String())
	}

	members := runWorkspaceRequest(t, handler.listMembers, http.MethodGet, "/api/workspaces/"+sharedID+"/members", "", map[string]string{"id": sharedID})
	if members.Code != http.StatusOK || !strings.Contains(members.Body.String(), "member@example.com") {
		t.Fatalf("member list anggota = %d: %s", members.Code, members.Body.String())
	}
	current = "owner"
	already := runWorkspaceRequest(t, handler.inviteMember, http.MethodPost, "/api/workspaces/"+sharedID+"/invitations", `{"email":"member@example.com"}`, map[string]string{"id": sharedID})
	if already.Code != http.StatusConflict {
		t.Fatalf("undang anggota aktif = %d; want 409", already.Code)
	}
	current = "member"
	memberInvite := runWorkspaceRequest(t, handler.inviteMember, http.MethodPost, "/api/workspaces/"+sharedID+"/invitations", `{"email":"x@example.com"}`, map[string]string{"id": sharedID})
	if memberInvite.Code != http.StatusForbidden {
		t.Fatalf("member undang = %d; want 403", memberInvite.Code)
	}

	left := runWorkspaceRequest(t, handler.leaveWorkspace, http.MethodDelete, "/api/workspaces/"+sharedID+"/members/me", "", map[string]string{"id": sharedID})
	if left.Code != http.StatusNoContent {
		t.Fatalf("member keluar = %d: %s", left.Code, left.Body.String())
	}

	current = "owner"
	deleted := runWorkspaceRequest(t, handler.deleteWorkspace, http.MethodDelete, "/api/workspaces/"+sharedID, "", map[string]string{"id": sharedID})
	if deleted.Code != http.StatusNoContent {
		t.Fatalf("hapus workspace = %d: %s", deleted.Code, deleted.Body.String())
	}
}

func TestWorkspaceHandlerRequiresUsernameToMatchSession(t *testing.T) {
	db, service := testServiceWithUsers(t,
		UserRef{ID: "owner", Email: "owner@example.com"},
		UserRef{ID: "member", Email: "member@example.com"},
	)
	handler := NewHandler(service, "").WithControlDB(db)

	oldCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "member", true }
	t.Cleanup(func() { framework.CurrentUser = oldCurrentUser })

	matching := httptest.NewRequest(http.MethodGet, "/@member@example.com/api/workspaces", nil)
	matching.SetPathValue("username", "@member@example.com")
	matchingResponse := httptest.NewRecorder()
	handler.listWorkspaces(matchingResponse, matching)
	if matchingResponse.Code != http.StatusOK {
		t.Fatalf("matching username status = %d, body=%s", matchingResponse.Code, matchingResponse.Body)
	}

	mismatched := httptest.NewRequest(http.MethodGet, "/@owner@example.com/api/workspaces", nil)
	mismatched.SetPathValue("username", "@owner@example.com")
	mismatchedResponse := httptest.NewRecorder()
	handler.listWorkspaces(mismatchedResponse, mismatched)
	if mismatchedResponse.Code != http.StatusUnauthorized {
		t.Fatalf("mismatched username status = %d, body=%s; want %d",
			mismatchedResponse.Code, mismatchedResponse.Body, http.StatusUnauthorized)
	}
}
