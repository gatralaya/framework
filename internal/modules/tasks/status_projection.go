// Package tasks — event-driven status metric projections.
package tasks

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
)

const statusProjectionBatchSize = 50

// StatusProjectionForWorkspace reads only the workspace projection record.
func (r *Repository) StatusProjectionForWorkspace(workspaceID string) (*StatusProjection, error) {
	record, err := r.store.Get(context.Background(), taskStatusProjectionCollection, workspaceID)
	if errors.Is(err, collectionstore.ErrDocumentFound) || errors.Is(err, collectionstore.ErrCollectionFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var projection StatusProjection
	if err := json.Unmarshal(record.Payload, &projection); err != nil {
		return nil, err
	}
	return &projection, nil
}

// StatusDailyInPeriod reads indexed daily throughput projections for one workspace.
func (r *Repository) StatusDailyInPeriod(workspaceID, start, end string) ([]StatusDailyProjection, error) {
	options := collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{
			{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
			{Field: "bucket_date", Op: collectionstore.OpGreaterEq, Value: start},
			{Field: "bucket_date", Op: collectionstore.OpLessEq, Value: end},
		},
		Limit: collectionstore.MaxSearchLimit,
	}
	items := make([]StatusDailyProjection, 0)
	for {
		result, err := r.store.Search(context.Background(), taskStatusDailyCollection, options)
		if err != nil {
			if errors.Is(err, collectionstore.ErrCollectionFound) {
				return []StatusDailyProjection{}, nil
			}
			return nil, err
		}
		for i := range result.Documents {
			var item StatusDailyProjection
			if err := json.Unmarshal(result.Documents[i].Payload, &item); err != nil {
				return nil, err
			}
			if item.WorkspaceID == workspaceID {
				items = append(items, item)
			}
		}
		if result.NextCursor == "" {
			break
		}
		options.Cursor = result.NextCursor
	}
	return items, nil
}

// StatusStatesInPeriod reads task states with starts or completions in a workspace period.
func (r *Repository) StatusStatesInPeriod(workspaceID, start, end string) ([]StatusTaskState, error) {
	states := make([]StatusTaskState, 0)
	seen := make(map[string]bool)
	for _, field := range []string{"first_started_at", "first_completed_at"} {
		options := collectionstore.SearchOptions{
			Filters: []collectionstore.Filter{
				{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
				{Field: field, Op: collectionstore.OpGreaterEq, Value: start},
				{Field: field, Op: collectionstore.OpLessEq, Value: end},
			},
			SortBy: "task_id",
			Limit:  collectionstore.MaxSearchLimit,
		}
		for {
			result, err := r.store.Search(context.Background(), taskStatusTaskStateCollection, options)
			if err != nil {
				if errors.Is(err, collectionstore.ErrCollectionFound) {
					break
				}
				return nil, err
			}
			for i := range result.Documents {
				var item StatusTaskState
				if err := json.Unmarshal(result.Documents[i].Payload, &item); err != nil {
					return nil, err
				}
				if item.WorkspaceID == workspaceID && !seen[item.TaskID] {
					states = append(states, item)
					seen[item.TaskID] = true
				}
			}
			if result.NextCursor == "" {
				break
			}
			options.Cursor = result.NextCursor
		}
	}
	return states, nil
}

// ProcessStatusOutboxBatch processes a bounded batch of durable status events.
func ProcessStatusOutboxBatch(ctx context.Context, db *sql.DB, limit int) (int, error) {
	return ProcessStatusOutboxBatchWithStore(ctx, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), db, limit)
}

// ProcessStatusOutboxBatchWithStore processes a bounded batch using the supplied tenant store.
func ProcessStatusOutboxBatchWithStore(ctx context.Context, store *collectionstore.Store, db *sql.DB, limit int) (int, error) {
	if db == nil {
		return 0, errors.New("database tasks tidak tersedia")
	}
	if store == nil {
		store = collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	}
	if limit < 1 {
		limit = 1
	}
	if limit > statusProjectionBatchSize {
		limit = statusProjectionBatchSize
	}

	repo := NewRepository(db).WithStore(store)
	if err := repo.EnsureCollections(); err != nil {
		return 0, err
	}

	result, err := store.Search(ctx, taskStatusOutboxCollection, collectionstore.SearchOptions{
		SortBy: "changed_at",
		Desc:   false,
		Limit:  limit,
	})
	if err != nil {
		if errors.Is(err, collectionstore.ErrCollectionFound) {
			return 0, nil
		}
		return 0, err
	}

	processed := 0
	for i := range result.Documents {
		var event StatusChangeEvent
		if err := json.Unmarshal(result.Documents[i].Payload, &event); err != nil {
			return processed, fmt.Errorf("decode status event %s: %w", result.Documents[i].ID, err)
		}
		event.ID = result.Documents[i].ID
		if err := processStatusEvent(ctx, store, &event); err != nil {
			return processed, err
		}
		processed++
	}
	return processed, nil
}

func processStatusEvent(ctx context.Context, store *collectionstore.Store, event *StatusChangeEvent) error {
	if event == nil || strings.TrimSpace(event.ID) == "" ||
		strings.TrimSpace(event.WorkspaceID) == "" || strings.TrimSpace(event.TaskID) == "" {
		return errors.New("status event tidak valid")
	}

	processedAt := time.Now().UTC().Format(time.RFC3339Nano)
	return store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		if _, err := tx.Get(ctx, taskStatusProcessedCollection, event.ID); err == nil {
			return markStatusEventProcessedTx(ctx, tx, event, processedAt)
		} else if !errors.Is(err, collectionstore.ErrDocumentFound) {
			return err
		}

		if err := updateStatusTaskStateTx(ctx, tx, event, processedAt); err != nil {
			return err
		}
		if err := insertProcessedStatusEventTx(ctx, tx, event, processedAt); err != nil {
			return err
		}
		if err := updateStatusProjectionTx(ctx, tx, event, processedAt); err != nil {
			return err
		}
		return markStatusEventProcessedTx(ctx, tx, event, processedAt)
	})
}

func updateStatusTaskStateTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	event *StatusChangeEvent,
	processedAt string,
) error {
	documentID := statusTaskStateDocumentID(event.WorkspaceID, event.TaskID)
	state := StatusTaskState{
		WorkspaceID: event.WorkspaceID,
		TaskID:      event.TaskID,
		UpdatedAt:   processedAt,
	}

	record, err := tx.Get(ctx, taskStatusTaskStateCollection, documentID)
	if err == nil {
		if err := json.Unmarshal(record.Payload, &state); err != nil {
			return err
		}
		state.UpdatedAt = processedAt
	} else if !errors.Is(err, collectionstore.ErrDocumentFound) {
		return err
	}
	state.SyntheticStarterActivity = state.SyntheticStarterActivity || event.SyntheticStarterActivity

	if event.BeforeStatus == TaskStatusTodo &&
		event.AfterStatus != TaskStatusTodo &&
		!event.AfterIsDone &&
		state.FirstStartedAt == nil {
		state.FirstStartedAt = stringPointer(event.ChangedAt)
	}

	firstCompletion := false
	if !event.BeforeIsDone && event.AfterIsDone && state.FirstCompletedAt == nil {
		state.FirstCompletedAt = stringPointer(event.ChangedAt)
		firstCompletion = true
	}

	payload, err := json.Marshal(state)
	if err != nil {
		return err
	}
	metadata := statusTaskStateMetadata(state)
	if record == nil {
		_, err = tx.Insert(ctx, taskStatusTaskStateCollection, collectionstore.Document{
			ID: documentID, Payload: payload, ContentType: taskJSONContentType, Metadata: metadata,
		})
	} else {
		err = tx.Update(ctx, taskStatusTaskStateCollection, documentID, collectionstore.DocumentPatch{
			Payload: &payload, Metadata: metadata,
		})
	}
	if err != nil {
		return err
	}
	if firstCompletion {
		return incrementStatusDailyProjectionTx(ctx, tx, event, processedAt)
	}
	return nil
}

func incrementStatusDailyProjectionTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	event *StatusChangeEvent,
	processedAt string,
) error {
	bucketDate := statusUTCDate(event.ChangedAt)
	documentID := statusDailyDocumentID(event.WorkspaceID, bucketDate)
	daily := StatusDailyProjection{
		WorkspaceID: event.WorkspaceID,
		BucketDate:  bucketDate,
		UpdatedAt:   processedAt,
	}

	record, err := tx.Get(ctx, taskStatusDailyCollection, documentID)
	if err == nil {
		if err := json.Unmarshal(record.Payload, &daily); err != nil {
			return err
		}
		daily.ThroughputCount++
		daily.UpdatedAt = processedAt
	} else if errors.Is(err, collectionstore.ErrDocumentFound) {
		daily.ThroughputCount = 1
	} else {
		return err
	}

	payload, err := json.Marshal(daily)
	if err != nil {
		return err
	}
	metadata := map[string]any{
		"workspace_id":     daily.WorkspaceID,
		"bucket_date":      daily.BucketDate,
		"throughput_count": daily.ThroughputCount,
		"updated_at":       daily.UpdatedAt,
	}
	if record == nil {
		_, err = tx.Insert(ctx, taskStatusDailyCollection, collectionstore.Document{
			ID: documentID, Payload: payload, ContentType: taskJSONContentType, Metadata: metadata,
		})
	} else {
		err = tx.Update(ctx, taskStatusDailyCollection, documentID, collectionstore.DocumentPatch{
			Payload: &payload, Metadata: metadata,
		})
	}
	return err
}

func insertProcessedStatusEventTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	event *StatusChangeEvent,
	processedAt string,
) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = tx.Insert(ctx, taskStatusProcessedCollection, collectionstore.Document{
		ID:          event.ID,
		Payload:     payload,
		ContentType: taskJSONContentType,
		Metadata: map[string]any{
			"workspace_id":               event.WorkspaceID,
			"task_id":                    event.TaskID,
			"changed_at":                 event.ChangedAt,
			"processed_at":               processedAt,
			"synthetic_starter_activity": event.SyntheticStarterActivity,
		},
	})
	return err
}

func updateStatusProjectionTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	event *StatusChangeEvent,
	processedAt string,
) error {
	projection := StatusProjection{
		WorkspaceID:        event.WorkspaceID,
		LastEventChangedAt: event.ChangedAt,
		LastProcessedAt:    processedAt,
		LastUpdatedAt:      processedAt,
	}
	record, err := tx.Get(ctx, taskStatusProjectionCollection, event.WorkspaceID)
	if err == nil {
		if err := json.Unmarshal(record.Payload, &projection); err != nil {
			return err
		}
		projection.LastEventChangedAt = event.ChangedAt
		projection.LastProcessedAt = processedAt
		projection.LastUpdatedAt = processedAt
	} else if !errors.Is(err, collectionstore.ErrDocumentFound) {
		return err
	}

	payload, err := json.Marshal(projection)
	if err != nil {
		return err
	}
	metadata := map[string]any{
		"workspace_id":          projection.WorkspaceID,
		"last_event_changed_at": projection.LastEventChangedAt,
		"last_processed_at":     projection.LastProcessedAt,
		"last_updated_at":       projection.LastUpdatedAt,
	}
	if record == nil {
		_, err = tx.Insert(ctx, taskStatusProjectionCollection, collectionstore.Document{
			ID: event.WorkspaceID, Payload: payload, ContentType: taskJSONContentType, Metadata: metadata,
		})
	} else {
		err = tx.Update(ctx, taskStatusProjectionCollection, event.WorkspaceID, collectionstore.DocumentPatch{
			Payload: &payload, Metadata: metadata,
		})
	}
	return err
}

func markStatusEventProcessedTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	event *StatusChangeEvent,
	processedAt string,
) error {
	processed := *event
	processed.ProcessedAt = stringPointer(processedAt)
	payload, err := json.Marshal(processed)
	if err != nil {
		return err
	}
	return tx.Update(ctx, taskStatusOutboxCollection, event.ID, collectionstore.DocumentPatch{
		Payload: &payload,
		Metadata: map[string]any{
			"workspace_id":   event.WorkspaceID,
			"task_id":        event.TaskID,
			"before_status":  string(event.BeforeStatus),
			"after_status":   string(event.AfterStatus),
			"before_is_done": event.BeforeIsDone,
			"after_is_done":  event.AfterIsDone,
			"changed_at":     event.ChangedAt,
			"processed_at":   processedAt,
		},
	})
}

func statusTaskStateDocumentID(workspaceID, taskID string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(workspaceID)) + "." +
		base64.RawURLEncoding.EncodeToString([]byte(taskID))
}

func statusDailyDocumentID(workspaceID, bucketDate string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(workspaceID)) + "." + bucketDate
}

func statusTaskStateMetadata(state StatusTaskState) map[string]any {
	metadata := map[string]any{
		"workspace_id":               state.WorkspaceID,
		"task_id":                    state.TaskID,
		"updated_at":                 state.UpdatedAt,
		"synthetic_starter_activity": state.SyntheticStarterActivity,
	}
	if state.FirstStartedAt != nil {
		metadata["first_started_at"] = *state.FirstStartedAt
	}
	if state.FirstCompletedAt != nil {
		metadata["first_completed_at"] = *state.FirstCompletedAt
	}
	return metadata
}

func removeStatusTaskContributionTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspaceID, taskID string,
) error {
	stateID := statusTaskStateDocumentID(workspaceID, taskID)
	stateRecord, err := tx.Get(ctx, taskStatusTaskStateCollection, stateID)
	if err == nil {
		var state StatusTaskState
		if err := json.Unmarshal(stateRecord.Payload, &state); err != nil {
			return err
		}
		if state.FirstCompletedAt != nil {
			bucketDate := statusUTCDate(*state.FirstCompletedAt)
			dailyID := statusDailyDocumentID(workspaceID, bucketDate)
			dailyRecord, getErr := tx.Get(ctx, taskStatusDailyCollection, dailyID)
			if getErr == nil {
				var daily StatusDailyProjection
				if err := json.Unmarshal(dailyRecord.Payload, &daily); err != nil {
					return err
				}
				if daily.ThroughputCount > 1 {
					daily.ThroughputCount--
					daily.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
					payload, err := json.Marshal(daily)
					if err != nil {
						return err
					}
					if err := tx.Update(ctx, taskStatusDailyCollection, dailyID, collectionstore.DocumentPatch{
						Payload: &payload,
						Metadata: map[string]any{
							"workspace_id":     daily.WorkspaceID,
							"bucket_date":      daily.BucketDate,
							"throughput_count": daily.ThroughputCount,
							"updated_at":       daily.UpdatedAt,
						},
					}); err != nil {
						return err
					}
				} else {
					if err := tx.Delete(ctx, taskStatusDailyCollection, dailyID); err != nil {
						return err
					}
				}
			} else if !errors.Is(getErr, collectionstore.ErrDocumentFound) {
				return getErr
			}
		}
		if err := tx.Delete(ctx, taskStatusTaskStateCollection, stateID); err != nil {
			return err
		}
	} else if !errors.Is(err, collectionstore.ErrDocumentFound) {
		return err
	}

	if _, err := tx.DeleteMany(ctx, taskStatusProcessedCollection, []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
		{Field: "task_id", Op: collectionstore.OpEqual, Value: taskID},
	}); err != nil {
		return err
	}
	return nil
}

func statusUTCDate(value string) string {
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err == nil {
		return parsed.UTC().Format(time.DateOnly)
	}
	parsed, err = time.Parse(time.RFC3339, value)
	if err == nil {
		return parsed.UTC().Format(time.DateOnly)
	}
	return strings.TrimSpace(value)
}
