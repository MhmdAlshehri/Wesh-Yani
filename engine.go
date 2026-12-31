package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// enginePort is the app's own (see mode_normal.go), so it never mixes with an Ollama the user runs
	ollamaURL = "http://" + enginePort
	engineZip = "https://github.com/ollama/ollama/releases/download/v0.40.25/ollama-windows-amd64.zip"
	// The same Q4_K_M models as Ollama's own, without the image-reading part this app never uses.
	modelSmall = "hf.co/42ailab/TranslateGemma-4B-GGUF:Q4_K_M"
	modelBig   = "hf.co/42ailab/TranslateGemma-12B-GGUF:Q4_K_M"
	ratesURL   = "https://open.er-api.com/v6/latest/USD"
	maxChars   = 2000
)

// official names the full version of each model, used when the slim one cannot be downloaded.
var official = map[string]string{modelSmall: "translategemma:4b", modelBig: "translategemma:12b"}

func sameModel(installed, model string) bool {
	return strings.EqualFold(installed, model) || installed == official[model]
}

// The model is always on this PC, so never go through a system proxy.
var local = &http.Client{Transport: &http.Transport{Proxy: nil}}

type Config struct {
	Target      string `json:"target"`
	Currency    string `json:"currency"`
	Quality     string `json:"quality"` // small, big
	Auto        bool   `json:"auto"`    // pop up on highlight; off = shortcut only
	Startup     bool   `json:"startup"`
	FontSize    int    `json:"font_size"` // points
	Back        uint32 `json:"back"`      // Windows colours, 0x00BBGGRR
	Text        uint32 `json:"text"`
	Agreed      int    `json:"agreed"`  // the termsVersion the user agreed to
	Seen        string `json:"seen"`    // the newsFor whose page was shown
	Look        string `json:"look"`    // auto, light, dark, sunrise, sunset
	History     bool   `json:"history"` // keep translations on this PC
	HistoryDays int    `json:"history_days"`
}

func defaultConfig() Config {
	return Config{Target: "ar", Currency: "SAR", Quality: "small", Auto: true, FontSize: 13, Back: 0x2E211B, Text: 0xFFFFFF, Look: "auto", HistoryDays: 30}
}

func dataDir() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = "."
	}
	d = filepath.Join(d, appName)
	os.MkdirAll(d, 0o755)
	return d
}

func loadConfig() (c Config, first bool) {
	c = defaultConfig()
	b, err := os.ReadFile(filepath.Join(dataDir(), "settings.json"))
	if err != nil || json.Unmarshal(b, &c) != nil {
		return defaultConfig(), true
	}
	if c.FontSize < 8 || c.FontSize > 40 {
		c.FontSize = 13
	}
	if !slices.ContainsFunc(langs, func(l Lang) bool { return l.Code == c.Target }) {
		c.Target = "ar"
	}
	if _, ok := map[string]bool{"small": true, "big": true, "auto": true}[c.Quality]; !ok {
		c.Quality = "small"
	}
	if !slices.Contains([]string{"auto", "light", "dark", "sunrise", "sunset"}, c.Look) {
		c.Look = "auto"
	}
	if !slices.Contains(historyDays, c.HistoryDays) {
		c.HistoryDays = 30
	}
	return c, false
}

func saveConfig(c Config) error { return writeJSON("settings.json", c) }

