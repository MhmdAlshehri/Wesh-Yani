package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUpdate(t *testing.T) {
	tag := "v1.10"
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"tag_name":"` + tag + `"}`)) }))
	defer s.Close()
	updateAPI = s.URL + "/"
	for cur, want := range map[string]string{"1.0": "1.10", "1.9": "1.10", "1.10": "", "2.0": ""} {
		if g, err := newVersion(context.Background(), "a/b", cur); err != nil || g != want {
			t.Errorf("%s: %q", cur, g)
		}
	}
	tag = "11"
	if g, err := newVersion(context.Background(), "a/b", "1.2"); err != nil || g != "" {
		t.Errorf("tag without a dot: %q", g)
	}
}
