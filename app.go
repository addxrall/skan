package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"skan/discovery"
	"skan/escl"
	"skan/pdf"
)

type storedPage struct {
	ID     int `json:"id"`
	DPI    int `json:"dpi"`
	Width  int `json:"width"`
	Height int `json:"height"`
	jpeg   []byte
	thumb  []byte
}

type scanState struct {
	Running bool   `json:"running"`
	Pages   int    `json:"pages"`
	Error   string `json:"error,omitempty"`
	cancel  context.CancelFunc
}

type App struct {
	mu          sync.Mutex
	cfg         *Config
	cfgPath     string
	found       []discovery.Scanner
	caps        map[string]*escl.Capabilities
	pages       []*storedPage
	nextID      int
	scan        scanState
	discovering bool
}

func newApp(cfg *Config, cfgPath string) *App {
	for i := range cfg.Scanners {
		cfg.Scanners[i].URL = escl.New(cfg.Scanners[i].URL).BaseURL
	}
	return &App{cfg: cfg, cfgPath: cfgPath, caps: map[string]*escl.Capabilities{}, nextID: 1}
}

func (a *App) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/scanners", a.handleScanners)
	mux.HandleFunc("POST /api/scanners/discover", a.handleDiscover)
	mux.HandleFunc("POST /api/scanners", a.handleAddScanner)
	mux.HandleFunc("GET /api/caps", a.handleCaps)
	mux.HandleFunc("GET /api/feeder", a.handleFeeder)
	mux.HandleFunc("GET /api/state", a.handleState)
	mux.HandleFunc("POST /api/scan", a.handleScan)
	mux.HandleFunc("POST /api/scan/cancel", a.handleCancel)
	mux.HandleFunc("GET /api/pages/{id}/thumb", a.handlePageImage(true))
	mux.HandleFunc("GET /api/pages/{id}/full", a.handlePageImage(false))
	mux.HandleFunc("DELETE /api/pages/{id}", a.handleDeletePage)
	mux.HandleFunc("POST /api/pages/{id}/rotate", a.handleRotate)
	mux.HandleFunc("POST /api/pages/order", a.handleOrder)
	mux.HandleFunc("DELETE /api/pages", a.handleClear)
	mux.HandleFunc("POST /api/save", a.handleSave)
	mux.HandleFunc("POST /api/reveal", a.handleReveal)
	mux.HandleFunc("PUT /api/folder", a.handleSetFolder)
	mux.HandleFunc("POST /api/folder/pick", a.handlePickFolder)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]string{"error": err.Error()})
}

func readJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(v)
}

func (a *App) scannerList() []discovery.Scanner {
	seen := map[string]bool{}
	var out []discovery.Scanner
	for _, s := range a.cfg.Scanners {
		if !seen[s.URL] {
			seen[s.URL] = true
			out = append(out, discovery.Scanner{Name: s.Name, URL: s.URL})
		}
	}
	for _, s := range a.found {
		if !seen[s.URL] {
			seen[s.URL] = true
			out = append(out, s)
		}
	}
	return out
}

func (a *App) discover() {
	a.mu.Lock()
	if a.discovering {
		a.mu.Unlock()
		return
	}
	a.discovering = true
	a.mu.Unlock()

	found, err := discovery.Find(2500 * time.Millisecond)
	if err != nil {
		log.Printf("mdns discovery: %v", err)
	}
	a.mu.Lock()
	if err == nil {
		a.found = found
	}
	a.discovering = false
	a.mu.Unlock()
}

func (a *App) handleScanners(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	writeJSON(w, 200, map[string]any{"scanners": a.scannerList(), "discovering": a.discovering})
}

func (a *App) handleDiscover(w http.ResponseWriter, r *http.Request) {
	a.discover()
	a.handleScanners(w, r)
}

func (a *App) handleAddScanner(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, Address string }
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.Address) == "" {
		writeErr(w, 400, errors.New("podaj adres skanera"))
		return
	}
	c := escl.New(strings.TrimSpace(in.Address))
	caps, err := c.Capabilities(r.Context())
	if err != nil {
		writeErr(w, 502, fmt.Errorf("pod tym adresem nie odpowiada skaner eSCL: %w", err))
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = caps.Model
	}
	a.mu.Lock()
	a.caps[c.BaseURL] = caps
	a.cfg.addScanner(name, c.BaseURL)
	err = a.cfg.save(a.cfgPath)
	a.mu.Unlock()
	if err != nil {
		log.Printf("save config: %v", err)
	}
	writeJSON(w, 200, discovery.Scanner{Name: name, URL: c.BaseURL})
}

