// Package tasks — handler HTTP untuk attachment tugas.
package tasks

import (
	"errors"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

type attachmentContext struct {
	ownerNamespace string
	ownerID        string
	workspaceID    string
	service        *Service
}

func (h *Handler) uploadAttachment(w http.ResponseWriter, r *http.Request) {
	ctx, ok := h.resolveAttachmentContext(w, r)
	if !ok {
		return
	}
	defer ctx.service.Release()

	attachmentID := r.PathValue("attachment_id")
	filename := r.PathValue("filename")
	if err := validateAttachmentParts(ctx.ownerID, ctx.workspaceID, attachmentID, filename); err != nil {
		h.writeAttachmentError(w, r, err)
		return
	}

	reader, contentType, err := multipartAttachmentReader(r)
	if err != nil {
		h.writeAttachmentError(w, r, err)
		return
	}
	defer func() { _ = reader.Close() }()

	metadata, err := h.attachments.save(
		ctx.ownerID,
		ctx.workspaceID,
		attachmentID,
		filename,
		contentType,
		reader,
	)
	if err != nil {
		h.writeAttachmentError(w, r, err)
		return
	}
	framework.JSON(w, http.StatusCreated, map[string]any{
		"attachment": Attachment{
			ID:          metadata.ID,
			WorkspaceID: metadata.WorkspaceID,
			Filename:    metadata.Filename,
			URL:         attachmentURL(ctx.ownerNamespace, metadata.WorkspaceID, metadata.ID, metadata.Filename),
			ContentType: metadata.ContentType,
			Size:        metadata.Size,
			CreatedAt:   metadata.CreatedAt,
		},
	})
}

func (h *Handler) downloadAttachment(w http.ResponseWriter, r *http.Request) {
	ctx, ok := h.resolveAttachmentContext(w, r)
	if !ok {
		return
	}
	defer ctx.service.Release()

	attachmentID := r.PathValue("attachment_id")
	filename := r.PathValue("filename")
	file, metadata, err := h.attachments.open(
		ctx.ownerID,
		ctx.workspaceID,
		attachmentID,
		filename,
	)
	if err != nil {
		h.writeAttachmentError(w, r, err)
		return
	}
	defer func() { _ = file.Close() }()

	info, err := file.Stat()
	if err != nil {
		h.writeAttachmentError(w, r, ErrAttachmentStorage)
		return
	}
	dispositionType := "attachment"
	if strings.HasPrefix(metadata.ContentType, "image/") {
		dispositionType = "inline"
	}
	disposition := mime.FormatMediaType(dispositionType, map[string]string{"filename": filename})
	if disposition == "" {
		disposition = dispositionType
	}
	w.Header().Set("Content-Disposition", disposition)
	w.Header().Set("Content-Type", metadata.ContentType)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, filename, info.ModTime(), file)
}

func (h *Handler) resolveAttachmentContext(w http.ResponseWriter, r *http.Request) (attachmentContext, bool) {
	userID, ok := framework.CurrentUser(r)
	if !ok || strings.TrimSpace(userID) == "" {
		framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
		return attachmentContext{}, false
	}

	ownerNamespace := strings.TrimPrefix(r.PathValue("username"), "@")
	workspaceID := r.PathValue("workspace_id")
	if !validAttachmentPathSegment(ownerNamespace) {
		h.writeAttachmentError(w, r, ErrAttachmentInvalid)
		return attachmentContext{}, false
	}
	ownerID, err := workspaces.OwnerIDFromWorkspaceID(workspaceID)
	if err != nil || !validAttachmentPathSegment(workspaceID) {
		h.writeAttachmentError(w, r, ErrWorkspaceNotFound)
		return attachmentContext{}, false
	}
	if h.lookupEmail == nil {
		h.writeAttachmentError(w, r, ErrAttachmentStorage)
		return attachmentContext{}, false
	}
	ownerEmail, found := h.lookupEmail(ownerID)
	if !found || !strings.EqualFold(ownerNamespace, ownerEmail) {
		h.writeAttachmentError(w, r, ErrAttachmentNotFound)
		return attachmentContext{}, false
	}

	service, err := h.serviceForWorkspace(r, userID, workspaceID)
	if err != nil {
		h.writeAttachmentError(w, r, err)
		return attachmentContext{}, false
	}
	if _, err := service.GetWorkspace(userID, workspaceID); err != nil {
		service.Release()
		h.writeAttachmentError(w, r, err)
		return attachmentContext{}, false
	}
	return attachmentContext{
		ownerNamespace: ownerEmail,
		ownerID:        ownerID,
		workspaceID:    workspaceID,
		service:        service,
	}, true
}

func multipartAttachmentReader(r *http.Request) (*multipart.Part, string, error) {
	reader, err := r.MultipartReader()
	if err != nil {
		return nil, "", ErrAttachmentInvalid
	}
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return nil, "", ErrAttachmentInvalid
		}
		if err != nil {
			return nil, "", ErrAttachmentInvalid
		}
		if part.FormName() != "file" {
			_ = part.Close()
			continue
		}
		return part, part.Header.Get("Content-Type"), nil
	}
}

func (h *Handler) writeAttachmentError(w http.ResponseWriter, r *http.Request, err error) {
	lang := framework.Resolve(r)
	if framework.IsChargeError(err) {
		framework.WriteChargeError(w, r, err)
		return
	}
	switch {
	case errors.Is(err, ErrAttachmentNotFound), errors.Is(err, ErrWorkspaceNotFound):
		framework.ErrorJSON(w, http.StatusNotFound, framework.T(lang, "err.attachment_not_found"))
	case errors.Is(err, ErrAttachmentInvalid):
		framework.ErrorJSON(w, http.StatusBadRequest, framework.T(lang, "err.attachment_invalid"))
	case errors.Is(err, ErrAttachmentTooLarge):
		framework.ErrorJSON(w, http.StatusRequestEntityTooLarge, framework.T(lang, "err.attachment_too_large"))
	case errors.Is(err, ErrAttachmentExists):
		framework.ErrorJSON(w, http.StatusConflict, framework.T(lang, "err.attachment_exists"))
	case errors.Is(err, ErrForbidden):
		framework.ErrorJSON(w, http.StatusForbidden, framework.T(lang, "err.forbidden"))
	default:
		log.Printf("task attachment operation: %v", err)
		framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(lang, "err.attachment_failed"))
	}
}
