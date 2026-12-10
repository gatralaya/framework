package framework

import (
	"context"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
)

func benchmarkTenantStore(b *testing.B, userID string) (*TenantDatabaseResolver, *TenantHandle, *collectionstore.Store) {
	b.Helper()
	resolver := NewTenantDatabaseResolver("/tmp/control.db", filepath.Join(b.TempDir(), "tenants"))
	handle, err := resolver.Open(userID)
	if err != nil {
		b.Fatal(err)
	}
	store := collectionstore.New(handle.DB)
	ctx := context.Background()
	if _, err := store.EnsureCollection(ctx, counterSpec()); err != nil {
		b.Fatal(err)
	}
	if _, err := store.Insert(ctx, "counters", collectionstore.Document{
		ID: "counter", Payload: []byte("counter"), ContentType: "text/plain",
		Metadata: map[string]any{"count": int64(0)},
	}); err != nil {
		b.Fatal(err)
	}
	return resolver, handle, store
}

func runFixedWorkers(b *testing.B, workers int, fn func()) {
	b.Helper()
	var next atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				index := next.Add(1)
				if index > int64(b.N) {
					return
				}
				fn()
			}
		}()
	}
	wg.Wait()
}

func incrementCounter(store *collectionstore.Store) error {
	_, err := store.FindOneAndUpdate(context.Background(), "counters", collectionstore.SearchOptions{},
		collectionstore.UpdateOps{Increment: map[string]any{"count": 1}})
	return err
}

// BenchmarkTenantWriteContention mengukur antrean writer pada satu tenant.
func BenchmarkTenantWriteContention(b *testing.B) {
	resolver, handle, store := benchmarkTenantStore(b, "bench-writer")
	defer func() { _ = resolver.Close(context.Background()) }()
	defer handle.Release()

	b.ResetTimer()
	runFixedWorkers(b, 8, func() {
		if err := incrementCounter(store); err != nil {
			b.Error(err)
		}
	})
}

// BenchmarkTenantReadParallel mengukur pembaca paralel pada satu tenant.
func BenchmarkTenantReadParallel(b *testing.B) {
	resolver, handle, store := benchmarkTenantStore(b, "bench-reader")
	defer func() { _ = resolver.Close(context.Background()) }()
	defer handle.Release()

	ctx := context.Background()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if _, err := store.Get(ctx, "counters", "counter"); err != nil {
				b.Error(err)
				return
			}
		}
	})
}

// BenchmarkDifferentTenantsParallel mengukur isolasi writer antar tenant.
func BenchmarkDifferentTenantsParallel(b *testing.B) {
	resolver := NewTenantDatabaseResolver("/tmp/control.db", filepath.Join(b.TempDir(), "tenants"))
	defer func() { _ = resolver.Close(context.Background()) }()

	const tenantCount = 4
	stores := make([]*collectionstore.Store, tenantCount)
	handles := make([]*TenantHandle, tenantCount)
	for i := 0; i < tenantCount; i++ {
		handle, err := resolver.Open("bench-tenant-" + string(rune('a'+i)))
		if err != nil {
			b.Fatal(err)
		}
		handles[i] = handle
		store := collectionstore.New(handle.DB)
		ctx := context.Background()
		if _, err := store.EnsureCollection(ctx, counterSpec()); err != nil {
			b.Fatal(err)
		}
		if _, err := store.Insert(ctx, "counters", collectionstore.Document{
			ID: "counter", Payload: []byte("counter"), ContentType: "text/plain",
			Metadata: map[string]any{"count": int64(0)},
		}); err != nil {
			b.Fatal(err)
		}
		stores[i] = store
	}
	defer func() {
		for _, handle := range handles {
			handle.Release()
		}
	}()

	var next atomic.Int64
	b.ResetTimer()
	runFixedWorkers(b, tenantCount, func() {
		index := int(next.Add(1)-1) % tenantCount
		if err := incrementCounter(stores[index]); err != nil {
			b.Error(err)
		}
	})
}
