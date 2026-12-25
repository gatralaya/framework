// Package insights — layanan laporan overview workspace.
package insights

import (
	"database/sql"
	"errors"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/tasks"
	"github.com/gatralaya/framework/internal/modules/workspaces"
)

// OverviewService builds workspace overview reports from task projections.
type OverviewService struct {
	controlDB *sql.DB
	tenants   *framework.TenantDatabaseResolver
	tenantDB  *sql.DB
}

// NewOverviewService creates the workspace overview service.
func NewOverviewService(controlDB *sql.DB, tenants *framework.TenantDatabaseResolver) *OverviewService {
	return &OverviewService{controlDB: controlDB, tenants: tenants}
}

// WithTenantDB configures a direct tenant database for focused service tests.
func (s *OverviewService) WithTenantDB(db *sql.DB) *OverviewService {
	s.tenantDB = db
	return s
}

// Report returns the requested workspace overview report.
func (s *OverviewService) Report(userID, workspaceID, start, end string) (*tasks.InsightsReport, error) {
	ownerID, err := workspaces.OwnerIDFromWorkspaceID(workspaceID)
	if err != nil {
		return nil, err
	}

	var tenantHandle *framework.TenantHandle
	var tenantDB *sql.DB
	var tenantStore *collectionstore.Store
	if s.tenantDB != nil {
		tenantDB = s.tenantDB
		tenantStore = collectionstore.New(s.tenantDB)
	} else {
		if s.tenants == nil {
			return nil, errors.New("tenant database resolver unavailable")
		}
		tenantHandle, err = s.tenants.Open(ownerID)
		if err != nil {
			return nil, err
		}
		defer tenantHandle.Release()
		tenantDB = tenantHandle.DB
		tenantStore = tenantHandle.Store
	}

	repo := tasks.NewRepository(tenantDB).WithStore(tenantStore).WithUserDB(s.controlDB)
	if err := repo.EnsureCollections(); err != nil {
		return nil, err
	}
	return tasks.NewService(repo).InsightsReport(userID, workspaceID, start, end)
}
