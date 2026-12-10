package workspaces

import (
	"fmt"
	"sync"
	"testing"
)

// TestSharedWorkspaceOwnerHotspot memastikan database owner tetap melayani
// banyak anggota secara serentak tanpa kehilangan status membership.
func TestSharedWorkspaceOwnerHotspot(t *testing.T) {
	const memberCount = 8
	users := []UserRef{{ID: "owner", Email: "owner@example.com"}}
	for i := 0; i < memberCount; i++ {
		users = append(users, UserRef{
			ID:    fmt.Sprintf("member-%d", i),
			Email: fmt.Sprintf("member-%d@example.com", i),
		})
	}
	_, service := testServiceWithUsers(t, users...)

	workspace, err := service.CreateWorkspace("owner", "Shared")
	if err != nil {
		t.Fatalf("buat workspace: %v", err)
	}
	for i := 0; i < memberCount; i++ {
		joinWorkspace(t, service, "owner", workspace.ID,
			fmt.Sprintf("member-%d@example.com", i), fmt.Sprintf("member-%d", i))
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < memberCount; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			role, ok, err := service.Membership(workspace.ID, fmt.Sprintf("member-%d", i))
			if err != nil {
				t.Errorf("pemeriksaan membership ke-%d: %v", i, err)
				return
			}
			if !ok || role != RoleMember {
				t.Errorf("membership ke-%d = %q, %v; want member, true", i, role, ok)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	members, err := service.ListWorkspaceMembers("owner", workspace.ID)
	if err != nil {
		t.Fatalf("daftar anggota: %v", err)
	}
	if len(members) != memberCount+1 {
		t.Fatalf("jumlah anggota = %d, want %d", len(members), memberCount+1)
	}
}
