// Package workspaces — lapisan penyimpanan collection store untuk workspace.
package workspaces

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	appid "github.com/gatralaya/framework/internal/framework/id"
)

const (
	workspacesCollection           = "workspace_records"
	workspaceMembersCollection     = "workspace_memberships"
	workspaceInvitationsCollection = "workspace_invitations_v2"
	workspaceRefsCollection        = "workspace_refs"
	taskItemsCollection            = "task_items"
	taskGroupsCollection           = "task_groups_v2"
	taskSettingsCollection         = "task_settings_v2"
	taskCountersCollection         = "task_counters"
	taskStatusOutboxCollection     = "task_status_outbox"
	taskStatusProcessedCollection  = "task_status_processed"
	taskStatusTaskStateCollection  = "task_status_task_state"
	taskStatusDailyCollection      = "task_status_daily"
	taskStatusProjectionCollection = "task_status_projection"
	jsonContentType                = "application/json"
)

var workspaceCollectionSpecs = []collectionstore.CollectionSpec{
	{
		Name:      workspacesCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "tenant_owner_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "name", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "type", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "created_by_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "created_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "updated_at", Type: collectionstore.FieldText, Required: true},
		},
	},
	{
		Name:      workspaceMembersCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "user_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "role", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "joined_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
		},
		Indexes: []collectionstore.IndexSpec{
			{Fields: []string{"workspace_id", "user_id"}, Unique: true},
		},
	},
	{
		Name:      workspaceInvitationsCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "email", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "email_norm", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "invited_by_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "token_hash", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "status", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "expires_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "created_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
		},
		Indexes: []collectionstore.IndexSpec{
			{Fields: []string{"workspace_id", "email_norm", "status"}},
			{Fields: []string{"workspace_id", "status", "created_at"}},
		},
	},
	{
		Name:      workspaceRefsCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "owner_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "user_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "created_at", Type: collectionstore.FieldText, Required: true},
		},
		Indexes: []collectionstore.IndexSpec{
			{Fields: []string{"workspace_id", "user_id"}, Unique: true},
			{Fields: []string{"user_id", "owner_id"}},
		},
	},
}

// Repository mengakses workspace dan membership melalui collection store.
type Repository struct {
	db        *sql.DB
	store     *collectionstore.Store
	userDB    *sql.DB
	userStore *collectionstore.Store
	release   func()
}

// Release mengembalikan pinjaman handle tenant setelah request selesai.
func (r *Repository) Release() {
	if r != nil && r.release != nil {
		release := r.release
		r.release = nil
		release()
	}
}

// NewRepository membuat repository workspace untuk satu tenant.
func NewRepository(db *sql.DB) *Repository {
	key := defaultTenantEncryptionKey()
	return &Repository{
		db:        db,
		store:     collectionstore.New(db, collectionstore.WithEncryptionKey(key)),
		userDB:    db,
		userStore: collectionstore.New(db, collectionstore.WithEncryptionKey(key)),
	}
}

func defaultTenantEncryptionKey() []byte {
	if value := os.Getenv("GATRA_USER_DB_MASTER_KEY"); value != "" {
		if key, err := base64.StdEncoding.DecodeString(value); err == nil && len(key) > 0 {
			return key
		}
	}
	return []byte("gatra-dev-tenant-key")
}

// WithUserDB mengatur collection users yang menjadi sumber identitas pengguna.
func (r *Repository) WithUserDB(db *sql.DB) *Repository {
	if db != nil {
		r.userDB = db
		r.userStore = collectionstore.New(db)
	}
	return r
}

// WithStore menetapkan collection store yang dipakai repository, termasuk kunci
// enkripsi pengguna dari TenantHandle.Store.
func (r *Repository) WithStore(store *collectionstore.Store) *Repository {
	if store != nil {
		r.store = store
	}
	return r
}

// DB mengembalikan database yang digunakan oleh collection store.
func (r *Repository) DB() *sql.DB {
	return r.db
}

// EnsureCollections memastikan seluruh koleksi workspace tersedia.
func (r *Repository) EnsureCollections() error {
	ctx := context.Background()
	for _, spec := range workspaceCollectionSpecs {
		if _, err := r.store.EnsureCollection(ctx, spec); err != nil {
			return fmt.Errorf("ensure collection %s: %w", spec.Name, err)
		}
	}
	return nil
}

// EnsurePersonalWorkspace memastikan pengguna memiliki workspace personal.
func (r *Repository) EnsurePersonalWorkspace(userID, now string) (*Workspace, error) {
	if err := r.EnsureCollections(); err != nil {
		return nil, err
	}
	ctx := context.Background()
	var workspace *Workspace
	err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		records, err := tx.Search(ctx, workspacesCollection, collectionstore.SearchOptions{
			Filters: []collectionstore.Filter{
				{Field: "created_by_id", Op: collectionstore.OpEqual, Value: userID},
				{Field: "type", Op: collectionstore.OpEqual, Value: WorkspaceTypePersonal},
			},
			Limit: 2,
		})
		if err != nil {
			return err
		}
		if len(records.Documents) > 1 {
			return fmt.Errorf("multiple personal workspaces found for user %q", userID)
		}
		if len(records.Documents) == 1 {
			workspace, err = decodeWorkspace(&records.Documents[0])
			if err != nil {
				return err
			}
			workspace.Role = RoleOwner
			return insertMembershipIfMissing(ctx, tx, workspace.ID, userID, RoleOwner, now)
		}

		id, err := NewWorkspaceID(userID)
		if err != nil {
			return err
		}
		workspace = &Workspace{
			ID:          id,
			Name:        "Personal",
			Type:        WorkspaceTypePersonal,
			Role:        RoleOwner,
			CreatedByID: userID,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		if err := insertWorkspace(ctx, tx, workspace, userID); err != nil {
			return err
		}
		return insertMembershipIfMissing(ctx, tx, workspace.ID, userID, RoleOwner, now)
	})
	if err != nil {
		return nil, err
	}
	return workspace, nil
}

