// Package workspaces — logika bisnis workspace, anggota, dan undangan.
package workspaces

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log"
	"net/mail"
	"os"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
)

// Service mengkoordinasikan repository workspace.
type Service struct {
	repo *Repository
}

// Release mengembalikan pinjaman handle tenant setelah request selesai.
func (s *Service) Release() {
	if s != nil && s.repo != nil {
		s.repo.Release()
	}
}

// NewService membuat service workspace.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Now mengembalikan waktu UTC RFC3339 (dapat di-override untuk tes).
var Now = func() string { return time.Now().UTC().Format(time.RFC3339) }

// InvitationTTL adalah masa berlaku undangan workspace.
const InvitationTTL = 7 * 24 * time.Hour

// InvitationCooldown membatasi pengiriman ulang undangan ke email yang sama.
const InvitationCooldown = time.Minute

// ListWorkspaces mengembalikan workspace yang diikuti pengguna.
func (s *Service) ListWorkspaces(userID string) ([]Workspace, error) {
	if _, err := s.repo.EnsurePersonalWorkspace(userID, Now()); err != nil {
		return nil, err
	}
	if captureSeedEnabled() {
		if err := s.repo.EnsureStarterWorkspaces(context.Background(), userID, Now()); err != nil {
			return nil, err
		}
	}
	return s.repo.ListWorkspacesForUser(userID)
}

// PersonalWorkspace memastikan dan mengembalikan workspace personal pengguna.
func (s *Service) PersonalWorkspace(userID string) (*Workspace, error) {
	return s.repo.EnsurePersonalWorkspace(userID, Now())
}

// SeedStarterWorkspaces membuat beberapa workspace bersama secara idempoten
// untuk keperluan capture/demo. Aman dipanggil berulang.
func SeedStarterWorkspaces(db *sql.DB, store *collectionstore.Store, ownerID, now string) error {
	if store == nil {
		store = collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	}
	return NewRepository(db).WithStore(store).EnsureStarterWorkspaces(context.Background(), ownerID, now)
}

// CreateWorkspace membuat workspace bersama dengan pemanggil sebagai owner.
func (s *Service) CreateWorkspace(userID, name string) (*Workspace, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrEmptyWorkspaceName
	}
	if len([]rune(name)) > 80 {
		return nil, ErrWorkspaceNameTooLong
	}
	return s.repo.CreateSharedWorkspace(userID, name, Now())
}

// GetWorkspace mengembalikan detail workspace yang dapat diakses pengguna.
func (s *Service) GetWorkspace(userID, workspaceID string) (*Workspace, error) {
	workspace, err := s.repo.GetWorkspaceForUser(workspaceID, userID)
	if err != nil {
		return nil, err
	}
	if workspace == nil {
		return nil, ErrWorkspaceNotFound
	}
	return workspace, nil
}

// UpdateWorkspace mengganti nama workspace yang dimiliki pengguna.
func (s *Service) UpdateWorkspace(userID, workspaceID, name string) (*Workspace, error) {
	workspace, err := s.requireOwner(workspaceID, userID)
	if err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrEmptyWorkspaceName
	}
	if len([]rune(name)) > 80 {
		return nil, ErrWorkspaceNameTooLong
	}
	return s.repo.RenameWorkspace(workspace.ID, name, Now())
}

// DeleteWorkspace menghapus workspace bersama milik owner.
func (s *Service) DeleteWorkspace(userID, workspaceID string) error {
	workspace, err := s.requireOwner(workspaceID, userID)
	if err != nil {
		return err
	}
	if workspace.Type != WorkspaceTypeShared {
		return ErrPersonalWorkspaceLocked
	}
	return s.repo.DeleteWorkspace(workspace.ID)
}

// ListWorkspaceMembers mengembalikan anggota workspace untuk anggota aktif.
func (s *Service) ListWorkspaceMembers(userID, workspaceID string) ([]WorkspaceMember, error) {
	if _, err := s.requireMembership(workspaceID, userID); err != nil {
		return nil, err
	}
	return s.repo.ListWorkspaceMembers(workspaceID)
}

