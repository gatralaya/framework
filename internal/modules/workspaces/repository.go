// Package workspaces — lapisan penyimpanan SQLite untuk workspace, anggota, dan undangan.
package workspaces

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"strings"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	appid "github.com/gatralaya/framework/internal/framework/id"
)

// Migrations membuat tabel inti workspace. Tabel task dikelola modul tasks.
const Migrations = `
CREATE TABLE IF NOT EXISTS workspaces (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('personal', 'shared')),
    created_by_id TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_workspaces_created_by ON workspaces(created_by_id, type);

CREATE TABLE IF NOT EXISTS workspace_members (
    workspace_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('owner', 'member')),
    joined_at TEXT NOT NULL,
    PRIMARY KEY (workspace_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_workspace_members_user ON workspace_members(user_id, workspace_id);

CREATE TABLE IF NOT EXISTS workspace_invitations (
    id TEXT PRIMARY KEY,
    workspace_id TEXT NOT NULL,
    email TEXT NOT NULL,
    invited_by_id TEXT NOT NULL,
    token_hash TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    expires_at TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_workspace_invitations_workspace
    ON workspace_invitations(workspace_id, status, email);
CREATE INDEX IF NOT EXISTS idx_workspace_invitations_token
    ON workspace_invitations(token_hash);
`

// ApplySchema menerapkan skema workspace di dalam transaksi pemanggil.
func ApplySchema(tx *sql.Tx) error {
	_, err := tx.Exec(Migrations)
	return err
}

// Repository beroperasi pada database tunggal.
type Repository struct {
	db     *sql.DB
	userDB *sql.DB
}

// NewRepository membuat repository workspace.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db, userDB: db}
}

// WithUserDB mengatur database sumber data pengguna (mis. control DB pada mode tenant).
func (r *Repository) WithUserDB(db *sql.DB) *Repository {
	if db != nil {
		r.userDB = db
	}
	return r
}

// DB mengembalikan koneksi database untuk modul lain yang perlu berbagi transaksi.
func (r *Repository) DB() *sql.DB {
	return r.db
}

