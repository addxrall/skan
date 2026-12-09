package escl

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	BaseURL string
	HTTP    *http.Client
}

func New(baseURL string) *Client {
	baseURL = strings.TrimRight(baseURL, "/")
	if !strings.Contains(baseURL, "://") {
		baseURL = "http://" + baseURL
	}
	if u, err := url.Parse(baseURL); err == nil && (u.Path == "" || u.Path == "/") {
		baseURL += "/eSCL"
	}
	return &Client{
		BaseURL: baseURL,
		HTTP: &http.Client{
			Timeout: 0,
			Transport: &http.Transport{
				TLSClientConfig:     &tls.Config{InsecureSkipVerify: true},
				MaxIdleConnsPerHost: 2,
				IdleConnTimeout:     30 * time.Second,
			},
		},
	}
}

type Resolution struct {
	X int `xml:"XResolution" json:"x"`
	Y int `xml:"YResolution" json:"y"`
}

type inputCaps struct {
	MaxWidth  int `xml:"MaxWidth"`
	MaxHeight int `xml:"MaxHeight"`
	Profiles  []struct {
		ColorModes  []string     `xml:"ColorModes>ColorMode"`
		Formats     []string     `xml:"DocumentFormats>DocumentFormat"`
		FormatsExt  []string     `xml:"DocumentFormats>DocumentFormatExt"`
		Resolutions []Resolution `xml:"SupportedResolutions>DiscreteResolutions>DiscreteResolution"`
	} `xml:"SettingProfiles>SettingProfile"`
}

type rawCaps struct {
	MakeAndModel string     `xml:"MakeAndModel"`
	SerialNumber string     `xml:"SerialNumber"`
	Platen       *inputCaps `xml:"Platen>PlatenInputCaps"`
	AdfSimplex   *inputCaps `xml:"Adf>AdfSimplexInputCaps"`
	AdfDuplex    *inputCaps `xml:"Adf>AdfDuplexInputCaps"`
}

type Source struct {
	ID          string       `json:"id"`
	MaxWidth    int          `json:"maxWidth"`
	MaxHeight   int          `json:"maxHeight"`
	ColorModes  []string     `json:"colorModes"`
	Resolutions []int        `json:"resolutions"`
	Formats     []string     `json:"formats"`
	Duplex      bool         `json:"duplex"`
	rawRes      []Resolution `json:"-"`
}

type Capabilities struct {
	Model   string   `json:"model"`
	Serial  string   `json:"serial"`
	Sources []Source `json:"sources"`
}

func (c *Capabilities) Source(id string) *Source {
	for i := range c.Sources {
		if c.Sources[i].ID == id {
			return &c.Sources[i]
		}
	}
	return nil
}

func toSource(id string, ic *inputCaps) Source {
	s := Source{ID: id, MaxWidth: ic.MaxWidth, MaxHeight: ic.MaxHeight}
	seenC, seenR, seenF := map[string]bool{}, map[int]bool{}, map[string]bool{}
	for _, p := range ic.Profiles {
		for _, m := range p.ColorModes {
			if !seenC[m] {
				seenC[m] = true
				s.ColorModes = append(s.ColorModes, m)
			}
		}
		for _, r := range p.Resolutions {
			if r.X == r.Y && !seenR[r.X] {
				seenR[r.X] = true
				s.Resolutions = append(s.Resolutions, r.X)
			}
		}
		for _, f := range append(p.Formats, p.FormatsExt...) {
			if !seenF[f] {
				seenF[f] = true
				s.Formats = append(s.Formats, f)
			}
		}
	}
	return s
}

func (c *Client) Capabilities(ctx context.Context) (*Capabilities, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	body, _, err := c.do(ctx, http.MethodGet, c.BaseURL+"/ScannerCapabilities", nil)
	if err != nil {
		return nil, err
	}
	var rc rawCaps
	if err := xml.Unmarshal(body, &rc); err != nil {
		return nil, fmt.Errorf("niepoprawny XML capabilities: %w", err)
	}
	caps := &Capabilities{Model: rc.MakeAndModel, Serial: rc.SerialNumber}
	if rc.Platen != nil {
		caps.Sources = append(caps.Sources, toSource("Platen", rc.Platen))
	}
	if rc.AdfSimplex != nil {
		s := toSource("Feeder", rc.AdfSimplex)
		s.Duplex = rc.AdfDuplex != nil
		caps.Sources = append(caps.Sources, s)
	}
	if len(caps.Sources) == 0 {
		return nil, errors.New("skaner nie zgłosił żadnego źródła (szyba/podajnik)")
	}
	return caps, nil
}

