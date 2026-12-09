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
)

//go:embed web
var webFS embed.FS

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address (0.0.0.0:8080 allows other computers on the network)")
	cfgPath := flag.String("config", "skan.json", "config file (created on first settings change)")
	scanner := flag.String("scanner", "", "scanner address, e.g. 192.168.1.50 (optional, added to discovery)")
	open := flag.Bool("open", true, "open the browser on start")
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
		log.Fatalf("listen on %s: %v", *addr, err)
	}
	url := "http://" + displayAddr(ln.Addr().String())
	log.Printf("Skan running at %s (saving to %s)", url, cfg.OutputDir)
	if *open {
		go openBrowser(url)
	}
	log.Fatal(http.Serve(ln, mux))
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