// EnsureStarterWorkspaces membuat beberapa workspace bersama secara idempoten
// untuk keperluan capture/demo. Fungsi ini tidak membuat task atau sprint.
func (r *Repository) EnsureStarterWorkspaces(ctx context.Context, ownerID, now string) error {
	if err := r.EnsureCollections(); err != nil {
		return err
	}
	names := []string{"Tim Produk", "Proyek Alpha", "Riset Pengguna"}
	return r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		for i, name := range names {
			seedKey := fmt.Sprintf("capture_workspace_v%d", i+1)
			id, err := starterWorkspaceID(ownerID, seedKey)
			if err != nil {
				return err
			}
			if existing, err := r.getWorkspaceTx(ctx, tx, id); err == nil && existing != nil {
				continue
			} else if err != nil {
				return err
			}
			workspace := &Workspace{
				ID:          id,
				Name:        name,
				Type:        WorkspaceTypeShared,
				Role:        RoleOwner,
				CreatedByID: ownerID,
				CreatedAt:   now,
				UpdatedAt:   now,
			}
			if err := insertWorkspace(ctx, tx, workspace, ownerID); err != nil {
				return err
			}
			if err := insertMembershipIfMissing(ctx, tx, id, ownerID, RoleOwner, now); err != nil {
				return err
			}
		}
		return nil
	})
}

func starterWorkspaceID(ownerID, seedKey string) (string, error) {
	return ownerScopedID(workspaceIDVersion, ownerID, seedKey)
}

// GetPersonalWorkspace mencari workspace personal milik pengguna.
func (r *Repository) GetPersonalWorkspace(userID string) (*Workspace, error) {
	records, err := r.search(ctxBackground(), workspacesCollection, []collectionstore.Filter{
		{Field: "created_by_id", Op: collectionstore.OpEqual, Value: userID},
		{Field: "type", Op: collectionstore.OpEqual, Value: WorkspaceTypePersonal},
	}, 2)
	if errors.Is(err, collectionstore.ErrCollectionFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		workspace, err := decodeWorkspace(&record)
		if err != nil {
			return nil, err
		}
		role, exists, err := r.GetMembership(workspace.ID, userID)
		if err != nil {
			return nil, err
		}
		if exists {
			workspace.Role = role
			return workspace, nil
		}
	}
	return nil, nil
}

// ListWorkspacesForUser mengembalikan workspace yang memiliki membership kanonis di tenant ini.
func (r *Repository) ListWorkspacesForUser(userID string) ([]Workspace, error) {
	records, err := r.search(ctxBackground(), workspaceMembersCollection, []collectionstore.Filter{
		{Field: "user_id", Op: collectionstore.OpEqual, Value: userID},
	}, 0)
	if errors.Is(err, collectionstore.ErrCollectionFound) {
		return []Workspace{}, nil
	}
	if err != nil {
		return nil, err
	}
	workspaceIDs := make([]string, 0, len(records))
	roles := make(map[string]string, len(records))
	for _, record := range records {
		workspaceID, _ := record.Metadata["workspace_id"].(string)
		role, _ := record.Metadata["role"].(string)
		if workspaceID != "" {
			workspaceIDs = append(workspaceIDs, workspaceID)
			roles[workspaceID] = role
		}
	}
	workspaces := make([]Workspace, 0, len(workspaceIDs))
	for _, workspaceID := range workspaceIDs {
		workspace, err := r.GetWorkspace(workspaceID)
		if err != nil {
			return nil, err
		}
		if workspace == nil {
			continue
		}
		workspace.Role = roles[workspaceID]
		workspaces = append(workspaces, *workspace)
	}
	sort.Slice(workspaces, func(i, j int) bool {
		left, right := workspaces[i], workspaces[j]
		if left.Type != right.Type {
			return left.Type == WorkspaceTypePersonal
		}
		if !strings.EqualFold(left.Name, right.Name) {
			return strings.ToLower(left.Name) < strings.ToLower(right.Name)
		}
		return left.CreatedAt < right.CreatedAt
	})
	return workspaces, nil
}