func (a *App) getCaps(ctx context.Context, url string, refresh bool) (*escl.Capabilities, error) {
	a.mu.Lock()
	c, ok := a.caps[url]
	a.mu.Unlock()
	if ok && !refresh {
		return c, nil
	}
	c, err := escl.New(url).Capabilities(ctx)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	a.caps[url] = c
	a.mu.Unlock()
	return c, nil
}

func (a *App) handleCaps(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	if url == "" {
		writeErr(w, 400, errors.New("brak parametru url"))
		return
	}
	caps, err := a.getCaps(r.Context(), url, r.URL.Query().Get("refresh") == "1")
	if err != nil {
		writeErr(w, 502, err)
		return
	}
	writeJSON(w, 200, caps)
}

func (a *App) handleFeeder(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	caps, err := a.getCaps(r.Context(), url, false)
	if err != nil {
		writeErr(w, 502, err)
		return
	}
	if caps.Source("Feeder") == nil {
		writeJSON(w, 200, map[string]any{"hasFeeder": false})
		return
	}
	state, adf, err := escl.New(url).Status(r.Context())
	if err != nil {
		writeErr(w, 502, err)
		return
	}
	writeJSON(w, 200, map[string]any{"hasFeeder": true, "loaded": adf == "ScannerAdfLoaded", "state": state})
}

func (a *App) handleState(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	pages := make([]*storedPage, len(a.pages))
	copy(pages, a.pages)
	writeJSON(w, 200, map[string]any{"scan": a.scan, "pages": pages, "outputDir": a.cfg.OutputDir, "canPickFolder": runtime.GOOS == "darwin"})
}

func (a *App) handleScan(w http.ResponseWriter, r *http.Request) {
	var in struct {
		URL        string `json:"url"`
		Source     string `json:"source"`
		ColorMode  string `json:"colorMode"`
		Resolution int    `json:"resolution"`
		Duplex     bool   `json:"duplex"`
		Compact    bool   `json:"compact"`
	}
	if err := readJSON(r, &in); err != nil || in.URL == "" {
		writeErr(w, 400, errors.New("wybierz skaner"))
		return
	}
	caps, err := a.getCaps(r.Context(), in.URL, false)
	if err != nil {
		writeErr(w, 502, err)
		return
	}

	if in.Source == "" {
		in.Source = "Auto"
	}
	if caps.Source("Feeder") == nil {
		if in.Source == "Auto" {
			in.Source = "Platen"
		}
	} else {
		_, adf, err := escl.New(in.URL).Status(r.Context())
		loaded := err == nil && adf == "ScannerAdfLoaded"
		switch {
		case in.Source == "Auto" || in.Source == "Platen" && loaded:
			if loaded {
				in.Source = "Feeder"
			} else {
				in.Source = "Platen"
			}
		case in.Source == "Feeder" && err == nil && adf == "ScannerAdfEmpty":
			writeErr(w, 409, errors.New("Podajnik jest pusty. Włóż kartki drukiem do góry albo połóż dokument na szybie."))
			return
		}
	}
	if in.Source == "Platen" {
		in.Duplex = false
	}

	a.mu.Lock()
	if a.scan.Running {
		a.mu.Unlock()
		writeErr(w, 409, errors.New("skanowanie już trwa"))
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	a.scan = scanState{Running: true, cancel: cancel}
	a.mu.Unlock()

	go func() {
		defer cancel()
		c := escl.New(in.URL)
		_, err := c.Scan(ctx, escl.ScanRequest{
			Source: in.Source, ColorMode: in.ColorMode, Resolution: in.Resolution, Duplex: in.Duplex,
		}, caps, func(p escl.Page) error {
			return a.addPage(p.Data, p.DPI, in.Compact)
		})
		a.mu.Lock()
		a.scan.Running = false
		a.scan.cancel = nil
		if err != nil {
			if errors.Is(err, context.Canceled) {
				a.scan.Error = "Przerwano skanowanie"
			} else {
				a.scan.Error = err.Error()
			}
			log.Printf("scan: %v", err)
		}
		a.mu.Unlock()
	}()
	writeJSON(w, 202, map[string]bool{"started": true})
}

func (a *App) handleCancel(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	if a.scan.cancel != nil {
		a.scan.cancel()
	}
	a.mu.Unlock()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

const compactQuality = 55

func (a *App) addPage(data []byte, dpi int, compact bool) error {
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("skaner zwrócił obraz, którego nie da się odczytać: %w", err)
	}
	b := img.Bounds()
	thumb := encodeJPEG(downscale(img, 360), 80)
	if compact {
		if small := encodeJPEG(img, compactQuality); len(small) < len(data) {
			data = small
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.pages = append(a.pages, &storedPage{ID: a.nextID, DPI: dpi, Width: b.Dx(), Height: b.Dy(), jpeg: data, thumb: thumb})
	a.nextID++
	a.scan.Pages++
	return nil
}

func (a *App) findPage(r *http.Request) (*storedPage, int) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	for i, p := range a.pages {
		if p.ID == id {
			return p, i
		}
	}
	return nil, -1
}

func (a *App) handlePageImage(thumb bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		p, _ := a.findPage(r)
		a.mu.Unlock()
		if p == nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "no-store")
		if thumb {
			w.Write(p.thumb)
		} else {
			w.Write(p.jpeg)
		}
	}
}