// Membership mengembalikan role pengguna pada workspace.
func (s *Service) Membership(workspaceID, userID string) (string, bool, error) {
	return s.repo.GetMembership(workspaceID, userID)
}

// InviteWorkspaceMember membuat atau memperbarui undangan ke alamat email.
func (s *Service) InviteWorkspaceMember(userID, workspaceID, email string) (*WorkspaceInvitation, error) {
	workspace, err := s.requireOwner(workspaceID, userID)
	if err != nil {
		return nil, err
	}
	if workspace.Type != WorkspaceTypeShared {
		return nil, ErrPersonalWorkspaceLocked
	}
	email, err = normalizeInviteEmail(email)
	if err != nil {
		return nil, err
	}
	if existingMember, err := s.repo.UserByEmail(email); err != nil {
		return nil, err
	} else if existingMember != nil {
		if _, isMember, err := s.repo.GetMembership(workspace.ID, existingMember.ID); err != nil {
			return nil, err
		} else if isMember {
			return nil, ErrAlreadyMember
		}
	}
	pending, err := s.repo.PendingInvitationByEmail(workspace.ID, email)
	if err != nil {
		return nil, err
	}
	if pending != nil && invitationCooldownActive(pending.CreatedAt) {
		return nil, ErrInvitationCooldown
	}
	rawToken, tokenHash, err := newInvitationToken()
	if err != nil {
		return nil, err
	}
	now, expiresAt := invitationWindow()
	invitation, err := s.repo.CreateOrReplaceInvitation(
		workspace.ID,
		email,
		userID,
		tokenHash,
		expiresAt,
		now,
	)
	if err != nil {
		return nil, err
	}
	invitation.Token = rawToken
	if inviter, err := s.repo.UserByID(userID); err == nil && inviter != nil {
		invitation.InvitedBy = inviter
	}
	return invitation, nil
}

// ListWorkspaceInvitations mengembalikan undangan pending bagi owner.
func (s *Service) ListWorkspaceInvitations(userID, workspaceID string) ([]WorkspaceInvitation, error) {
	if _, err := s.requireOwner(workspaceID, userID); err != nil {
		return nil, err
	}
	return s.repo.ListPendingInvitations(workspaceID)
}

// RevokeWorkspaceInvitation membatalkan undangan pending.
func (s *Service) RevokeWorkspaceInvitation(userID, workspaceID, invitationID string) error {
	if _, err := s.requireOwner(workspaceID, userID); err != nil {
		return err
	}
	return s.repo.RevokeInvitation(workspaceID, invitationID, Now())
}

// ResendWorkspaceInvitation menerbitkan token baru untuk undangan pending.
func (s *Service) ResendWorkspaceInvitation(userID, workspaceID, invitationID string) (*WorkspaceInvitation, error) {
	if _, err := s.requireOwner(workspaceID, userID); err != nil {
		return nil, err
	}
	existing, err := s.repo.GetWorkspaceInvitation(workspaceID, invitationID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrInvitationNotFound
	}
	if existing.Status != InvitationPending {
		return nil, ErrInvitationNotPending
	}
	if invitationCooldownActive(existing.CreatedAt) {
		return nil, ErrInvitationCooldown
	}
	rawToken, tokenHash, err := newInvitationToken()
	if err != nil {
		return nil, err
	}
	now, expiresAt := invitationWindow()
	invitation, err := s.repo.CreateOrReplaceInvitation(
		workspaceID,
		existing.Email,
		userID,
		tokenHash,
		expiresAt,
		now,
	)
	if err != nil {
		return nil, err
	}
	invitation.Token = rawToken
	if inviter, err := s.repo.UserByID(userID); err == nil && inviter != nil {
		invitation.InvitedBy = inviter
	}
	return invitation, nil
}

