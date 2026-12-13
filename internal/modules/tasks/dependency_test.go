package tasks

import (
	"errors"
	"testing"

	"github.com/gatralaya/framework/internal/modules/workspaces"
)

func TestTaskDependencyContractValidatesWorkspaceAndCycle(t *testing.T) {
	db, service := testServiceWithUsers(t,
		UserRef{ID: "owner", Email: "owner@example.com"},
	)
	workspaceService := workspaces.NewService(workspaces.NewRepository(db))
	workspace, err := workspaceService.CreateWorkspace("owner", "Plan")
	if err != nil {
		t.Fatal(err)
	}
	first, err := service.CreateTaskInWorkspace(
		"owner", workspace.ID, "First", "", TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.CreateTaskInWorkspace(
		"owner", workspace.ID, "Second", "", TaskStatusTodo, nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	updated, err := service.UpdateTaskByID("owner", second.ID, UpdateRequest{
		DependencyTaskIDs: NullableStringSlice{
			Set:   true,
			Value: []string{first.ID},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.DependencyTaskIDs) != 1 ||
		updated.DependencyTaskIDs[0] != first.ID {
		t.Fatalf("dependency ids = %#v", updated.DependencyTaskIDs)
	}

	_, err = service.UpdateTaskByID("owner", first.ID, UpdateRequest{
		DependencyTaskIDs: NullableStringSlice{
			Set:   true,
			Value: []string{second.ID},
		},
	})
	if !errors.Is(err, ErrInvalidDependency) {
		t.Fatalf("cycle error = %v", err)
	}
}