// GetWorkspaceForUser mencari workspace yang dapat diakses pengguna.
func (r *Repository) GetWorkspaceForUser(workspaceID, userID string) (*Workspace, error) {
	tenantOwnerID, err := OwnerIDFromWorkspaceID(workspaceID)
	if err != nil {
		return nil, nil
	}
	workspace, err := r.GetWorkspace(workspaceID)
	if err != nil || workspace == nil {
		return workspace, err
	}
	ownerRecord, err := r.store.Get(ctxBackground(), workspacesCollection, workspaceID)
	if err != nil {
		return nil, err
	}
	if owner, _ := ownerRecord.Metadata["tenant_owner_id"].(string); owner != tenantOwnerID {
		return nil, nil
	}
	role, exists, err := r.GetMembership(workspaceID, userID)
	if err != nil || !exists {
		return nil, err
	}
	workspace.Role = role
	return workspace, nil
}

// GetWorkspace mencari workspace tanpa memeriksa membership.
func (r *Repository) GetWorkspace(workspaceID string) (*Workspace, error) {
	if _, err := OwnerIDFromWorkspaceID(workspaceID); err != nil {
		return nil, nil
	}
	record, err := r.store.Get(ctxBackground(), workspacesCollection, workspaceID)
	if errors.Is(err, collectionstore.ErrDocumentFound) || errors.Is(err, collectionstore.ErrCollectionFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return decodeWorkspace(record)
}

// CreateSharedWorkspace membuat workspace bersama dengan pemanggil sebagai owner.
func (r *Repository) CreateSharedWorkspace(creatorID, name, now string) (*Workspace, error) {
	if err := r.EnsureCollections(); err != nil {
		return nil, err
	}
	id, err := NewWorkspaceID(creatorID)
	if err != nil {
		return nil, err
	}
	workspace := &Workspace{
		ID:          id,
		Name:        name,
		Type:        WorkspaceTypeShared,
		Role:        RoleOwner,
		CreatedByID: creatorID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	ctx := ctxBackground()
	err = r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		if err := insertWorkspace(ctx, tx, workspace, creatorID); err != nil {
			return err
		}
		return insertMembershipIfMissing(ctx, tx, workspace.ID, creatorID, RoleOwner, now)
	})
	return workspace, err
}

// RenameWorkspace mengganti nama workspace.
func (r *Repository) RenameWorkspace(workspaceID, name, now string) (*Workspace, error) {
	workspace, err := r.GetWorkspace(workspaceID)
	if err != nil || workspace == nil {
		return nil, err
	}
	workspace.Name = name
	workspace.UpdatedAt = now
	if err := r.updateWorkspace(workspace, nil); err != nil {
		return nil, err
	}
	return workspace, nil
}

// DeleteWorkspace menghapus workspace beserta data koleksi yang menggunakannya.
func (r *Repository) DeleteWorkspace(workspaceID string) error {
	ctx := ctxBackground()
	return r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		for _, collection := range []string{
			taskItemsCollection,
			taskGroupsCollection,
			taskSettingsCollection,
			taskCountersCollection,
			taskStatusOutboxCollection,
			taskStatusProcessedCollection,
			taskStatusTaskStateCollection,
			taskStatusDailyCollection,
			taskStatusProjectionCollection,
			workspaceInvitationsCollection,
			workspaceMembersCollection,
			workspaceRefsCollection,
		} {
			if err := deleteWorkspaceDocuments(ctx, tx, r.store, collection, workspaceID); err != nil {
				return err
			}
		}
		if err := tx.Delete(ctx, workspacesCollection, workspaceID); err != nil {
			if errors.Is(err, collectionstore.ErrDocumentFound) {
				return ErrWorkspaceNotFound
			}
			return err
		}
		return nil
	})
}

// ListWorkspaceMembers mengembalikan anggota aktif sebuah workspace.
func (r *Repository) ListWorkspaceMembers(workspaceID string) ([]WorkspaceMember, error) {
	records, err := r.search(ctxBackground(), workspaceMembersCollection, []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
	}, 0)
	if err != nil {
		if errors.Is(err, collectionstore.ErrCollectionFound) {
			return []WorkspaceMember{}, nil
		}
		return nil, err
	}
	members := make([]WorkspaceMember, 0, len(records))
	ids := make([]string, 0, len(records))
	for _, record := range records {
		member, err := decodeWorkspaceMember(&record)
		if err != nil {
			return nil, err
		}
		members = append(members, member)
		ids = append(ids, member.ID)
	}
	refs, err := r.usersByIDs(ids)
	if err != nil {
		return nil, err
	}
	for i := range members {
		members[i].Email = refs[members[i].ID].Email
	}
	sort.Slice(members, func(i, j int) bool {
		if members[i].Role != members[j].Role {
			return members[i].Role == RoleOwner
		}
		if members[i].JoinedAt != members[j].JoinedAt {
			return members[i].JoinedAt < members[j].JoinedAt
		}
		return members[i].ID < members[j].ID
	})
	return members, nil
}

// GetMembership mengembalikan role pengguna pada workspace.
func (r *Repository) GetMembership(workspaceID, userID string) (string, bool, error) {
	records, err := r.search(ctxBackground(), workspaceMembersCollection, []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
		{Field: "user_id", Op: collectionstore.OpEqual, Value: userID},
	}, 1)
	if errors.Is(err, collectionstore.ErrCollectionFound) || len(records) == 0 {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	role, _ := records[0].Metadata["role"].(string)
	return role, role != "", nil
}

