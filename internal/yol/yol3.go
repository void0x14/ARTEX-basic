package yol

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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

var reCWEID = regexp.MustCompile(`CWE-\d+`)
var reCVEID = regexp.MustCompile(`CVE-\d{4}-\d{4,7}`)

// CVERecord coklu onayli kaynaktan birlestirilmis tekil aciklik kaydidir.
type CVERecord struct {
	ID          string
	Aliases     []string
	Summary     string
	Description string
	Severity    string
	CVSS        float64
	Published   string
	Year        string
	CWEs        []string
	Sources     []string
	Products    []string
	References  []string
}

// CWEMeta resmi MITRE CWE baslik ve kisa aciklamasidir.
type CWEMeta struct {
	ID          string
	Name        string
	Description string
	Family      string
}

// Yol3Report canli Yol-3 kosusunun olculmus sonucudur.
type Yol3Report struct {
	Target       string         `json:"target"`
	TotalCVEs    int            `json:"total_cves"`
	WithCWE      int            `json:"with_cwe"`
	UniqueCWEs   int            `json:"unique_cwes"`
	SourceCounts map[string]int `json:"source_counts"`
	TopCWE       string         `json:"top_cwe"`
	TopCWEShare  float64        `json:"top_cwe_share"`
	ElapsedMs    int64          `json:"elapsed_ms"`
	FilesWritten []string       `json:"files_written"`
}

func cleanTargetSlug(raw string) (vendor, product, display string) {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		if u, err := url.Parse(s); err == nil && u.Host != "" {
			host := strings.ToLower(u.Hostname())
			host = strings.TrimPrefix(host, "www.")
			parts := strings.Split(host, ".")
			if len(parts) >= 2 {
				s = parts[0]
			} else {
				s = host
			}
		}
	}
	s = strings.Trim(strings.ToLower(s), "/")
	if strings.Contains(s, "/") {
		parts := strings.Split(s, "/")
		if len(parts) >= 2 {
			return parts[len(parts)-2], parts[len(parts)-1], parts[len(parts)-2] + "/" + parts[len(parts)-1]
		}
	}
	return s, s, s
}

func cweFamily(cweID, name string) string {
	n := strings.ToLower(name)
	switch cweID {
	case "CWE-79", "CWE-80", "CWE-89", "CWE-78", "CWE-77", "CWE-94", "CWE-95", "CWE-74", "CWE-917", "CWE-1336", "CWE-116", "CWE-93", "CWE-113":
		return "Girdi/Cikti Temizleme (XSS / Enjeksiyon)"
	case "CWE-287", "CWE-288", "CWE-285", "CWE-269", "CWE-266", "CWE-862", "CWE-863", "CWE-639", "CWE-306", "CWE-284", "CWE-384", "CWE-613", "CWE-798", "CWE-347":
		return "Yetki / Kimlik / Erisim Kontrolu"
	case "CWE-22", "CWE-23", "CWE-36", "CWE-73", "CWE-434", "CWE-918", "CWE-601", "CWE-98":
		return "Dosya / Yol / SSRF / Yonlendirme"
	case "CWE-352", "CWE-362", "CWE-840", "CWE-502", "CWE-611", "CWE-1321":
		return "Durum / CSRF / Serilestirme / Is Mantigi"
	case "CWE-200", "CWE-209", "CWE-532", "CWE-312", "CWE-319", "CWE-522", "CWE-311", "CWE-327", "CWE-330":
		return "Bilgi Ifsasi / Kripto / Yapilandirma"
	case "CWE-400", "CWE-770", "CWE-1333", "CWE-476", "CWE-119", "CWE-125", "CWE-787", "CWE-416":
		return "Kaynak Tuketimi / Bellek / DoS"
	}
	switch {
	case strings.Contains(n, "cross-site scripting") || strings.Contains(n, "injection"):
		return "Girdi/Cikti Temizleme (XSS / Enjeksiyon)"
	case strings.Contains(n, "authorization") || strings.Contains(n, "authentication") || strings.Contains(n, "privilege") || strings.Contains(n, "access control"):
		return "Yetki / Kimlik / Erisim Kontrolu"
	case strings.Contains(n, "path") || strings.Contains(n, "redirect") || strings.Contains(n, "ssrf") || strings.Contains(n, "file"):
		return "Dosya / Yol / SSRF / Yonlendirme"
	case strings.Contains(n, "exposure") || strings.Contains(n, "information") || strings.Contains(n, "cleartext"):
		return "Bilgi Ifsasi / Kripto / Yapilandirma"
	case strings.Contains(n, "resource") || strings.Contains(n, "denial") || strings.Contains(n, "overflow"):
		return "Kaynak Tuketimi / Bellek / DoS"
	default:
		return "Diger / Karma Kok Hata"
	}
}

func normalizeSeverity(sev string, cvss float64) string {
	s := strings.ToUpper(strings.TrimSpace(sev))
	switch s {
	case "CRITICAL", "HIGH", "MEDIUM", "LOW":
		return s
	case "MODERATE":
		return "MEDIUM"
	}
	switch {
	case cvss >= 9.0:
		return "CRITICAL"
	case cvss >= 7.0:
		return "HIGH"
	case cvss >= 4.0:
		return "MEDIUM"
	case cvss > 0:
		return "LOW"
	default:
		return "BELIRSIZ"
	}
}

func extractYear(ts string) string {
	if len(ts) >= 4 && ts[0] >= '1' && ts[0] <= '2' {
		return ts[:4]
	}
	return "Bilinmiyor"
}

func addUnique(slice []string, val string) []string {
	val = strings.TrimSpace(val)
	if val == "" {
		return slice
	}
	for _, x := range slice {
		if strings.EqualFold(x, val) {
			return slice
		}
	}
	return append(slice, val)
}

