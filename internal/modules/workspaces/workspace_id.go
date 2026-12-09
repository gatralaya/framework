// Package workspaces — identitas tenant pada ID workspace.
package workspaces

import (
	"encoding/base64"
	"errors"
	"strings"

	appid "github.com/gatralaya/framework/internal/framework/id"
)

const workspaceIDVersion = "w1"
const invitationIDVersion = "i1"

var errInvalidWorkspaceID = errors.New("invalid workspace ID")

// NewWorkspaceID creates a workspace ID with its tenant owner embedded.
func NewWorkspaceID(ownerID string) (string, error) {
	localID, err := appid.NewULID()
	if err != nil {
		return "", err
	}
	return ownerScopedID(workspaceIDVersion, ownerID, localID)
}

// OwnerIDFromWorkspaceID extracts the owner ID used to locate the tenant DB.
func OwnerIDFromWorkspaceID(id string) (string, error) {
	return ownerIDFromScopedID(workspaceIDVersion, id)
}

// NewInvitationID creates an invitation ID with its workspace tenant owner embedded.
func NewInvitationID(ownerID string) (string, error) {
	localID, err := appid.NewULID()
	if err != nil {
		return "", err
	}
	return ownerScopedID(invitationIDVersion, ownerID, localID)
}

// OwnerIDFromInvitationID extracts the owner ID used to locate the tenant DB.
func OwnerIDFromInvitationID(id string) (string, error) {
	return ownerIDFromScopedID(invitationIDVersion, id)
}

func ownerIDFromScopedID(version, id string) (string, error) {
	parts := strings.Split(id, ".")
	if len(parts) != 3 || parts[0] != version {
		return "", errInvalidWorkspaceID
	}
	ownerID, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil ||
		len(ownerID) == 0 ||
		base64.RawURLEncoding.EncodeToString(ownerID) != parts[1] ||
		strings.TrimSpace(string(ownerID)) != string(ownerID) {
		return "", errInvalidWorkspaceID
	}
	localID, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(localID) == 0 || base64.RawURLEncoding.EncodeToString(localID) != parts[2] {
		return "", errInvalidWorkspaceID
	}
	return string(ownerID), nil
}

func ownerScopedID(version, ownerID, localID string) (string, error) {
	if strings.TrimSpace(ownerID) == "" || strings.TrimSpace(localID) == "" {
		return "", errInvalidWorkspaceID
	}
	return version + "." +
		base64.RawURLEncoding.EncodeToString([]byte(ownerID)) + "." +
		base64.RawURLEncoding.EncodeToString([]byte(localID)), nil
}