// RemoveWorkspaceMember mengeluarkan anggota dan membersihkan assignment-nya.
func (r *Repository) RemoveWorkspaceMember(workspaceID, userID, now string) error {
	ctx := ctxBackground()
	return r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		record, err := r.findMembershipTx(ctx, tx, workspaceID, userID)
		if err != nil {
			return err
		}
		if record == nil {
			return ErrMemberNotFound
		}
		role, _ := record.Metadata["role"].(string)
		if role == RoleOwner {
			return ErrCannotRemoveOwner
		}
		if err := tx.Delete(ctx, workspaceMembersCollection, record.ID); err != nil {
			return err
		}
		return r.clearTaskAssignmentTx(ctx, tx, workspaceID, userID, now)
	})
}

// TransferWorkspaceOwnership memindahkan role owner ke anggota lain.
func (r *Repository) TransferWorkspaceOwnership(workspaceID, currentOwnerID, targetID, now string) error {
	if currentOwnerID == targetID {
		return ErrInvalidTransferTarget
	}
	ctx := ctxBackground()
	return r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		current, err := r.findMembershipTx(ctx, tx, workspaceID, currentOwnerID)
		if err != nil {
			return err
		}
		if current == nil {
			return ErrForbidden
		}
		currentRole, _ := current.Metadata["role"].(string)
		if currentRole != RoleOwner {
			return ErrForbidden
		}
		target, err := r.findMembershipTx(ctx, tx, workspaceID, targetID)
		if err != nil {
			return err
		}
		if target == nil {
			return ErrMemberNotFound
		}
		if err := r.updateMembershipTx(ctx, tx, target, RoleOwner); err != nil {
			return err
		}
		if err := r.updateMembershipTx(ctx, tx, current, RoleMember); err != nil {
			return err
		}
		workspace, err := r.getWorkspaceTx(ctx, tx, workspaceID)
		if err != nil || workspace == nil {
			if err == nil {
				return ErrWorkspaceNotFound
			}
			return err
		}
		workspace.CreatedByID = targetID
		workspace.UpdatedAt = now
		return r.updateWorkspaceTx(ctx, tx, workspace, nil)
	})
}

// CreateOrReplaceInvitation menyimpan atau memperbarui undangan pending.
func (r *Repository) CreateOrReplaceInvitation(
	workspaceID, email, invitedByID, tokenHash, expiresAt, now string,
) (*WorkspaceInvitation, error) {
	emailNorm := strings.ToLower(strings.TrimSpace(email))
	ctx := ctxBackground()
	var invitation *WorkspaceInvitation
	err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		records, err := searchAllTx(ctx, tx, workspaceInvitationsCollection, []collectionstore.Filter{
			{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
			{Field: "email_norm", Op: collectionstore.OpEqual, Value: emailNorm},
			{Field: "status", Op: collectionstore.OpEqual, Value: InvitationPending},
		})
		if err != nil {
			return err
		}
		if len(records) > 0 {
			invitation, err = decodeInvitation(&records[0])
			if err != nil {
				return err
			}
			invitation.Email = email
			invitation.InvitedByID = invitedByID
			invitation.TokenHash = tokenHash
			invitation.ExpiresAt = expiresAt
			invitation.CreatedAt = now
			return updateInvitation(ctx, tx, invitation)
		}
		ownerID, err := OwnerIDFromWorkspaceID(workspaceID)
		if err != nil {
			return err
		}
		invitationID, err := NewInvitationID(ownerID)
		if err != nil {
			return err
		}
		invitation = &WorkspaceInvitation{
			ID:          invitationID,
			WorkspaceID: workspaceID,
			Email:       email,
			InvitedByID: invitedByID,
			TokenHash:   tokenHash,
			Status:      InvitationPending,
			ExpiresAt:   expiresAt,
			CreatedAt:   now,
		}
		return insertInvitation(ctx, tx, invitation)
	})
	if err != nil {
		return nil, err
	}
	invitation.Token = ""
	return invitation, nil
}

// PendingInvitationByEmail mencari undangan pending untuk alamat email.
func (r *Repository) PendingInvitationByEmail(workspaceID, email string) (*WorkspaceInvitation, error) {
	records, err := r.search(ctxBackground(), workspaceInvitationsCollection, []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
		{Field: "email_norm", Op: collectionstore.OpEqual, Value: strings.ToLower(strings.TrimSpace(email))},
		{Field: "status", Op: collectionstore.OpEqual, Value: InvitationPending},
	}, 0)
	if err != nil {
		if errors.Is(err, collectionstore.ErrCollectionFound) {
			return nil, nil
		}
		return nil, err
	}
	if len(records) == 0 {
		return nil, nil
	}
	return decodeInvitation(&records[0])
}

