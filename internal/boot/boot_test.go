package boot

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthMux(t *testing.T) {
	srv := httptest.NewServer(HealthMux())
	t.Cleanup(srv.Close)

	for _, path := range []string{"/healthz", "/readyz"} {
		res, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("%s status = %d, want 200", path, res.StatusCode)
		}
	}
}
