package yol

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var (
	reOzetHeader  = regexp.MustCompile(`(?m)^#\s+(.+)$`)
	reTargetMeta  = regexp.MustCompile(`\*\*Hedef:\*\*\s*` + "`([^`]+)`")
	reSevStrip    = regexp.MustCompile("`CRITICAL:\\s*(\\d+)`\\s*·\\s*`HIGH:\\s*(\\d+)`\\s*·\\s*`MEDIUM:\\s*(\\d+)`\\s*·\\s*`LOW:\\s*(\\d+)`\\s*·\\s*`BELIRSIZ:\\s*(\\d+)`")
	reCWETableRow = regexp.MustCompile(`(?m)^\|\s*\d+\s*\|\s*` + "`(CWE-\\d+)`" + `\s*\|\s*([^|]+)\|\s*(\d+)\s*\|\s*([0-9.]+)%\s*\|\s*bkz\(([^)]+)\)`)
	reYearRow     = regexp.MustCompile(`(?m)^\|\s*` + "`(\\d{4})`" + `\s*\|\s*(\d+)\s*\|`)
	reSourceRow   = regexp.MustCompile(`(?m)^\|\s*([^|]+?)\s*\|\s*(\d+)\s*\|\s*Veri alindi\s*\|`)
)

// MetricBar gorsel panelde tiklanabilir cubuk grafik ogesidir.
type MetricBar struct {
	Label  string  `json:"label"`
	Sub    string  `json:"sub,omitempty"`
	Count  int     `json:"count"`
	Share  float64 `json:"share,omitempty"`
	BkzRef string  `json:"bkz_ref,omitempty"`
}

// YolAnalytics duz metin .md dosyalarindan (0 DB / 0 sidecar JSON) canli cikarilan gorsel ozettir.
type YolAnalytics struct {
	Title      string         `json:"title"`
	Target     string         `json:"target"`
	TotalDocs  int            `json:"total_docs"`
	TotalLines int            `json:"total_lines"`
	Severities map[string]int `json:"severities,omitempty"`
	CWEBars    []MetricBar    `json:"cwe_bars,omitempty"`
	YearBars   []MetricBar    `json:"year_bars,omitempty"`
	Sources    []MetricBar    `json:"sources,omitempty"`
}

// ExtractAnalytics yalniz YolIndex icindeki duz metin .md dosyalarini okuyarak panel grafiklerini uretir.
func ExtractAnalytics(idx *YolIndex) YolAnalytics {
	a := YolAnalytics{
		TotalDocs: len(idx.FileOrder),
	}
	for _, st := range idx.FileOrder {
		a.TotalLines += idx.Files[st].Lines
	}
	if oz, ok := idx.Files["ozet"]; ok {
		if m := reOzetHeader.FindStringSubmatch(oz.Content); m != nil {
			a.Title = strings.TrimSpace(m[1])
		}
		if m := reTargetMeta.FindStringSubmatch(oz.Content); m != nil {
			a.Target = strings.TrimSpace(m[1])
		}
		if m := reSevStrip.FindStringSubmatch(oz.Content); m != nil {
			a.Severities = map[string]int{
				"CRITICAL": mustInt(m[1]),
				"HIGH":     mustInt(m[2]),
				"MEDIUM":   mustInt(m[3]),
				"LOW":      mustInt(m[4]),
				"BELIRSIZ": mustInt(m[5]),
			}
		}
		for _, m := range reCWETableRow.FindAllStringSubmatch(oz.Content, -1) {
			sh, _ := strconv.ParseFloat(m[4], 64)
			a.CWEBars = append(a.CWEBars, MetricBar{
				Label:  m[1],
				Sub:    strings.TrimSpace(m[2]),
				Count:  mustInt(m[3]),
				Share:  sh,
				BkzRef: strings.TrimSpace(m[5]),
			})
		}
	}
	if or, ok := idx.Files["oruntu"]; ok {
		for _, m := range reYearRow.FindAllStringSubmatch(or.Content, -1) {
			a.YearBars = append(a.YearBars, MetricBar{
				Label: m[1],
				Count: mustInt(m[2]),
			})
		}
		sort.Slice(a.YearBars, func(i, j int) bool { return a.YearBars[i].Label < a.YearBars[j].Label })
		for _, m := range reSourceRow.FindAllStringSubmatch(or.Content, -1) {
			a.Sources = append(a.Sources, MetricBar{
				Label:  strings.TrimSpace(m[1]),
				Count:  mustInt(m[2]),
				BkzRef: "oruntu#kaynaklar",
			})
		}
	}
	return a
}

func mustInt(s string) int {
	v, _ := strconv.Atoi(strings.TrimSpace(s))
	return v
}
