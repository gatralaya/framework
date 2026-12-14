package framework

import (
	"context"
	"errors"
	"log"
	"net/http"
)

// ErrInsufficientCredits menandai saldo usage akun owner sudah habis.
var ErrInsufficientCredits = errors.New("insufficient credits")

// ErrWorkspaceNotAccessible menandai workspace scope tidak valid atau pemanggil
// bukan anggota/owner kanonis workspace tersebut.
var ErrWorkspaceNotAccessible = errors.New("workspace not accessible")

// WorkspaceCharger menagih satu unit usage untuk request workspace yang sudah
// lolos autentikasi dan verifikasi membership kanonis.
type WorkspaceCharger interface {
	ChargeWorkspace(ctx context.Context, userID, workspaceID string) error
}

var workspaceCharger WorkspaceCharger

// SetWorkspaceCharger menghubungkan modul usage sebagai charging boundary.
func SetWorkspaceCharger(charger WorkspaceCharger) {
	workspaceCharger = charger
}

// ChargeWorkspaceRequest menjalankan charging boundary bila modul usage aktif.
// Bila modul usage tidak dipasang, request workspace berjalan tanpa charge.
func ChargeWorkspaceRequest(ctx context.Context, userID, workspaceID string) error {
	if workspaceCharger == nil {
		return nil
	}
	return workspaceCharger.ChargeWorkspace(ctx, userID, workspaceID)
}

// UserProvisionedHook dipanggil setelah provisioning akun selesai agar modul
// usage dapat memberikan grant awal secara idempotent.
var UserProvisionedHook func(ctx context.Context, accountID string) error

// WorkspaceDeletedHook dipanggil setelah workspace dihapus agar modul usage
// dapat membersihkan breakdown dan charge event yang masih tertunda.
var WorkspaceDeletedHook func(ctx context.Context, workspaceID string) error

// IsChargeError melaporkan apakah error berasal dari keputusan charging boundary
// yang memiliki pemetaan HTTP khusus (saldo habis atau workspace tidak dapat diakses).
func IsChargeError(err error) bool {
	return errors.Is(err, ErrInsufficientCredits) || errors.Is(err, ErrWorkspaceNotAccessible)
}

// WriteChargeError menulis respons gagal untuk charging boundary. Nilai balik
// true berarti respons sudah ditulis dan handler bisnis tidak boleh berjalan.
func WriteChargeError(w http.ResponseWriter, r *http.Request, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, ErrInsufficientCredits):
		JSON(w, http.StatusPaymentRequired, map[string]string{
			"error": T(Resolve(r), "usage.insufficient_credits"),
			"code":  "insufficient_credits",
		})
		return true
	case errors.Is(err, ErrWorkspaceNotAccessible):
		ErrorJSON(w, http.StatusNotFound, T(Resolve(r), "err.workspace_not_found"))
		return true
	default:
		log.Printf("charging workspace request: %v", err)
		ErrorJSON(w, http.StatusInternalServerError, T(Resolve(r), "usage.billing_unavailable"))
		return true
	}
}
