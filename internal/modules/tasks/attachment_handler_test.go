package tasks

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

func TestAttachmentUploadDownloadEnforcesOwnerNamespaceAndWorkspace(t *testing.T) {
	handler, workspace, secondWorkspace := attachmentTestFixture(t)
	ownerNamespace := "owner@example.test"
	attachmentID := "attachment-1"
	filename := "report final.txt"
	uploadBody, uploadContentType := attachmentMultipart(t, filename, []byte("attachment contents"))

	upload := runAttachmentRequest(
		t,
		handler.uploadAttachment,
		http.MethodPost,
		ownerNamespace,
		workspace.ID,
		attachmentID,
		filename,
		uploadBody,
		uploadContentType,
	)
	if upload.Code != http.StatusCreated {
		t.Fatalf("upload status = %d, body=%s; want 201", upload.Code, upload.Body)
	}
	var uploadResponse struct {
		Attachment Attachment `json:"attachment"`
	}
	if err := json.Unmarshal(upload.Body.Bytes(), &uploadResponse); err != nil {
		t.Fatal(err)
	}
	attachment := uploadResponse.Attachment
	if attachment.ID != attachmentID ||
		attachment.WorkspaceID != workspace.ID ||
		attachment.Filename != filename ||
		attachment.Size != int64(len("attachment contents")) ||
		attachment.ContentType != "application/octet-stream" {
		t.Fatalf("upload response = %+v", attachment)
	}
	expectedURL := attachmentURL(ownerNamespace, workspace.ID, attachmentID, filename)
	if attachment.URL != expectedURL ||
		!strings.Contains(attachment.URL, "owner%40example.test") ||
		!strings.Contains(attachment.URL, "report%20final.txt") {
		t.Fatalf("attachment URL = %q, want encoded target %q", attachment.URL, expectedURL)
	}

	payloadPath := filepath.Join(
		handler.attachments.root,
		"tenant-owner",
		"workspaces",
		workspace.ID,
		attachmentID,
		"payload",
	)
	payload, err := os.ReadFile(payloadPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(payload) != "attachment contents" {
		t.Fatalf("stored payload = %q", payload)
	}

	download := runAttachmentRequest(
		t,
		handler.downloadAttachment,
		http.MethodGet,
		ownerNamespace,
		workspace.ID,
		attachmentID,
		filename,
		nil,
		"",
	)
	if download.Code != http.StatusOK {
		t.Fatalf("download status = %d, body=%s; want 200", download.Code, download.Body)
	}
	if download.Body.String() != "attachment contents" {
		t.Fatalf("download body = %q", download.Body.String())
	}
	if got := download.Header().Get("Content-Disposition"); !strings.Contains(got, "filename") {
		t.Fatalf("download Content-Disposition = %q", got)
	}
	if got := download.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q", got)
	}

	duplicateBody, duplicateContentType := attachmentMultipart(t, filename, []byte("replacement"))
	duplicate := runAttachmentRequest(
		t,
		handler.uploadAttachment,
		http.MethodPost,
		ownerNamespace,
		workspace.ID,
		attachmentID,
		filename,
		duplicateBody,
		duplicateContentType,
	)
	if duplicate.Code != http.StatusConflict {
		t.Fatalf("duplicate attachment status = %d, body=%s; want 409", duplicate.Code, duplicate.Body)
	}

	wrongNamespace := runAttachmentRequest(
		t,
		handler.downloadAttachment,
		http.MethodGet,
		"member@example.test",
		workspace.ID,
		attachmentID,
		filename,
		nil,
		"",
	)
	if wrongNamespace.Code != http.StatusNotFound {
		t.Fatalf("wrong owner namespace status = %d, body=%s; want 404",
			wrongNamespace.Code, wrongNamespace.Body)
	}

	crossWorkspace := runAttachmentRequest(
		t,
		handler.downloadAttachment,
		http.MethodGet,
		ownerNamespace,
		secondWorkspace.ID,
		attachmentID,
		filename,
		nil,
		"",
	)
	if crossWorkspace.Code != http.StatusNotFound {
		t.Fatalf("cross-workspace download status = %d, body=%s; want 404",
			crossWorkspace.Code, crossWorkspace.Body)
	}

	wrongFilename := runAttachmentRequest(
		t,
		handler.downloadAttachment,
		http.MethodGet,
		ownerNamespace,
		workspace.ID,
		attachmentID,
		"other.txt",
		nil,
		"",
	)
	if wrongFilename.Code != http.StatusNotFound {
		t.Fatalf("wrong filename status = %d, body=%s; want 404",
			wrongFilename.Code, wrongFilename.Body)
	}

	previousCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "tenant-outsider", true }
	t.Cleanup(func() { framework.CurrentUser = previousCurrentUser })
	notMember := runAttachmentRequest(
		t,
		handler.downloadAttachment,
		http.MethodGet,
		ownerNamespace,
		workspace.ID,
		attachmentID,
		filename,
		nil,
		"",
	)
	if notMember.Code != http.StatusNotFound {
		t.Fatalf("non-member download status = %d, body=%s; want 404",
			notMember.Code, notMember.Body)
	}

	framework.CurrentUser = func(*http.Request) (string, bool) { return "", false }
	unauthorizedBody, unauthorizedContentType := attachmentMultipart(t, "unauthorized.txt", []byte("no"))
	unauthorized := runAttachmentRequest(
		t,
		handler.uploadAttachment,
		http.MethodPost,
		ownerNamespace,
		workspace.ID,
		"attachment-2",
		"unauthorized.txt",
		unauthorizedBody,
		unauthorizedContentType,
	)
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized upload status = %d, body=%s; want 401",
			unauthorized.Code, unauthorized.Body)
	}

}