// ListPendingInvitations mengembalikan undangan pending untuk owner.
func (r *Repository) ListPendingInvitations(workspaceID string) ([]WorkspaceInvitation, error) {
	records, err := r.search(ctxBackground(), workspaceInvitationsCollection, []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
		{Field: "status", Op: collectionstore.OpEqual, Value: InvitationPending},
	}, 0)
	if err != nil {
		if errors.Is(err, collectionstore.ErrCollectionFound) {
			return []WorkspaceInvitation{}, nil
		}
		return nil, err
	}
	invitations := make([]WorkspaceInvitation, 0, len(records))
	for _, record := range records {
		invitation, err := decodeInvitation(&record)
		if err != nil {
			return nil, err
		}
		invitations = append(invitations, *invitation)
	}
	sort.Slice(invitations, func(i, j int) bool {
		if invitations[i].CreatedAt != invitations[j].CreatedAt {
			return invitations[i].CreatedAt > invitations[j].CreatedAt
		}
		return invitations[i].ID < invitations[j].ID
	})
	if err := r.attachInvitationInviter(invitations); err != nil {
		return nil, err
	}
	return invitations, nil
}

func (r *Repository) attachInvitationInviter(invitations []WorkspaceInvitation) error {
	ids := make([]string, 0, len(invitations))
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
	invitation, err := r.getInvitation(invitationID)
	if err != nil || invitation == nil || invitation.WorkspaceID != workspaceID {
		return nil, err
	}
	return invitation, nil
}

// RevokeInvitation membatalkan undangan pending.
func (r *Repository) RevokeInvitation(workspaceID, invitationID, now string) error {
	ctx := ctxBackground()
	return r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		invitation, err := r.getInvitationTx(ctx, tx, invitationID)
		if err != nil {
			return err
		}
		if invitation == nil || invitation.WorkspaceID != workspaceID || invitation.Status != InvitationPending {
			return ErrInvitationNotFound
		}
		invitation.Status = InvitationRevoked
		return updateInvitation(ctx, tx, invitation)
	})
}

// GetInvitationDetails mengambil undangan, workspace, dan pengundang.
func (r *Repository) GetInvitationDetails(invitationID string) (*InvitationDetails, error) {
	invitation, err := r.getInvitation(invitationID)
	if err != nil || invitation == nil {
		return nil, err
	}
	workspace, err := r.GetWorkspace(invitation.WorkspaceID)
	if err != nil || workspace == nil {
		return nil, err
	}
	details := &InvitationDetails{
		ID:            invitation.ID,
		WorkspaceID:   invitation.WorkspaceID,
		WorkspaceName: workspace.Name,
		Email:         invitation.Email,
		Status:        invitation.Status,
		ExpiresAt:     invitation.ExpiresAt,
	}
	details.InvitedBy, err = r.UserByID(invitation.InvitedByID)
	if err != nil {
		return nil, err
	}
	return details, nil
}

// AcceptInvitation menandai undangan diterima dan menambahkan membership.
func (r *Repository) AcceptInvitation(
	invitationID, tokenHash, userID, userEmail, now string,
) (*Workspace, error) {
	ctx := ctxBackground()
	var accepted *Workspace
	err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		invitation, err := r.getInvitationTx(ctx, tx, invitationID)
		if err != nil {
			return err
		}
		if invitation == nil || tokenHash == "" || invitation.TokenHash != tokenHash ||
			!strings.EqualFold(invitation.Email, userEmail) {
			return ErrInvitationNotFound
		}
		if invitation.Status != InvitationPending {
			return ErrInvitationNotPending
		}
		if invitation.ExpiresAt <= now {
			invitation.Status = InvitationExpired
			if err := updateInvitation(ctx, tx, invitation); err != nil {
				return err
			}
			accepted = nil
			return ErrInvitationExpired
		}
		if err := insertMembershipIfMissing(ctx, tx, invitation.WorkspaceID, userID, RoleMember, now); err != nil {
			return err
		}
		invitation.Status = InvitationAccepted
		if err := updateInvitation(ctx, tx, invitation); err != nil {
			return err
		}
		accepted, err = r.getWorkspaceTx(ctx, tx, invitation.WorkspaceID)
		if err != nil {
			return err
		}
		if accepted == nil {
			return ErrWorkspaceNotFound
		}
		accepted.Role = RoleMember
		return nil
	})
	if errors.Is(err, ErrInvitationExpired) {
		if persistErr := r.updateInvitationExpiry(invitationID, now); persistErr != nil {
			return nil, persistErr
		}
	}
	return accepted, err
}

// InvitationTokenHash mengembalikan hash token untuk validasi resend/cooldown.
func (r *Repository) InvitationTokenHash(invitationID string) (string, error) {
	invitation, err := r.getInvitation(invitationID)
	if err != nil || invitation == nil {
		if err == nil {
			return "", collectionstore.ErrDocumentFound
		}
		return "", err
	}
	return invitation.TokenHash, nil
}

