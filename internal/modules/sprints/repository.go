// Package sprints — lapisan penyimpanan collection store untuk Sprint.
package sprints

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	appid "github.com/gatralaya/framework/internal/framework/id"
	"github.com/gatralaya/framework/internal/modules/tasks"
)

const sprintCollection = "sprint_records"
const (
	starterSprintSeedKey = "signup_default_sprint_v1"
	starterSprintCount   = 5
)

var sprintCollectionSpec = collectionstore.CollectionSpec{
	Name: sprintCollection,
	Fields: []collectionstore.Field{
		{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
		{Key: "name", Type: collectionstore.FieldText, Required: true, Indexed: true},
		{Key: "seed_key", Type: collectionstore.FieldText, Indexed: true},
		{Key: "start_date", Type: collectionstore.FieldText},
		{Key: "end_date", Type: collectionstore.FieldText},
		{Key: "created_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
		{Key: "updated_at", Type: collectionstore.FieldText, Required: true},
	},
	Indexes: []collectionstore.IndexSpec{
		{Fields: []string{"workspace_id", "created_at"}},
	},
}

// Repository mengakses Sprint melalui collection store tenant.
type Repository struct {
	db    *sql.DB
	store *collectionstore.Store
}

// NewRepository membuat repository Sprint untuk satu tenant.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db, store: collectionstore.New(db)}
}

// EnsureCollections memastikan collection Sprint tersedia.
func (r *Repository) EnsureCollections(ctx context.Context) error {
	if _, err := r.store.EnsureCollection(ctx, sprintCollectionSpec); err != nil {
		return fmt.Errorf("ensure collection %s: %w", sprintCollection, err)
	}
	return nil
}

func (r *Repository) Insert(ctx context.Context, sprint *Sprint) error {
	payload, err := json.Marshal(sprint)
	if err != nil {
		return err
	}
	_, err = r.store.Insert(ctx, sprintCollection, collectionstore.Document{
		ID:          sprint.ID,
		Payload:     payload,
		ContentType: "application/json",
		Metadata: map[string]any{
			"workspace_id": sprint.WorkspaceID,
			"name":         sprint.Name,
			"seed_key":     sprint.SeedKey,
			"start_date":   pointerValue(sprint.StartDate),
			"end_date":     pointerValue(sprint.EndDate),
			"created_at":   sprint.CreatedAt,
			"updated_at":   sprint.UpdatedAt,
		},
	})
	return err
}

// EnsureStarterSprint creates or returns the idempotent signup sprint for a workspace.
func (r *Repository) EnsureStarterSprint(ctx context.Context, workspaceID, now string) (*Sprint, error) {
	sprints, err := r.EnsureStarterSprints(ctx, workspaceID, now)
	if err != nil {
		return nil, err
	}
	return sprints[0], nil
}

// EnsureStarterSprints membuat lima sprint awal pada workspace secara idempoten.
func (r *Repository) EnsureStarterSprints(ctx context.Context, workspaceID, now string) ([]*Sprint, error) {
	baseDate := time.Now().UTC()
	if parsed, err := time.Parse(time.RFC3339, now); err == nil {
		baseDate = parsed.UTC()
	}
	baseDate = time.Date(baseDate.Year(), baseDate.Month(), baseDate.Day(), 0, 0, 0, 0, time.UTC)

	sprints := make([]*Sprint, 0, starterSprintCount)
	err := r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		for index := 0; index < starterSprintCount; index++ {
			seedKey := starterSprintSeedKey
			if index > 0 {
				seedKey = fmt.Sprintf("signup_default_sprint_v%d", index+1)
			}
			startDate := baseDate.AddDate(0, 0, index*7)
			endDate := startDate.AddDate(0, 0, 6)
			start := startDate.Format("2006-01-02")
			end := endDate.Format("2006-01-02")
			result, err := tx.Search(ctx, sprintCollection, collectionstore.SearchOptions{
				Filters: []collectionstore.Filter{
					{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
					{Field: "seed_key", Op: collectionstore.OpEqual, Value: seedKey},
				},
				Limit: 2,
			})
			if err != nil {
				return err
			}
			if len(result.Documents) > 0 {
				existing, err := decodeSprint(&result.Documents[0])
				if err != nil {
					return err
				}
				changed := false
				if existing.StartDate == nil {
					existing.StartDate = &start
					changed = true
				}
				if existing.EndDate == nil {
					existing.EndDate = &end
					changed = true
				}
				if changed {
					payload, err := json.Marshal(existing)
					if err != nil {
						return err
					}
					if err := tx.Update(ctx, sprintCollection, existing.ID, collectionstore.DocumentPatch{
						Payload: &payload,
						Metadata: map[string]any{
							"workspace_id": existing.WorkspaceID,
							"name":         existing.Name,
							"seed_key":     existing.SeedKey,
							"start_date":   pointerValue(existing.StartDate),
							"end_date":     pointerValue(existing.EndDate),
							"created_at":   existing.CreatedAt,
							"updated_at":   existing.UpdatedAt,
						},
					}); err != nil {
						return err
					}
				}
				sprints = append(sprints, existing)
				continue
			}

			id, err := appid.NewULID()
			if err != nil {
				return err
			}
			sprint := &Sprint{
				ID:          id,
				WorkspaceID: workspaceID,
				Name:        fmt.Sprintf("Sprint %d", index+1),
				SeedKey:     seedKey,
				StartDate:   &start,
				EndDate:     &end,
				CreatedAt:   now,
				UpdatedAt:   now,
			}
			payload, err := json.Marshal(sprint)
			if err != nil {
				return err
			}
			if _, err := tx.Insert(ctx, sprintCollection, collectionstore.Document{
				ID:          id,
				Payload:     payload,
				ContentType: "application/json",
				Metadata: map[string]any{
					"workspace_id": sprint.WorkspaceID,
					"name":         sprint.Name,
					"seed_key":     sprint.SeedKey,
					"start_date":   start,
					"end_date":     end,
					"created_at":   sprint.CreatedAt,
					"updated_at":   sprint.UpdatedAt,
				},
			}); err != nil {
				return err
			}
			sprints = append(sprints, sprint)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return sprints, nil
}

// List mengembalikan seluruh sprint dalam workspace.
func (r *Repository) List(ctx context.Context, workspaceID string) ([]Sprint, error) {
	result, err := r.store.Search(ctx, sprintCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID}},
		Limit:   collectionstore.MaxSearchLimit,
	})
	if errors.Is(err, collectionstore.ErrCollectionFound) {
		return []Sprint{}, nil
	}
	if err != nil {
		return nil, err
	}
	items := make([]Sprint, 0, len(result.Documents))
	for i := range result.Documents {
		item, err := decodeSprint(&result.Documents[i])
		if err != nil {
			return nil, err
		}
		items = append(items, *item)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].CreatedAt != items[j].CreatedAt {
			return items[i].CreatedAt < items[j].CreatedAt
		}
		return items[i].Name < items[j].Name
	})
	return items, nil
}

