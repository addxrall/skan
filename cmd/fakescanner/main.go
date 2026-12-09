package main

import (
	"bytes"
	"encoding/xml"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
)

const capsXML = `<?xml version="1.0" encoding="UTF-8"?>
<scan:ScannerCapabilities xmlns:scan="http://schemas.hp.com/imaging/escl/2011/05/03" xmlns:pwg="http://www.pwg.org/schemas/2010/12/sm">
 <pwg:Version>2.62</pwg:Version>
 <pwg:MakeAndModel>Brother MFC-L2750DW (atrapa)</pwg:MakeAndModel>
 <pwg:SerialNumber>FAKE000123</pwg:SerialNumber>
 <scan:Platen><scan:PlatenInputCaps>
  <scan:MinWidth>16</scan:MinWidth><scan:MaxWidth>2550</scan:MaxWidth>
  <scan:MinHeight>16</scan:MinHeight><scan:MaxHeight>3507</scan:MaxHeight>
  <scan:SettingProfiles><scan:SettingProfile>
   <scan:ColorModes><scan:ColorMode>BlackAndWhite1</scan:ColorMode><scan:ColorMode>Grayscale8</scan:ColorMode><scan:ColorMode>RGB24</scan:ColorMode></scan:ColorModes>
   <scan:DocumentFormats><pwg:DocumentFormat>application/pdf</pwg:DocumentFormat><pwg:DocumentFormat>image/jpeg</pwg:DocumentFormat><scan:DocumentFormatExt>image/jpeg</scan:DocumentFormatExt></scan:DocumentFormats>
   <scan:SupportedResolutions><scan:DiscreteResolutions>
    <scan:DiscreteResolution><scan:XResolution>100</scan:XResolution><scan:YResolution>100</scan:YResolution></scan:DiscreteResolution>
    <scan:DiscreteResolution><scan:XResolution>200</scan:XResolution><scan:YResolution>200</scan:YResolution></scan:DiscreteResolution>
    <scan:DiscreteResolution><scan:XResolution>300</scan:XResolution><scan:YResolution>300</scan:YResolution></scan:DiscreteResolution>
    <scan:DiscreteResolution><scan:XResolution>600</scan:XResolution><scan:YResolution>600</scan:YResolution></scan:DiscreteResolution>
   </scan:DiscreteResolutions></scan:SupportedResolutions>
  </scan:SettingProfile></scan:SettingProfiles>
 </scan:PlatenInputCaps></scan:Platen>
 <scan:Adf>
  <scan:AdfSimplexInputCaps>
   <scan:MaxWidth>2550</scan:MaxWidth><scan:MaxHeight>4200</scan:MaxHeight>
   <scan:SettingProfiles><scan:SettingProfile>
    <scan:ColorModes><scan:ColorMode>Grayscale8</scan:ColorMode><scan:ColorMode>RGB24</scan:ColorMode></scan:ColorModes>
    <scan:DocumentFormats><pwg:DocumentFormat>image/jpeg</pwg:DocumentFormat></scan:DocumentFormats>
    <scan:SupportedResolutions><scan:DiscreteResolutions>
     <scan:DiscreteResolution><scan:XResolution>200</scan:XResolution><scan:YResolution>200</scan:YResolution></scan:DiscreteResolution>
     <scan:DiscreteResolution><scan:XResolution>300</scan:XResolution><scan:YResolution>300</scan:YResolution></scan:DiscreteResolution>
    </scan:DiscreteResolutions></scan:SupportedResolutions>
   </scan:SettingProfile></scan:SettingProfiles>
  </scan:AdfSimplexInputCaps>
  <scan:AdfDuplexInputCaps>
   <scan:MaxWidth>2550</scan:MaxWidth><scan:MaxHeight>3507</scan:MaxHeight>
  </scan:AdfDuplexInputCaps>
 </scan:Adf>
</scan:ScannerCapabilities>`

type settings struct {
	Source    string `xml:"InputSource"`
	ColorMode string `xml:"ColorMode"`
	XRes      int    `xml:"XResolution"`
	Duplex    bool   `xml:"Duplex"`
	Width     int    `xml:"ScanRegions>ScanRegion>Width"`
	Height    int    `xml:"ScanRegions>ScanRegion>Height"`
}

type job struct {
	s        settings
	left     int
	served   int
	warmedUp bool
}

