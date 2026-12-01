package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Go 1.27: NewTestServer closes itself when the test ends.
func TestWithNewTestServer(t *testing.T) {
	srv := httptest.NewTestServer(t, newTestServer(t).Handler())
	resp, err := srv.Client().Get(srv.URL + "/nope")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	assertStatus(t, resp.StatusCode, http.StatusNotFound)
}