// GetInvitationDetails mengembalikan pratinjau undangan untuk penerima yang cocok.
func (s *Service) GetInvitationDetails(userID, invitationID, token string) (*InvitationDetails, error) {
	details, err := s.repo.GetInvitationDetails(invitationID)
	if err != nil || details == nil {
		return nil, ErrInvitationNotFound
	}
	user, err := s.repo.UserByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil || !strings.EqualFold(user.Email, details.Email) {
		return nil, ErrInvitationNotFound
	}
	if token == "" || !s.tokenMatches(invitationID, token) {
		return nil, ErrInvitationNotFound
	}
	return details, nil
}

// AcceptWorkspaceInvitation menerima undangan untuk sesi dengan email yang cocok.
func (s *Service) AcceptWorkspaceInvitation(userID, invitationID, token string) (*Workspace, error) {
	user, err := s.repo.UserByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrInvitationNotFound
	}
	tokenHash := hashInvitationToken(token)
	workspace, err := s.repo.AcceptInvitation(
		invitationID,
		tokenHash,
		userID,
		user.Email,
		Now(),
	)
	if err != nil {
		return nil, err
	}
	return workspace, nil
}

// RemoveWorkspaceMember mengeluarkan anggota workspace oleh owner.
func (s *Service) RemoveWorkspaceMember(userID, workspaceID, targetUserID string) error {
	workspace, err := s.requireOwner(workspaceID, userID)
	if err != nil {
		return err
	}
	if workspace.Type != WorkspaceTypeShared {
		return ErrPersonalWorkspaceLocked
	}
	return s.repo.RemoveWorkspaceMember(workspaceID, targetUserID, Now())
}

// LeaveWorkspace membuat member keluar dari workspace bersama.
func (s *Service) LeaveWorkspace(userID, workspaceID string) error {
	workspace, err := s.repo.GetWorkspaceForUser(workspaceID, userID)
	if err != nil {
		return err
	}
	if workspace == nil {
		return ErrWorkspaceNotFound
	}
	if workspace.Type != WorkspaceTypeShared {
		return ErrPersonalWorkspaceLocked
	}
	if workspace.Role == RoleOwner {
		return ErrCannotRemoveOwner
	}
	return s.repo.RemoveWorkspaceMember(workspaceID, userID, Now())
}

// TransferWorkspaceOwnership memindahkan kepemilikan workspace ke anggota lain.
func (s *Service) TransferWorkspaceOwnership(userID, workspaceID, targetUserID string) error {
	workspace, err := s.requireOwner(workspaceID, userID)
	if err != nil {
		return err
	}
	if workspace.Type != WorkspaceTypeShared {
		return ErrPersonalWorkspaceLocked
	}
	return s.repo.TransferWorkspaceOwnership(workspaceID, userID, targetUserID, Now())
}

func (s *Service) requireOwner(workspaceID, userID string) (*Workspace, error) {
	workspace, err := s.repo.GetWorkspaceForUser(workspaceID, userID)
	if err != nil {
		return nil, err
	}
	if workspace == nil {
		return nil, ErrWorkspaceNotFound
	}
	if workspace.Role != RoleOwner {
		return nil, ErrForbidden
	}
	return workspace, nil
}

func (s *Service) requireMembership(workspaceID, userID string) (*Workspace, error) {
	workspace, err := s.repo.GetWorkspaceForUser(workspaceID, userID)
	if err != nil {
		return nil, err
	}
	if workspace == nil {
		return nil, ErrWorkspaceNotFound
	}
	return workspace, nil
}

func invitationWindow() (now, expiresAt string) {
	nowText := Now()
	nowTime, err := time.Parse(time.RFC3339, nowText)
	if err != nil {
		nowTime = time.Now().UTC()
		nowText = nowTime.Format(time.RFC3339)
	}
	return nowText, nowTime.Add(InvitationTTL).UTC().Format(time.RFC3339)
}