func TestAttachmentDownloadUsesInlineDispositionForImages(t *testing.T) {
	handler, workspace, _ := attachmentTestFixture(t)
	ownerNamespace := "owner@example.test"
	attachmentID := "image-1"
	filename := "diagram.png"
	uploadBody, uploadContentType := attachmentMultipartWithContentType(
		t,
		filename,
		"image/png",
		[]byte("image bytes"),
	)
	upload := runAttachmentRequest(
		t,
		handler.uploadAttachment,
		http.MethodPost,
		ownerNamespace,
		workspace.ID,
		attachmentID,
		filename,
		uploadBody,
		uploadContentType,
	)
	if upload.Code != http.StatusCreated {
		t.Fatalf("upload status = %d, body=%s; want 201", upload.Code, upload.Body)
	}

	download := runAttachmentRequest(
		t,
		handler.downloadAttachment,
		http.MethodGet,
		ownerNamespace,
		workspace.ID,
		attachmentID,
		filename,
		nil,
		"",
	)
	if download.Code != http.StatusOK {
		t.Fatalf("download status = %d, body=%s; want 200", download.Code, download.Body)
	}
	if got := download.Header().Get("Content-Disposition"); !strings.HasPrefix(got, "inline;") {
		t.Fatalf("image Content-Disposition = %q, want inline", got)
	}
	if got := download.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("image Content-Type = %q, want image/png", got)
	}
}

