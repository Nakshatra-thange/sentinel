package api

import (
	"errors"
	"net/http/httptest"
	"sentinel/internal/store"
	"testing"
)

func TestPageAndErrors(t *testing.T) {
	for q, want := range map[string]bool{"": true, "?cursor=2&limit=100": true, "?cursor=a": false, "?limit=101": false, "?limit=0": false} {
		_, _, ok := page(httptest.NewRequest("GET", "/"+q, nil))
		if ok != want {
			t.Fatal(q)
		}
	}
	for e, want := range map[error]int{store.Missing: 404, store.Invalid: 422, store.Conflict: 409, errors.New("private"): 503} {
		n, _ := status(e)
		if n != want {
			t.Fatal(n)
		}
	}
}
