package main

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fake engine on the app's own port
func fakeEngine(t *testing.T, h http.HandlerFunc) {
	l, err := net.Listen("tcp", enginePort)
	if err != nil {
		t.Skip(err)
	}
	s := httptest.NewUnstartedServer(h)
	s.Listener = l
	s.Start()
	t.Cleanup(s.Close)
}

func TestFallback(t *testing.T) {
	for _, c := range []struct {
		slimWorks bool
		want      string
	}{{true, modelSmall}, {false, "translategemma:4b"}} {
		t.Run(c.want, func(t *testing.T) {
			have := ""
			fakeEngine(t, func(w http.ResponseWriter, r *http.Request) {
				var b struct{ Model string }
				json.NewDecoder(r.Body).Decode(&b)
				switch r.URL.Path {
				case "/api/pull":
					if b.Model == modelSmall && !c.slimWorks {
						w.Write([]byte(`{"error":"not found"}` + "\n"))
						return
					}
					have = b.Model
					w.Write([]byte(`{"status":"success"}` + "\n"))
				case "/api/tags":
					json.NewEncoder(w).Encode(map[string]any{"models": []map[string]string{{"name": have}}})
				case "/api/delete":
					have = ""
				}
			})
			if err := getModel(context.Background(), modelSmall, func(int64, int64) {}); err != nil {
				t.Fatal(err)
			}
			if n := installedName(modelSmall); n != c.want {
				t.Fatal(n)
			}
			if installedName(modelBig) != "" {
				t.Fatal("big reported")
			}
			deleteModel(modelSmall)
			if installedName(modelSmall) != "" {
				t.Fatal("not deleted")
			}
		})
	}
}

// Runs against a real engine that holds a stand-in model under the slim model's name.
func TestRealEngine(t *testing.T) {
	if os.Getenv("REAL_ENGINE") == "" {
		t.Skip()
	}
	out, err := translate(context.Background(), modelSmall, langOf("en"), langOf("ar"), "hello world", func(string) {})
	if err != nil && !strings.Contains(err.Error(), "empty answer") {
		t.Fatal(err)
	}
	t.Logf("%q %v", out, err)
}

// A chosen version that is not downloaded yet must not stop the translation.
func TestOtherVersion(t *testing.T) {
	have, asked := modelSmall, ""
	fakeEngine(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/tags" {
			json.NewEncoder(w).Encode(map[string]any{"models": []map[string]string{{"name": have}}})
			return
		}
		var b struct{ Model string }
		json.NewDecoder(r.Body).Decode(&b)
		asked = b.Model
		w.Write([]byte(`{"response":"ok","done":true}`))
	})
	go1 := func(m, src, dst string) error {
		asked = ""
		_, err := translate(context.Background(), m, langOf(src), langOf(dst), "x", func(string) {})
		return err
	}
	if err := go1(modelBig, "en", "ar"); err != nil || asked != modelSmall {
		t.Fatal(err, asked)
	}
	if err := go1(modelBig, "hi", "ar"); err != errNoModel {
		t.Fatal("the small version must not be used for Hindi", err)
	}
	have = modelBig
	if err := go1(modelSmall, "en", "ar"); err != nil || asked != modelBig {
		t.Fatal(err, asked)
	}
}

func TestBrokenSettings(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	os.WriteFile(filepath.Join(dataDir(), "settings.json"), []byte(`{"target":"xx","quality":"huge","font_size":900}`), 0o644)
	if c, _ := loadConfig(); c.Target != "ar" || c.Quality != "small" || c.FontSize != 13 {
		t.Fatalf("%+v", c)
	}
}