func mergeRecord(store map[string]*CVERecord, rec CVERecord) {
	id := strings.ToUpper(strings.TrimSpace(rec.ID))
	if id == "" {
		return
	}
	// Eger alias icinde CVE- varsa kanonik anahtar olarak CVE ID kullan
	if !strings.HasPrefix(id, "CVE-") {
		for _, a := range rec.Aliases {
			ua := strings.ToUpper(strings.TrimSpace(a))
			if strings.HasPrefix(ua, "CVE-") {
				rec.Aliases = addUnique(rec.Aliases, id)
				id = ua
				break
			}
		}
	}
	rec.ID = id

	cur, ok := store[id]
	if !ok {
		cp := rec
		cp.Severity = normalizeSeverity(cp.Severity, cp.CVSS)
		if cp.Year == "" {
			cp.Year = extractYear(cp.Published)
		}
		store[id] = &cp
		return
	}
	for _, a := range rec.Aliases {
		if !strings.EqualFold(a, id) {
			cur.Aliases = addUnique(cur.Aliases, a)
		}
	}
	if len(rec.Summary) > len(cur.Summary) {
		cur.Summary = rec.Summary
	}
	if len(rec.Description) > len(cur.Description) {
		cur.Description = rec.Description
	}
	if rec.CVSS > cur.CVSS {
		cur.CVSS = rec.CVSS
	}
	newSev := normalizeSeverity(rec.Severity, rec.CVSS)
	if cur.Severity == "" || cur.Severity == "BELIRSIZ" || sevRank(newSev) > sevRank(cur.Severity) {
		cur.Severity = newSev
	}
	if cur.Published == "" || (rec.Published != "" && rec.Published < cur.Published) {
		cur.Published = rec.Published
		cur.Year = extractYear(cur.Published)
	}
	for _, c := range rec.CWEs {
		cur.CWEs = addUnique(cur.CWEs, strings.ToUpper(c))
	}
	for _, s := range rec.Sources {
		cur.Sources = addUnique(cur.Sources, s)
	}
	for _, p := range rec.Products {
		cur.Products = addUnique(cur.Products, p)
	}
	for _, r := range rec.References {
		if len(cur.References) < 6 {
			cur.References = addUnique(cur.References, r)
		}
	}
}

func sevRank(s string) int {
	switch s {
	case "CRITICAL":
		return 4
	case "HIGH":
		return 3
	case "MEDIUM":
		return 2
	case "LOW":
		return 1
	default:
		return 0
	}
}

// RunYol3 yalniz onayli kaynaklardan (CIRCL cvelistV5 + fkie_nvd + CWE, OSV.dev, GitHub Advisory DB, CVE.org)
// modelsiz CVE + CWE + kok hata oruntusu cikarir ve dogrudan Yol-3 klasorune duz metin .md yazar.
func RunYol3(ctx context.Context, target, yol3Dir string) (*Yol3Report, error) {
	start := time.Now()
	vendor, product, display := cleanTargetSlug(target)
	if product == "" {
		return nil, fmt.Errorf("gecersiz hedef: %q", target)
	}

	client := &http.Client{Timeout: 14 * time.Second}
	var mu sync.Mutex
	records := make(map[string]*CVERecord)
	cweNames := make(map[string]string)
	sourceCounts := map[string]int{
		"CIRCL / cvelistV5":  0,
		"CIRCL / fkie_nvd":   0,
		"OSV.dev API":        0,
		"GitHub Advisory DB": 0,
		"CVE.org API (5.1)":  0,
	}

	addRec := func(src string, rec CVERecord) {
		mu.Lock()
		defer mu.Unlock()
		rec.Sources = addUnique(rec.Sources, src)
		mergeRecord(records, rec)
		sourceCounts[src]++
	}

	// 1. CIRCL browse -> urun adaylari bul (en fazla 3 urun, sabit hedef varsayimi yok)
	circlPairs := [][2]string{{vendor, product}}
	if browseProds := fetchCIRCLBrowse(ctx, client, vendor); len(browseProds) > 0 {
		for _, p := range browseProds {
			pl := strings.ToLower(p)
			if pl == product || strings.HasPrefix(pl, product+" ") || strings.Contains(pl, product) {
				exists := false
				for _, pair := range circlPairs {
					if strings.EqualFold(pair[0], vendor) && strings.EqualFold(pair[1], p) {
						exists = true
						break
					}
				}
				if !exists && len(circlPairs) < 3 {
					circlPairs = append(circlPairs, [2]string{vendor, p})
				}
			}
		}
	}

	var wg sync.WaitGroup

	// A) CIRCL Vulnerability-Lookup API (cvelistv5 + fkie_nvd)
	for _, pair := range circlPairs {
		pair := pair
		wg.Add(1)
		go func() {
			defer wg.Done()
			fetchCIRCLSearch(ctx, client, pair[0], pair[1], addRec, &mu, cweNames)
		}()
	}

	// B) OSV.dev API (coklu ekosistem adaylari)
	type osvQuery struct {
		pkg string
		eco string
	}
	osvCandidates := []osvQuery{
		{pkg: vendor + "/" + product, eco: "Packagist"},
		{pkg: "github.com/" + vendor + "/" + product, eco: "Go"},
		{pkg: product, eco: "npm"},
		{pkg: product, eco: "PyPI"},
	}
	if vendor != product {
		osvCandidates = append(osvCandidates, osvQuery{pkg: vendor + "/" + product, eco: "npm"})
	}
	for _, cand := range osvCandidates {
		cand := cand
		wg.Add(1)
		go func() {
			defer wg.Done()
			fetchOSV(ctx, client, cand.pkg, cand.eco, addRec)
		}()
	}

	// C) GitHub Advisory Database API
	ghCandidates := []string{
		vendor + "/" + product,
		"github.com/" + vendor + "/" + product,
	}
	if vendor == product {
		ghCandidates = append(ghCandidates, product)
	}
	for _, pkg := range ghCandidates {
		pkg := pkg
		wg.Add(1)
		go func() {
			defer wg.Done()
			fetchGitHubAdvisories(ctx, client, pkg, addRec, &mu, cweNames)
		}()
	}

	wg.Wait()

	// D) CVE.org API (MITRE CVE 5.1) — CWE bilgisi eksik CVE'leri tamamla (en fazla 15 adet)
	var missingCWE []string
	for id, rec := range records {
		if strings.HasPrefix(id, "CVE-") && len(rec.CWEs) == 0 {
			missingCWE = append(missingCWE, id)
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(missingCWE)))
	if len(missingCWE) > 15 {
		missingCWE = missingCWE[:15]
	}
	if len(missingCWE) > 0 {
		sem := make(chan struct{}, 5)
		var wg2 sync.WaitGroup
		for _, cveID := range missingCWE {
			cveID := cveID
			wg2.Add(1)
			go func() {
				defer wg2.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				fetchCVEOrg(ctx, client, cveID, addRec, &mu, cweNames)
			}()
		}
		wg2.Wait()
	}

	// E) Kesfedilen tum CWE'ler icin resmi MITRE CWE ad + aciklama (CIRCL /api/cwe/<id>)
	cweSet := make(map[string]struct{})
	for _, rec := range records {
		for _, c := range rec.CWEs {
			cweSet[c] = struct{}{}
		}
	}
	cweMetas := make(map[string]CWEMeta)
	{
		sem := make(chan struct{}, 6)
		var wg3 sync.WaitGroup
		for cid := range cweSet {
			cid := cid
			wg3.Add(1)
			go func() {
				defer wg3.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				meta := fetchMITRECWE(ctx, client, cid, cweNames[cid])
				mu.Lock()
				cweMetas[cid] = meta
				mu.Unlock()
			}()
		}
		wg3.Wait()
	}

	// Kayitlari sirala (en yeni / en yuksek CVSS once)
	allRecs := make([]*CVERecord, 0, len(records))
	for _, r := range records {
		allRecs = append(allRecs, r)
	}
	sort.Slice(allRecs, func(i, j int) bool {
		if allRecs[i].Year != allRecs[j].Year {
			return allRecs[i].Year > allRecs[j].Year
		}
		if allRecs[i].CVSS != allRecs[j].CVSS {
			return allRecs[i].CVSS > allRecs[j].CVSS
		}
		return allRecs[i].ID > allRecs[j].ID
	})

	if err := os.MkdirAll(yol3Dir, 0o755); err != nil {
		return nil, err
	}
	// Eski .md ciktilarini temizle (farkli hedefler karismasin)
	if entries, err := os.ReadDir(yol3Dir); err == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
				_ = os.Remove(filepath.Join(yol3Dir, e.Name()))
			}
		}
	}

	files, topCWE, topShare, withCWE := writeYol3Markdown(yol3Dir, display, allRecs, cweMetas, sourceCounts, time.Since(start).Milliseconds())

	return &Yol3Report{
		Target:       display,
		TotalCVEs:    len(allRecs),
		WithCWE:      withCWE,
		UniqueCWEs:   len(cweSet),
		SourceCounts: sourceCounts,
		TopCWE:       topCWE,
		TopCWEShare:  topShare,
		ElapsedMs:    time.Since(start).Milliseconds(),
		FilesWritten: files,
	}, nil
}