// RunMigrations menerapkan skema workspace secara idempoten.
func (r *Repository) RunMigrations() error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := ApplySchema(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// EnsurePersonalWorkspaceTx memastikan pengguna memiliki workspace personal.
func EnsurePersonalWorkspaceTx(tx *sql.Tx, userID, now string) (*Workspace, error) {
	var workspace Workspace
	err := tx.QueryRow(`
		SELECT w.id, w.name, w.type, w.created_by_id, w.created_at, w.updated_at
		FROM workspaces AS w
		JOIN workspace_members AS m ON m.workspace_id = w.id
		WHERE w.type = 'personal' AND m.user_id = ? AND m.role = 'owner'
		LIMIT 1
	`, userID).Scan(
		&workspace.ID,
		&workspace.Name,
		&workspace.Type,
		&workspace.CreatedByID,
		&workspace.CreatedAt,
		&workspace.UpdatedAt,
	)
	if err == nil {
		workspace.Role = RoleOwner
		return &workspace, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}

	// Bisa terjadi bila workspace personal ada tetapi membership belum ada.
	if err := tx.QueryRow(`
		SELECT id, name, type, created_by_id, created_at, updated_at
		FROM workspaces
		WHERE type = 'personal' AND created_by_id = ?
		LIMIT 1
	`, userID).Scan(
		&workspace.ID,
		&workspace.Name,
		&workspace.Type,
		&workspace.CreatedByID,
		&workspace.CreatedAt,
		&workspace.UpdatedAt,
	); err == nil {
		if _, err := tx.Exec(`
			INSERT INTO workspace_members (workspace_id, user_id, role, joined_at)
			VALUES (?, ?, 'owner', ?)
			ON CONFLICT(workspace_id, user_id) DO NOTHING
		`, workspace.ID, userID, now); err != nil {
			return nil, err
		}
		workspace.Role = RoleOwner
		return &workspace, nil
	} else if err != sql.ErrNoRows {
		return nil, err
	}

	workspace = Workspace{
		ID:          mustID(),
		Name:        "Personal",
		Type:        WorkspaceTypePersonal,
		Role:        RoleOwner,
		CreatedByID: userID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if _, err := tx.Exec(`
		INSERT INTO workspaces (id, name, type, created_by_id, created_at, updated_at)
		VALUES (?, ?, 'personal', ?, ?, ?)
	`, workspace.ID, workspace.Name, userID, now, now); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`
		INSERT INTO workspace_members (workspace_id, user_id, role, joined_at)
		VALUES (?, ?, 'owner', ?)
	`, workspace.ID, userID, now); err != nil {
		return nil, err
	}
	return &workspace, nil
}

// EnsurePersonalWorkspace memastikan pengguna memiliki workspace personal.
func (r *Repository) EnsurePersonalWorkspace(userID, now string) (*Workspace, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	workspace, err := EnsurePersonalWorkspaceTx(tx, userID, now)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return workspace, nil
}

// GetPersonalWorkspace mencari workspace personal milik pengguna.
func (r *Repository) GetPersonalWorkspace(userID string) (*Workspace, error) {
	var workspace Workspace
	err := r.db.QueryRow(`
		SELECT w.id, w.name, w.type, w.created_by_id, w.created_at, w.updated_at, m.role
		FROM workspaces AS w
		JOIN workspace_members AS m ON m.workspace_id = w.id
		WHERE w.type = 'personal' AND m.user_id = ?
		LIMIT 1
	`, userID).Scan(
		&workspace.ID,
		&workspace.Name,
		&workspace.Type,
		&workspace.CreatedByID,
		&workspace.CreatedAt,
		&workspace.UpdatedAt,
		&workspace.Role,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &workspace, nil
}

// ListWorkspacesForUser mengembalikan workspace yang diikuti beserta role pemanggil.
func (r *Repository) ListWorkspacesForUser(userID string) ([]Workspace, error) {
	rows, err := r.db.Query(`
		SELECT w.id, w.name, w.type, w.created_by_id, w.created_at, w.updated_at, m.role
		FROM workspaces AS w
		JOIN workspace_members AS m ON m.workspace_id = w.id
		WHERE m.user_id = ?
		ORDER BY CASE w.type WHEN 'personal' THEN 0 ELSE 1 END, w.name COLLATE NOCASE, w.created_at
	`, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var workspaces []Workspace
	for rows.Next() {
		var workspace Workspace
		if err := rows.Scan(
			&workspace.ID,
			&workspace.Name,
			&workspace.Type,
			&workspace.CreatedByID,
			&workspace.CreatedAt,
			&workspace.UpdatedAt,
			&workspace.Role,
		); err != nil {
			return nil, err
		}
		workspaces = append(workspaces, workspace)
	}
	return workspaces, rows.Err()
}

// GetWorkspaceForUser mencari workspace yang dapat diakses pengguna.
func (r *Repository) GetWorkspaceForUser(workspaceID, userID string) (*Workspace, error) {
	var workspace Workspace
	err := r.db.QueryRow(`
		SELECT w.id, w.name, w.type, w.created_by_id, w.created_at, w.updated_at, m.role
		FROM workspaces AS w
		JOIN workspace_members AS m ON m.workspace_id = w.id
		WHERE w.id = ? AND m.user_id = ?
	`, workspaceID, userID).Scan(
		&workspace.ID,
		&workspace.Name,
		&workspace.Type,
		&workspace.CreatedByID,
		&workspace.CreatedAt,
		&workspace.UpdatedAt,
		&workspace.Role,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &workspace, nil
}

// GetWorkspace mencari workspace tanpa memeriksa anggota.
func (r *Repository) GetWorkspace(workspaceID string) (*Workspace, error) {
	var workspace Workspace
	err := r.db.QueryRow(`
		SELECT id, name, type, created_by_id, created_at, updated_at
		FROM workspaces WHERE id = ?
	`, workspaceID).Scan(
		&workspace.ID,
		&workspace.Name,
		&workspace.Type,
		&workspace.CreatedByID,
		&workspace.CreatedAt,
		&workspace.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &workspace, nil
}

// CreateSharedWorkspace membuat workspace bersama dengan pemanggil sebagai owner.
func (r *Repository) CreateSharedWorkspace(creatorID, name, now string) (*Workspace, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	workspace := Workspace{
		ID:          mustID(),
		Name:        name,
		Type:        WorkspaceTypeShared,
		Role:        RoleOwner,
		CreatedByID: creatorID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if _, err := tx.Exec(`
		INSERT INTO workspaces (id, name, type, created_by_id, created_at, updated_at)
		VALUES (?, ?, 'shared', ?, ?, ?)
	`, workspace.ID, name, creatorID, now, now); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`
		INSERT INTO workspace_members (workspace_id, user_id, role, joined_at)
		VALUES (?, ?, 'owner', ?)
	`, workspace.ID, creatorID, now); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &workspace, nil
}

// RenameWorkspace mengganti nama workspace.
func (r *Repository) RenameWorkspace(workspaceID, name, now string) (*Workspace, error) {
	if _, err := r.db.Exec(
		`UPDATE workspaces SET name = ?, updated_at = ? WHERE id = ?`,
		name, now, workspaceID,
	); err != nil {
		return nil, err
	}
	return r.GetWorkspace(workspaceID)
}

// DeleteWorkspace menghapus workspace beserta data task dan keanggotaannya.
func (r *Repository) DeleteWorkspace(workspaceID string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, table := range []string{"tasks", "task_groups", "task_settings"} {
		if err := deleteWorkspaceRows(tx, table, workspaceID); err != nil {
			return err
		}
	}
	for _, statement := range []string{
		`DELETE FROM workspace_invitations WHERE workspace_id = ?`,
		`DELETE FROM workspace_members WHERE workspace_id = ?`,
		`DELETE FROM workspaces WHERE id = ?`,
	} {
		if _, err := tx.Exec(statement, workspaceID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func deleteWorkspaceRows(tx *sql.Tx, table, workspaceID string) error {
	exists, err := tableExistsTx(tx, table)
	if err != nil || !exists {
		return err
	}
	_, err = tx.Exec(`DELETE FROM `+table+` WHERE workspace_id = ?`, workspaceID)
	return err
}

// ListWorkspaceMembers mengembalikan anggota aktif workspace.
func (r *Repository) ListWorkspaceMembers(workspaceID string) ([]WorkspaceMember, error) {
	rows, err := r.db.Query(`
		SELECT user_id, role, joined_at
		FROM workspace_members
		WHERE workspace_id = ?
		ORDER BY CASE role WHEN 'owner' THEN 0 ELSE 1 END, joined_at, user_id
	`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var members []WorkspaceMember
	var ids []string
	for rows.Next() {
		var member WorkspaceMember
		if err := rows.Scan(&member.ID, &member.Role, &member.JoinedAt); err != nil {
			return nil, err
		}
		members = append(members, member)
		ids = append(ids, member.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	refs, err := r.usersByIDs(ids)
	if err != nil {
		return nil, err
	}
	for i := range members {
		members[i].Email = refs[members[i].ID].Email
	}
	return members, nil
}

// GetMembership mengembalikan role pengguna pada workspace.
func (r *Repository) GetMembership(workspaceID, userID string) (string, bool, error) {
	var role string
	err := r.db.QueryRow(
		`SELECT role FROM workspace_members WHERE workspace_id = ? AND user_id = ?`,
		workspaceID,
		userID,
	).Scan(&role)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", false, nil
		}
		return "", false, err
	}
	return role, true, nil
}

// RemoveWorkspaceMember mengeluarkan anggota dan membersihkan assignment aktifnya.
func (r *Repository) RemoveWorkspaceMember(workspaceID, userID, now string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var role string
	if err := tx.QueryRow(
		`SELECT role FROM workspace_members WHERE workspace_id = ? AND user_id = ?`,
		workspaceID,
		userID,
	).Scan(&role); err != nil {
		if err == sql.ErrNoRows {
			return ErrMemberNotFound
		}
		return err
	}
	if role == RoleOwner {
		return ErrCannotRemoveOwner
	}
	if _, err := tx.Exec(
		`DELETE FROM workspace_members WHERE workspace_id = ? AND user_id = ?`,
		workspaceID,
		userID,
	); err != nil {
		return err
	}
	// Assignment pada anggota yang dikeluarkan dibersihkan secara atomik.
	if exists, err := tableExistsTx(tx, "tasks"); err != nil {
		return err
	} else if exists {
		if _, err := tx.Exec(`
			UPDATE tasks
			SET assignee_id = NULL, assigned_by_id = NULL, assigned_at = NULL, updated_at = ?
			WHERE workspace_id = ? AND assignee_id = ?
		`, now, workspaceID, userID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// TransferWorkspaceOwnership memindahkan role owner ke anggota lain.
func (r *Repository) TransferWorkspaceOwnership(workspaceID, currentOwnerID, targetID, now string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if currentOwnerID == targetID {
		return ErrInvalidTransferTarget
	}
	var currentRole, targetRole string
	if err := tx.QueryRow(
		`SELECT role FROM workspace_members WHERE workspace_id = ? AND user_id = ?`,
		workspaceID, currentOwnerID,
	).Scan(&currentRole); err != nil {
		if err == sql.ErrNoRows {
			return ErrForbidden
		}
		return err
	}
	if currentRole != RoleOwner {
		return ErrForbidden
	}
	if err := tx.QueryRow(
		`SELECT role FROM workspace_members WHERE workspace_id = ? AND user_id = ?`,
		workspaceID, targetID,
	).Scan(&targetRole); err != nil {
		if err == sql.ErrNoRows {
			return ErrMemberNotFound
		}
		return err
	}
	if _, err := tx.Exec(
		`UPDATE workspace_members SET role = 'owner' WHERE workspace_id = ? AND user_id = ?`,
		workspaceID, targetID,
	); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`UPDATE workspace_members SET role = 'member' WHERE workspace_id = ? AND user_id = ?`,
		workspaceID, currentOwnerID,
	); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`UPDATE workspaces SET created_by_id = ?, updated_at = ? WHERE id = ?`,
		targetID, now, workspaceID,
	); err != nil {
		return err
	}
	return tx.Commit()
}

// CreateOrReplaceInvitation menyimpan undangan pending, mengganti token lama bila ada.
func (r *Repository) CreateOrReplaceInvitation(
	workspaceID, email, invitedByID, tokenHash, expiresAt, now string,
) (*WorkspaceInvitation, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var invitationID string
	err = tx.QueryRow(`
		SELECT id FROM workspace_invitations
		WHERE workspace_id = ? AND email = ? COLLATE NOCASE AND status = 'pending'
		ORDER BY created_at DESC LIMIT 1
	`, workspaceID, email).Scan(&invitationID)
	switch err {
	case nil:
		if _, err := tx.Exec(`
			UPDATE workspace_invitations
			SET email = ?, invited_by_id = ?, token_hash = ?, expires_at = ?, created_at = ?, status = 'pending'
			WHERE id = ?
		`, email, invitedByID, tokenHash, expiresAt, now, invitationID); err != nil {
			return nil, err
		}
	case sql.ErrNoRows:
		invitationID = mustID()
		if _, err := tx.Exec(`
			INSERT INTO workspace_invitations (
				id, workspace_id, email, invited_by_id, token_hash, status, expires_at, created_at
			) VALUES (?, ?, ?, ?, ?, 'pending', ?, ?)
		`, invitationID, workspaceID, email, invitedByID, tokenHash, expiresAt, now); err != nil {
			return nil, err
		}
	default:
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &WorkspaceInvitation{
		ID:          invitationID,
		WorkspaceID: workspaceID,
		Email:       email,
		InvitedByID: invitedByID,
		Status:      InvitationPending,
		ExpiresAt:   expiresAt,
		CreatedAt:   now,
	}, nil
}

// PendingInvitationByEmail mencari undangan pending untuk alamat email tertentu.
func (r *Repository) PendingInvitationByEmail(workspaceID, email string) (*WorkspaceInvitation, error) {
	var invitation WorkspaceInvitation
	err := r.db.QueryRow(`
		SELECT id, workspace_id, email, invited_by_id, status, expires_at, created_at
		FROM workspace_invitations
		WHERE workspace_id = ? AND email = ? COLLATE NOCASE AND status = 'pending'
		ORDER BY created_at DESC LIMIT 1
	`, workspaceID, email).Scan(
		&invitation.ID,
		&invitation.WorkspaceID,
		&invitation.Email,
		&invitation.InvitedByID,
		&invitation.Status,
		&invitation.ExpiresAt,
		&invitation.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &invitation, nil
}

// ListPendingInvitations mengembalikan undangan pending untuk owner.
func (r *Repository) ListPendingInvitations(workspaceID string) ([]WorkspaceInvitation, error) {
	rows, err := r.db.Query(`
		SELECT id, workspace_id, email, invited_by_id, status, expires_at, created_at
		FROM workspace_invitations
		WHERE workspace_id = ? AND status = 'pending'
		ORDER BY created_at DESC, id
	`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var invitations []WorkspaceInvitation
	for rows.Next() {
		var invitation WorkspaceInvitation
		if err := rows.Scan(
			&invitation.ID,
			&invitation.WorkspaceID,
			&invitation.Email,
			&invitation.InvitedByID,
			&invitation.Status,
			&invitation.ExpiresAt,
			&invitation.CreatedAt,
		); err != nil {
			return nil, err
		}
		invitations = append(invitations, invitation)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := r.attachInvitationInviter(invitations); err != nil {
		return nil, err
	}
	return invitations, nil
}

func (r *Repository) attachInvitationInviter(invitations []WorkspaceInvitation) error {
	var ids []string
	for _, invitation := range invitations {
		ids = append(ids, invitation.InvitedByID)
	}
	refs, err := r.usersByIDs(ids)
	if err != nil {
		return err
	}
	for i := range invitations {
		ref := refs[invitations[i].InvitedByID]
		invitations[i].InvitedBy = &UserRef{ID: invitations[i].InvitedByID, Email: ref.Email}
	}
	return nil
}

// GetWorkspaceInvitation mengambil undangan berdasarkan workspace dan id.
func (r *Repository) GetWorkspaceInvitation(workspaceID, invitationID string) (*WorkspaceInvitation, error) {
	var invitation WorkspaceInvitation
	err := r.db.QueryRow(`
		SELECT id, workspace_id, email, invited_by_id, status, expires_at, created_at
		FROM workspace_invitations
		WHERE id = ? AND workspace_id = ?
	`, invitationID, workspaceID).Scan(
		&invitation.ID,
		&invitation.WorkspaceID,
		&invitation.Email,
		&invitation.InvitedByID,
		&invitation.Status,
		&invitation.ExpiresAt,
		&invitation.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &invitation, nil
}

// RevokeInvitation membatalkan undangan pending.
func (r *Repository) RevokeInvitation(workspaceID, invitationID, now string) error {
	result, err := r.db.Exec(`
		UPDATE workspace_invitations SET status = 'revoked'
		WHERE id = ? AND workspace_id = ? AND status = 'pending'
	`, invitationID, workspaceID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrInvitationNotFound
	}
	return nil
}

// GetInvitationDetails mengambil undangan beserta nama workspace dan pengundang.
func (r *Repository) GetInvitationDetails(invitationID string) (*InvitationDetails, error) {
	var details InvitationDetails
	var invitedByID string
	err := r.db.QueryRow(`
		SELECT i.id, i.workspace_id, w.name, i.email, i.status, i.expires_at, i.invited_by_id
		FROM workspace_invitations AS i
		JOIN workspaces AS w ON w.id = i.workspace_id
		WHERE i.id = ?
	`, invitationID).Scan(
		&details.ID,
		&details.WorkspaceID,
		&details.WorkspaceName,
		&details.Email,
		&details.Status,
		&details.ExpiresAt,
		&invitedByID,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	if ref, err := r.UserByID(invitedByID); err == nil && ref != nil {
		details.InvitedBy = ref
	} else if err != nil {
		return nil, err
	}
	return &details, nil
}

// AcceptInvitation menandai undangan diterima dan menambahkan anggota.
func (r *Repository) AcceptInvitation(
	invitationID, tokenHash, userID, userEmail, now string,
) (*Workspace, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var invitation WorkspaceInvitation
	var storedHash string
	err = tx.QueryRow(`
		SELECT id, workspace_id, email, invited_by_id, token_hash, status, expires_at, created_at
		FROM workspace_invitations WHERE id = ?
	`, invitationID).Scan(
		&invitation.ID,
		&invitation.WorkspaceID,
		&invitation.Email,
		&invitation.InvitedByID,
		&storedHash,
		&invitation.Status,
		&invitation.ExpiresAt,
		&invitation.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrInvitationNotFound
		}
		return nil, err
	}
	if tokenHash == "" || storedHash != tokenHash || !strings.EqualFold(invitation.Email, userEmail) {
		return nil, ErrInvitationNotFound
	}
	if invitation.Status != InvitationPending {
		return nil, ErrInvitationNotPending
	}
	if invitation.ExpiresAt <= now {
		if _, err := tx.Exec(
			`UPDATE workspace_invitations SET status = 'expired' WHERE id = ?`,
			invitationID,
		); err != nil {
			return nil, err
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return nil, ErrInvitationExpired
	}
	if _, err := tx.Exec(`
		INSERT INTO workspace_members (workspace_id, user_id, role, joined_at)
		VALUES (?, ?, 'member', ?)
		ON CONFLICT(workspace_id, user_id) DO NOTHING
	`, invitation.WorkspaceID, userID, now); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(
		`UPDATE workspace_invitations SET status = 'accepted' WHERE id = ?`,
		invitationID,
	); err != nil {
		return nil, err
	}
	var workspace Workspace
	if err := tx.QueryRow(`
		SELECT w.id, w.name, w.type, w.created_by_id, w.created_at, w.updated_at, m.role
		FROM workspaces AS w
		JOIN workspace_members AS m ON m.workspace_id = w.id
		WHERE w.id = ? AND m.user_id = ?
	`, invitation.WorkspaceID, userID).Scan(
		&workspace.ID,
		&workspace.Name,
		&workspace.Type,
		&workspace.CreatedByID,
		&workspace.CreatedAt,
		&workspace.UpdatedAt,
		&workspace.Role,
	); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &workspace, nil
}

// usersByIDs memuat email pengguna dalam satu query batch bila tabel users ada.
func (r *Repository) usersByIDs(ids []string) (map[string]UserRef, error) {
	refs := make(map[string]UserRef, len(ids))
	unique := make(map[string]bool, len(ids))
	for _, id := range ids {
		if id != "" && !unique[id] {
			unique[id] = true
			refs[id] = UserRef{ID: id}
		}
	}
	if len(unique) == 0 {
		return refs, nil
	}
	store := collectionstore.New(r.userDB)
	keys := make([]string, 0, len(unique))
	for id := range unique {
		keys = append(keys, id)
	}
	records, err := store.BatchGet(context.Background(), collectionstore.UsersCollection, keys)
	if err != nil {
		if errors.Is(err, collectionstore.ErrCollectionFound) {
			return refs, nil
		}
		return nil, err
	}
	for _, record := range records {
		email, _ := record.Metadata["email"].(string)
		refs[record.ID] = UserRef{ID: record.ID, Email: email}
	}
	return refs, nil
}

// UserByID mengembalikan identitas pengguna bila tabel users tersedia.
func (r *Repository) UserByID(id string) (*UserRef, error) {
	refs, err := r.usersByIDs([]string{id})
	if err != nil {
		return nil, err
	}
	ref, ok := refs[id]
	if !ok {
		return nil, nil
	}
	return &ref, nil
}

// UserByEmail mencari identitas pengguna berdasarkan email.
func (r *Repository) UserByEmail(email string) (*UserRef, error) {
	store := collectionstore.New(r.userDB)
	result, err := store.Search(context.Background(), collectionstore.UsersCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{{Field: "email_norm", Op: collectionstore.OpEqual, Value: strings.ToLower(strings.TrimSpace(email))}},
		Limit:   1,
	})
	if err != nil {
		if errors.Is(err, collectionstore.ErrCollectionFound) {
			return nil, nil
		}
		return nil, err
	}
	if len(result.Documents) == 0 {
		return nil, nil
	}
	refEmail, _ := result.Documents[0].Metadata["email"].(string)
	return &UserRef{ID: result.Documents[0].ID, Email: refEmail}, nil
}

func tableExistsTx(tx *sql.Tx, name string) (bool, error) {
	var exists bool
	err := tx.QueryRow(
		`SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?)`,
		name,
	).Scan(&exists)
	return exists, err
}

func mustID() string {
	id, err := appid.NewULID()
	if err != nil {
		log.Printf("peringatan generate ULID: %v", err)
		return ""
	}
	return id
}
