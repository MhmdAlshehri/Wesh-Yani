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
	"time"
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
	for _, l := range []string{"hi", "ur"} { // the standard version does these too, since 1.2
		if err := go1(modelBig, l, "ar"); err != nil || asked != modelSmall {
			t.Fatal(l, err, asked)
		}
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

// Waking and translating must ask for the same context size, or the engine loads the model a second time.
func TestWake(t *testing.T) {
	v, r := vram, ramSize
	defer func() { vram, ramSize = v, r }()
	var asked []map[string]any
	fakeEngine(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/tags" {
			w.Write([]byte(`{"models":[{"name":"` + modelSmall + `"}]}`))
			return
		}
		var b map[string]any
		json.NewDecoder(r.Body).Decode(&b)
		asked = append(asked, b)
		w.Write([]byte(`{"response":"ok","done":true}`))
	})
	vram, ramSize = 0, 16<<30
	if err := loadModel(context.Background(), modelSmall, stayAwake(modelSmall)); err != nil {
		t.Fatal(err)
	}
	if _, err := translate(context.Background(), modelSmall, langOf("en"), langOf("ar"), "x", func(string) {}); err != nil {
		t.Fatal(err)
	}
	if err := loadModel(context.Background(), modelSmall, "0"); err != nil {
		t.Fatal(err)
	}
	size := func(i int) any { return asked[i]["options"].(map[string]any)["num_ctx"] }
	if len(asked) != 3 || size(0) != size(1) || asked[0]["keep_alive"] != "30m" || asked[1]["keep_alive"] != "30m" || asked[2]["keep_alive"] != 0.0 || asked[0]["prompt"] != nil {
		t.Fatalf("%v", asked)
	}
	for _, c := range []struct {
		card, ram  uint64
		small, big bool
	}{{16 << 30, 32 << 30, true, true}, {0, 16 << 30, true, true}, {0, 8 << 30, true, false}, {0, 4 << 30, false, false}, {6 << 30, 8 << 30, true, false}, {0, 0, true, true}} {
		vram, ramSize = c.card, c.ram
		if roomFor(modelSmall) != c.small || !cpuOnly && roomFor(modelBig) != c.big {
			t.Errorf("%+v", c)
		}
	}
	if wakeDelay(30*time.Second) != time.Minute || wakeDelay(time.Hour) > 5*time.Second {
		t.Error("delay")
	}
}