// Get mengambil sprint pada workspace.
func (r *Repository) Get(ctx context.Context, workspaceID, sprintID string) (*Sprint, error) {
	record, err := r.store.Get(ctx, sprintCollection, sprintID)
	if errors.Is(err, collectionstore.ErrDocumentFound) || errors.Is(err, collectionstore.ErrCollectionFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	sprint, err := decodeSprint(record)
	if err != nil || sprint.WorkspaceID != workspaceID {
		return nil, err
	}
	return sprint, nil
}

// Update memperbarui sprint pada workspace.
func (r *Repository) Update(ctx context.Context, sprint *Sprint) error {
	payload, err := json.Marshal(sprint)
	if err != nil {
		return err
	}
	return r.store.Update(ctx, sprintCollection, sprint.ID, collectionstore.DocumentPatch{
		Payload: &payload,
		Metadata: map[string]any{
			"workspace_id": sprint.WorkspaceID,
			"name":         sprint.Name,
			"seed_key":     sprint.SeedKey,
			"start_date":   pointerValue(sprint.StartDate),
			"end_date":     pointerValue(sprint.EndDate),
			"created_at":   sprint.CreatedAt,
			"updated_at":   sprint.UpdatedAt,
		},
	})
}

// Delete menghapus sprint dan mengembalikan seluruh task ke Backlog secara atomik.
func (r *Repository) Delete(ctx context.Context, workspaceID, sprintID string) error {
	return r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		record, err := tx.Get(ctx, sprintCollection, sprintID)
		if errors.Is(err, collectionstore.ErrDocumentFound) {
			return nil
		}
		if err != nil {
			return err
		}
		sprint, err := decodeSprint(record)
		if err != nil || sprint.WorkspaceID != workspaceID {
			return nil
		}
		if err := tasks.UnassignSprintTasksTx(ctx, tx, workspaceID, sprintID, Now()); err != nil {
			return err
		}
		return tx.Delete(ctx, sprintCollection, sprintID)
	})
}

func decodeSprint(record *collectionstore.Record) (*Sprint, error) {
	var sprint Sprint
	if err := json.Unmarshal(record.Payload, &sprint); err != nil {
		return nil, err
	}
	sprint.ID = record.ID
	sprint.WorkspaceID, _ = record.Metadata["workspace_id"].(string)
	sprint.Name, _ = record.Metadata["name"].(string)
	sprint.SeedKey, _ = record.Metadata["seed_key"].(string)
	sprint.StartDate = metadataStringPointer(record.Metadata["start_date"])
	sprint.EndDate = metadataStringPointer(record.Metadata["end_date"])
	sprint.CreatedAt, _ = record.Metadata["created_at"].(string)
	sprint.UpdatedAt, _ = record.Metadata["updated_at"].(string)
	return &sprint, nil
}

func metadataStringPointer(value any) *string {
	text, _ := value.(string)
	if text == "" {
		return nil
	}
	return &text
}

func pointerValue(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

// mustSprintID creates a stable sprint identifier.
func mustSprintID() string {
	id, err := appid.NewULID()
	if err != nil {
		panic(err)
	}
	return id
}
