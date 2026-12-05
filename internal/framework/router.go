package framework

import (
	"net/http"
)

// AccessLevel menentukan tingkat otorisasi rute.
type AccessLevel int

const (
	// AccessPublic dapat diakses tanpa autentikasi.
	AccessPublic AccessLevel = iota
	// AccessPrivate memerlukan sesi yang valid.
	AccessPrivate
)

// Route mendefinisikan satu rute HTTP.
type Route struct {
	Method  string
	Path    string
	Handler http.HandlerFunc
	Access  AccessLevel
}

// Group adalah kumpulan rute yang bisa dipasang bersama.
type Group struct {
	Prefix string
	Routes []Route
	Access AccessLevel
}

// Mount memasang semua rute group ke mux dengan awalan path.
func (g Group) Mount(mux *http.ServeMux) {
	for _, r := range g.Routes {
		path := g.Prefix + r.Path
		access := r.Access
		if access == AccessPublic {
			access = g.Access
		}
		mux.HandleFunc(r.Method+" "+path, wrap(r.Handler, access))
	}
}

// wrap mengemas handler dengan middleware otorisasi.
func wrap(h http.HandlerFunc, access AccessLevel) http.HandlerFunc {
	if access == AccessPrivate {
		return func(w http.ResponseWriter, r *http.Request) {
			Private(h).ServeHTTP(w, r)
		}
	}
	return h
}
