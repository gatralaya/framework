package framework

import (
	"context"
	"sync"
	"testing"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
)

func counterSpec() collectionstore.CollectionSpec {
	return collectionstore.CollectionSpec{
		Name: "counters",
		Fields: []collectionstore.Field{
			{Key: "count", Type: collectionstore.FieldInteger, Required: true, Indexed: true},
		},
	}
}

func seedCounter(t *testing.T, store *collectionstore.Store) {
	t.Helper()
	ctx := context.Background()
	if _, err := store.EnsureCollection(ctx, counterSpec()); err != nil {
		t.Fatalf("ensure collection: %v", err)
	}
	if _, err := store.Insert(ctx, "counters", collectionstore.Document{
		ID: "counter", Payload: []byte("counter"), ContentType: "text/plain",
		Metadata: map[string]any{"count": int64(0)},
	}); err != nil {
		t.Fatalf("insert counter: %v", err)
	}
}

func incrementConcurrently(t *testing.T, store *collectionstore.Store, workers int) {
	t.Helper()
	ctx := context.Background()
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := store.FindOneAndUpdate(ctx, "counters", collectionstore.SearchOptions{}, collectionstore.UpdateOps{
				Increment: map[string]any{"count": 1},
			})
			if err != nil {
				t.Errorf("increment atomik: %v", err)
			}
		}()
	}
	close(start)
	wg.Wait()
}

func assertCounter(t *testing.T, store *collectionstore.Store, want int) {
	t.Helper()
	record, err := store.Get(context.Background(), "counters", "counter")
	if err != nil {
		t.Fatalf("baca counter: %v", err)
	}
	count, _ := record.Metadata["count"].(int64)
	if int(count) != want {
		t.Fatalf("counter = %d, want %d", count, want)
	}
}

func TestConcurrentWritersAndReadersOnSameTenant(t *testing.T) {
	resolver := NewTenantDatabaseResolver("/tmp/control.db", t.TempDir())
	t.Cleanup(func() { _ = resolver.Close(t.Context()) })
	handle, err := resolver.Open("writer-user")
	if err != nil {
		t.Fatal(err)
	}
	defer handle.Release()
	store := collectionstore.New(handle.DB)
	seedCounter(t, store)

	const workers = 12
	incrementConcurrently(t, store, workers)
	assertCounter(t, store, workers)
}

func TestWritesOnDifferentTenantsDoNotShareSQLiteLock(t *testing.T) {
	resolver := NewTenantDatabaseResolver("/tmp/control.db", t.TempDir())
	t.Cleanup(func() { _ = resolver.Close(t.Context()) })

	stores := make([]*collectionstore.Store, 2)
	for i, userID := range []string{"tenant-a", "tenant-b"} {
		handle, err := resolver.Open(userID)
		if err != nil {
			t.Fatal(err)
		}
		defer handle.Release()
		stores[i] = collectionstore.New(handle.DB)
		seedCounter(t, stores[i])
	}
	if stores[0] == stores[1] {
		t.Fatal("tenant berbeda tidak boleh memakai store yang sama")
	}

	var wg sync.WaitGroup
	for _, store := range stores {
		wg.Add(1)
		go func(store *collectionstore.Store) {
			defer wg.Done()
			incrementConcurrently(t, store, 8)
		}(store)
	}
	wg.Wait()
	for _, store := range stores {
		assertCounter(t, store, 8)
	}
}
