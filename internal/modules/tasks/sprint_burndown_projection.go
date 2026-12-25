// Package tasks — event-driven projection for sprint burndown and burnup charts.
package tasks

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	appid "github.com/gatralaya/framework/internal/framework/id"
)

const sprintBurndownProjectionBatchSize = 50
const sprintBurndownBaselineID = "baseline-v1"

// sprintMetricDelta is the daily change in one sprint's task counts.
type sprintMetricDelta struct {
	totalScope             int64
	completed              int64
	syntheticTotalScope    int64
	syntheticCompleted     int64
	syntheticEventCount    int64
	scopeTaskRemoveID      string
	scopeTaskRemoveDone    bool
	scopeTaskDeletedID     string
	scopeTaskAddID         string
	scopeTaskAddDone       bool
	scopeTaskStateID       string
	scopeTaskStateDone     bool
	scopeTaskAuthoritative bool
	scopeAdditions         int64
	scopeRemovals          int64
}

// SprintBurndownProjectionForSprint reads history metadata for one workspace sprint.
func (r *Repository) SprintBurndownProjectionForSprint(
	workspaceID, sprintID string,
) (*SprintBurndownProjection, error) {
	record, err := r.store.Get(
		context.Background(),
		taskSprintBurndownProjectionCollection,
		sprintBurndownProjectionDocumentID(workspaceID, sprintID),
	)
	if errors.Is(err, collectionstore.ErrDocumentFound) ||
		errors.Is(err, collectionstore.ErrCollectionFound) {
		pending, pendingErr := r.pendingSprintBurndownEvents(workspaceID)
		if pendingErr != nil {
			return nil, pendingErr
		}
		if pending[sprintID] {
			return &SprintBurndownProjection{
				WorkspaceID:   workspaceID,
				SprintID:      sprintID,
				PendingEvents: true,
			}, nil
		}
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var projection SprintBurndownProjection
	if err := json.Unmarshal(record.Payload, &projection); err != nil {
		return nil, err
	}
	pending, pendingErr := r.pendingSprintBurndownEvents(workspaceID)
	if pendingErr != nil {
		return nil, pendingErr
	}
	projection.PendingEvents = pending[sprintID]
	return &projection, nil
}

// pendingSprintBurndownEvents reads only unprocessed metric outbox events for a workspace.
func (r *Repository) pendingSprintBurndownEvents(workspaceID string) (map[string]bool, error) {
	pendingSprints := make(map[string]bool)
	cursor := ""
	for {
		result, err := r.store.Search(context.Background(), taskSprintBurndownOutboxCollection,
			collectionstore.SearchOptions{
				Filters: []collectionstore.Filter{
					{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
					{Field: "processed", Op: collectionstore.OpEqual, Value: false},
				},
				SortBy: "sort_key",
				Limit:  collectionstore.MaxSearchLimit,
				Cursor: cursor,
			})
		if errors.Is(err, collectionstore.ErrCollectionFound) {
			return pendingSprints, nil
		}
		if err != nil {
			return nil, err
		}
		for i := range result.Documents {
			var event SprintBurndownEvent
			if err := json.Unmarshal(result.Documents[i].Payload, &event); err != nil {
				return nil, err
			}
			if event.BeforeSprintID != nil && strings.TrimSpace(*event.BeforeSprintID) != "" {
				pendingSprints[*event.BeforeSprintID] = true
			}
			if event.AfterSprintID != nil && strings.TrimSpace(*event.AfterSprintID) != "" {
				pendingSprints[*event.AfterSprintID] = true
			}
		}
		if result.NextCursor == "" {
			break
		}
		cursor = result.NextCursor
	}
	return pendingSprints, nil
}

// SprintBurndownDailyInPeriod reads indexed snapshots and the latest baseline before a period.
func (r *Repository) SprintBurndownDailyInPeriod(
	workspaceID, sprintID, startDate, endDate string,
) (*SprintBurndownProjection, []SprintBurndownDailyProjection, error) {
	projection, err := r.SprintBurndownProjectionForSprint(workspaceID, sprintID)
	if err != nil || projection == nil {
		return projection, []SprintBurndownDailyProjection{}, err
	}

	filters := []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
		{Field: "sprint_id", Op: collectionstore.OpEqual, Value: sprintID},
		{Field: "bucket_date", Op: collectionstore.OpLess, Value: startDate},
	}
	baseline, err := r.store.Search(context.Background(), taskSprintBurndownDailyCollection,
		collectionstore.SearchOptions{
			Filters: filters,
			SortBy:  "bucket_date",
			Desc:    true,
			Limit:   1,
		})
	if err != nil {
		return nil, nil, err
	}
	items := make([]SprintBurndownDailyProjection, 0)
	if len(baseline.Documents) > 0 {
		item, err := decodeSprintBurndownDaily(&baseline.Documents[0])
		if err != nil {
			return nil, nil, err
		}
		items = append(items, *item)
	}

	rangeFilters := []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
		{Field: "sprint_id", Op: collectionstore.OpEqual, Value: sprintID},
		{Field: "bucket_date", Op: collectionstore.OpGreaterEq, Value: startDate},
		{Field: "bucket_date", Op: collectionstore.OpLessEq, Value: endDate},
	}
	cursor := ""
	for {
		result, err := r.store.Search(context.Background(), taskSprintBurndownDailyCollection,
			collectionstore.SearchOptions{
				Filters: rangeFilters,
				SortBy:  "bucket_date",
				Limit:   collectionstore.MaxSearchLimit,
				Cursor:  cursor,
			})
		if err != nil {
			return nil, nil, err
		}
		for i := range result.Documents {
			item, err := decodeSprintBurndownDaily(&result.Documents[i])
			if err != nil {
				return nil, nil, err
			}
			items = append(items, *item)
		}
		if result.NextCursor == "" {
			break
		}
		cursor = result.NextCursor
	}
	return projection, items, nil
}