func (c *Client) Status(ctx context.Context) (string, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	body, _, err := c.do(ctx, http.MethodGet, c.BaseURL+"/ScannerStatus", nil)
	if err != nil {
		return "", "", err
	}
	var st struct {
		State    string `xml:"State"`
		AdfState string `xml:"AdfState"`
	}
	if err := xml.Unmarshal(body, &st); err != nil {
		return "", "", err
	}
	return st.State, st.AdfState, nil
}

type ScanRequest struct {
	Source        string
	ColorMode     string
	Resolution    int
	Duplex        bool
	Width, Height int
}

type Page struct {
	Data   []byte
	Format string
	DPI    int
}

const (
	a4Width  = 2480
	a4Height = 3508
)

func (c *Client) settingsXML(r ScanRequest, src *Source) []byte {
	w, h := r.Width, r.Height
	if w == 0 || h == 0 {
		w, h = a4Width, a4Height
	}
	if src != nil {
		if src.MaxWidth > 0 && w > src.MaxWidth {
			w = src.MaxWidth
		}
		if src.MaxHeight > 0 && h > src.MaxHeight {
			h = src.MaxHeight
		}
	}
	duplex := ""
	if r.Source == "Feeder" && r.Duplex {
		duplex = "<scan:Duplex>true</scan:Duplex>"
	}
	return []byte(`<?xml version="1.0" encoding="UTF-8"?>` +
		`<scan:ScanSettings xmlns:scan="http://schemas.hp.com/imaging/escl/2011/05/03" xmlns:pwg="http://www.pwg.org/schemas/2010/12/sm">` +
		`<pwg:Version>2.0</pwg:Version>` +
		`<scan:Intent>Document</scan:Intent>` +
		`<pwg:ScanRegions><pwg:ScanRegion>` +
		fmt.Sprintf(`<pwg:Height>%d</pwg:Height>`, h) +
		`<pwg:ContentRegionUnits>escl:ThreeHundredthsOfInches</pwg:ContentRegionUnits>` +
		fmt.Sprintf(`<pwg:Width>%d</pwg:Width>`, w) +
		`<pwg:XOffset>0</pwg:XOffset><pwg:YOffset>0</pwg:YOffset>` +
		`</pwg:ScanRegion></pwg:ScanRegions>` +
		fmt.Sprintf(`<pwg:InputSource>%s</pwg:InputSource>`, r.Source) +
		fmt.Sprintf(`<scan:ColorMode>%s</scan:ColorMode>`, r.ColorMode) +
		fmt.Sprintf(`<scan:XResolution>%d</scan:XResolution><scan:YResolution>%d</scan:YResolution>`, r.Resolution, r.Resolution) +
		`<pwg:DocumentFormat>image/jpeg</pwg:DocumentFormat>` +
		`<scan:DocumentFormatExt>image/jpeg</scan:DocumentFormatExt>` +
		duplex +
		`</scan:ScanSettings>`)
}

func (c *Client) Scan(ctx context.Context, r ScanRequest, caps *Capabilities, onPage func(Page) error) (int, error) {
	var src *Source
	if caps != nil {
		src = caps.Source(r.Source)
	}
	if r.Resolution == 0 {
		r.Resolution = 300
	}
	if r.ColorMode == "" {
		r.ColorMode = "RGB24"
	}

	jobURL, err := c.createJob(ctx, c.settingsXML(r, src))
	if err != nil {
		return 0, err
	}

	pages := 0
	for {
		p, err := c.nextDocument(ctx, jobURL)
		if errors.Is(err, errNoMoreDocs) {
			break
		}
		if err != nil {
			if pages == 0 && r.Source == "Feeder" && errors.Is(err, errConflict) {
				return 0, errors.New("podajnik jest pusty albo zajęty — włóż kartki do ADF")
			}
			c.cancel(jobURL)
			return pages, err
		}
		p.DPI = r.Resolution
		pages++
		if err := onPage(p); err != nil {
			c.cancel(jobURL)
			return pages, err
		}
		if r.Source == "Platen" {
			break
		}
	}
	if pages == 0 {
		return 0, errors.New("skaner nie zwrócił żadnej strony")
	}
	return pages, nil
}