func TestAttachmentRootUsesUserTenantDirectory(t *testing.T) {
	tests := []struct {
		name   string
		config framework.Config
		want   string
	}{
		{
			name: "configured user database directory",
			config: framework.Config{
				UserDatabaseDir: filepath.Join("custom", "users"),
			},
			want: filepath.Join("custom", "users"),
		},
		{
			name: "database directory",
			config: framework.Config{
				DatabaseURL: filepath.Join("data", "app.db"),
			},
			want: filepath.Join("data", "users"),
		},
		{
			name:   "default",
			config: framework.Config{},
			want:   filepath.Join("data", "users"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := attachmentRoot(test.config); got != test.want {
				t.Fatalf("attachmentRoot() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestAttachmentUploadRejectsOversizeAndUnsafePaths(t *testing.T) {
	handler, workspace, _ := attachmentTestFixture(t)
	ownerNamespace := "owner@example.test"

	oversizedBody, oversizedContentType := attachmentMultipart(
		t,
		"large.bin",
		bytes.Repeat([]byte{'x'}, int(MaxAttachmentBytes)+1),
	)
	oversized := runAttachmentRequest(
		t,
		handler.uploadAttachment,
		http.MethodPost,
		ownerNamespace,
		workspace.ID,
		"attachment-large",
		"large.bin",
		oversizedBody,
		oversizedContentType,
	)
	if oversized.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized upload status = %d, body=%s; want 413",
			oversized.Code, oversized.Body)
	}
	if _, err := os.Lstat(filepath.Join(
		handler.attachments.root,
		"tenant-owner",
		"workspaces",
		workspace.ID,
		"attachment-large",
	)); !os.IsNotExist(err) {
		t.Fatalf("oversized attachment was published: err=%v", err)
	}

	traversalIDBody, traversalIDContentType := attachmentMultipart(t, "escape.txt", []byte("escape"))
	traversalID := runAttachmentRequest(
		t,
		handler.uploadAttachment,
		http.MethodPost,
		ownerNamespace,
		workspace.ID,
		"..",
		"escape.txt",
		traversalIDBody,
		traversalIDContentType,
	)
	if traversalID.Code != http.StatusBadRequest {
		t.Fatalf("traversal attachment ID status = %d, body=%s; want 400",
			traversalID.Code, traversalID.Body)
	}

	traversalFilenameBody, traversalFilenameContentType := attachmentMultipart(t, "../escape.txt", []byte("escape"))
	traversalFilename := runAttachmentRequest(
		t,
		handler.uploadAttachment,
		http.MethodPost,
		ownerNamespace,
		workspace.ID,
		"attachment-traversal",
		"../escape.txt",
		traversalFilenameBody,
		traversalFilenameContentType,
	)
	if traversalFilename.Code != http.StatusBadRequest {
		t.Fatalf("traversal filename status = %d, body=%s; want 400",
			traversalFilename.Code, traversalFilename.Body)
	}
	if _, err := os.Lstat(filepath.Join(handler.attachments.root, "escape.txt")); !os.IsNotExist(err) {
		t.Fatalf("traversal escaped storage root: err=%v", err)
	}

	otherOwner := filepath.Join(handler.attachments.root, "other-owner")
	if err := os.MkdirAll(otherOwner, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(handler.attachments.root, "tenant-owner")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(otherOwner, filepath.Join(handler.attachments.root, "tenant-owner")); err != nil {
		t.Fatal(err)
	}
	symlinkUploadBody, symlinkUploadContentType := attachmentMultipart(
		t,
		"symlink.txt",
		[]byte("symlink"),
	)
	symlinkUpload := runAttachmentRequest(
		t,
		handler.uploadAttachment,
		http.MethodPost,
		ownerNamespace,
		workspace.ID,
		"attachment-symlink",
		"symlink.txt",
		symlinkUploadBody,
		symlinkUploadContentType,
	)
	if symlinkUpload.Code != http.StatusInternalServerError {
		t.Fatalf("symlink upload status = %d, body=%s; want 500",
			symlinkUpload.Code, symlinkUpload.Body)
	}
	if _, err := os.Lstat(filepath.Join(
		otherOwner,
		"workspaces",
		workspace.ID,
		"attachment-symlink",
	)); !os.IsNotExist(err) {
		t.Fatalf("symlink redirected attachment outside namespace: err=%v", err)
	}
}

func attachmentTestFixture(
	t *testing.T,
) (*Handler, *workspaces.Workspace, *workspaces.Workspace) {
	t.Helper()
	fixture := newTenantTestFixture(t)
	ownerRepository := NewRepository(fixture.owner.DB).WithStore(fixture.owner.Store).WithUserDB(fixture.control.DB)
	if err := ownerRepository.EnsureCollections(); err != nil {
		t.Fatal(err)
	}
	ownerService := NewService(ownerRepository)
	workspace := createAttachmentWorkspace(t, ownerService, "Workspace satu")
	secondWorkspace := createAttachmentWorkspace(t, ownerService, "Workspace dua")
	joinAttachmentWorkspace(t, ownerService, workspace.ID)
	joinAttachmentWorkspace(t, ownerService, secondWorkspace.ID)

	handler := NewHandler(ownerService, fixture.resolver).
		WithControlDB(fixture.control.DB).
		WithAttachmentRoot(t.TempDir())
	handler.lookupUser = func(email string) (string, bool) {
		if strings.EqualFold(email, "member@example.test") {
			return "tenant-member", true
		}
		return "", false
	}
	handler.lookupEmail = func(userID string) (string, bool) {
		if userID == "tenant-owner" {
			return "owner@example.test", true
		}
		if userID == "tenant-member" {
			return "member@example.test", true
		}
		return "", false
	}

	previousCurrentUser := framework.CurrentUser
	framework.CurrentUser = func(*http.Request) (string, bool) { return "tenant-member", true }
	t.Cleanup(func() { framework.CurrentUser = previousCurrentUser })
	return handler, workspace, secondWorkspace
}

func createAttachmentWorkspace(
	t *testing.T,
	service *Service,
	name string,
) *workspaces.Workspace {
	t.Helper()
	workspace, err := service.workspaces.CreateWorkspace("tenant-owner", name)
	if err != nil {
		t.Fatal(err)
	}
	return workspace
}

func joinAttachmentWorkspace(t *testing.T, service *Service, workspaceID string) {
	t.Helper()
	invitation, err := service.workspaces.InviteWorkspaceMember(
		"tenant-owner",
		workspaceID,
		"member@example.test",
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.workspaces.AcceptWorkspaceInvitation(
		"tenant-member",
		invitation.ID,
		invitation.Token,
	); err != nil {
		t.Fatal(err)
	}
}

func attachmentMultipart(t *testing.T, filename string, content []byte) (*bytes.Reader, string) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(body.Bytes()), writer.FormDataContentType()
}

func attachmentMultipartWithContentType(
	t *testing.T,
	filename string,
	contentType string,
	content []byte,
) (*bytes.Reader, string) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := make(map[string][]string)
	header["Content-Disposition"] = []string{
		`form-data; name="file"; filename="` + filename + `"`,
	}
	header["Content-Type"] = []string{contentType}
	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(body.Bytes()), writer.FormDataContentType()
}

func runAttachmentRequest(
	t *testing.T,
	handler http.HandlerFunc,
	method, ownerNamespace, workspaceID, attachmentID, filename string,
	body io.Reader,
	contentType string,
) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, "/attachment", body)
	request.SetPathValue("username", ownerNamespace)
	request.SetPathValue("workspace_id", workspaceID)
	request.SetPathValue("attachment_id", attachmentID)
	request.SetPathValue("filename", filename)
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}