// SprintBurndownMetricsInPeriod reads async boundary snapshots and full-interval membership transitions.
func (r *Repository) SprintBurndownMetricsInPeriod(
	workspaceID, sprintID, startDate, endDate string,
) (*SprintBurndownMetricsProjection, error) {
	if _, err := time.Parse(time.DateOnly, startDate); err != nil {
		return nil, ErrInvalidSprintBurndownPeriod
	}
	start, err := time.Parse(time.DateOnly, startDate)
	if err != nil {
		return nil, ErrInvalidSprintBurndownPeriod
	}
	end, err := time.Parse(time.DateOnly, endDate)
	if err != nil || end.Before(start) {
		return nil, ErrInvalidSprintBurndownPeriod
	}

	projection, err := r.SprintBurndownProjectionForSprint(workspaceID, sprintID)
	if err != nil {
		return nil, err
	}
	result := &SprintBurndownMetricsProjection{
		InitialScopeTaskIDs: []string{},
		EndTaskStates:       map[string]SprintBurndownTaskEndState{},
	}
	if projection == nil || projection.HistoryAvailableFrom == "" {
		return result, nil
	}
	today := time.Now().UTC().Format(time.DateOnly)
	if startDate > today || endDate > today {
		return result, nil
	}
	historyStart, err := time.Parse(time.DateOnly, projection.HistoryAvailableFrom)
	if err != nil {
		return nil, ErrInvalidSprintBurndownPeriod
	}
	historyText := historyStart.Format(time.RFC3339)
	result.HistoryAvailableFrom = &historyText
	updated := projection.LastUpdatedAt
	if updated != "" {
		result.ProjectionUpdatedAt = &updated
	}
	if start.Before(historyStart) || end.Before(historyStart) {
		return result, nil
	}

	_, snapshots, err := r.SprintBurndownDailyInPeriod(workspaceID, sprintID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	ordered := append([]SprintBurndownDailyProjection(nil), snapshots...)
	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].BucketDate < ordered[j].BucketDate
	})

	var startSnapshot *SprintBurndownDailyProjection
	var endSnapshot *SprintBurndownDailyProjection
	for i := range ordered {
		daily := &ordered[i]
		if daily.BucketDate <= startDate {
			copy := *daily
			startSnapshot = &copy
		}
		if daily.BucketDate <= endDate {
			copy := *daily
			endSnapshot = &copy
		}
	}
	if startSnapshot == nil || endSnapshot == nil ||
		!startSnapshot.TaskStateAvailable || !endSnapshot.TaskStateAvailable {
		return result, nil
	}

	result.HistoryAvailable = true
	result.InitialScopeAvailable = true
	result.InitialScopeTaskIDs = append([]string(nil), startSnapshot.ScopeTaskIDs...)
	sort.Strings(result.InitialScopeTaskIDs)
	for _, state := range endSnapshot.TaskStates {
		result.EndTaskStates[state.TaskID] = SprintBurndownTaskEndState{
			IsDone: state.IsDone, Deleted: state.Deleted,
		}
	}

	var additions int64
	var removals int64
	for i := range ordered {
		daily := &ordered[i]
		if daily.BucketDate < startDate || daily.BucketDate > endDate {
			continue
		}
		additions += daily.ScopeAdditions
		removals += daily.ScopeRemovals
	}
	result.ScopeAdditions = &additions
	result.ScopeRemovals = &removals
	return result, nil
}