var (
	errNoMoreDocs = errors.New("no more documents")
	errConflict   = errors.New("conflict")
)

func (c *Client) createJob(ctx context.Context, settings []byte) (string, error) {
	var lastErr error
	for attempt := 0; attempt < 8; attempt++ {
		reqCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		req, _ := http.NewRequestWithContext(reqCtx, http.MethodPost, c.BaseURL+"/ScanJobs", bytes.NewReader(settings))
		req.Header.Set("Content-Type", "text/xml")
		resp, err := c.HTTP.Do(req)
		if err != nil {
			cancel()
			return "", fmt.Errorf("nie można połączyć się ze skanerem: %w", err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		cancel()

		switch resp.StatusCode {
		case http.StatusCreated, http.StatusOK:
			loc := resp.Header.Get("Location")
			if loc == "" {
				return "", errors.New("skaner nie zwrócił adresu zadania (Location)")
			}
			return c.resolveJobURL(loc), nil
		case http.StatusServiceUnavailable:
			lastErr = errors.New("skaner zajęty (503)")
		case http.StatusConflict:
			return "", errors.New("skaner odrzucił zadanie (409) — sprawdź, czy jest papier w wybranym źródle")
		default:
			return "", fmt.Errorf("skaner odrzucił zadanie: HTTP %d", resp.StatusCode)
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(time.Duration(attempt+1) * 500 * time.Millisecond):
		}
	}
	return "", lastErr
}

func (c *Client) resolveJobURL(loc string) string {
	base, _ := url.Parse(c.BaseURL)
	u, err := url.Parse(loc)
	if err != nil {
		return strings.TrimRight(c.BaseURL, "/") + "/" + strings.TrimLeft(loc, "/")
	}
	out := *base
	if strings.HasPrefix(u.Path, "/") {
		out.Path = u.Path
	} else {
		out.Path = strings.TrimRight(base.Path, "/") + "/" + u.Path
	}
	out.RawQuery = ""
	return strings.TrimRight(out.String(), "/")
}

func (c *Client) nextDocument(ctx context.Context, jobURL string) (Page, error) {
	for attempt := 0; attempt < 60; attempt++ {
		reqCtx, cancel := context.WithTimeout(ctx, 120*time.Second)
		req, _ := http.NewRequestWithContext(reqCtx, http.MethodGet, jobURL+"/NextDocument", nil)
		resp, err := c.HTTP.Do(req)
		if err != nil {
			cancel()
			return Page{}, fmt.Errorf("błąd pobierania strony: %w", err)
		}
		data, rerr := io.ReadAll(resp.Body)
		resp.Body.Close()
		cancel()

		switch resp.StatusCode {
		case http.StatusOK:
			if rerr != nil {
				return Page{}, fmt.Errorf("przerwany transfer strony: %w", rerr)
			}
			return Page{Data: data, Format: resp.Header.Get("Content-Type")}, nil
		case http.StatusNotFound, http.StatusGone:
			return Page{}, errNoMoreDocs
		case http.StatusConflict:
			return Page{}, errConflict
		case http.StatusServiceUnavailable:
		default:
			return Page{}, fmt.Errorf("pobieranie strony: HTTP %d", resp.StatusCode)
		}
		select {
		case <-ctx.Done():
			return Page{}, ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return Page{}, errors.New("skaner nie oddał strony w rozsądnym czasie")
}

func (c *Client) cancel(jobURL string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c.do(ctx, http.MethodDelete, jobURL, nil)
}

func (c *Client) do(ctx context.Context, method, u string, body []byte) ([]byte, int, error) {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return nil, 0, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("nie można połączyć się ze skanerem: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if resp.StatusCode >= 300 {
		return data, resp.StatusCode, fmt.Errorf("%s %s: HTTP %d", method, u, resp.StatusCode)
	}
	return data, resp.StatusCode, nil
}