func writeJSON(name string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	p := filepath.Join(dataDir(), name)
	if err := os.WriteFile(p+".tmp", b, 0o644); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

func pickModel(quality string) string {
	if quality == "big" {
		return modelBig
	}
	return modelSmall
}

// strongPC says whether the graphics card can hold the big model.
func strongPC(vram uint64) bool { return vram >= 11<<30 }

// ---- translation ----

func buildPrompt(src, dst Lang, text string) string {
	return fmt.Sprintf("You are a professional %[1]s (%[2]s) to %[3]s (%[4]s) translator. Your goal is to accurately convey the meaning and nuances of the original %[1]s text while adhering to %[3]s grammar, vocabulary, and cultural sensitivities.\nProduce only the %[3]s translation, without any additional explanations or commentary. Please translate the following %[1]s text into %[3]s:\n\n\n%[5]s",
		src.EnName, src.Model, dst.EnName, dst.Model, text)
}

// cleanText keeps highlighted text from ending the request early.
func cleanText(s string) string {
	return strings.NewReplacer("<start_of_turn>", "", "<end_of_turn>", "").Replace(s)
}

var errNoModel = errors.New("model missing")

func translate(ctx context.Context, model string, src, dst Lang, text string, partial func(string)) (string, error) {
	name := installedName(model)
	if name == "" { // the chosen version is not downloaded: use the other one if it is there
		if model == modelSmall {
			name = installedName(modelBig)
		} else {
			name = installedName(modelSmall)
		}
	}
	if name == "" {
		return "", errNoModel
	}
	// raw: the request layout is written here, because the one stored with a downloaded file can be wrong.
	body, _ := json.Marshal(map[string]any{
		"model":      name,
		"prompt":     "<start_of_turn>user\n" + buildPrompt(src, dst, cleanText(text)) + "<end_of_turn>\n<start_of_turn>model\n",
		"raw":        true,
		"stream":     true,
		"keep_alive": stayAwake(model),
		"options":    map[string]any{"temperature": 0, "num_ctx": contextSize, "stop": []string{"<end_of_turn>"}},
	})
	req, err := http.NewRequestWithContext(ctx, "POST", ollamaURL+"/api/generate", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := local.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode == 404 {
		return "", errNoModel
	}
	if res.StatusCode != 200 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 300))
		return "", fmt.Errorf("Ollama %d: %s", res.StatusCode, b)
	}
	var out strings.Builder
	dec := json.NewDecoder(res.Body)
	for {
		var m struct {
			Response string
			Done     bool
			Error    string
		}
		if err := dec.Decode(&m); err != nil {
			return "", err
		}
		if m.Error != "" {
			return "", errors.New(m.Error)
		}
		out.WriteString(m.Response)
		if m.Done {
			break
		}
		if s := strings.TrimSpace(out.String()); s != "" {
			partial(s)
		}
	}
	s := strings.TrimSpace(out.String())
	if s == "" {
		return "", errors.New("empty answer")
	}
	return s, nil
}

// ---- engine state ----

func getJSON(ctx context.Context, c *http.Client, url string, v any) error {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}
	res, err := c.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(v)
}

func installedModels() ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var t struct{ Models []struct{ Name string } }
	if err := getJSON(ctx, local, ollamaURL+"/api/tags", &t); err != nil {
		return nil, err
	}
	var out []string
	for _, m := range t.Models {
		out = append(out, m.Name)
	}
	return out, nil
}

// installedName is what the engine calls the model on this PC, or "".
func installedName(model string) string {
	all, _ := installedModels()
	for _, n := range all {
		if sameModel(n, model) {
			return n
		}
	}
	return ""
}

// engineState reports whether the engine answers and whether it has the model.
func engineState(model string) (up, has bool) {
	all, err := installedModels()
	for _, n := range all {
		has = has || sameModel(n, model)
	}
	return err == nil, has
}

// gpuShare says how much of the loaded model sits on the graphics card, or -1.
func gpuShare(model string) int {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var t struct {
		Models []struct {
			Name string
			Size int64
			Vram int64 `json:"size_vram"`
		}
	}
	if getJSON(ctx, local, ollamaURL+"/api/ps", &t) != nil {
		return -1
	}
	for _, m := range t.Models {
		if sameModel(m.Name, model) && m.Size > 0 {
			return int(m.Vram * 100 / m.Size)
		}
	}
	return -1
}

// getModel downloads the slim model, or the full one when the slim one is not available.
func getModel(ctx context.Context, model string, progress func(done, total int64)) error {
	started := false
	err := pullModel(ctx, model, func(d, t int64) { started = started || d > 0; progress(d, t) })
	if err == nil || started || ctx.Err() != nil { // once started, trying again continues the same download
		return err
	}
	if pullModel(ctx, official[model], progress) == nil {
		return nil
	}
	return err
}

