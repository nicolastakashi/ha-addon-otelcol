package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExists(t *testing.T) {
	for _, tc := range []struct {
		name      string
		token     int
		manifest  int
		published bool
		wantErr   bool
	}{
		{"published", 200, 200, true, false},
		{"missing", 200, 404, false, false},
		{"registry error", 200, 500, false, true},
		{"rate limited", 200, 429, false, true},
		{"token denied", 403, 200, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/token":
					if r.URL.Query().Get("scope") != "repository:o/amd64-addon-otelcol:pull" {
						t.Errorf("scope = %q", r.URL.Query().Get("scope"))
					}
					w.WriteHeader(tc.token)
					w.Write([]byte(`{"token":"t"}`))
				case "/v2/o/amd64-addon-otelcol/manifests/1.2.3":
					if r.Method != http.MethodHead || r.Header.Get("Authorization") != "Bearer t" {
						t.Errorf("manifest request: %s %q", r.Method, r.Header.Get("Authorization"))
					}
					w.WriteHeader(tc.manifest)
				default:
					t.Errorf("unexpected path %s", r.URL.Path)
				}
			}))
			defer srv.Close()

			got, err := exists(srv.Client(), srv.URL, "o/amd64-addon-otelcol", "1.2.3", "u", "p")
			if (err != nil) != tc.wantErr || got != tc.published {
				t.Fatalf("exists = %v, %v; want %v, err %v", got, err, tc.published, tc.wantErr)
			}
		})
	}
}