// SprintBurndownVelocityData reads projection metadata and latest daily snapshots
// for all requested sprint reference dates in a workspace.
func (r *Repository) SprintBurndownVelocityData(
	workspaceID string,
	referenceDates map[string]string,
) (map[string]*SprintBurndownProjection, map[string]*SprintBurndownDailyProjection, error) {
	projections := make(map[string]*SprintBurndownProjection)
	pendingSprints, err := r.pendingSprintBurndownEvents(workspaceID)
	if err != nil {
		return nil, nil, err
	}
	projectionCursor := ""
	for {
		result, err := r.store.Search(context.Background(), taskSprintBurndownProjectionCollection,
			collectionstore.SearchOptions{
				Filters: []collectionstore.Filter{{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID}},
				Limit:   collectionstore.MaxSearchLimit,
				Cursor:  projectionCursor,
			})
		if errors.Is(err, collectionstore.ErrCollectionFound) {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		for i := range result.Documents {
			var projection SprintBurndownProjection
			if err := json.Unmarshal(result.Documents[i].Payload, &projection); err != nil {
				return nil, nil, err
			}
			projection.PendingEvents = pendingSprints[projection.SprintID]
			projectionCopy := projection
			projections[projection.SprintID] = &projectionCopy
		}
		if result.NextCursor == "" {
			break
		}
		projectionCursor = result.NextCursor
	}
	for sprintID := range pendingSprints {
		if _, requested := referenceDates[sprintID]; requested {
			if projections[sprintID] == nil {
				projections[sprintID] = &SprintBurndownProjection{
					WorkspaceID:   workspaceID,
					SprintID:      sprintID,
					PendingEvents: true,
				}
			}
		}
	}

	maxReferenceDate := ""
	for _, referenceDate := range referenceDates {
		if referenceDate > maxReferenceDate {
			maxReferenceDate = referenceDate
		}
	}
	latest := make(map[string]*SprintBurndownDailyProjection)
	if maxReferenceDate == "" {
		return projections, latest, nil
	}
	dailyCursor := ""
	for {
		result, err := r.store.Search(context.Background(), taskSprintBurndownDailyCollection,
			collectionstore.SearchOptions{
				Filters: []collectionstore.Filter{
					{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
					{Field: "bucket_date", Op: collectionstore.OpLessEq, Value: maxReferenceDate},
				},
				SortBy: "bucket_date",
				Limit:  collectionstore.MaxSearchLimit,
				Cursor: dailyCursor,
			})
		if errors.Is(err, collectionstore.ErrCollectionFound) {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		for i := range result.Documents {
			daily, err := decodeSprintBurndownDaily(&result.Documents[i])
			if err != nil {
				return nil, nil, err
			}
			referenceDate, requested := referenceDates[daily.SprintID]
			if !requested || daily.BucketDate > referenceDate {
				continue
			}
			current := latest[daily.SprintID]
			if current == nil || daily.BucketDate > current.BucketDate {
				dailyCopy := *daily
				latest[daily.SprintID] = &dailyCopy
			}
		}
		if result.NextCursor == "" {
			break
		}
		dailyCursor = result.NextCursor
	}
	return projections, latest, nil
}

// ProcessSprintBurndownOutboxBatch projects a bounded batch of task metric events.
func ProcessSprintBurndownOutboxBatch(ctx context.Context, db *sql.DB, limit int) (int, error) {
	return ProcessSprintBurndownOutboxBatchWithStore(ctx, collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey())), db, limit)
}

// ProcessSprintBurndownOutboxBatchWithStore processes events using the supplied tenant store.
func ProcessSprintBurndownOutboxBatchWithStore(ctx context.Context, store *collectionstore.Store, db *sql.DB, limit int) (int, error) {
	return processSprintBurndownOutboxBatch(ctx, store, db, limit, true)
}

// processSprintBurndownOutboxBatch processes events with optional collection initialization.
func processSprintBurndownOutboxBatch(
	ctx context.Context,
	store *collectionstore.Store,
	db *sql.DB,
	limit int,
	ensureCollections bool,
) (int, error) {
	if db == nil {
		return 0, errors.New("database tasks tidak tersedia")
	}
	if store == nil {
		store = collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	}
	if limit < 1 {
		limit = 1
	}
	if limit > sprintBurndownProjectionBatchSize {
		limit = sprintBurndownProjectionBatchSize
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	if ensureCollections {
		if err := NewRepository(db).WithStore(store).EnsureCollections(); err != nil {
			return 0, err
		}
	}
	result, err := store.Search(ctx, taskSprintBurndownOutboxCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{
			{Field: "processed", Op: collectionstore.OpEqual, Value: false},
		},
		SortBy: "sort_key",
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
		var event SprintBurndownEvent
		if err := json.Unmarshal(result.Documents[i].Payload, &event); err != nil {
			return processed, fmt.Errorf("decode sprint burndown event %s: %w", result.Documents[i].ID, err)
		}
		event.ID = result.Documents[i].ID
		if err := processSprintBurndownEvent(ctx, store, &event); err != nil {
			return processed, err
		}
		processed++
	}
	return processed, nil
}

// initializeSprintBurndownHistory captures current sprint scope once before consuming new events.
func (r *Repository) initializeSprintBurndownHistory(ctx context.Context) error {
	if _, err := r.store.Get(ctx, taskSprintBurndownInitCollection, sprintBurndownBaselineID); err == nil {
		return nil
	} else if !errors.Is(err, collectionstore.ErrDocumentFound) {
		return err
	}
	now := Now()
	initializedAt, err := time.Parse(time.RFC3339Nano, now)
	if err != nil {
		return errors.New("waktu inisialisasi sprint burndown tidak valid")
	}
	initializedAt = initializedAt.UTC()
	changedAt := initializedAt.Format(time.RFC3339Nano)
	return r.store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		if _, err := tx.Get(ctx, taskSprintBurndownInitCollection, sprintBurndownBaselineID); err == nil {
			return nil
		} else if !errors.Is(err, collectionstore.ErrDocumentFound) {
			return err
		}

		records, err := searchAllTx(ctx, tx, taskItemsCollection, []collectionstore.Filter{
			{Field: "sprint_id", Op: collectionstore.OpNotEqual, Value: ""},
		})
		if err != nil && !errors.Is(err, collectionstore.ErrCollectionFound) {
			return err
		}
		for i := range records {
			task, err := decodeTask(&records[i])
			if err != nil {
				return err
			}
			if task.SprintID == nil || strings.TrimSpace(*task.SprintID) == "" {
				continue
			}
			isDone, err := taskStatusDoneTx(ctx, tx, task.WorkspaceID, task.Status)
			if err != nil {
				return err
			}
			if err := insertSprintBurndownEventWithProvenanceTx(
				ctx, tx, task.WorkspaceID, task.ID, nil, false, task.SprintID, isDone, changedAt,
				task.SyntheticStarterActivity,
			); err != nil {
				return err
			}
		}

		payload, err := json.Marshal(map[string]string{"initialized_at": changedAt})
		if err != nil {
			return err
		}
		_, err = tx.Insert(ctx, taskSprintBurndownInitCollection, collectionstore.Document{
			ID:          sprintBurndownBaselineID,
			Payload:     payload,
			ContentType: taskJSONContentType,
			Metadata:    map[string]any{"initialized_at": changedAt},
		})
		return err
	})
}

