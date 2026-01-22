package client

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetSuccess(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true}`)
	}))
	t.Cleanup(ts.Close)

	c := New()
	c.httpClient = ts.Client()

	resp := c.Get(ts.URL, nil)
	if resp == nil {
		t.Fatalf("expected response bytes, got nil")
	}

	expected := []byte(`{"ok":true}`)
	if string(resp) != string(expected) {
		t.Fatalf("expected %s, got %s", expected, resp)
	}
}
