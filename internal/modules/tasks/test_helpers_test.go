package tasks

import "testing"

func createTaskInStatusForTest(
	t *testing.T,
	service *Service,
	actorID, workspaceID, title string,
	status TaskStatus,
	assigneeID *string,
) *Task {
	t.Helper()
	if workspaceID == "" {
		workspace, err := service.PersonalWorkspace(actorID)
		if err != nil {
			t.Fatal(err)
		}
		workspaceID = workspace.ID
	}
	task, err := service.CreateTaskInWorkspace(
		actorID, workspaceID, title, "", TaskStatusTodo, assigneeID,
	)
	if err != nil {
		t.Fatal(err)
	}
	if status == TaskStatusTodo {
		return task
	}
	task = assignTaskToSprintForTest(t, service, task)
	task, err = service.UpdateTaskByID(actorID, task.ID, UpdateRequest{Status: &status})
	if err != nil {
		t.Fatal(err)
	}
	return task
}

func createPersonalTaskInStatusForTest(
	t *testing.T,
	service *Service,
	ownerID, title string,
	status TaskStatus,
) *Task {
	t.Helper()
	return createTaskInStatusForTest(t, service, ownerID, "", title, status, nil)
}

func assignTaskToSprintForTest(t *testing.T, service *Service, task *Task) *Task {
	t.Helper()
	sprintID := "test-sprint"
	assigned, err := service.repo.SetSprintInWorkspace(task.ID, task.WorkspaceID, &sprintID, Now())
	if err != nil {
		t.Fatal(err)
	}
	return assigned
}