// PutWorkspaceRef menyimpan proyeksi discovery non-kanonis pada tenant member.
func (r *Repository) PutWorkspaceRef(userID, ownerID, workspaceID, now string) error {
	if err := r.EnsureCollections(); err != nil {
		return err
	}
	ctx := ctxBackground()
	ref := workspaceRef{WorkspaceID: workspaceID, OwnerID: ownerID, UserID: userID, CreatedAt: now}
	payload, err := json.Marshal(ref)
	if err != nil {
		return err
	}
	doc := collectionstore.Document{
		ID:          workspaceID,
		Payload:     payload,
		ContentType: jsonContentType,
		Metadata: map[string]any{
			"workspace_id": workspaceID,
			"owner_id":     ownerID,
			"user_id":      userID,
			"created_at":   now,
		},
	}
	_, err = r.store.Get(ctx, workspaceRefsCollection, workspaceID)
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		_, err = r.store.Insert(ctx, workspaceRefsCollection, doc)
		return err
	}
	if err != nil {
		return err
	}
	err = r.store.Update(ctx, workspaceRefsCollection, workspaceID, collectionstore.DocumentPatch{
		Payload: &payload,
		Metadata: map[string]any{
			"workspace_id": workspaceID,
			"owner_id":     ownerID,
			"user_id":      userID,
			"created_at":   now,
		},
	})
	if err == nil {
		return nil
	}
	return err
}

// RemoveWorkspaceRef menghapus proyeksi workspace dari tenant member.
func (r *Repository) RemoveWorkspaceRef(workspaceID string) error {
	err := r.store.Delete(ctxBackground(), workspaceRefsCollection, workspaceID)
	if errors.Is(err, collectionstore.ErrDocumentFound) || errors.Is(err, collectionstore.ErrCollectionFound) {
		return nil
	}
	return err
}

// ListWorkspaceRefs mengembalikan proyeksi workspace tenant ini.
func (r *Repository) ListWorkspaceRefs(userID string) ([]workspaceRef, error) {
	records, err := r.search(ctxBackground(), workspaceRefsCollection, []collectionstore.Filter{
		{Field: "user_id", Op: collectionstore.OpEqual, Value: userID},
	}, 0)
	if errors.Is(err, collectionstore.ErrCollectionFound) {
		return []workspaceRef{}, nil
	}
	if err != nil {
		return nil, err
	}
	refs := make([]workspaceRef, 0, len(records))
	for _, record := range records {
		var ref workspaceRef
		if err := json.Unmarshal(record.Payload, &ref); err != nil {
			return nil, err
		}
		refs = append(refs, ref)
	}
	return refs, nil
}

type workspaceRef struct {
	WorkspaceID string `json:"workspace_id"`
	OwnerID     string `json:"owner_id"`
	UserID      string `json:"user_id"`
	CreatedAt   string `json:"created_at"`
}

func (r *Repository) updateInvitationExpiry(invitationID, now string) error {
	ctx := ctxBackground()
	return r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		invitation, err := r.getInvitationTx(ctx, tx, invitationID)
		if err != nil || invitation == nil {
			return err
		}
		if invitation.Status != InvitationPending || invitation.ExpiresAt > now {
			return nil
		}
		invitation.Status = InvitationExpired
		return updateInvitation(ctx, tx, invitation)
	})
}

func (r *Repository) getInvitation(id string) (*WorkspaceInvitation, error) {
	record, err := r.store.Get(ctxBackground(), workspaceInvitationsCollection, id)
	if errors.Is(err, collectionstore.ErrDocumentFound) || errors.Is(err, collectionstore.ErrCollectionFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return decodeInvitation(record)
}

func (r *Repository) getInvitationTx(ctx context.Context, tx *collectionstore.Tx, id string) (*WorkspaceInvitation, error) {
	record, err := tx.Get(ctx, workspaceInvitationsCollection, id)
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return decodeInvitation(record)
}

func (r *Repository) getWorkspaceTx(ctx context.Context, tx *collectionstore.Tx, id string) (*Workspace, error) {
	record, err := tx.Get(ctx, workspacesCollection, id)
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return decodeWorkspace(record)
}

func (r *Repository) findMembershipTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspaceID, userID string,
) (*collectionstore.Record, error) {
	result, err := tx.Search(ctx, workspaceMembersCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{
			{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
			{Field: "user_id", Op: collectionstore.OpEqual, Value: userID},
		},
		Limit: 1,
	})
	if err != nil {
		return nil, err
	}
	if len(result.Documents) == 0 {
		return nil, nil
	}
	return &result.Documents[0], nil
}

func (r *Repository) updateMembershipTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	record *collectionstore.Record,
	role string,
) error {
	member, err := decodeWorkspaceMember(record)
	if err != nil {
		return err
	}
	member.Role = role
	workspaceID, _ := record.Metadata["workspace_id"].(string)
	payload, err := json.Marshal(struct {
		WorkspaceID string `json:"workspace_id"`
		WorkspaceMember
	}{WorkspaceID: workspaceID, WorkspaceMember: member})
	if err != nil {
		return err
	}
	return tx.Update(ctx, workspaceMembersCollection, record.ID, collectionstore.DocumentPatch{
		Payload: &payload,
		Metadata: map[string]any{
			"workspace_id": workspaceID,
			"user_id":      member.ID,
			"role":         member.Role,
			"joined_at":    member.JoinedAt,
		},
	})
}

func (r *Repository) updateWorkspaceTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspace *Workspace,
	tenantOwnerID *string,
) error {
	ownerID, err := OwnerIDFromWorkspaceID(workspace.ID)
	if err != nil {
		return err
	}
	if tenantOwnerID != nil {
		ownerID = *tenantOwnerID
	}
	return updatePayloadAndMetadata(ctx, tx, workspacesCollection, workspace.ID, workspace, workspaceMetadata(workspace, ownerID))
}