func pullModel(ctx context.Context, model string, progress func(done, total int64)) error {
	body, _ := json.Marshal(map[string]any{"model": model, "stream": true})
	req, err := http.NewRequestWithContext(ctx, "POST", ollamaURL+"/api/pull", bytes.NewReader(body))
	if err != nil {
		return err
	}
	res, err := local.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	layers := map[string][2]int64{}
	sc := bufio.NewScanner(res.Body)
	ok := false
	for sc.Scan() {
		var m struct {
			Status, Digest, Error string
			Total, Completed      int64
		}
		if json.Unmarshal(sc.Bytes(), &m) != nil {
			continue
		}
		if m.Error != "" {
			return errors.New(m.Error)
		}
		if m.Status == "success" {
			ok = true
		}
		if m.Digest != "" && m.Total > 0 {
			layers[m.Digest] = [2]int64{m.Completed, m.Total}
			var d, t int64
			for _, l := range layers {
				d, t = d+l[0], t+l[1]
			}
			progress(d, t)
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if !ok {
		return errors.New("download stopped early")
	}
	return nil
}

// ---- exchange rates ----

type Rates struct {
	At    int64              `json:"time_last_update_unix"`
	Rates map[string]float64 `json:"rates"`
}

var (
	ratesMu sync.Mutex
	rates   Rates
)

func loadRates() {
	b, err := os.ReadFile(filepath.Join(dataDir(), "rates.json"))
	var r Rates
	if err == nil && json.Unmarshal(b, &r) == nil {
		ratesMu.Lock()
		rates = r
		ratesMu.Unlock()
	}
}

func refreshRates() {
	ratesMu.Lock()
	fresh := time.Since(time.Unix(rates.At, 0)) < 24*time.Hour
	ratesMu.Unlock()
	if fresh {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var r Rates
	if getJSON(ctx, http.DefaultClient, ratesURL, &r) != nil || r.Rates["SAR"] == 0 {
		return // keep the last saved rates
	}
	ratesMu.Lock()
	rates = r
	ratesMu.Unlock()
	writeJSON("rates.json", r)
}

func convert(v float64, from, to string) (res float64, at time.Time, ok bool) {
	ratesMu.Lock()
	defer ratesMu.Unlock()
	a, b := rates.Rates[from], rates.Rates[to]
	if a <= 0 || b <= 0 {
		return 0, time.Time{}, false
	}
	return v / a * b, time.Unix(rates.At, 0), true
}

// ---- getting the engine ----

// remoteZip reads parts of a file on a web server, so only the wanted files are downloaded.
type remoteZip struct {
	ctx  context.Context
	url  string
	size int64
}

func (z *remoteZip) get(from, to int64) (*http.Response, error) {
	req, err := http.NewRequestWithContext(z.ctx, "GET", z.url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", from, to))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != 206 {
		res.Body.Close()
		return nil, fmt.Errorf("engine download: HTTP %d", res.StatusCode)
	}
	return res, nil
}

func (z *remoteZip) ReadAt(p []byte, off int64) (int, error) {
	if off >= z.size {
		return 0, io.EOF
	}
	end := min(off+int64(len(p)), z.size)
	res, err := z.get(off, end-1)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	n, err := io.ReadFull(res.Body, p[:end-off])
	if err == nil && n < len(p) {
		err = io.EOF
	}
	return n, err
}

// downloadEngine fetches Ollama without its NVIDIA CUDA files (1.7 of 1.8 GB):
// the Vulkan part that stays runs on AMD, NVIDIA and Intel cards.
func downloadEngine(ctx context.Context, dir string, progress func(done, total int64)) error {
	z := &remoteZip{ctx: ctx, url: engineZip}
	res, err := z.get(0, 0)
	if err != nil {
		return err
	}
	res.Body.Close()
	z.url = res.Request.URL.String() // after the redirect
	if _, err := fmt.Sscanf(res.Header.Get("Content-Range"), "bytes 0-0/%d", &z.size); err != nil {
		return err
	}
	// one request per 1 MB instead of one per small read
	zr, err := zip.NewReader(&blockReader{r: z, size: z.size}, z.size)
	if err != nil {
		return err
	}
	var files []*zip.File
	var total, done int64
	for _, f := range zr.File {
		if strings.Contains(f.Name, "/cuda_") || strings.HasSuffix(f.Name, "/") {
			continue
		}
		files = append(files, f)
		total += int64(f.UncompressedSize64)
	}
	tmp := dir + ".part"
	os.RemoveAll(tmp)
	for _, f := range files {
		if !filepath.IsLocal(filepath.FromSlash(f.Name)) {
			return fmt.Errorf("bad file name in archive: %q", f.Name)
		}
		dst := filepath.Join(tmp, filepath.FromSlash(f.Name))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := extract(f, dst, func(n int64) { done += n; progress(done, total) }); err != nil {
			return err
		}
	}
	os.RemoveAll(dir)
	return os.Rename(tmp, dir)
}

func extract(f *zip.File, dst string, wrote func(int64)) error {
	in, err := f.Open() // checks the CRC at the end
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	buf := make([]byte, 256<<10)
	for {
		n, rerr := in.Read(buf)
		if _, err := out.Write(buf[:n]); err != nil {
			out.Close()
			return err
		}
		wrote(int64(n))
		if rerr == io.EOF {
			return out.Close()
		}
		if rerr != nil {
			out.Close()
			return rerr
		}
	}
}

type blockReader struct {
	r    io.ReaderAt
	size int64
	at   int64
	buf  []byte
}

func (b *blockReader) ReadAt(p []byte, off int64) (int, error) {
	n := 0
	for n < len(p) {
		pos := off + int64(n)
		if pos >= b.size {
			return n, io.EOF
		}
		if b.buf == nil || pos < b.at || pos >= b.at+int64(len(b.buf)) {
			const block = 1 << 20
			at := pos / block * block
			buf := make([]byte, min(block, b.size-at))
			if _, err := b.r.ReadAt(buf, at); err != nil && err != io.EOF {
				return n, err
			}
			b.at, b.buf = at, buf
		}
		n += copy(p[n:], b.buf[pos-b.at:])
	}
	return n, nil
}

// ---- updates ----

// updateRepo is the GitHub "name/project" where new versions are published. Empty turns the check off.
const updateRepo = "mhmdalshehri/Wesh-Yani"

var updateAPI = "https://api.github.com/repos/"

var errNoRepo = errors.New("no update page yet")

// newVersion returns the newest published version, or "" when cur is up to date.
func newVersion(ctx context.Context, repo, cur string) (string, error) {
	if repo == "" {
		return "", errNoRepo
	}
	var r struct {
		Tag string `json:"tag_name"`
	}
	if err := getJSON(ctx, http.DefaultClient, updateAPI+repo+"/releases/latest", &r); err != nil {
		return "", err
	}
	// a tag without its dot, such as 11 for 1.1, is a slip and not version eleven
	if tag := strings.TrimPrefix(r.Tag, "v"); strings.Contains(tag, ".") && versionNewer(tag, cur) {
		return tag, nil
	}
	return "", nil
}

func versionNewer(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < max(len(x), len(y)); i++ {
		var p, q int
		if i < len(x) {
			p, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			q, _ = strconv.Atoi(y[i])
		}
		if p != q {
			return p > q
		}
	}
	return false
}

// ---- waking the model early, so the first translation is as quick as the rest ----

const contextSize = 4096 // the same when waking and when translating, or the engine would load the model twice

var vram, ramSize uint64 // of this PC, 0 when unknown

// roomFor says whether this PC can hold the model for a while without starving other programs.
func roomFor(model string) bool {
	card, ram := uint64(4<<30), uint64(7<<30)
	if model == modelBig {
		card, ram = 11<<30, 15<<30
	}
	return vram >= card && !cpuOnly || ramSize >= ram || ramSize == 0
}

// stayAwake is how long the engine keeps the model in memory after its last use.
func stayAwake(model string) string {
	if roomFor(model) {
		return "30m"
	}
	return "5m"
}

// wakeDelay leaves a PC that has just been switched on alone for its first minute or so.
func wakeDelay(sinceBoot time.Duration) time.Duration {
	if sinceBoot < 3*time.Minute {
		return time.Minute
	}
	return 2 * time.Second
}

// loadModel asks the engine to load the model, or with keep "0" to let go of it, without translating anything.
func loadModel(ctx context.Context, model, keep string) error {
	name := installedName(model)
	if name == "" {
		return errNoModel
	}
	ask := map[string]any{"model": name, "stream": false, "options": map[string]any{"num_ctx": contextSize}, "keep_alive": keep}
	if keep == "0" {
		ask["keep_alive"] = 0
	}
	body, _ := json.Marshal(ask)
	req, err := http.NewRequestWithContext(ctx, "POST", ollamaURL+"/api/generate", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := local.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	io.Copy(io.Discard, res.Body)
	if res.StatusCode != 200 {
		return fmt.Errorf("engine answered %s", res.Status)
	}
	return nil
}

func deleteModel(model string) {
	name := installedName(model)
	if name == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	body, _ := json.Marshal(map[string]string{"model": name})
	req, err := http.NewRequestWithContext(ctx, "DELETE", ollamaURL+"/api/delete", bytes.NewReader(body))
	if err != nil {
		return
	}
	if res, err := local.Do(req); err == nil {
		res.Body.Close()
	}
}
