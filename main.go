package main

import (
	"embed"
	"encoding/json"
	"flag"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

//go:embed web
var webFS embed.FS

func main() {
	addr := flag.String("addr", "127.0.0.1:47380", "listen address (0.0.0.0:47380 allows other computers on the network)")
	cfgPath := flag.String("config", defaultConfigPath(), "config file (created on first settings change)")
	scanner := flag.String("scanner", "", "scanner address, e.g. 192.168.1.50 (optional, added to discovery)")
	open := flag.Bool("open", true, "open the app window on start and quit when it is closed")
	flag.Parse()

	cfg, err := loadConfig(*cfgPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if *scanner != "" {
		cfg.addScanner("Skaner (z parametru)", *scanner)
	}

	app := newApp(cfg, *cfgPath)
	go app.discover()

	mux := http.NewServeMux()
	app.routes(mux)
	static, _ := fs.Sub(webFS, "web")
	mux.Handle("/", http.FileServer(http.FS(static)))

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		url := "http://" + displayAddr(*addr)
		if *open && isSkan(url) {
			openAppWindow(url)
			return
		}
		log.Fatalf("listen on %s: %v", *addr, err)
	}
	url := "http://" + displayAddr(ln.Addr().String())
	log.Printf("Skan running at %s (saving to %s)", url, cfg.OutputDir)
	var handler http.Handler = mux
	if *open {
		life := newLifetime()
		mux.HandleFunc("POST /api/bye", life.bye)
		handler = life.track(mux)
		go life.exitWhenClosed()
		go openAppWindow(url)
	}
	log.Fatal(http.Serve(ln, handler))
}

func defaultConfigPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "skan.json"
	}
	return filepath.Join(dir, "Skan", "skan.json")
}

func isSkan(url string) bool {
	c := http.Client{Timeout: 2 * time.Second}
	resp, err := c.Get(url + "/api/state")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var st struct {
		OutputDir *string `json:"outputDir"`
	}
	return resp.StatusCode == 200 && json.NewDecoder(resp.Body).Decode(&st) == nil && st.OutputDir != nil
}

type lifetime struct {
	mu   sync.Mutex
	last time.Time
	byAt time.Time
}

func newLifetime() *lifetime { return &lifetime{last: time.Now()} }

func (l *lifetime) track(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		l.mu.Lock()
		l.last = time.Now()
		l.mu.Unlock()
		next.ServeHTTP(w, r)
	})
}

func (l *lifetime) bye(w http.ResponseWriter, r *http.Request) {
	l.mu.Lock()
	l.byAt = time.Now()
	l.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (l *lifetime) closed(now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return !l.byAt.IsZero() && !l.last.After(l.byAt) && now.Sub(l.byAt) > 4*time.Second
}

func (l *lifetime) exitWhenClosed() {
	for now := range time.Tick(time.Second) {
		if l.closed(now) {
			log.Printf("window closed, exiting")
			os.Exit(0)
		}
	}
}

func openAppWindow(url string) {
	args := []string{"--app=" + url, "--window-size=1240,880"}
	switch runtime.GOOS {
	case "windows":
		for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LocalAppData")} {
			for _, exe := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
				if p := filepath.Join(base, exe); base != "" && fileExists(p) {
					if exec.Command(p, args...).Start() == nil {
						return
					}
				}
			}
		}
	case "darwin":
		for _, app := range []string{"Google Chrome", "Microsoft Edge", "Brave Browser", "Chromium"} {
			if fileExists("/Applications/" + app + ".app") {
				if exec.Command("open", append([]string{"-na", app, "--args"}, args...)...).Start() == nil {
					return
				}
			}
		}
	default:
		for _, name := range []string{"google-chrome", "chromium", "chromium-browser", "microsoft-edge"} {
			if p, err := exec.LookPath(name); err == nil && exec.Command(p, args...).Start() == nil {
				return
			}
		}
	}
	openBrowser(url)
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func displayAddr(a string) string {
	host, port, _ := net.SplitHostPort(a)
	if host == "0.0.0.0" || host == "::" || host == "" {
		host = "localhost"
	}
	return net.JoinHostPort(host, port)
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

type ScannerEntry struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Config struct {
	OutputDir string         `json:"outputDir"`
	Scanners  []ScannerEntry `json:"scanners"`
}

func defaultConfig() *Config {
	home, _ := os.UserHomeDir()
	return &Config{
		OutputDir: filepath.Join(home, "Skany"),
	}
}

func loadConfig(path string) (*Config, error) {
	cfg := defaultConfig()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return cfg, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) save(path string) error {
	data, _ := json.MarshalIndent(c, "", "  ")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func (c *Config) addScanner(name, url string) bool {
	for _, s := range c.Scanners {
		if s.URL == url {
			return false
		}
	}
	c.Scanners = append(c.Scanners, ScannerEntry{Name: name, URL: url})
	return true
}