func (r *Repository) updateWorkspace(workspace *Workspace, tenantOwnerID *string) error {
	ctx := ctxBackground()
	return r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		return r.updateWorkspaceTx(ctx, tx, workspace, tenantOwnerID)
	})
}

func (r *Repository) clearTaskAssignmentTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspaceID, userID, now string,
) error {
	records, err := searchAllTx(ctx, tx, taskItemsCollection, []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
		{Field: "assignee_id", Op: collectionstore.OpEqual, Value: userID},
	})
	if errors.Is(err, collectionstore.ErrCollectionFound) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, record := range records {
		var payload map[string]any
		if err := json.Unmarshal(record.Payload, &payload); err != nil {
			return err
		}
		payload["assignee_id"] = nil
		payload["assigned_by_id"] = nil
		payload["assigned_at"] = nil
		payload["updated_at"] = now
		encoded, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		if err := tx.Update(ctx, taskItemsCollection, record.ID, collectionstore.DocumentPatch{
			Payload: &encoded,
			Metadata: map[string]any{
				"assignee_id":    nil,
				"assigned_by_id": nil,
				"assigned_at":    nil,
				"updated_at":     now,
			},
		}); err != nil {
			return err
		}
	}
	return nil
}

func insertWorkspace(ctx context.Context, tx *collectionstore.Tx, workspace *Workspace, tenantOwnerID string) error {
	payload, err := json.Marshal(workspace)
	if err != nil {
		return err
	}
	_, err = tx.Insert(ctx, workspacesCollection, collectionstore.Document{
		ID:          workspace.ID,
		Payload:     payload,
		ContentType: jsonContentType,
		Metadata:    workspaceMetadata(workspace, tenantOwnerID),
	})
	return err
}

func updateInvitation(ctx context.Context, tx *collectionstore.Tx, invitation *WorkspaceInvitation) error {
	metadata, err := invitationMetadata(invitation)
	if err != nil {
		return err
	}
	return updatePayloadAndMetadata(ctx, tx, workspaceInvitationsCollection, invitation.ID, invitation, metadata)
}

func insertInvitation(ctx context.Context, tx *collectionstore.Tx, invitation *WorkspaceInvitation) error {
	metadata, err := invitationMetadata(invitation)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(invitation)
	if err != nil {
		return err
	}
	_, err = tx.Insert(ctx, workspaceInvitationsCollection, collectionstore.Document{
		ID:          invitation.ID,
		Payload:     payload,
		ContentType: jsonContentType,
		Metadata:    metadata,
	})
	return err
}

func invitationMetadata(invitation *WorkspaceInvitation) (map[string]any, error) {
	emailNorm := strings.ToLower(strings.TrimSpace(invitation.Email))
	if emailNorm == "" {
		return nil, ErrInvalidInviteEmail
	}
	return map[string]any{
		"workspace_id":  invitation.WorkspaceID,
		"email":         invitation.Email,
		"email_norm":    emailNorm,
		"invited_by_id": invitation.InvitedByID,
		"token_hash":    invitation.TokenHash,
		"status":        invitation.Status,
		"expires_at":    invitation.ExpiresAt,
		"created_at":    invitation.CreatedAt,
	}, nil
}

func workspaceMetadata(workspace *Workspace, tenantOwnerID string) map[string]any {
	return map[string]any{
		"tenant_owner_id": tenantOwnerID,
		"name":            workspace.Name,
		"type":            workspace.Type,
		"created_by_id":   workspace.CreatedByID,
		"created_at":      workspace.CreatedAt,
		"updated_at":      workspace.UpdatedAt,
	}
}

func insertMembershipIfMissing(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspaceID, userID, role, joinedAt string,
) error {
	result, err := tx.Search(ctx, workspaceMembersCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{
			{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
			{Field: "user_id", Op: collectionstore.OpEqual, Value: userID},
		},
		Limit: 1,
	})
	if err != nil {
		return err
	}
	if len(result.Documents) > 0 {
		return nil
	}
	member := WorkspaceMember{ID: userID, Role: role, JoinedAt: joinedAt}
	payload, err := json.Marshal(struct {
		WorkspaceID string `json:"workspace_id"`
		WorkspaceMember
	}{WorkspaceID: workspaceID, WorkspaceMember: member})
	if err != nil {
		return err
	}
	_, err = tx.Insert(ctx, workspaceMembersCollection, collectionstore.Document{
		ID:          mustID(),
		Payload:     payload,
		ContentType: jsonContentType,
		Metadata: map[string]any{
			"workspace_id": workspaceID,
			"user_id":      userID,
			"role":         role,
			"joined_at":    joinedAt,
		},
	})
	return err
}

func (r *Repository) search(
	ctx context.Context,
	collection string,
	filters []collectionstore.Filter,
	limit int,
) ([]collectionstore.Record, error) {
	if limit > 0 && limit < collectionstore.MaxSearchLimit {
		result, err := r.store.Search(ctx, collection, collectionstore.SearchOptions{Filters: filters, Limit: limit})
		if err != nil {
			return nil, err
		}
		return result.Documents, nil
	}
	return searchAll(ctx, r.store, collection, filters)
}