func (a *App) handleDeletePage(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, i := a.findPage(r); i >= 0 {
		a.pages = append(a.pages[:i], a.pages[i+1:]...)
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *App) handleClear(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	a.pages = nil
	a.mu.Unlock()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *App) handleRotate(w http.ResponseWriter, r *http.Request) {
	deg, _ := strconv.Atoi(r.URL.Query().Get("deg"))
	if deg != 90 && deg != 180 && deg != 270 {
		writeErr(w, 400, errors.New("deg musi być 90, 180 lub 270"))
		return
	}
	a.mu.Lock()
	p, _ := a.findPage(r)
	a.mu.Unlock()
	if p == nil {
		http.NotFound(w, r)
		return
	}
	img, err := jpeg.Decode(bytes.NewReader(p.jpeg))
	if err != nil {
		writeErr(w, 500, err)
		return
	}
	rot := rotate(img, deg)
	data := encodeJPEG(rot, 92)
	thumb := encodeJPEG(downscale(rot, 360), 80)
	a.mu.Lock()
	p.jpeg, p.thumb = data, thumb
	p.Width, p.Height = rot.Bounds().Dx(), rot.Bounds().Dy()
	a.mu.Unlock()
	writeJSON(w, 200, p)
}

func (a *App) handleOrder(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDs []int `json:"ids"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, err)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	byID := map[int]*storedPage{}
	for _, p := range a.pages {
		byID[p.ID] = p
	}
	var out []*storedPage
	for _, id := range in.IDs {
		if p, ok := byID[id]; ok {
			out = append(out, p)
			delete(byID, id)
		}
	}
	for _, p := range a.pages {
		if _, ok := byID[p.ID]; ok {
			out = append(out, p)
		}
	}
	a.pages = out
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (a *App) snapshotPDFPages() []pdf.Page {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]pdf.Page, len(a.pages))
	for i, p := range a.pages {
		out[i] = pdf.Page{JPEG: p.jpeg, DPI: p.DPI}
	}
	return out
}

var (
	unsafeChars = regexp.MustCompile(`[^\p{L}\p{N}._ -]+`)
	spaces      = regexp.MustCompile(`\s+`)
)

func sanitize(s string) string {
	s = spaces.ReplaceAllString(strings.TrimSpace(s), " ")
	s = unsafeChars.ReplaceAllString(s, "")
	return strings.Trim(s, ". -_")
}

func (a *App) handleSave(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name  string `json:"name"`
		Clear bool   `json:"clear"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, err)
		return
	}
	pages := a.snapshotPDFPages()
	if len(pages) == 0 {
		writeErr(w, 400, errors.New("brak stron do zapisania"))
		return
	}
	base := sanitize(in.Name)
	if base == "" {
		base = "Skan " + time.Now().Format("2006-01-02")
	}

	a.mu.Lock()
	dir := a.cfg.OutputDir
	a.mu.Unlock()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		writeErr(w, 500, fmt.Errorf("nie można utworzyć folderu: %w", err))
		return
	}
	path := filepath.Join(dir, base+".pdf")
	for i := 2; ; i++ {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			break
		}
		path = filepath.Join(dir, fmt.Sprintf("%s (%d).pdf", base, i))
	}

	var buf bytes.Buffer
	if err := pdf.Write(&buf, pages); err != nil {
		writeErr(w, 500, err)
		return
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		writeErr(w, 500, fmt.Errorf("zapis pliku: %w", err))
		return
	}
	if in.Clear {
		a.mu.Lock()
		a.pages = nil
		a.mu.Unlock()
	}
	log.Printf("saved %s (%d pages, %d KB)", path, len(pages), buf.Len()/1024)
	writeJSON(w, 200, map[string]any{"path": path, "pages": len(pages), "bytes": buf.Len()})
}

func encodeJPEG(img image.Image, q int) []byte {
	var b bytes.Buffer
	jpeg.Encode(&b, img, &jpeg.Options{Quality: q})
	return b.Bytes()
}

