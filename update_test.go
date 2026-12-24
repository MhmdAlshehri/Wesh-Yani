package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUpdate(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"tag_name":"v1.10"}`)) }))
	defer s.Close()
	updateAPI = s.URL + "/"
	for cur, want := range map[string]string{"1.0": "1.10", "1.9": "1.10", "1.10": "", "2.0": ""} {
		if g, err := newVersion(context.Background(), "a/b", cur); err != nil || g != want {
			t.Errorf("%s: %q", cur, g)
		}
	}
}

func TestContact(t *testing.T) {
	if g := contactLines("", ""); g != "" {
		t.Error(g)
	}
	if g := contactLines("a/wesh-yani", "x.com/a"); g != "GitHub: github.com/a/wesh-yani\nX: x.com/a\n" {
		t.Error(g)
	}
}