func searchAll(
	ctx context.Context,
	store *collectionstore.Store,
	collection string,
	filters []collectionstore.Filter,
) ([]collectionstore.Record, error) {
	var records []collectionstore.Record
	cursor := ""
	for {
		result, err := store.Search(ctx, collection, collectionstore.SearchOptions{
			Filters: filters,
			Limit:   collectionstore.MaxSearchLimit,
			Cursor:  cursor,
		})
		if err != nil {
			return nil, err
		}
		records = append(records, result.Documents...)
		if result.NextCursor == "" {
			return records, nil
		}
		cursor = result.NextCursor
	}
}

func searchAllTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	collection string,
	filters []collectionstore.Filter,
) ([]collectionstore.Record, error) {
	var records []collectionstore.Record
	cursor := ""
	for {
		result, err := tx.Search(ctx, collection, collectionstore.SearchOptions{
			Filters: filters,
			Limit:   collectionstore.MaxSearchLimit,
			Cursor:  cursor,
		})
		if err != nil {
			return nil, err
		}
		records = append(records, result.Documents...)
		if result.NextCursor == "" {
			return records, nil
		}
		cursor = result.NextCursor
	}
}

func deleteWorkspaceDocuments(
	ctx context.Context,
	tx *collectionstore.Tx,
	store *collectionstore.Store,
	collection, workspaceID string,
) error {
	if _, err := store.CollectionSchema(ctx, collection); err != nil {
		if errors.Is(err, collectionstore.ErrCollectionFound) {
			return nil
		}
		return err
	}
	_, err := tx.DeleteMany(ctx, collection, []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
	})
	return err
}

func updatePayloadAndMetadata(
	ctx context.Context,
	tx *collectionstore.Tx,
	collection, id string,
	value any,
	metadata map[string]any,
) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return tx.Update(ctx, collection, id, collectionstore.DocumentPatch{
		Payload:  &payload,
		Metadata: metadata,
	})
}

func decodeWorkspace(record *collectionstore.Record) (*Workspace, error) {
	var workspace Workspace
	if err := json.Unmarshal(record.Payload, &workspace); err != nil {
		return nil, err
	}
	workspace.ID = record.ID
	workspace.CreatedByID, _ = record.Metadata["created_by_id"].(string)
	return &workspace, nil
}

func decodeWorkspaceMember(record *collectionstore.Record) (WorkspaceMember, error) {
	var stored struct {
		WorkspaceID string `json:"workspace_id"`
		WorkspaceMember
	}
	if err := json.Unmarshal(record.Payload, &stored); err != nil {
		return WorkspaceMember{}, err
	}
	return stored.WorkspaceMember, nil
}

func decodeInvitation(record *collectionstore.Record) (*WorkspaceInvitation, error) {
	var invitation WorkspaceInvitation
	if err := json.Unmarshal(record.Payload, &invitation); err != nil {
		return nil, err
	}
	invitation.ID = record.ID
	invitation.WorkspaceID, _ = record.Metadata["workspace_id"].(string)
	invitation.InvitedByID, _ = record.Metadata["invited_by_id"].(string)
	invitation.Email, _ = record.Metadata["email"].(string)
	invitation.Status, _ = record.Metadata["status"].(string)
	invitation.ExpiresAt, _ = record.Metadata["expires_at"].(string)
	invitation.CreatedAt, _ = record.Metadata["created_at"].(string)
	invitation.TokenHash, _ = record.Metadata["token_hash"].(string)
	invitation.Token = ""
	return &invitation, nil
}

func ctxBackground() context.Context {
	return context.Background()
}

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
	keys := make([]string, 0, len(unique))
	for id := range unique {
		keys = append(keys, id)
	}
	records, err := r.userStore.BatchGet(ctxBackground(), collectionstore.UsersCollection, keys)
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

// UserByID mengembalikan identitas pengguna dari koleksi users.
func (r *Repository) UserByID(id string) (*UserRef, error) {
	record, err := r.userStore.Get(ctxBackground(), collectionstore.UsersCollection, id)
	if errors.Is(err, collectionstore.ErrDocumentFound) || errors.Is(err, collectionstore.ErrCollectionFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	email, _ := record.Metadata["email"].(string)
	return &UserRef{ID: record.ID, Email: email}, nil
}

// UserByEmail mencari identitas pengguna berdasarkan email ternormalisasi.
func (r *Repository) UserByEmail(email string) (*UserRef, error) {
	result, err := r.userStore.Search(ctxBackground(), collectionstore.UsersCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{{
			Field: "email_norm",
			Op:    collectionstore.OpEqual,
			Value: strings.ToLower(strings.TrimSpace(email)),
		}},
		Limit: 1,
	})
	if errors.Is(err, collectionstore.ErrCollectionFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(result.Documents) == 0 {
		return nil, nil
	}
	record := result.Documents[0]
	refEmail, _ := record.Metadata["email"].(string)
	return &UserRef{ID: record.ID, Email: refEmail}, nil
}

func mustID() string {
	id, err := appid.NewULID()
	if err != nil {
		log.Printf("peringatan generate ULID: %v", err)
		return ""
	}
	return id
}
