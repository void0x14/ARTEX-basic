package yol

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	reTitle      = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	reHref       = regexp.MustCompile(`(?i)href=["']([^"'#]+)["']`)
	reScriptSrc  = regexp.MustCompile(`(?i)<script[^>]+src=["']([^"']+)["']`)
	reFormTag    = regexp.MustCompile(`(?is)<form\b([^>]*)>(.*?)</form>`)
	reFormAction = regexp.MustCompile(`(?i)action=["']([^"']*)["']`)
	reFormMethod = regexp.MustCompile(`(?i)method=["']([^"']*)["']`)
	reInputName  = regexp.MustCompile(`(?i)<(?:input|select|textarea)\b[^>]*name=["']([^"']+)["']`)
	reJSEndpoint = regexp.MustCompile(`["']((?:/api/|/v[0-9]+/|/graphql|/rest/|/wp-json/|/oauth|/auth/|/login|/admin|/internal/)[A-Za-z0-9._:/{}-]{0,90})["']`)
	reWSURL      = regexp.MustCompile(`["'](wss?://[^"'\s]{4,120})["']`)
)

// Yol1Report modelsiz web yuzey toplayicisinin olculmus ciktisidir.
type Yol1Report struct {
	Target       string   `json:"target"`
	PagesCount   int      `json:"pages_count"`
	JSCount      int      `json:"js_count"`
	APICount     int      `json:"api_count"`
	FormsCount   int      `json:"forms_count"`
	ElapsedMs    int64    `json:"elapsed_ms"`
	FilesWritten []string `json:"files_written"`
}

type pageRecord struct {
	ID          string
	URL         string
	Path        string
	Status      int
	ContentType string
	Title       string
	Bytes       int
	Server      string
	Headers     http.Header
}

type formRecord struct {
	ID      string
	PageURL string
	Method  string
	Action  string
	Fields  []string
}

type jsRecord struct {
	ID        string
	URL       string
	Bytes     int
	Endpoints []string
}