// processSprintBurndownEvent applies one outbox event and its idempotency marker atomically.
func processSprintBurndownEvent(
	ctx context.Context,
	store *collectionstore.Store,
	event *SprintBurndownEvent,
) error {
	if event == nil || strings.TrimSpace(event.ID) == "" ||
		strings.TrimSpace(event.WorkspaceID) == "" || strings.TrimSpace(event.TaskID) == "" {
		return errors.New("sprint burndown event tidak valid")
	}
	changedAt, err := time.Parse(time.RFC3339Nano, event.ChangedAt)
	if err != nil {
		return errors.New("waktu sprint burndown event tidak valid")
	}
	changedAt = changedAt.UTC()
	bucketDate := changedAt.Format(time.DateOnly)
	changedAtText := changedAt.Format(time.RFC3339Nano)
	processedAt := time.Now().UTC().Format(time.RFC3339Nano)

	return store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		if _, err := tx.Get(ctx, taskSprintBurndownProcessedCollection, event.ID); err == nil {
			return markSprintBurndownEventProcessedTx(ctx, tx, event, processedAt)
		} else if !errors.Is(err, collectionstore.ErrDocumentFound) {
			return err
		}

		stateID := sprintBurndownTaskStateDocumentID(event.WorkspaceID, event.TaskID)
		stateRecord, err := tx.Get(ctx, taskSprintBurndownTaskStateCollection, stateID)
		stateExists := err == nil
		var state SprintBurndownTaskState
		if stateExists {
			if err := json.Unmarshal(stateRecord.Payload, &state); err != nil {
				return err
			}
		} else if !errors.Is(err, collectionstore.ErrDocumentFound) {
			return err
		}

		deltas := make(map[string]sprintMetricDelta, 2)
		if stateExists {
			addSprintMetricContribution(deltas, state.SprintID, -1, state.IsDone, state.SyntheticStarterActivity)
			addSprintMetricContribution(
				deltas, event.AfterSprintID, 1, event.AfterIsDone, event.SyntheticStarterActivity,
			)
		} else {
			addSprintMetricContribution(
				deltas, event.AfterSprintID, 1, event.AfterIsDone, event.SyntheticStarterActivity,
			)
			if event.AfterSprintID == nil {
				addSprintMetricContribution(deltas, event.BeforeSprintID, 0, false, event.SyntheticStarterActivity)
			}
		}

		beforeSprint := ""
		if event.BeforeSprintID != nil {
			beforeSprint = *event.BeforeSprintID
		}
		afterSprint := ""
		if event.AfterSprintID != nil {
			afterSprint = *event.AfterSprintID
		}
		if beforeSprint != "" && beforeSprint != afterSprint {
			delta := deltas[beforeSprint]
			delta.scopeTaskRemoveID = event.TaskID
			delta.scopeTaskRemoveDone = event.BeforeIsDone
			if event.Deleted {
				delta.scopeTaskDeletedID = event.TaskID
			}
			delta.scopeTaskStateID = event.TaskID
			delta.scopeTaskStateDone = event.BeforeIsDone
			delta.scopeTaskAuthoritative = event.SyntheticStarterActivity
			delta.scopeRemovals++
			deltas[beforeSprint] = delta
		}
		if afterSprint != "" && afterSprint != beforeSprint {
			delta := deltas[afterSprint]
			delta.scopeTaskAddID = event.TaskID
			delta.scopeTaskAddDone = event.AfterIsDone
			delta.scopeTaskStateID = event.TaskID
			delta.scopeTaskStateDone = event.AfterIsDone
			delta.scopeTaskAuthoritative = event.SyntheticStarterActivity
			delta.scopeAdditions++
			deltas[afterSprint] = delta
		}
		if beforeSprint != "" && beforeSprint == afterSprint && event.BeforeIsDone != event.AfterIsDone {
			delta := deltas[beforeSprint]
			delta.scopeTaskStateID = event.TaskID
			delta.scopeTaskStateDone = event.AfterIsDone
			delta.scopeTaskAuthoritative = event.SyntheticStarterActivity
			deltas[beforeSprint] = delta
		}

		state = SprintBurndownTaskState{
			WorkspaceID: event.WorkspaceID,
			TaskID:      event.TaskID,
			SprintID:    cloneStringPointer(event.AfterSprintID),
			IsDone:      event.AfterIsDone,
			SyntheticStarterActivity: event.SyntheticStarterActivity ||
				(stateExists && state.SyntheticStarterActivity),
			LastChangedAt: changedAtText,
		}
		if err := saveSprintBurndownTaskStateTx(ctx, tx, stateID, state, stateRecord, stateExists); err != nil {
			return err
		}

		sprintIDs := make([]string, 0, len(deltas))
		for sprintID := range deltas {
			if event.SyntheticStarterActivity {
				delta := deltas[sprintID]
				delta.syntheticEventCount++
				deltas[sprintID] = delta
			}
			sprintIDs = append(sprintIDs, sprintID)
		}
		sort.Strings(sprintIDs)
		for _, sprintID := range sprintIDs {
			if err := applySprintBurndownDailyDeltaTx(
				ctx, tx, event.WorkspaceID, sprintID, bucketDate, deltas[sprintID], processedAt,
			); err != nil {
				return err
			}
			if err := updateSprintBurndownProjectionTx(
				ctx, tx, event.WorkspaceID, sprintID, bucketDate, changedAtText, processedAt,
			); err != nil {
				return err
			}
		}
		if err := insertProcessedSprintBurndownEventTx(ctx, tx, event, processedAt); err != nil {
			return err
		}
		return markSprintBurndownEventProcessedTx(ctx, tx, event, processedAt)
	})
}