func invitationCooldownActive(createdAt string) bool {
	created, err := time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return false
	}
	now, err := time.Parse(time.RFC3339, Now())
	if err != nil {
		return false
	}
	return now.Sub(created) < InvitationCooldown
}

func newInvitationToken() (raw, hashed string, err error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(buffer)
	return raw, hashInvitationToken(raw), nil
}

func hashInvitationToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s *Service) tokenMatches(invitationID, token string) bool {
	storedHash, err := s.repo.InvitationTokenHash(invitationID)
	if err != nil {
		log.Printf("workspaces: read invitation token: %v", err)
		return false
	}
	return storedHash == hashInvitationToken(token)
}

func normalizeInviteEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if len(email) == 0 || len(email) > 254 {
		return "", ErrInvalidInviteEmail
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || !strings.Contains(email, "@") {
		return "", ErrInvalidInviteEmail
	}
	return email, nil
}

var (
	// ErrWorkspaceNotFound dikembalikan saat workspace tidak ada atau tidak dapat diakses.
	ErrWorkspaceNotFound = errors.New("workspace tidak ditemukan")
	// ErrEmptyWorkspaceName dikembalikan saat nama workspace kosong.
	ErrEmptyWorkspaceName = errors.New("nama workspace wajib diisi")
	// ErrWorkspaceNameTooLong dikembalikan saat nama workspace melebihi batas.
	ErrWorkspaceNameTooLong = errors.New("nama workspace terlalu panjang")
	// ErrPersonalWorkspaceLocked dikembalikan saat operasi membership dilakukan pada workspace personal.
	ErrPersonalWorkspaceLocked = errors.New("workspace personal tidak mendukung anggota")
	// ErrForbidden dikembalikan saat role tidak memiliki izin aksi.
	ErrForbidden = errors.New("tidak memiliki izin")
	// ErrMemberNotFound dikembalikan saat anggota workspace tidak ditemukan.
	ErrMemberNotFound = errors.New("anggota workspace tidak ditemukan")
	// ErrCannotRemoveOwner dikembalikan saat owner mencoba keluar atau dikeluarkan.
	ErrCannotRemoveOwner = errors.New("owner tidak dapat keluar sebelum memindahkan kepemilikan")
	// ErrInvalidTransferTarget dikembalikan saat transfer ke diri sendiri.
	ErrInvalidTransferTarget = errors.New("target transfer tidak valid")
	// ErrInvalidInviteEmail dikembalikan saat format email undangan salah.
	ErrInvalidInviteEmail = errors.New("format email undangan tidak valid")
	// ErrInvitationNotFound dikembalikan saat undangan tidak valid atau bukan milik penerima.
	ErrInvitationNotFound = errors.New("undangan tidak ditemukan")
	// ErrInvitationExpired dikembalikan saat undangan melewati masa berlaku.
	ErrInvitationExpired = errors.New("undangan sudah kedaluwarsa")
	// ErrInvitationNotPending dikembalikan saat undangan sudah dipakai atau dibatalkan.
	ErrInvitationNotPending = errors.New("undangan sudah tidak aktif")
	// ErrInvitationCooldown dikembalikan saat undangan dikirim terlalu sering.
	ErrInvitationCooldown = errors.New("undangan baru saja dikirim, coba lagi nanti")
	// ErrAlreadyMember dikembalikan saat email sudah menjadi anggota workspace.
	ErrAlreadyMember = errors.New("pengguna sudah menjadi anggota workspace")
)

// captureSeedEnabled menentukan apakah seed workspace tambahan untuk capture/demo
// diaktifkan. Aktif pada mode development atau bila diminta eksplisit.
func captureSeedEnabled() bool {
	if os.Getenv("GATRA_SEED_WORKSPACES") == "1" {
		return true
	}
	if os.Getenv("GATRA_DEV") == "1" {
		return true
	}
	return os.Getenv("APP_ENV") == "development"
}