func httpGetJSON(ctx context.Context, client *http.Client, rawURL string, hdrs map[string]string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", "artex-yol3/1.0")
	for k, v := range hdrs {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	return body, resp.StatusCode, err
}

func fetchCIRCLBrowse(ctx context.Context, client *http.Client, vendor string) []string {
	u := "https://vulnerability.circl.lu/api/browse/" + url.PathEscape(vendor)
	body, st, err := httpGetJSON(ctx, client, u, nil)
	if err != nil || st != 200 {
		return nil
	}
	var list []string
	if json.Unmarshal(body, &list) != nil {
		return nil
	}
	return list
}

func fetchCIRCLSearch(ctx context.Context, client *http.Client, vendor, product string, addRec func(string, CVERecord), mu *sync.Mutex, cweNames map[string]string) {
	u := fmt.Sprintf("https://vulnerability.circl.lu/api/vulnerability/search/%s/%s?per_page=100", url.PathEscape(vendor), url.PathEscape(product))
	body, st, err := httpGetJSON(ctx, client, u, nil)
	if err != nil || st != 200 {
		return
	}
	var payload struct {
		Results map[string][][2]json.RawMessage `json:"results"`
	}
	if json.Unmarshal(body, &payload) != nil {
		return
	}

	// 1) cvelistv5 (CVEProject/cvelistV5 JSON 5.x)
	for _, entry := range payload.Results["cvelistv5"] {
		rec := parseCVE5JSON(entry[1], mu, cweNames)
		if rec.ID != "" {
			addRec("CIRCL / cvelistV5", rec)
		}
	}

	// 2) fkie_nvd
	for _, entry := range payload.Results["fkie_nvd"] {
		var raw struct {
			ID           string `json:"id"`
			Published    string `json:"published"`
			Descriptions []struct {
				Lang  string `json:"lang"`
				Value string `json:"value"`
			} `json:"descriptions"`
			Weaknesses []struct {
				Description []struct {
					Value string `json:"value"`
				} `json:"description"`
			} `json:"weaknesses"`
			Metrics map[string][]struct {
				CVSSData struct {
					BaseScore    float64 `json:"baseScore"`
					BaseSeverity string  `json:"baseSeverity"`
				} `json:"cvssData"`
			} `json:"metrics"`
			References []struct {
				URL string `json:"url"`
			} `json:"references"`
		}
		if json.Unmarshal(entry[1], &raw) != nil || raw.ID == "" {
			continue
		}
		rec := CVERecord{
			ID:        raw.ID,
			Published: raw.Published,
			Year:      extractYear(raw.Published),
			Products:  []string{vendor + "/" + product},
		}
		for _, d := range raw.Descriptions {
			if d.Lang == "en" || rec.Description == "" {
				rec.Description = strings.TrimSpace(d.Value)
			}
		}
		for _, w := range raw.Weaknesses {
			for _, wd := range w.Description {
				for _, cid := range reCWEID.FindAllString(wd.Value, -1) {
					rec.CWEs = addUnique(rec.CWEs, cid)
				}
			}
		}
		for _, mlist := range raw.Metrics {
			for _, m := range mlist {
				if m.CVSSData.BaseScore > rec.CVSS {
					rec.CVSS = m.CVSSData.BaseScore
					rec.Severity = m.CVSSData.BaseSeverity
				}
			}
		}
		for _, r := range raw.References {
			if len(rec.References) < 5 {
				rec.References = addUnique(rec.References, r.URL)
			}
		}
		addRec("CIRCL / fkie_nvd", rec)
	}
}

func parseCVE5JSON(rawBytes []byte, mu *sync.Mutex, cweNames map[string]string) CVERecord {
	var doc struct {
		CVEMetadata struct {
			CVEID         string `json:"cveId"`
			DatePublished string `json:"datePublished"`
		} `json:"cveMetadata"`
		Containers struct {
			CNA struct {
				Title        string `json:"title"`
				Descriptions []struct {
					Lang  string `json:"lang"`
					Value string `json:"value"`
				} `json:"descriptions"`
				ProblemTypes []struct {
					Descriptions []struct {
						CWEID       string `json:"cweId"`
						Description string `json:"description"`
					} `json:"descriptions"`
				} `json:"problemTypes"`
				Affected []struct {
					Vendor  string `json:"vendor"`
					Product string `json:"product"`
				} `json:"affected"`
				Metrics []struct {
					CVSS31 *struct {
						BaseScore    float64 `json:"baseScore"`
						BaseSeverity string  `json:"baseSeverity"`
					} `json:"cvssV3_1"`
					CVSS30 *struct {
						BaseScore    float64 `json:"baseScore"`
						BaseSeverity string  `json:"baseSeverity"`
					} `json:"cvssV3_0"`
					CVSS40 *struct {
						BaseScore    float64 `json:"baseScore"`
						BaseSeverity string  `json:"baseSeverity"`
					} `json:"cvssV4_0"`
				} `json:"metrics"`
				References []struct {
					URL string `json:"url"`
				} `json:"references"`
			} `json:"cna"`
			ADP []struct {
				ProblemTypes []struct {
					Descriptions []struct {
						CWEID       string `json:"cweId"`
						Description string `json:"description"`
					} `json:"descriptions"`
				} `json:"problemTypes"`
			} `json:"adp"`
		} `json:"containers"`
	}
	if json.Unmarshal(rawBytes, &doc) != nil || doc.CVEMetadata.CVEID == "" {
		return CVERecord{}
	}
	rec := CVERecord{
		ID:        doc.CVEMetadata.CVEID,
		Summary:   strings.TrimSpace(doc.Containers.CNA.Title),
		Published: doc.CVEMetadata.DatePublished,
		Year:      extractYear(doc.CVEMetadata.DatePublished),
	}
	for _, d := range doc.Containers.CNA.Descriptions {
		if strings.HasPrefix(strings.ToLower(d.Lang), "en") || rec.Description == "" {
			rec.Description = strings.TrimSpace(d.Value)
		}
	}
	collectPT := func(pts []struct {
		Descriptions []struct {
			CWEID       string `json:"cweId"`
			Description string `json:"description"`
		} `json:"descriptions"`
	}) {
		for _, pt := range pts {
			for _, pd := range pt.Descriptions {
				cid := strings.ToUpper(strings.TrimSpace(pd.CWEID))
				if cid == "" {
					if m := reCWEID.FindString(pd.Description); m != "" {
						cid = m
					}
				}
				if reCWEID.MatchString(cid) {
					rec.CWEs = addUnique(rec.CWEs, cid)
					descClean := strings.TrimSpace(strings.TrimPrefix(pd.Description, cid))
					descClean = strings.TrimLeft(descClean, " :-")
					if descClean != "" {
						mu.Lock()
						if _, ok := cweNames[cid]; !ok {
							cweNames[cid] = descClean
						}
						mu.Unlock()
					}
				}
			}
		}
	}
	collectPT(doc.Containers.CNA.ProblemTypes)
	for _, adp := range doc.Containers.ADP {
		collectPT(adp.ProblemTypes)
	}
	for _, m := range doc.Containers.CNA.Metrics {
		for _, cv := range []*struct {
			BaseScore    float64 `json:"baseScore"`
			BaseSeverity string  `json:"baseSeverity"`
		}{m.CVSS40, m.CVSS31, m.CVSS30} {
			if cv != nil && cv.BaseScore > rec.CVSS {
				rec.CVSS = cv.BaseScore
				rec.Severity = cv.BaseSeverity
			}
		}
	}
	for _, a := range doc.Containers.CNA.Affected {
		if a.Product != "" {
			p := a.Product
			if a.Vendor != "" && !strings.EqualFold(a.Vendor, a.Product) {
				p = a.Vendor + " / " + a.Product
			}
			rec.Products = addUnique(rec.Products, p)
		}
	}
	for _, r := range doc.Containers.CNA.References {
		if len(rec.References) < 5 {
			rec.References = addUnique(rec.References, r.URL)
		}
	}
	return rec
}

func fetchOSV(ctx context.Context, client *http.Client, pkg, eco string, addRec func(string, CVERecord)) {
	reqBody, _ := json.Marshal(map[string]any{
		"package": map[string]string{"name": pkg, "ecosystem": eco},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.osv.dev/v1/query", bytes.NewReader(reqBody))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "artex-yol3/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return
	}
	var payload struct {
		Vulns []struct {
			ID               string   `json:"id"`
			Summary          string   `json:"summary"`
			Details          string   `json:"details"`
			Aliases          []string `json:"aliases"`
			Published        string   `json:"published"`
			DatabaseSpecific struct {
				CWEIDs   []string `json:"cwe_ids"`
				Severity string   `json:"severity"`
			} `json:"database_specific"`
			References []struct {
				URL string `json:"url"`
			} `json:"references"`
		} `json:"vulns"`
	}
	if json.Unmarshal(body, &payload) != nil {
		return
	}
	for _, v := range payload.Vulns {
		rec := CVERecord{
			ID:          v.ID,
			Aliases:     v.Aliases,
			Summary:     strings.TrimSpace(v.Summary),
			Description: strings.TrimSpace(v.Details),
			Severity:    v.DatabaseSpecific.Severity,
			Published:   v.Published,
			Year:        extractYear(v.Published),
			Products:    []string{eco + ":" + pkg},
		}
		for _, c := range v.DatabaseSpecific.CWEIDs {
			if reCWEID.MatchString(c) {
				rec.CWEs = addUnique(rec.CWEs, strings.ToUpper(c))
			}
		}
		for _, r := range v.References {
			if len(rec.References) < 5 {
				rec.References = addUnique(rec.References, r.URL)
			}
		}
		addRec("OSV.dev API", rec)
	}
}

func fetchGitHubAdvisories(ctx context.Context, client *http.Client, pkg string, addRec func(string, CVERecord), mu *sync.Mutex, cweNames map[string]string) {
	u := "https://api.github.com/advisories?affects=" + url.QueryEscape(pkg) + "&per_page=100"
	body, st, err := httpGetJSON(ctx, client, u, map[string]string{
		"Accept":               "application/vnd.github+json",
		"X-GitHub-Api-Version": "2022-11-28",
	})
	if err != nil || st != 200 {
		return
	}
	var list []struct {
		GHSAID      string `json:"ghsa_id"`
		CVEID       string `json:"cve_id"`
		Summary     string `json:"summary"`
		Description string `json:"description"`
		Severity    string `json:"severity"`
		PublishedAt string `json:"published_at"`
		HTMLURL     string `json:"html_url"`
		CVSS        struct {
			Score float64 `json:"score"`
		} `json:"cvss"`
		CWEs []struct {
			CWEID string `json:"cwe_id"`
			Name  string `json:"name"`
		} `json:"cwes"`
	}
	if json.Unmarshal(body, &list) != nil {
		return
	}
	for _, a := range list {
		id := a.CVEID
		var aliases []string
		if id == "" {
			id = a.GHSAID
		} else if a.GHSAID != "" {
			aliases = append(aliases, a.GHSAID)
		}
		rec := CVERecord{
			ID:          id,
			Aliases:     aliases,
			Summary:     strings.TrimSpace(a.Summary),
			Description: strings.TrimSpace(a.Description),
			Severity:    a.Severity,
			CVSS:        a.CVSS.Score,
			Published:   a.PublishedAt,
			Year:        extractYear(a.PublishedAt),
			Products:    []string{pkg},
		}
		if a.HTMLURL != "" {
			rec.References = []string{a.HTMLURL}
		}
		for _, c := range a.CWEs {
			cid := strings.ToUpper(strings.TrimSpace(c.CWEID))
			if reCWEID.MatchString(cid) {
				rec.CWEs = addUnique(rec.CWEs, cid)
				if c.Name != "" {
					mu.Lock()
					cweNames[cid] = c.Name
					mu.Unlock()
				}
			}
		}
		addRec("GitHub Advisory DB", rec)
	}
}

func fetchCVEOrg(ctx context.Context, client *http.Client, cveID string, addRec func(string, CVERecord), mu *sync.Mutex, cweNames map[string]string) {
	u := "https://cveawg.mitre.org/api/cve/" + url.PathEscape(cveID)
	body, st, err := httpGetJSON(ctx, client, u, nil)
	if err != nil || st != 200 {
		return
	}
	rec := parseCVE5JSON(body, mu, cweNames)
	if rec.ID != "" {
		addRec("CVE.org API (5.1)", rec)
	}
}

func fetchMITRECWE(ctx context.Context, client *http.Client, cweID, fallbackName string) CWEMeta {
	num := strings.TrimPrefix(strings.ToUpper(cweID), "CWE-")
	meta := CWEMeta{
		ID:   strings.ToUpper(cweID),
		Name: fallbackName,
	}
	u := "https://vulnerability.circl.lu/api/cwe/" + url.PathEscape(num)
	body, st, err := httpGetJSON(ctx, client, u, nil)
	if err == nil && st == 200 {
		var raw struct {
			Name        string `json:"@Name"`
			Description string `json:"Description"`
		}
		if json.Unmarshal(body, &raw) == nil {
			if raw.Name != "" {
				meta.Name = strings.TrimSpace(raw.Name)
			}
			if raw.Description != "" {
				meta.Description = strings.TrimSpace(raw.Description)
			}
		}
	}
	if meta.Name == "" {
		meta.Name = cweID
	}
	meta.Family = cweFamily(meta.ID, meta.Name)
	return meta
}

func trimText(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

func writeYol3Markdown(yol3Dir, target string, recs []*CVERecord, cweMetas map[string]CWEMeta, sourceCounts map[string]int, elapsedMs int64) (files []string, topCWE string, topShare float64, withCWE int) {
	// CWE -> CVE esleme, yil dagilimi, aile dagilimi, bilesen ipuclari
	cweToCVEs := make(map[string][]*CVERecord)
	yearCounts := make(map[string]int)
	yearCWEs := make(map[string]map[string]int)
	famCounts := make(map[string]int)
	sevCounts := map[string]int{"CRITICAL": 0, "HIGH": 0, "MEDIUM": 0, "LOW": 0, "BELIRSIZ": 0}
	hotspotRules := []struct {
		label string
		keys  []string
	}{
		{"Eklenti / Plugin / Moduller", []string{"plugin", "module", "extension", "wordpress", "addon"}},
		{"Parametre / Sorgu / Filtre", []string{"parameter", "query", "filter", "search", "idsite", "segment"}},
		{"API / HTTP Uclari / Webhook", []string{"api", "endpoint", "rest", "graphql", "webhook", "proxy"}},
		{"Yetki / Oturum / Admin Paneli", []string{"admin", "privilege", "permission", "auth", "session", "token", "login", "role"}},
		{"Dosya / Yukleme / Sablon / Dizin", []string{"file", "upload", "path", "directory", "template", "export", "import"}},
		{"Yonlendirme / URL / Baglanti", []string{"redirect", "url", "ssrf", "host", "header", "origin", "cors"}},
	}
	hotspotHits := make(map[string][]*CVERecord)

	for _, r := range recs {
		sevCounts[normalizeSeverity(r.Severity, r.CVSS)]++
		yearCounts[r.Year]++
		if yearCWEs[r.Year] == nil {
			yearCWEs[r.Year] = make(map[string]int)
		}
		if len(r.CWEs) > 0 {
			withCWE++
			seenFam := make(map[string]bool)
			for _, cid := range r.CWEs {
				cweToCVEs[cid] = append(cweToCVEs[cid], r)
				yearCWEs[r.Year][cid]++
				fam := cweMetas[cid].Family
				if fam != "" && !seenFam[fam] {
					famCounts[fam]++
					seenFam[fam] = true
				}
			}
		}
		blob := strings.ToLower(r.Summary + " " + r.Description + " " + strings.Join(r.Products, " "))
		for _, hr := range hotspotRules {
			for _, kw := range hr.keys {
				if strings.Contains(blob, kw) {
					hotspotHits[hr.label] = append(hotspotHits[hr.label], r)
					break
				}
			}
		}
	}

	type cweRank struct {
		id    string
		count int
		share float64
	}
	var rankedCWEs []cweRank
	for cid, list := range cweToCVEs {
		sh := 0.0
		if withCWE > 0 {
			sh = (float64(len(list)) / float64(withCWE)) * 100.0
		}
		rankedCWEs = append(rankedCWEs, cweRank{id: cid, count: len(list), share: sh})
	}
	sort.Slice(rankedCWEs, func(i, j int) bool {
		if rankedCWEs[i].count != rankedCWEs[j].count {
			return rankedCWEs[i].count > rankedCWEs[j].count
		}
		return rankedCWEs[i].id < rankedCWEs[j].id
	})
	if len(rankedCWEs) > 0 {
		topCWE = rankedCWEs[0].id
		topShare = rankedCWEs[0].share
	}

	nowStr := time.Now().Format("2006-01-02 15:04:05")

	// 1) ozet.md — Tembel okuma giris noktasi (0 .md eki bkz icinde, 0 ekler/)
	var oz strings.Builder
	oz.WriteString(fmt.Sprintf("# Yol-3 Ozet — %s (Modelsiz CVE + CWE + Oruntu)\n\n", target))
	oz.WriteString(fmt.Sprintf("- **Hedef:** `%s` | **Tarih:** `%s` | **Sure:** `%d ms` | **LLM Token:** `0`\n", target, nowStr, elapsedMs))
	oz.WriteString(fmt.Sprintf("- **Toplam Aciklik:** `%d` | **CWE Etiketli:** `%d` | **Tekil CWE:** `%d`\n", len(recs), withCWE, len(rankedCWEs)))
	oz.WriteString(fmt.Sprintf("- **Siddet Dagilimi:** `CRITICAL: %d` · `HIGH: %d` · `MEDIUM: %d` · `LOW: %d` · `BELIRSIZ: %d`\n",
		sevCounts["CRITICAL"], sevCounts["HIGH"], sevCounts["MEDIUM"], sevCounts["LOW"], sevCounts["BELIRSIZ"]))

	// Kaynak satiri
	var srcParts []string
	for _, k := range []string{"CIRCL / cvelistV5", "CIRCL / fkie_nvd", "OSV.dev API", "GitHub Advisory DB", "CVE.org API (5.1)"} {
		if sourceCounts[k] > 0 {
			srcParts = append(srcParts, fmt.Sprintf("%s (%d)", k, sourceCounts[k]))
		}
	}
	if len(srcParts) == 0 {
		srcParts = append(srcParts, "Kayit donmedi")
	}
	oz.WriteString(fmt.Sprintf("- **Onayli Kaynaklar:** %s — bkz(oruntu#kaynaklar)\n\n", strings.Join(srcParts, " · ")))

	// Kok hata oruntu hukmu
	oz.WriteString("## Kok Hata Oruntusu (Hizli Bakis)\n\n")
	if len(rankedCWEs) == 0 {
		oz.WriteString("- Bu hedef icin onayli kaynaklarda CWE kaydi bulunamadi. Detay: bkz(oruntu#kaynaklar)\n\n")
	} else {
		verdict := "Dagilimli kok hata profili (tek bir CWE hakim degil; coklu sinif taranmali)"
		if topShare >= 40.0 {
			verdict = fmt.Sprintf("Tekrarlayan baskin kok hata (%s tek basina %%%.1f pay aliyor)", topCWE, topShare)
		} else if topShare >= 25.0 {
			verdict = fmt.Sprintf("Belirgin odakli kok hata (%s %%%.1f lider, yaninda ikincil aileler var)", topCWE, topShare)
		}
		oz.WriteString(fmt.Sprintf("- **Oruntu Teshisi:** %s — tam analiz: bkz(oruntu#dagilim) · yil egilimi: bkz(oruntu#egilim) · bilesen yogunlugu: bkz(oruntu#bilesenler)\n\n", verdict))
		oz.WriteString("| Sira | CWE | Kok Hata Adi | Adet | Pay | Baglanti |\n")
		oz.WriteString("|---:|---|---|---:|---:|---|\n")
		limit := len(rankedCWEs)
		if limit > 8 {
			limit = 8
		}
		for i := 0; i < limit; i++ {
			cr := rankedCWEs[i]
			m := cweMetas[cr.id]
			oz.WriteString(fmt.Sprintf("| %d | `%s` | %s | %d | %.1f%% | bkz(cweler#%s) |\n",
				i+1, cr.id, trimText(m.Name, 58), cr.count, cr.share, strings.ToLower(cr.id)))
		}
		oz.WriteString("\n")
	}

	// En kritik / en guncel CVE'ler
	oz.WriteString("## One Cikan CVE Kayitlari (En Guncel / En Yuksek CVSS)\n\n")
	if len(recs) == 0 {
		oz.WriteString("- Onayli kaynaklarda bu hedef icin CVE kaydi donmedi.\n")
	} else {
		oz.WriteString("| CVE | Yil | Siddet / CVSS | CWE | Kisa Ozet | Detay |\n")
		oz.WriteString("|---|---|---|---|---|---|\n")
		limit := len(recs)
		if limit > 12 {
			limit = 12
		}
		for i := 0; i < limit; i++ {
			r := recs[i]
			var cweLinks []string
			for _, c := range r.CWEs {
				cweLinks = append(cweLinks, fmt.Sprintf("bkz(cweler#%s)", strings.ToLower(c)))
			}
			cweCell := "-"
			if len(cweLinks) > 0 {
				cweCell = strings.Join(cweLinks, " ")
			}
			cvssStr := r.Severity
			if r.CVSS > 0 {
				cvssStr = fmt.Sprintf("%s (%.1f)", r.Severity, r.CVSS)
			}
			txt := r.Summary
			if txt == "" {
				txt = r.Description
			}
			oz.WriteString(fmt.Sprintf("| `%s` | %s | %s | %s | %s | bkz(cveler#%s) |\n",
				r.ID, r.Year, cvssStr, cweCell, trimText(txt, 74), strings.ToLower(r.ID)))
		}
	}
	oz.WriteString("\n## Bagli Dosyalar\n\n")
	oz.WriteString("- Kok hata oruntu analizi: bkz(oruntu)\n")
	oz.WriteString("- Tum CWE siniflari: bkz(cweler)\n")
	oz.WriteString("- Tum CVE kayitlari: bkz(cveler)\n")

	// 2) oruntu.md — Dagilim, Yil Egilimi, Bilesen Yogunlugu, Kaynak Seffafligi
	var or strings.Builder
	or.WriteString(fmt.Sprintf("# %s — Kok Hata Oruntu Analizi (Modelsiz)\n\n", target))
	or.WriteString("Ana ozete donus: bkz(ozet)\n\n")

	or.WriteString("<h3 id=\"dagilim\">CWE ve Kok Hata Ailesi Dagilimi</h3>\n\n")
	if len(rankedCWEs) == 0 {
		or.WriteString("- CWE kaydi bulunamadi.\n\n")
	} else {
		or.WriteString("#### Aile Bazli Kumeleme\n\n")
		type famItem struct {
			name  string
			count int
		}
		var fams []famItem
		for k, v := range famCounts {
			fams = append(fams, famItem{name: k, count: v})
		}
		sort.Slice(fams, func(i, j int) bool {
			if fams[i].count != fams[j].count {
				return fams[i].count > fams[j].count
			}
			return fams[i].name < fams[j].name
		})
		for _, f := range fams {
			or.WriteString(fmt.Sprintf("- **%s:** `%d` aciklik\n", f.name, f.count))
		}
		or.WriteString("\n#### Tekil CWE Siralamasi\n\n")
		for _, cr := range rankedCWEs {
			m := cweMetas[cr.id]
			var sampleCVEs []string
			for idx, r := range cweToCVEs[cr.id] {
				if idx >= 4 {
					break
				}
				sampleCVEs = append(sampleCVEs, fmt.Sprintf("bkz(cveler#%s)", strings.ToLower(r.ID)))
			}
			or.WriteString(fmt.Sprintf("- **%s** (`%d` adet · `%.1f%%`) — %s · %s · Ornekler: %s\n",
				cr.id, cr.count, cr.share, trimText(m.Name, 70), fmt.Sprintf("bkz(cweler#%s)", strings.ToLower(cr.id)), strings.Join(sampleCVEs, " ")))
		}
		or.WriteString("\n")
	}

	or.WriteString("<h3 id=\"egilim\">Yillara Gore Tekrar Egilimi</h3>\n\n")
	var years []string
	for y := range yearCounts {
		years = append(years, y)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(years)))
	if len(years) == 0 {
		or.WriteString("- Yil verisi yok.\n\n")
	} else {
		or.WriteString("| Yil | CVE Adedi | O Yilin Baskin CWE'leri |\n")
		or.WriteString("|---|---:|---|\n")
		for _, y := range years {
			type yc struct {
				id string
				n  int
			}
			var ylist []yc
			for cid, n := range yearCWEs[y] {
				ylist = append(ylist, yc{id: cid, n: n})
			}
			sort.Slice(ylist, func(i, j int) bool {
				if ylist[i].n != ylist[j].n {
					return ylist[i].n > ylist[j].n
				}
				return ylist[i].id < ylist[j].id
			})
			var tags []string
			for idx, item := range ylist {
				if idx >= 4 {
					break
				}
				tags = append(tags, fmt.Sprintf("bkz(cweler#%s) (%d)", strings.ToLower(item.id), item.n))
			}
			tagStr := "-"
			if len(tags) > 0 {
				tagStr = strings.Join(tags, " · ")
			}
			or.WriteString(fmt.Sprintf("| `%s` | %d | %s |\n", y, yearCounts[y], tagStr))
		}
		or.WriteString("\n")
	}

	or.WriteString("<h3 id=\"bilesenler\">Tekrarlayan Bilesen ve Yuzey Yogunlugu</h3>\n\n")
	hasHot := false
	for _, hr := range hotspotRules {
		list := hotspotHits[hr.label]
		if len(list) == 0 {
			continue
		}
		hasHot = true
		var refs []string
		for idx, r := range list {
			if idx >= 5 {
				break
			}
			refs = append(refs, fmt.Sprintf("bkz(cveler#%s)", strings.ToLower(r.ID)))
		}
		or.WriteString(fmt.Sprintf("- **%s:** `%d` aciklik — %s\n", hr.label, len(list), strings.Join(refs, " ")))
	}
	if !hasHot {
		or.WriteString("- Yeterli metin aciklamasi bulunamadi.\n")
	}
	or.WriteString("\n")

	or.WriteString("<h3 id=\"kaynaklar\">Kullanilan Onayli Kaynaklar (NVD 2.0 API YOK)</h3>\n\n")
	or.WriteString("| Kaynak | Ham Kayit | Durum |\n")
	or.WriteString("|---|---:|---|\n")
	for _, k := range []string{"CIRCL / cvelistV5", "CIRCL / fkie_nvd", "OSV.dev API", "GitHub Advisory DB", "CVE.org API (5.1)"} {
		st := "Veri alindi"
		if sourceCounts[k] == 0 {
			st = "Eslesme yok"
		}
		or.WriteString(fmt.Sprintf("| %s | %d | %s |\n", k, sourceCounts[k], st))
	}
	or.WriteString("\n")

	// 3) cweler.md — Her CWE icin ayri capa blogu
	var cw strings.Builder
	cw.WriteString(fmt.Sprintf("# %s — CWE Kok Hata Katalogu\n\n", target))
	cw.WriteString("Ana ozet: bkz(ozet) · Oruntu dagilimi: bkz(oruntu#dagilim)\n\n")
	for _, cr := range rankedCWEs {
		m := cweMetas[cr.id]
		slug := strings.ToLower(cr.id)
		cw.WriteString(fmt.Sprintf("<h3 id=\"%s\">%s — %s</h3>\n\n", slug, cr.id, m.Name))
		cw.WriteString(fmt.Sprintf("- **Adet / Pay:** `%d` aciklik (`%.1f%%`) | **Kok Hata Ailesi:** %s\n", cr.count, cr.share, m.Family))
		if m.Description != "" {
			cw.WriteString(fmt.Sprintf("- **MITRE CWE Tanimi:** %s\n", trimText(m.Description, 320)))
		}
		cw.WriteString("- **Bagli CVE'ler:**\n")
		for _, r := range cweToCVEs[cr.id] {
			txt := r.Summary
			if txt == "" {
				txt = r.Description
			}
			cw.WriteString(fmt.Sprintf("  - bkz(cveler#%s) (`%s` · %s) — %s\n",
				strings.ToLower(r.ID), r.Year, r.Severity, trimText(txt, 110)))
		}
		cw.WriteString("\n")
	}

	// 4) cveler.md — Her CVE icin ayri capa blogu
	var cv strings.Builder
	cv.WriteString(fmt.Sprintf("# %s — CVE ve Guvenlik Bulteni Kayitlari\n\n", target))
	cv.WriteString("Ana ozet: bkz(ozet) · Oruntu: bkz(oruntu#dagilim) · CWE Katalogu: bkz(cweler)\n\n")
	for _, r := range recs {
		slug := strings.ToLower(r.ID)
		cv.WriteString(fmt.Sprintf("<h3 id=\"%s\">%s</h3>\n\n", slug, r.ID))
		cvssStr := r.Severity
		if r.CVSS > 0 {
			cvssStr = fmt.Sprintf("%s (CVSS %.1f)", r.Severity, r.CVSS)
		}
		cv.WriteString(fmt.Sprintf("- **Siddet:** `%s` | **Yayin:** `%s` | **Kaynaklar:** `%s`\n",
			cvssStr, r.Published, strings.Join(r.Sources, ", ")))
		if len(r.Aliases) > 0 {
			cv.WriteString(fmt.Sprintf("- **Diger Kimlikler:** `%s`\n", strings.Join(r.Aliases, ", ")))
		}
		if len(r.CWEs) > 0 {
			var cl []string
			for _, c := range r.CWEs {
				cl = append(cl, fmt.Sprintf("bkz(cweler#%s)", strings.ToLower(c)))
			}
			cv.WriteString(fmt.Sprintf("- **Kok Hata (CWE):** %s\n", strings.Join(cl, " · ")))
		} else {
			cv.WriteString("- **Kok Hata (CWE):** Etiketlenmemis\n")
		}
		if len(r.Products) > 0 {
			cv.WriteString(fmt.Sprintf("- **Etkilenen Urun/Paket:** `%s`\n", strings.Join(r.Products, "`, `")))
		}
		if r.Summary != "" {
			cv.WriteString(fmt.Sprintf("- **Baslik:** %s\n", r.Summary))
		}
		if r.Description != "" && r.Description != r.Summary {
			cv.WriteString(fmt.Sprintf("- **Aciklama:** %s\n", trimText(r.Description, 460)))
		}
		if len(r.References) > 0 {
			cv.WriteString("- **Referanslar:**\n")
			for _, ref := range r.References {
				cv.WriteString(fmt.Sprintf("  - %s\n", ref))
			}
		}
		cv.WriteString("\n")
	}

	writeList := []struct {
		name string
		body string
	}{
		{"ozet.md", oz.String()},
		{"oruntu.md", or.String()},
		{"cweler.md", cw.String()},
		{"cveler.md", cv.String()},
	}
	for _, item := range writeList {
		p := filepath.Join(yol3Dir, item.name)
		if err := os.WriteFile(p, []byte(item.body), 0o644); err == nil {
			files = append(files, item.name)
		}
	}
	return files, topCWE, topShare, withCWE
}