// addSprintMetricContribution adds one task's signed contribution for its sprint.
func addSprintMetricContribution(
	deltas map[string]sprintMetricDelta,
	sprintID *string,
	sign int64,
	isDone bool,
	syntheticStarterActivity bool,
) {
	if sprintID == nil || strings.TrimSpace(*sprintID) == "" {
		return
	}
	delta := deltas[*sprintID]
	delta.totalScope += sign
	if isDone {
		delta.completed += sign
	}
	if syntheticStarterActivity {
		delta.syntheticTotalScope += sign
		if isDone {
			delta.syntheticCompleted += sign
		}
	}
	deltas[*sprintID] = delta
}

// saveSprintBurndownTaskStateTx inserts or updates a task's projected metric state.
func saveSprintBurndownTaskStateTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	documentID string,
	state SprintBurndownTaskState,
	record *collectionstore.Record,
	exists bool,
) error {
	payload, err := json.Marshal(state)
	if err != nil {
		return err
	}
	metadata := map[string]any{
		"workspace_id":               state.WorkspaceID,
		"task_id":                    state.TaskID,
		"sprint_id":                  pointerValue(state.SprintID),
		"is_done":                    state.IsDone,
		"synthetic_starter_activity": state.SyntheticStarterActivity,
		"last_changed_at":            state.LastChangedAt,
	}
	if !exists {
		_, err = tx.Insert(ctx, taskSprintBurndownTaskStateCollection, collectionstore.Document{
			ID: documentID, Payload: payload, ContentType: taskJSONContentType, Metadata: metadata,
		})
		return err
	}
	if record == nil {
		return errors.New("sprint burndown task state missing")
	}
	return tx.Update(ctx, taskSprintBurndownTaskStateCollection, documentID, collectionstore.DocumentPatch{
		Payload: &payload, Metadata: metadata,
	})
}

// applySprintBurndownDailyDeltaTx updates the event-day snapshot and later snapshots.
func applySprintBurndownDailyDeltaTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspaceID, sprintID, bucketDate string,
	delta sprintMetricDelta,
	updatedAt string,
) error {
	baseline, err := latestSprintBurndownDailyBeforeTx(ctx, tx, workspaceID, sprintID, bucketDate)
	if err != nil {
		return err
	}
	future, err := searchSprintBurndownDailyTx(ctx, tx, workspaceID, sprintID, bucketDate, "")
	if err != nil {
		return err
	}
	exactDateFound := false
	for i := range future {
		daily, err := decodeSprintBurndownDaily(&future[i])
		if err != nil {
			return err
		}
		if daily.BucketDate == bucketDate {
			exactDateFound = true
		}
		daily.TotalScope += delta.totalScope
		daily.Completed += delta.completed
		daily.SyntheticTotalScope += delta.syntheticTotalScope
		daily.SyntheticCompleted += delta.syntheticCompleted
		if daily.BucketDate == bucketDate {
			daily.SyntheticEventCount += delta.syntheticEventCount
			daily.ScopeAdditions += delta.scopeAdditions
			daily.ScopeRemovals += delta.scopeRemovals
		}
		daily.UpdatedAt = updatedAt
		applySprintBurndownTaskStateDelta(daily, delta)
		if err := validateSprintBurndownDaily(*daily); err != nil {
			return err
		}
		if err := saveSprintBurndownDailyTx(ctx, tx, *daily); err != nil {
			return err
		}
	}
	if exactDateFound {
		return nil
	}
	daily := SprintBurndownDailyProjection{
		WorkspaceID:         workspaceID,
		SprintID:            sprintID,
		BucketDate:          bucketDate,
		TotalScope:          delta.totalScope,
		Completed:           delta.completed,
		SyntheticTotalScope: delta.syntheticTotalScope,
		SyntheticCompleted:  delta.syntheticCompleted,
		SyntheticEventCount: delta.syntheticEventCount,
		ScopeAdditions:      delta.scopeAdditions,
		ScopeRemovals:       delta.scopeRemovals,
		UpdatedAt:           updatedAt,
	}
	if baseline != nil {
		daily.TotalScope += baseline.TotalScope
		daily.Completed += baseline.Completed
		daily.SyntheticTotalScope += baseline.SyntheticTotalScope
		daily.SyntheticCompleted += baseline.SyntheticCompleted
		daily.ScopeTaskIDs = append([]string(nil), baseline.ScopeTaskIDs...)
		daily.TaskStates = append([]SprintBurndownTaskStateProjection(nil), baseline.TaskStates...)
		daily.TaskStateAvailable = baseline.TaskStateAvailable
	}
	if baseline == nil &&
		(delta.scopeTaskAddID != "" || delta.scopeTaskRemoveID != "" || delta.scopeTaskStateID != "") {
		daily.TaskStateAvailable = true
	}
	applySprintBurndownTaskStateDelta(&daily, delta)
	if err := validateSprintBurndownDaily(daily); err != nil {
		return err
	}
	payload, err := json.Marshal(daily)
	if err != nil {
		return err
	}
	_, err = tx.Insert(ctx, taskSprintBurndownDailyCollection, collectionstore.Document{
		ID:          sprintBurndownDailyDocumentID(workspaceID, sprintID, bucketDate),
		Payload:     payload,
		ContentType: taskJSONContentType,
		Metadata:    sprintBurndownDailyMetadata(daily),
	})
	return err
}

