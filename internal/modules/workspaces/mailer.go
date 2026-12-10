// Package workspaces — penyusunan dan pengiriman email undangan.
package workspaces

import (
	"context"
	"html"
	"net/url"
	"strings"

	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/mailer"
)

// sendInvitationEmail adalah titik injeksi pengiriman email agar dapat diuji.
var sendInvitationEmail = mailer.Send

// invitationLink menyusun tautan penerimaan undangan yang aman untuk query.
func invitationLink(baseURL, invitationID, token string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		base = "http://localhost:3000"
	}
	params := url.Values{}
	params.Set("invitation", invitationID)
	params.Set("token", token)
	return base + "/workspaces?" + params.Encode()
}

// buildInvitationEmail membuat pesan undangan dengan tautan sekali pakai.
func buildInvitationEmail(
	baseURL, lang, workspaceName string,
	invitation *WorkspaceInvitation,
) mailer.Email {
	link := invitationLink(baseURL, invitation.ID, invitation.Token)
	inviter := invitation.Email
	if invitation.InvitedBy != nil && invitation.InvitedBy.Email != "" {
		inviter = invitation.InvitedBy.Email
	}

	replace := strings.NewReplacer(
		"{workspace}", workspaceName,
		"{inviter}", inviter,
		"{email}", invitation.Email,
		"{link}", link,
	)
	subject := replace.Replace(framework.T(lang, "workspaces.invite.email_subject"))
	text := replace.Replace(framework.T(lang, "workspaces.invite.email_body"))
	htmlBody := "<p>" + html.EscapeString(text) + "</p>"
	htmlBody = strings.ReplaceAll(htmlBody, "\n", "<br />")
	htmlBody = strings.ReplaceAll(
		htmlBody,
		html.EscapeString(link),
		`<a href="`+html.EscapeString(link)+`">`+html.EscapeString(link)+`</a>`,
	)

	return mailer.Email{
		To:      invitation.Email,
		Subject: subject,
		Text:    text,
		HTML:    htmlBody,
	}
}

// sendInvitation mengirim email undangan untuk workspace terkait.
func (h *Handler) sendInvitation(ctx context.Context, lang string, invitation *WorkspaceInvitation) error {
	// Workspace dan undangan disimpan pada tenant owner, bukan control database.
	service, err := h.serviceForInvitation(invitation.ID)
	if err != nil {
		return err
	}
	workspace, err := service.GetWorkspace(invitation.InvitedByID, invitation.WorkspaceID)
	if err != nil {
		return err
	}
	return sendInvitationEmail(ctx, buildInvitationEmail(h.baseURL, lang, workspace.Name, invitation))
}