// RunYol1 hedef URL uzerinde salt-okunur, sinirli ve modelsiz web yuzey envanteri cikarir
// ve dogrudan Yollar/Yol-1/ icine duz metin .md + bkz(x#id) olarak yazar.
func RunYol1(ctx context.Context, rawTarget, yol1Dir string) (*Yol1Report, error) {
	start := time.Now()
	t := strings.TrimSpace(rawTarget)
	if t == "" {
		return nil, fmt.Errorf("hedef URL bos")
	}
	if !strings.HasPrefix(t, "http://") && !strings.HasPrefix(t, "https://") {
		t = "https://" + t
	}
	baseURL, err := url.Parse(t)
	if err != nil || baseURL.Host == "" {
		return nil, fmt.Errorf("gecersiz URL: %s", rawTarget)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	fetchText := func(targetURL string, maxBytes int64) (int, http.Header, string, error) {
		req, rerr := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
		if rerr != nil {
			return 0, nil, "", rerr
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) ARTEX-Yol1/1.0")
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/javascript,text/plain;q=0.9,*/*;q=0.5")
		resp, derr := client.Do(req)
		if derr != nil {
			return 0, nil, "", derr
		}
		defer resp.Body.Close()
		b, ierr := io.ReadAll(io.LimitReader(resp.Body, maxBytes))
		return resp.StatusCode, resp.Header, string(b), ierr
	}

	origin := baseURL.Scheme + "://" + baseURL.Host
	queue := []string{baseURL.String()}
	seenPage := map[string]bool{baseURL.String(): true}
	jsURLSet := make(map[string]bool)
	var pages []pageRecord
	var forms []formRecord
	apiMap := make(map[string][]string) // endpoint -> source list

	// 1) robots.txt (pasif)
	robotsText := ""
	robotsStatus := 0
	if st, _, body, rerr := fetchText(origin+"/robots.txt", 128<<10); rerr == nil {
		robotsStatus = st
		if st == 200 {
			robotsText = body
			for _, ln := range strings.Split(body, "\n") {
				ln = strings.TrimSpace(ln)
				if strings.HasPrefix(strings.ToLower(ln), "allow:") || strings.HasPrefix(strings.ToLower(ln), "disallow:") {
					parts := strings.SplitN(ln, ":", 2)
					if len(parts) == 2 {
						p := strings.TrimSpace(parts[1])
						if strings.HasPrefix(p, "/") && !strings.Contains(p, "*") && len(queue) < 12 {
							full := origin + p
							if !seenPage[full] {
								seenPage[full] = true
								queue = append(queue, full)
							}
						}
					}
				}
			}
		}
	}

	// 2) Sayfa tarama (en fazla 10 ayni-origin sayfa, salt GET)
	const maxPages = 10
	for i := 0; i < len(queue) && len(pages) < maxPages; i++ {
		uStr := queue[i]
		st, hdr, body, ferr := fetchText(uStr, 512<<10)
		if ferr != nil {
			continue
		}
		pu, _ := url.Parse(uStr)
		pPath := "/"
		if pu != nil && pu.RequestURI() != "" {
			pPath = pu.RequestURI()
		}
		ct := hdr.Get("Content-Type")
		title := ""
		if m := reTitle.FindStringSubmatch(body); m != nil {
			title = trimText(html.UnescapeString(reHTMLTag.ReplaceAllString(m[1], "")), 90)
		}
		pid := fmt.Sprintf("sayfa-%d", len(pages)+1)
		pages = append(pages, pageRecord{
			ID:          pid,
			URL:         uStr,
			Path:        pPath,
			Status:      st,
			ContentType: ct,
			Title:       title,
			Bytes:       len(body),
			Server:      hdr.Get("Server"),
			Headers:     hdr,
		})

		if !strings.Contains(strings.ToLower(ct), "html") {
			continue
		}

		// Ic linkler
		for _, m := range reHref.FindAllStringSubmatch(body, 60) {
			href := strings.TrimSpace(m[1])
			if href == "" || strings.HasPrefix(href, "javascript:") || strings.HasPrefix(href, "mailto:") || strings.HasPrefix(href, "tel:") {
				continue
			}
			ru, perr := pu.Parse(href)
			if perr != nil || ru.Host != baseURL.Host {
				continue
			}
			ru.Fragment = ""
			low := strings.ToLower(ru.Path)
			if strings.HasSuffix(low, ".png") || strings.HasSuffix(low, ".jpg") || strings.HasSuffix(low, ".svg") ||
				strings.HasSuffix(low, ".css") || strings.HasSuffix(low, ".ico") || strings.HasSuffix(low, ".woff2") ||
				strings.HasSuffix(low, ".pdf") || strings.HasSuffix(low, ".zip") {
				continue
			}
			full := ru.String()
			if !seenPage[full] && len(queue) < maxPages*2 {
				seenPage[full] = true
				queue = append(queue, full)
			}
		}

		// Script dosyalari
		for _, m := range reScriptSrc.FindAllStringSubmatch(body, 40) {
			ru, perr := pu.Parse(strings.TrimSpace(m[1]))
			if perr != nil {
				continue
			}
			if ru.Host == baseURL.Host && len(jsURLSet) < 10 {
				jsURLSet[ru.String()] = true
			}
		}

		// Formlar
		for _, fm := range reFormTag.FindAllStringSubmatch(body, 20) {
			attrs, inner := fm[1], fm[2]
			method := "GET"
			if mm := reFormMethod.FindStringSubmatch(attrs); mm != nil && strings.TrimSpace(mm[1]) != "" {
				method = strings.ToUpper(strings.TrimSpace(mm[1]))
			}
			action := pPath
			if am := reFormAction.FindStringSubmatch(attrs); am != nil && strings.TrimSpace(am[1]) != "" {
				action = strings.TrimSpace(am[1])
			}
			var fields []string
			for _, im := range reInputName.FindAllStringSubmatch(inner, 30) {
				fields = addUnique(fields, im[1])
			}
			fid := fmt.Sprintf("form-%d", len(forms)+1)
			forms = append(forms, formRecord{
				ID:      fid,
				PageURL: uStr,
				Method:  method,
				Action:  action,
				Fields:  fields,
			})
		}

		// Inline JS API uclari
		for _, em := range reJSEndpoint.FindAllStringSubmatch(body, 40) {
			apiMap[em[1]] = addUnique(apiMap[em[1]], "bkz(sayfalar#"+pid+")")
		}
		for _, wm := range reWSURL.FindAllStringSubmatch(body, 10) {
			apiMap[wm[1]] = addUnique(apiMap[wm[1]], "bkz(sayfalar#"+pid+")")
		}
	}

	// 3) Ayni-origin JS dosyalari (paralel, en fazla 10 dosya)
	jsList := make([]string, 0, len(jsURLSet))
	for ju := range jsURLSet {
		jsList = append(jsList, ju)
	}
	sort.Strings(jsList)

	var jsRecs []jsRecord
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for idx, ju := range jsList {
		idx, ju := idx, ju
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			st, _, body, ferr := fetchText(ju, 1<<20)
			if ferr != nil || st != 200 {
				return
			}
			var eps []string
			for _, em := range reJSEndpoint.FindAllStringSubmatch(body, 80) {
				eps = addUnique(eps, em[1])
			}
			for _, wm := range reWSURL.FindAllStringSubmatch(body, 20) {
				eps = addUnique(eps, wm[1])
			}
			sort.Strings(eps)
			jid := fmt.Sprintf("js-%d", idx+1)
			mu.Lock()
			jsRecs = append(jsRecs, jsRecord{ID: jid, URL: ju, Bytes: len(body), Endpoints: eps})
			for _, ep := range eps {
				apiMap[ep] = addUnique(apiMap[ep], "bkz(js-uclar#"+jid+")")
			}
			mu.Unlock()
		}()
	}
	wg.Wait()
	sort.Slice(jsRecs, func(i, j int) bool { return jsRecs[i].ID < jsRecs[j].ID })

	if err := os.MkdirAll(yol1Dir, 0o755); err != nil {
		return nil, err
	}
	if entries, err := os.ReadDir(yol1Dir); err == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
				_ = os.Remove(filepath.Join(yol1Dir, e.Name()))
			}
		}
	}

	files := writeYol1Markdown(yol1Dir, baseURL.String(), pages, jsRecs, forms, apiMap, robotsStatus, robotsText, time.Since(start).Milliseconds())

	return &Yol1Report{
		Target:       baseURL.String(),
		PagesCount:   len(pages),
		JSCount:      len(jsRecs),
		APICount:     len(apiMap),
		FormsCount:   len(forms),
		ElapsedMs:    time.Since(start).Milliseconds(),
		FilesWritten: files,
	}, nil
}

func writeYol1Markdown(yol1Dir, target string, pages []pageRecord, jsRecs []jsRecord, forms []formRecord, apiMap map[string][]string, robotsStatus int, robotsText string, elapsedMs int64) []string {
	nowStr := time.Now().Format("2006-01-02 15:04:05")

	// Guvenlik baslik analizi (ana sayfa uzerinden)
	secHeaders := []string{
		"Content-Security-Policy",
		"Strict-Transport-Security",
		"X-Frame-Options",
		"X-Content-Type-Options",
		"Referrer-Policy",
		"Permissions-Policy",
	}
	var missingHdrs []string
	var presentHdrs []string
	var cookies []string
	var serverVals []string
	if len(pages) > 0 {
		h := pages[0].Headers
		for _, k := range secHeaders {
			if v := h.Get(k); v != "" {
				presentHdrs = append(presentHdrs, fmt.Sprintf("`%s`: `%s`", k, trimText(v, 90)))
			} else {
				missingHdrs = append(missingHdrs, k)
			}
		}
		cookies = h.Values("Set-Cookie")
		for _, k := range []string{"Server", "X-Powered-By", "X-Generator", "Via", "CF-RAY"} {
			if v := h.Get(k); v != "" {
				serverVals = append(serverVals, fmt.Sprintf("`%s`: `%s`", k, v))
			}
		}
	}

	// 1) ozet.md
	var oz strings.Builder
	oz.WriteString(fmt.Sprintf("# Yol-1 Ozet — %s (Modelsiz Yuzey Envanteri)\n\n", target))
	oz.WriteString(fmt.Sprintf("- **Hedef:** `%s` | **Tarih:** `%s` | **Sure:** `%d ms` | **LLM Token:** `0`\n", target, nowStr, elapsedMs))
	oz.WriteString("- **Izolasyon:** `Yol-2` (Modelli kesif) ile sifir temas; yalniz pasif GET envanteri.\n")
	oz.WriteString(fmt.Sprintf("- **Toplanan Yuzey:** `%d` sayfa bkz(sayfalar) · `%d` JS dosyasi / `%d` API yolu bkz(js-uclar#api-uclar) · `%d` form bkz(formlar) · `%d` eksik guvenlik basligi bkz(basliklar#guvenlik-basliklari)\n\n",
		len(pages), len(jsRecs), len(apiMap), len(forms), len(missingHdrs)))

	oz.WriteString("## Sayfa Haritasi\n\n")
	oz.WriteString("| # | Yol | HTTP | Boyut | Baslik | Detay |\n")
	oz.WriteString("|---|---|---:|---:|---|---|\n")
	for _, p := range pages {
		oz.WriteString(fmt.Sprintf("| `%s` | `%s` | `%d` | `%d B` | %s | bkz(sayfalar#%s) |\n",
			p.ID, p.Path, p.Status, p.Bytes, trimText(p.Title, 52), p.ID))
	}
	oz.WriteString("\n## Bagli Dosyalar\n\n")
	oz.WriteString("- Sayfa kayitlari ve `robots.txt`: bkz(sayfalar)\n")
	oz.WriteString("- JS paketleri ve cikarilan API/WS uclari: bkz(js-uclar#api-uclar)\n")
	oz.WriteString("- HTTP basliklari, cerezler ve teknoloji izleri: bkz(basliklar#guvenlik-basliklari)\n")
	oz.WriteString("- HTML formlari ve girdi alanlari: bkz(formlar)\n")

	// 2) sayfalar.md
	var sf strings.Builder
	sf.WriteString(fmt.Sprintf("# %s — Sayfalar ve Robots Envanteri\n\n", target))
	sf.WriteString("Ana ozet: bkz(ozet) · Basliklar: bkz(basliklar) · JS uclari: bkz(js-uclar#api-uclar)\n\n")
	for _, p := range pages {
		sf.WriteString(fmt.Sprintf("<h3 id=\"%s\">%s (%d)</h3>\n\n", p.ID, p.Path, p.Status))
		sf.WriteString(fmt.Sprintf("- **URL:** `%s`\n", p.URL))
		sf.WriteString(fmt.Sprintf("- **HTTP / Tur / Boyut:** `%d` · `%s` · `%d B`\n", p.Status, p.ContentType, p.Bytes))
		if p.Title != "" {
			sf.WriteString(fmt.Sprintf("- **Baslik:** %s\n", p.Title))
		}
		if p.Server != "" {
			sf.WriteString(fmt.Sprintf("- **Server:** `%s`\n", p.Server))
		}
		sf.WriteString("\n")
	}
	sf.WriteString("<h3 id=\"robots\">robots.txt Kaydi</h3>\n\n")
	sf.WriteString(fmt.Sprintf("- **HTTP Durum:** `%d`\n\n", robotsStatus))
	if robotsText != "" {
		lines := strings.Split(strings.TrimSpace(robotsText), "\n")
		if len(lines) > 40 {
			lines = append(lines[:40], "... (kirpildi)")
		}
		sf.WriteString("```text\n" + strings.Join(lines, "\n") + "\n```\n")
	}

	// 3) js-uclar.md
	var js strings.Builder
	js.WriteString(fmt.Sprintf("# %s — JS Paketleri ve API Yollari\n\n", target))
	js.WriteString("Ana ozet: bkz(ozet) · Sayfalar: bkz(sayfalar)\n\n")
	js.WriteString("<h3 id=\"api-uclar\">Cikarilan API / WS Uclari</h3>\n\n")
	if len(apiMap) == 0 {
		js.WriteString("- Ayni-origin HTML/JS paketlerinde acik API/WS yolu yakalanmadi.\n\n")
	} else {
		var eps []string
		for ep := range apiMap {
			eps = append(eps, ep)
		}
		sort.Strings(eps)
		js.WriteString("| Yol / Uc | Goruldugu Yer |\n")
		js.WriteString("|---|---|\n")
		for _, ep := range eps {
			js.WriteString(fmt.Sprintf("| `%s` | %s |\n", ep, strings.Join(apiMap[ep], " · ")))
		}
		js.WriteString("\n")
	}
	for _, jr := range jsRecs {
		js.WriteString(fmt.Sprintf("<h3 id=\"%s\">%s</h3>\n\n", jr.ID, jr.ID))
		js.WriteString(fmt.Sprintf("- **URL:** `%s` (`%d B`)\n", jr.URL, jr.Bytes))
		if len(jr.Endpoints) > 0 {
			js.WriteString(fmt.Sprintf("- **Icerdigi Uclar (%d):** `%s`\n", len(jr.Endpoints), strings.Join(jr.Endpoints, "`, `")))
		} else {
			js.WriteString("- **Icerdigi Uclar:** 0\n")
		}
		js.WriteString("\n")
	}

	// 4) basliklar.md
	var bs strings.Builder
	bs.WriteString(fmt.Sprintf("# %s — HTTP Basliklari, Cerezler ve Teknoloji\n\n", target))
	bs.WriteString("Ana ozet: bkz(ozet) · Ana sayfa: bkz(sayfalar#sayfa-1)\n\n")
	bs.WriteString("<h3 id=\"guvenlik-basliklari\">Guvenlik Basliklari</h3>\n\n")
	if len(presentHdrs) > 0 {
		bs.WriteString("**Mevcut:**\n")
		for _, p := range presentHdrs {
			bs.WriteString("- " + p + "\n")
		}
		bs.WriteString("\n")
	}
	if len(missingHdrs) > 0 {
		bs.WriteString("**Eksik:**\n")
		for _, m := range missingHdrs {
			bs.WriteString(fmt.Sprintf("- `%s`\n", m))
		}
		bs.WriteString("\n")
	}
	bs.WriteString("<h3 id=\"cerezler\">Set-Cookie Bayraklari</h3>\n\n")
	if len(cookies) == 0 {
		bs.WriteString("- Pasif GET yanitinda `Set-Cookie` gorulmedi.\n\n")
	} else {
		for _, c := range cookies {
			low := strings.ToLower(c)
			var flags []string
			if !strings.Contains(low, "httponly") {
				flags = append(flags, "HttpOnly eksik")
			}
			if !strings.Contains(low, "secure") {
				flags = append(flags, "Secure eksik")
			}
			if !strings.Contains(low, "samesite") {
				flags = append(flags, "SameSite eksik")
			}
			name := strings.SplitN(c, "=", 2)[0]
			bs.WriteString(fmt.Sprintf("- `%s` -> %s\n", strings.TrimSpace(name), strings.Join(flags, ", ")))
		}
		bs.WriteString("\n")
	}
	bs.WriteString("<h3 id=\"teknoloji\">Sunucu ve Katman Izleri</h3>\n\n")
	if len(serverVals) == 0 {
		bs.WriteString("- Acik sunucu/teknoloji basligi donmedi.\n")
	} else {
		for _, sv := range serverVals {
			bs.WriteString("- " + sv + "\n")
		}
	}

	// 5) formlar.md
	var fr strings.Builder
	fr.WriteString(fmt.Sprintf("# %s — HTML Formlari ve Girdi Alanlari\n\n", target))
	fr.WriteString("Ana ozet: bkz(ozet) · Sayfalar: bkz(sayfalar)\n\n")
	if len(forms) == 0 {
		fr.WriteString("- Taranan sayfalarda HTML `<form>` elementi bulunamadi.\n")
	} else {
		for _, f := range forms {
			fr.WriteString(fmt.Sprintf("<h3 id=\"%s\">%s %s</h3>\n\n", f.ID, f.Method, f.Action))
			fr.WriteString(fmt.Sprintf("- **Sayfa:** `%s`\n", f.PageURL))
			if len(f.Fields) > 0 {
				fr.WriteString(fmt.Sprintf("- **Alanlar (%d):** `%s`\n", len(f.Fields), strings.Join(f.Fields, "`, `")))
			} else {
				fr.WriteString("- **Alanlar:** 0\n")
			}
			fr.WriteString("\n")
		}
	}

	writeList := []struct {
		name string
		body string
	}{
		{"ozet.md", oz.String()},
		{"sayfalar.md", sf.String()},
		{"js-uclar.md", js.String()},
		{"basliklar.md", bs.String()},
		{"formlar.md", fr.String()},
	}
	var files []string
	for _, item := range writeList {
		p := filepath.Join(yol1Dir, item.name)
		if err := os.WriteFile(p, []byte(item.body), 0o644); err == nil {
			files = append(files, item.name)
		}
	}
	return files
}