// latestSprintBurndownDailyBeforeTx finds the preceding date's snapshot, if any.
func latestSprintBurndownDailyBeforeTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspaceID, sprintID, bucketDate string,
) (*SprintBurndownDailyProjection, error) {
	result, err := tx.Search(ctx, taskSprintBurndownDailyCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{
			{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
			{Field: "sprint_id", Op: collectionstore.OpEqual, Value: sprintID},
			{Field: "bucket_date", Op: collectionstore.OpLess, Value: bucketDate},
		},
		SortBy: "bucket_date",
		Desc:   true,
		Limit:  1,
	})
	if err != nil || len(result.Documents) == 0 {
		return nil, err
	}
	return decodeSprintBurndownDaily(&result.Documents[0])
}

// searchSprintBurndownDailyTx reads a date-ordered set of snapshots in one sprint.
func searchSprintBurndownDailyTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspaceID, sprintID, startDate, endDate string,
) ([]collectionstore.Record, error) {
	filters := []collectionstore.Filter{
		{Field: "workspace_id", Op: collectionstore.OpEqual, Value: workspaceID},
		{Field: "sprint_id", Op: collectionstore.OpEqual, Value: sprintID},
		{Field: "bucket_date", Op: collectionstore.OpGreaterEq, Value: startDate},
	}
	if endDate != "" {
		filters = append(filters, collectionstore.Filter{
			Field: "bucket_date", Op: collectionstore.OpLessEq, Value: endDate,
		})
	}
	records := make([]collectionstore.Record, 0)
	cursor := ""
	for {
		result, err := tx.Search(ctx, taskSprintBurndownDailyCollection, collectionstore.SearchOptions{
			Filters: filters,
			SortBy:  "bucket_date",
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

// saveSprintBurndownDailyTx updates an existing daily snapshot.
func saveSprintBurndownDailyTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	daily SprintBurndownDailyProjection,
) error {
	payload, err := json.Marshal(daily)
	if err != nil {
		return err
	}
	return tx.Update(ctx, taskSprintBurndownDailyCollection,
		sprintBurndownDailyDocumentID(daily.WorkspaceID, daily.SprintID, daily.BucketDate),
		collectionstore.DocumentPatch{Payload: &payload, Metadata: sprintBurndownDailyMetadata(daily)})
}

// sprintBurndownDailyMetadata returns the indexed metadata for a daily snapshot.
func sprintBurndownDailyMetadata(daily SprintBurndownDailyProjection) map[string]any {
	return map[string]any{
		"workspace_id":          daily.WorkspaceID,
		"sprint_id":             daily.SprintID,
		"bucket_date":           daily.BucketDate,
		"total_scope":           daily.TotalScope,
		"completed":             daily.Completed,
		"synthetic_total_scope": daily.SyntheticTotalScope,
		"synthetic_completed":   daily.SyntheticCompleted,
		"synthetic_event_count": daily.SyntheticEventCount,
		"task_state_available":  daily.TaskStateAvailable,
		"scope_additions":       daily.ScopeAdditions,
		"scope_removals":        daily.ScopeRemovals,
		"updated_at":            daily.UpdatedAt,
	}
}

// applySprintBurndownTaskStateDelta updates internal task IDs and end-state projections.
func applySprintBurndownTaskStateDelta(daily *SprintBurndownDailyProjection, delta sprintMetricDelta) {
	if !daily.TaskStateAvailable {
		return
	}
	if delta.scopeTaskRemoveID != "" {
		daily.ScopeTaskIDs = removeSprintBurndownTaskID(daily.ScopeTaskIDs, delta.scopeTaskRemoveID)
		upsertSprintBurndownTaskState(daily, delta.scopeTaskRemoveID, delta.scopeTaskRemoveDone)
	}
	if delta.scopeTaskDeletedID != "" {
		for i := range daily.TaskStates {
			if daily.TaskStates[i].TaskID == delta.scopeTaskDeletedID {
				daily.TaskStates[i].Deleted = true
				daily.TaskStates[i].IsDone = false
				break
			}
		}
	}
	if delta.scopeTaskAddID != "" {
		daily.ScopeTaskIDs = addSprintBurndownTaskID(daily.ScopeTaskIDs, delta.scopeTaskAddID)
		upsertSprintBurndownTaskState(daily, delta.scopeTaskAddID, delta.scopeTaskAddDone)
	}
	if delta.scopeTaskStateID != "" {
		if delta.scopeTaskStateID != delta.scopeTaskDeletedID {
			upsertSprintBurndownTaskState(daily, delta.scopeTaskStateID, delta.scopeTaskStateDone)
		}
	}
	sort.Strings(daily.ScopeTaskIDs)
	sort.Slice(daily.TaskStates, func(i, j int) bool {
		return daily.TaskStates[i].TaskID < daily.TaskStates[j].TaskID
	})
}

func addSprintBurndownTaskID(ids []string, taskID string) []string {
	for _, id := range ids {
		if id == taskID {
			return ids
		}
	}
	return append(ids, taskID)
}

func removeSprintBurndownTaskID(ids []string, taskID string) []string {
	filtered := ids[:0]
	for _, id := range ids {
		if id != taskID {
			filtered = append(filtered, id)
		}
	}
	return filtered
}

func upsertSprintBurndownTaskState(daily *SprintBurndownDailyProjection, taskID string, isDone bool) {
	for i := range daily.TaskStates {
		if daily.TaskStates[i].TaskID == taskID {
			daily.TaskStates[i].IsDone = isDone
			daily.TaskStates[i].Deleted = false
			return
		}
	}
	daily.TaskStates = append(daily.TaskStates, SprintBurndownTaskStateProjection{
		TaskID: taskID,
		IsDone: isDone,
	})
}

// validateSprintBurndownDaily checks the daily count invariants.
func validateSprintBurndownDaily(daily SprintBurndownDailyProjection) error {
	if daily.TotalScope < 0 || daily.Completed < 0 || daily.Completed > daily.TotalScope {
		return errors.New("sprint burndown projection invariant violated")
	}
	if daily.SyntheticTotalScope < 0 || daily.SyntheticTotalScope > daily.TotalScope {
		return errors.New("sprint burndown synthetic projection invariant violated")
	}
	if daily.SyntheticCompleted < 0 ||
		daily.SyntheticCompleted > daily.SyntheticTotalScope ||
		daily.SyntheticCompleted > daily.Completed {
		return errors.New("sprint burndown synthetic completion invariant violated")
	}
	return nil
}

// updateSprintBurndownProjectionTx records history coverage and consumer freshness.
func updateSprintBurndownProjectionTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspaceID, sprintID, bucketDate, changedAt, processedAt string,
) error {
	documentID := sprintBurndownProjectionDocumentID(workspaceID, sprintID)
	record, err := tx.Get(ctx, taskSprintBurndownProjectionCollection, documentID)
	exists := err == nil
	projection := SprintBurndownProjection{
		WorkspaceID:          workspaceID,
		SprintID:             sprintID,
		HistoryAvailableFrom: bucketDate,
		LastEventChangedAt:   changedAt,
		LastProcessedAt:      processedAt,
		LastUpdatedAt:        processedAt,
	}
	if exists {
		if err := json.Unmarshal(record.Payload, &projection); err != nil {
			return err
		}
		if bucketDate < projection.HistoryAvailableFrom {
			projection.HistoryAvailableFrom = bucketDate
		}
		if eventChangedAtAfter(changedAt, projection.LastEventChangedAt) {
			projection.LastEventChangedAt = changedAt
		}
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
		"workspace_id":           projection.WorkspaceID,
		"sprint_id":              projection.SprintID,
		"history_available_from": projection.HistoryAvailableFrom,
		"last_event_changed_at":  projection.LastEventChangedAt,
		"last_processed_at":      projection.LastProcessedAt,
		"last_updated_at":        projection.LastUpdatedAt,
	}
	if !exists {
		_, err = tx.Insert(ctx, taskSprintBurndownProjectionCollection, collectionstore.Document{
			ID: documentID, Payload: payload, ContentType: taskJSONContentType, Metadata: metadata,
		})
		return err
	}
	return tx.Update(ctx, taskSprintBurndownProjectionCollection, documentID,
		collectionstore.DocumentPatch{Payload: &payload, Metadata: metadata})
}

// eventChangedAtAfter compares event timestamps without relying on textual offsets.
func eventChangedAtAfter(candidate, current string) bool {
	candidateTime, candidateErr := time.Parse(time.RFC3339Nano, candidate)
	currentTime, currentErr := time.Parse(time.RFC3339Nano, current)
	return candidateErr == nil && (currentErr != nil || candidateTime.After(currentTime))
}

// insertProcessedSprintBurndownEventTx records a durable idempotency marker.
func insertProcessedSprintBurndownEventTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	event *SprintBurndownEvent,
	processedAt string,
) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = tx.Insert(ctx, taskSprintBurndownProcessedCollection, collectionstore.Document{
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

// markSprintBurndownEventProcessedTx marks an outbox event complete.
func markSprintBurndownEventProcessedTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	event *SprintBurndownEvent,
	processedAt string,
) error {
	processed := *event
	processed.ProcessedAt = stringPointer(processedAt)
	payload, err := json.Marshal(processed)
	if err != nil {
		return err
	}
	return tx.Update(ctx, taskSprintBurndownOutboxCollection, event.ID, collectionstore.DocumentPatch{
		Payload: &payload,
		Metadata: map[string]any{
			"workspace_id":               event.WorkspaceID,
			"task_id":                    event.TaskID,
			"changed_at":                 event.ChangedAt,
			"processed":                  true,
			"processed_at":               processedAt,
			"synthetic_starter_activity": event.SyntheticStarterActivity,
		},
	})
}

// decodeSprintBurndownDaily decodes a stored daily projection.
func decodeSprintBurndownDaily(record *collectionstore.Record) (*SprintBurndownDailyProjection, error) {
	var daily SprintBurndownDailyProjection
	if err := json.Unmarshal(record.Payload, &daily); err != nil {
		return nil, err
	}
	return &daily, nil
}

// insertSprintBurndownEventTx appends a task transition to the durable metric outbox.
func insertSprintBurndownEventTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspaceID, taskID string,
	beforeSprintID *string,
	beforeIsDone bool,
	afterSprintID *string,
	afterIsDone bool,
	changedAt string,
) error {
	return insertSprintBurndownEventWithProvenanceTx(
		ctx, tx, workspaceID, taskID, beforeSprintID, beforeIsDone, afterSprintID, afterIsDone, changedAt, false,
	)
}

// insertSprintBurndownEventWithProvenanceTx appends a transition with its sample-data provenance.
func insertSprintBurndownEventWithProvenanceTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspaceID, taskID string,
	beforeSprintID *string,
	beforeIsDone bool,
	afterSprintID *string,
	afterIsDone bool,
	changedAt string,
	syntheticStarterActivity bool,
) error {
	return insertSprintBurndownEventWithStateTx(
		ctx, tx, workspaceID, taskID, beforeSprintID, beforeIsDone, afterSprintID, afterIsDone,
		changedAt, false, syntheticStarterActivity,
	)
}

