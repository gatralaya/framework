package metrics

import "os"

var (
	// DBFileSizeBytes mengamati ukuran file database (label: control/tenant).
	DBFileSizeBytes = Default().Gauge("gatra_db_file_size_bytes", "ukuran file database dalam byte", "database")
	// DBWALSizeBytes mengamati ukuran file WAL (label: control/tenant).
	DBWALSizeBytes = Default().Gauge("gatra_db_wal_size_bytes", "ukuran file WAL dalam byte", "database")
)

// ObserveFileSizes mencatat ukuran file database dan WAL. Path yang bukan file
// (misalnya database dalam memori) diabaikan tanpa error.
func ObserveFileSizes(database, path string) {
	if path == "" || path == ":memory:" {
		return
	}
	if info, err := os.Stat(path); err == nil {
		DBFileSizeBytes.With(database).Set(info.Size())
	}
	if info, err := os.Stat(path + "-wal"); err == nil {
		DBWALSizeBytes.With(database).Set(info.Size())
	} else {
		DBWALSizeBytes.With(database).Set(0)
	}
}