func downscale(src image.Image, maxW int) image.Image {
	b := src.Bounds()
	if b.Dx() <= maxW {
		return src
	}
	f := float64(b.Dx()) / float64(maxW)
	w, h := maxW, int(float64(b.Dy())/f)
	if h < 1 {
		h = 1
	}
	_, gray := src.(*image.Gray)
	var dstGray *image.Gray
	var dstRGBA *image.RGBA
	if gray {
		dstGray = image.NewGray(image.Rect(0, 0, w, h))
	} else {
		dstRGBA = image.NewRGBA(image.Rect(0, 0, w, h))
	}
	for y := 0; y < h; y++ {
		y0, y1 := b.Min.Y+int(float64(y)*f), b.Min.Y+int(float64(y+1)*f)
		for x := 0; x < w; x++ {
			x0, x1 := b.Min.X+int(float64(x)*f), b.Min.X+int(float64(x+1)*f)
			var rs, gs, bs, n uint32
			step := 1 + (x1-x0)/3
			for yy := y0; yy < y1; yy += step {
				for xx := x0; xx < x1; xx += step {
					r, g, bb, _ := src.At(xx, yy).RGBA()
					rs, gs, bs, n = rs+r>>8, gs+g>>8, bs+bb>>8, n+1
				}
			}
			if n == 0 {
				n = 1
			}
			if gray {
				dstGray.Pix[y*dstGray.Stride+x] = uint8(rs / n)
			} else {
				i := y*dstRGBA.Stride + x*4
				dstRGBA.Pix[i], dstRGBA.Pix[i+1], dstRGBA.Pix[i+2], dstRGBA.Pix[i+3] = uint8(rs/n), uint8(gs/n), uint8(bs/n), 255
			}
		}
	}
	if gray {
		return dstGray
	}
	return dstRGBA
}

func rotate(src image.Image, deg int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dw, dh := h, w
	if deg == 180 {
		dw, dh = w, h
	}
	mapXY := func(x, y int) (int, int) {
		switch deg {
		case 90:
			return h - 1 - y, x
		case 180:
			return w - 1 - x, h - 1 - y
		default:
			return y, w - 1 - x
		}
	}
	if g, ok := src.(*image.Gray); ok {
		dst := image.NewGray(image.Rect(0, 0, dw, dh))
		for y := 0; y < h; y++ {
			row := g.Pix[(y)*g.Stride:]
			for x := 0; x < w; x++ {
				dx, dy := mapXY(x, y)
				dst.Pix[dy*dst.Stride+dx] = row[x]
			}
		}
		return dst
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, bb, _ := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			dx, dy := mapXY(x, y)
			i := dy*dst.Stride + dx*4
			dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2], dst.Pix[i+3] = uint8(r>>8), uint8(g>>8), uint8(bb>>8), 255
		}
	}
	return dst
}

func (a *App) handleReveal(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	dir := a.cfg.OutputDir
	a.mu.Unlock()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		writeErr(w, 500, err)
		return
	}
	go openBrowser(dir)
	writeJSON(w, 200, map[string]string{"dir": dir})
}

func (a *App) setFolder(dir string) (string, error) {
	dir = strings.TrimSpace(dir)
	if dir == "~" || strings.HasPrefix(dir, "~/") {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, strings.TrimPrefix(dir, "~"))
	}
	if !filepath.IsAbs(dir) {
		return "", errors.New("podaj pełną ścieżkę folderu")
	}
	dir = filepath.Clean(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("nie można użyć tego folderu: %w", err)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	old := a.cfg.OutputDir
	a.cfg.OutputDir = dir
	if err := a.cfg.save(a.cfgPath); err != nil {
		a.cfg.OutputDir = old
		return "", fmt.Errorf("nie można zapisać ustawień: %w", err)
	}
	return dir, nil
}

func (a *App) handleSetFolder(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Dir string `json:"dir"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, err)
		return
	}
	dir, err := a.setFolder(in.Dir)
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	writeJSON(w, 200, map[string]string{"dir": dir})
}

func (a *App) handlePickFolder(w http.ResponseWriter, r *http.Request) {
	if runtime.GOOS != "darwin" {
		writeErr(w, 501, errors.New("wpisz ścieżkę folderu ręcznie"))
		return
	}
	a.mu.Lock()
	cur := a.cfg.OutputDir
	a.mu.Unlock()
	if _, err := os.Stat(cur); err != nil {
		cur, _ = os.UserHomeDir()
	}
	out, err := exec.CommandContext(r.Context(), "osascript",
		"-e", "on run argv",
		"-e", `set f to choose folder with prompt "Gdzie zapisywać skany?" default location (POSIX file (item 1 of argv))`,
		"-e", "return POSIX path of f",
		"-e", "end run",
		cur).Output()
	if err != nil {
		writeJSON(w, 200, map[string]any{"cancelled": true})
		return
	}
	dir, err := a.setFolder(strings.TrimRight(strings.TrimSpace(string(out)), "/"))
	if err != nil {
		writeErr(w, 400, err)
		return
	}
	writeJSON(w, 200, map[string]string{"dir": dir})
}