// insertSprintBurndownDeletionEventTx appends an explicit task-deletion transition.
func insertSprintBurndownDeletionEventTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspaceID, taskID string,
	beforeSprintID *string,
	beforeIsDone bool,
	changedAt string,
	syntheticStarterActivity bool,
) error {
	return insertSprintBurndownEventWithStateTx(
		ctx, tx, workspaceID, taskID, beforeSprintID, beforeIsDone, nil, false,
		changedAt, true, syntheticStarterActivity,
	)
}

func insertSprintBurndownEventWithStateTx(
	ctx context.Context,
	tx *collectionstore.Tx,
	workspaceID, taskID string,
	beforeSprintID *string,
	beforeIsDone bool,
	afterSprintID *string,
	afterIsDone bool,
	changedAt string,
	deleted bool,
	syntheticStarterActivity bool,
) error {
	eventID, err := appid.NewULID()
	if err != nil {
		return err
	}
	event := SprintBurndownEvent{
		ID:                       eventID,
		WorkspaceID:              workspaceID,
		TaskID:                   taskID,
		BeforeSprintID:           cloneStringPointer(beforeSprintID),
		BeforeIsDone:             beforeIsDone,
		AfterSprintID:            cloneStringPointer(afterSprintID),
		AfterIsDone:              afterIsDone,
		Deleted:                  deleted,
		SyntheticStarterActivity: syntheticStarterActivity,
		ChangedAt:                changedAt,
	}
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	sortKey := sprintBurndownEventSortKey(changedAt, time.Now().UTC(), eventID)
	if sortKey == "" {
		return errors.New("waktu sprint burndown event tidak valid")
	}
	_, err = tx.Insert(ctx, taskSprintBurndownOutboxCollection, collectionstore.Document{
		ID:          eventID,
		Payload:     payload,
		ContentType: taskJSONContentType,
		Metadata: map[string]any{
			"workspace_id":               workspaceID,
			"task_id":                    taskID,
			"changed_at":                 changedAt,
			"sort_key":                   sortKey,
			"processed":                  false,
			"processed_at":               nil,
			"synthetic_starter_activity": syntheticStarterActivity,
		},
	})
	return err
}

