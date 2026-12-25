// Package sprints — lapisan penyimpanan collection store untuk Sprint.
package sprints

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	appid "github.com/gatralaya/framework/internal/framework/id"
	"github.com/gatralaya/framework/internal/modules/tasks"
)

const sprintCollection = "sprint_records"
const (
	starterSprintSeedKey              = "signup_default_sprint_v1"
	starterSprintCount                = 5
	starterSprintTombstonesCollection = "starter_sprint_tombstones"
)

var sprintCollectionSpec = collectionstore.CollectionSpec{
	Name:      sprintCollection,
	Encrypted: true,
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

var starterSprintTombstoneCollectionSpec = collectionstore.CollectionSpec{
	Name:      starterSprintTombstonesCollection,
	Encrypted: true,
	Fields: []collectionstore.Field{
		{Key: "workspace_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
		{Key: "seed_key", Type: collectionstore.FieldText, Required: true, Indexed: true},
		{Key: "deleted_at", Type: collectionstore.FieldText, Required: true},
	},
	Indexes: []collectionstore.IndexSpec{
		{Fields: []string{"workspace_id", "seed_key"}},
	},
}

// Repository mengakses Sprint melalui collection store tenant.
type Repository struct {
	db    *sql.DB
	store *collectionstore.Store
}

// NewRepository membuat repository Sprint untuk satu tenant.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db, store: collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))}
}

func defaultTenantEncryptionKey() []byte {
	if value := os.Getenv("GATRA_USER_DB_MASTER_KEY"); value != "" {
		if key, err := base64.StdEncoding.DecodeString(value); err == nil && len(key) > 0 {
			return key
		}
	}
	return []byte("gatra-dev-tenant-key")
}

// WithStore menetapkan collection store yang dipakai repository, termasuk kunci
// enkripsi pengguna dari TenantHandle.Store.
func (r *Repository) WithStore(store *collectionstore.Store) *Repository {
	if store != nil {
		r.store = store
	}
	return r
}

// EnsureCollections memastikan collection Sprint tersedia.
func (r *Repository) EnsureCollections(ctx context.Context) error {
	if _, err := r.store.EnsureCollection(ctx, sprintCollectionSpec); err != nil {
		return fmt.Errorf("ensure collection %s: %w", sprintCollection, err)
	}
	if _, err := r.store.EnsureCollection(ctx, starterSprintTombstoneCollectionSpec); err != nil {
		return fmt.Errorf("ensure collection %s: %w", starterSprintTombstonesCollection, err)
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
			startDate := baseDate.AddDate(0, 0, (index-2)*7)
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
				sprints = append(sprints, existing)
				continue
			}

			tombstoneID := starterSprintTombstoneID(workspaceID, seedKey)
			if _, err := tx.Get(ctx, starterSprintTombstonesCollection, tombstoneID); err == nil {
				continue
			} else if !errors.Is(err, collectionstore.ErrDocumentFound) {
				return err
			}
			id := starterSprintID(workspaceID, seedKey)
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
	items := make([]Sprint, 0)
	cursor := ""
	for {
		result, err := r.store.Search(ctx, sprintCollection, collectionstore.SearchOptions{
			Filters: []collectionstore.Filter{{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID}},
			Limit:   collectionstore.MaxSearchLimit,
			Cursor:  cursor,
		})
		if errors.Is(err, collectionstore.ErrCollectionFound) {
			return []Sprint{}, nil
		}
		if err != nil {
			return nil, err
		}
		for i := range result.Documents {
			item, err := decodeSprint(&result.Documents[i])
			if err != nil {
				return nil, err
			}
			items = append(items, *item)
		}
		if result.NextCursor == "" {
			break
		}
		cursor = result.NextCursor
	}
	sort.Slice(items, func(i, j int) bool {
		keyI := sprintOrderDate(items[i])
		keyJ := sprintOrderDate(items[j])
		if keyI != keyJ {
			return keyI < keyJ
		}
		timeI, errI := time.Parse(time.RFC3339Nano, items[i].CreatedAt)
		timeJ, errJ := time.Parse(time.RFC3339Nano, items[j].CreatedAt)
		if errI == nil && errJ == nil && !timeI.Equal(timeJ) {
			return timeI.Before(timeJ)
		}
		if items[i].CreatedAt != items[j].CreatedAt {
			return items[i].CreatedAt < items[j].CreatedAt
		}
		if items[i].Name != items[j].Name {
			return items[i].Name < items[j].Name
		}
		return items[i].ID < items[j].ID
	})
	return items, nil
}

func sprintOrderDate(sprint Sprint) string {
	if sprint.StartDate != nil {
		if _, err := time.Parse(time.DateOnly, *sprint.StartDate); err == nil {
			return *sprint.StartDate
		}
	}
	if created, err := time.Parse(time.RFC3339Nano, sprint.CreatedAt); err == nil {
		return created.UTC().Format(time.DateOnly)
	}
	if len(sprint.CreatedAt) >= len(time.DateOnly) {
		return sprint.CreatedAt[:len(time.DateOnly)]
	}
	return sprint.CreatedAt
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
		if sprint.SeedKey != "" {
			tombstoneID := starterSprintTombstoneID(workspaceID, sprint.SeedKey)
			payload, err := json.Marshal(map[string]string{
				"workspace_id": workspaceID,
				"seed_key":     sprint.SeedKey,
				"deleted_at":   Now(),
			})
			if err != nil {
				return err
			}
			if _, err := tx.Get(ctx, starterSprintTombstonesCollection, tombstoneID); err != nil {
				if errors.Is(err, collectionstore.ErrDocumentFound) {
					if _, err := tx.Insert(ctx, starterSprintTombstonesCollection, collectionstore.Document{
						ID:          tombstoneID,
						Payload:     payload,
						ContentType: "application/json",
						Metadata: map[string]any{
							"workspace_id": workspaceID,
							"seed_key":     sprint.SeedKey,
							"deleted_at":   Now(),
						},
					}); err != nil {
						return err
					}
				} else {
					return err
				}
			}
		}
		if err := tasks.UnassignSprintTasksTx(ctx, tx, workspaceID, sprintID, Now()); err != nil {
			return err
		}
		return tx.Delete(ctx, sprintCollection, sprintID)
	})
}

func starterSprintID(workspaceID, seedKey string) string {
	sum := sha256.Sum256([]byte(workspaceID + "\x00" + seedKey))
	return "starter-sprint-" + hex.EncodeToString(sum[:])
}

func starterSprintTombstoneID(workspaceID, seedKey string) string {
	sum := sha256.Sum256([]byte("sprint-tombstone\x00" + workspaceID + "\x00" + seedKey))
	return "starter-sprint-tombstone-" + hex.EncodeToString(sum[:])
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