func main() {
	addr := flag.String("addr", "127.0.0.1:9090", "listen address")
	sheets := flag.Int("sheets", 3, "sheets in the feeder")
	flag.Parse()

	var mu sync.Mutex
	jobs := map[int]*job{}
	nextID := 1

	mux := http.NewServeMux()
	mux.HandleFunc("GET /eSCL/ScannerCapabilities", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/xml")
		io.WriteString(w, capsXML)
	})
	mux.HandleFunc("GET /eSCL/ScannerStatus", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/xml")
		adf := "ScannerAdfEmpty"
		if *sheets > 0 {
			adf = "ScannerAdfLoaded"
		}
		io.WriteString(w, `<?xml version="1.0"?><scan:ScannerStatus xmlns:scan="http://schemas.hp.com/imaging/escl/2011/05/03" xmlns:pwg="http://www.pwg.org/schemas/2010/12/sm"><pwg:State>Idle</pwg:State><scan:AdfState>`+adf+`</scan:AdfState></scan:ScannerStatus>`)
	})
	mux.HandleFunc("POST /eSCL/ScanJobs", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var s settings
		if err := xml.Unmarshal(body, &s); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		mu.Lock()
		id := nextID
		nextID++
		n := 1
		if s.Source == "Feeder" {
			n = *sheets
			if s.Duplex {
				n *= 2
			}
		}
		jobs[id] = &job{s: s, left: n}
		mu.Unlock()
		log.Printf("job %d: %s %s %ddpi duplex=%v region=%dx%d", id, s.Source, s.ColorMode, s.XRes, s.Duplex, s.Width, s.Height)
		w.Header().Set("Location", fmt.Sprintf("http://BRN3C2AF4FAKE.local/eSCL/ScanJobs/%d", id))
		w.WriteHeader(http.StatusCreated)
	})
	mux.HandleFunc("GET /eSCL/ScanJobs/{id}/NextDocument", func(w http.ResponseWriter, r *http.Request) {
		var id int
		fmt.Sscan(r.PathValue("id"), &id)
		mu.Lock()
		j := jobs[id]
		if j == nil || j.left == 0 {
			mu.Unlock()
			http.NotFound(w, r)
			return
		}
		if !j.warmedUp {
			j.warmedUp = true
			mu.Unlock()
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		j.left--
		j.served++
		n, s := j.served, j.s
		mu.Unlock()
		w.Header().Set("Content-Type", "image/jpeg")
		w.Write(renderPage(n, s))
	})
	mux.HandleFunc("DELETE /eSCL/ScanJobs/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	})

	log.Printf("fake scanner at http://%s/eSCL (%d sheets in feeder)", *addr, *sheets)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func renderPage(n int, s settings) []byte {
	dpi := s.XRes
	if dpi == 0 {
		dpi = 300
	}
	w := s.Width * dpi / 300
	h := s.Height * dpi / 300
	gray := s.ColorMode != "RGB24"
	var img interface {
		image.Image
		Set(x, y int, c color.Color)
	}
	if gray {
		img = image.NewGray(image.Rect(0, 0, w, h))
	} else {
		img = image.NewRGBA(image.Rect(0, 0, w, h))
	}
	fill := func(x0, y0, x1, y1 int, c color.Color) {
		for y := max(0, y0); y < min(h, y1); y++ {
			for x := max(0, x0); x < min(w, x1); x++ {
				img.Set(x, y, c)
			}
		}
	}
	fill(0, 0, w, h, color.White)
	hues := []color.RGBA{{31, 95, 209, 255}, {30, 125, 58, 255}, {179, 38, 30, 255}, {200, 140, 20, 255}}
	fill(0, 0, w, h/10, hues[(n-1)%len(hues)])
	for i := 0; i < 18; i++ {
		y := h/4 + i*h/28
		fill(w/10, y, w/10+(w*7/10)*(3+(i*7)%5)/7, y+h/120, color.Gray{90})
	}
	digits := fmt.Sprint(n)
	sz := w / 8
	for di, ch := range digits {
		drawDigit(fill, w/10+di*sz*13/10, h/8, sz, int(ch-'0'))
	}
	var b bytes.Buffer
	jpeg.Encode(&b, img, &jpeg.Options{Quality: 85})
	return b.Bytes()
}

func drawDigit(fill func(x0, y0, x1, y1 int, c color.Color), x, y, s, d int) {
	segs := []string{"abcdef", "bc", "abged", "abgcd", "fgbc", "afgcd", "afgedc", "abc", "abcdefg", "abcdfg"}[d]
	t := s / 6
	k := color.Black
	for _, seg := range strings.Split(segs, "") {
		switch seg {
		case "a":
			fill(x, y, x+s, y+t, k)
		case "b":
			fill(x+s-t, y, x+s, y+s, k)
		case "c":
			fill(x+s-t, y+s, x+s, y+2*s, k)
		case "d":
			fill(x, y+2*s-t, x+s, y+2*s, k)
		case "e":
			fill(x, y+s, x+t, y+2*s, k)
		case "f":
			fill(x, y, x+t, y+s, k)
		case "g":
			fill(x, y+s-t/2, x+s, y+s+t/2, k)
		}
	}
}