// sprintBurndownEventSortKey orders equal event times by durable insertion sequence.
func sprintBurndownEventSortKey(changedAt string, insertedAt time.Time, eventID string) string {
	changed, err := time.Parse(time.RFC3339Nano, changedAt)
	if err != nil {
		return ""
	}
	const sortableTimestamp = "2006-01-02T15:04:05.000000000Z"
	return changed.UTC().Format(sortableTimestamp) + "|" +
		insertedAt.UTC().Format(sortableTimestamp) + "|" + eventID
}

// sprintBurndownTaskStateDocumentID returns a collision-safe task projection key.
func sprintBurndownTaskStateDocumentID(workspaceID, taskID string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(workspaceID)) + "." +
		base64.RawURLEncoding.EncodeToString([]byte(taskID))
}

// sprintBurndownProjectionDocumentID returns a collision-safe sprint projection key.
func sprintBurndownProjectionDocumentID(workspaceID, sprintID string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(workspaceID)) + "." +
		base64.RawURLEncoding.EncodeToString([]byte(sprintID))
}

// sprintBurndownDailyDocumentID returns a unique key for one sprint and UTC day.
func sprintBurndownDailyDocumentID(workspaceID, sprintID, bucketDate string) string {
	return sprintBurndownProjectionDocumentID(workspaceID, sprintID) + "." + bucketDate
}

// cloneStringPointer copies an optional string value.
func cloneStringPointer(value *string) *string {
	if value == nil {
		return nil
	}
	copied := *value
	return &copied
}
