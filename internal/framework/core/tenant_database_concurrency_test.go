package framework

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
)

func TestConcurrentOpenSameUserSharesDatabase(t *testing.T) {
	resolver := NewTenantDatabaseResolver("/tmp/control.db", t.TempDir())
	t.Cleanup(func() { _ = resolver.Close(t.Context()) })

	const workers = 12
	handles := make([]*TenantHandle, workers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			handle, err := resolver.Open("shared-user")
			if err != nil {
				t.Errorf("buka tenant bersama: %v", err)
				return
			}
			handles[i] = handle
		}(i)
	}
	close(start)
	wg.Wait()

	first := handles[0]
	if first == nil {
		t.Fatal("tidak ada handle yang berhasil dibuka")
	}
	for i, handle := range handles {
		if handle == nil {
			continue
		}
		if handle.DB != first.DB {
			t.Errorf("handle ke-%d memakai database berbeda", i)
		}
		handle.Release()
	}
}

func TestEvictionWaitsForActiveLease(t *testing.T) {
	t.Setenv("TENANT_IDLE_TTL", "1ms")
	resolver := NewTenantDatabaseResolver("/tmp/control.db", t.TempDir())
	t.Cleanup(func() { _ = resolver.Close(t.Context()) })

	handle, err := resolver.Open("busy-user")
	if err != nil {
		t.Fatal(err)
	}
	db := handle.DB
	resolver.evictIdle()
	if err := db.PingContext(t.Context()); err != nil {
		t.Fatalf("handle aktif ikut ditutup saat eviction: %v", err)
	}
	handle.Release()
	handle.Release() // idempoten

	time.Sleep(5 * time.Millisecond)
	resolver.evictIdle()
	if err := db.PingContext(context.Background()); err == nil {
		t.Fatal("handle idle tidak ditutup setelah eviction")
	}
	reopened, err := resolver.Open("busy-user")
	if err != nil {
		t.Fatalf("buka ulang setelah eviction: %v", err)
	}
	defer reopened.Release()
	if reopened.DB == db {
		t.Fatal("resolver memakai kembali handle yang sudah dievict")
	}
}

func TestTenantEvictionReleasesSchemaCache(t *testing.T) {
	t.Setenv("TENANT_IDLE_TTL", "1ms")
	resolver := NewTenantDatabaseResolver("/tmp/control.db", t.TempDir())
	t.Cleanup(func() { _ = resolver.Close(t.Context()) })

	handle, err := resolver.Open("schema-cache-user")
	if err != nil {
		t.Fatal(err)
	}
	store := collectionstore.New(handle.DB)
	spec := collectionstore.CollectionSpec{Name: "eviction-cache"}
	if _, err := store.CreateCollection(context.Background(), spec); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CollectionSchema(context.Background(), spec.Name); err != nil {
		t.Fatal(err)
	}
	handle.Release()

	time.Sleep(5 * time.Millisecond)
	resolver.evictIdle()

	reopened, err := resolver.Open("schema-cache-user")
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Release()
	if _, err := reopened.Exec(`DROP TABLE "eviction-cache"`); err != nil {
		t.Fatal(err)
	}
	_, err = collectionstore.New(reopened.DB).CollectionSchema(context.Background(), spec.Name)
	if !errors.Is(err, collectionstore.ErrCollectionFound) {
		t.Fatalf("CollectionSchema after eviction = %v; want ErrCollectionFound", err)
	}
}

func TestMaxHandlesGivesBackpressure(t *testing.T) {
	t.Setenv("TENANT_MAX_HANDLES", "1")
	resolver := NewTenantDatabaseResolver("/tmp/control.db", t.TempDir())
	t.Cleanup(func() { _ = resolver.Close(t.Context()) })

	first, err := resolver.Open("user-a")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := resolver.Open("user-b"); err == nil || !strings.Contains(err.Error(), "batas handle tenant") {
		t.Fatalf("buka user kedua = %v, harap error batas handle", err)
	}
	first.Release()
	second, err := resolver.Open("user-b")
	if err != nil {
		t.Fatalf("buka user setelah handle dibebaskan: %v", err)
	}
	second.Release()
}

// R1: Close harus menunggu pembukaan in-flight dan menolak/menutup handle yang
// selesai dibuka setelah resolver ditutup.
func TestCloseWaitsForInflightOpen(t *testing.T) {
	resolver := NewTenantDatabaseResolver("/tmp/control.db", t.TempDir())
	openStarted := make(chan struct{})
	releaseOpen := make(chan struct{})
	resolver.openHook = func(string) {
		close(openStarted)
		<-releaseOpen
	}

	openErr := make(chan error, 1)
	go func() {
		_, err := resolver.Open("slow-user")
		openErr <- err
	}()
	<-openStarted

	closeErr := make(chan error, 1)
	go func() { closeErr <- resolver.Close(context.Background()) }()
	select {
	case err := <-closeErr:
		t.Fatalf("Close selesai saat pembukaan masih in-flight: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	if _, err := resolver.Open("late-user"); !errors.Is(err, errResolverClosed) {
		t.Fatalf("Open setelah Close dimulai = %v, want errResolverClosed", err)
	}

	close(releaseOpen)
	select {
	case err := <-closeErr:
		if err != nil {
			t.Fatalf("Close: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Close tidak selesai setelah pembukaan in-flight berakhir")
	}
	if err := <-openErr; !errors.Is(err, errResolverClosed) {
		t.Fatalf("pembukaan yang selesai setelah Close = %v, want errResolverClosed", err)
	}
	if _, err := resolver.Open("slow-user"); !errors.Is(err, errResolverClosed) {
		t.Fatalf("handle baru tidak boleh muncul setelah Close: %v", err)
	}
}

// R2: timeout Close tidak boleh menutup handle yang masih ber-lease.
func TestCloseTimeoutDoesNotCloseLeasedHandle(t *testing.T) {
	resolver := NewTenantDatabaseResolver("/tmp/control.db", t.TempDir())
	handle, err := resolver.Open("leased-user")
	if err != nil {
		t.Fatal(err)
	}
	db := handle.DB

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if err := resolver.Close(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Close saat lease aktif = %v, want deadline exceeded", err)
	}
	if err := db.PingContext(context.Background()); err != nil {
		t.Fatalf("handle ber-lease ikut ditutup saat timeout: %v", err)
	}

	handle.Release()
	if err := resolver.Close(context.Background()); err != nil {
		t.Fatalf("Close setelah lease dilepaskan: %v", err)
	}
}

func TestCloseWaitsUntilLeaseReleased(t *testing.T) {
	resolver := NewTenantDatabaseResolver("/tmp/control.db", t.TempDir())
	handle, err := resolver.Open("wait-user")
	if err != nil {
		t.Fatal(err)
	}
	closeErr := make(chan error, 1)
	go func() { closeErr <- resolver.Close(context.Background()) }()
	select {
	case err := <-closeErr:
		t.Fatalf("Close selesai sebelum lease dilepaskan: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	handle.Release()
	select {
	case err := <-closeErr:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Close tidak selesai setelah lease dilepaskan")
	}
}

func TestOpenFailureIsCounted(t *testing.T) {
	badRoot := filepath.Join(t.TempDir(), "file-bukan-direktori")
	if err := os.WriteFile(badRoot, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	before := tenantOpenFailures.With().Value()
	resolver := NewTenantDatabaseResolver("/tmp/control.db", badRoot)
	t.Cleanup(func() { _ = resolver.Close(t.Context()) })
	if _, err := resolver.Open("user-gagal"); err == nil {
		t.Fatal("pembukaan dengan root bukan direktori seharusnya gagal")
	}
	if got := tenantOpenFailures.With().Value(); got <= before {
		t.Fatalf("metrik kegagalan tidak bertambah: before=%d after=%d", before, got)
	}
}
