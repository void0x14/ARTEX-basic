package yol

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// bkz(x) veya bkz(x#id) yakalayici (gecersiz kullanimlari da raporlamak icin genis yakalar, sonra kural denetler).
var reBkz = regexp.MustCompile(`bkz\(([^)\r\n]+)\)`)
var reHTMLHeadingID = regexp.MustCompile(`(?i)<h([1-6])\s+[^>]*id=["']([^"']+)["'][^>]*>(.*?)</h[1-6]>`)
var reHTMLAnchorID = regexp.MustCompile(`(?i)<a\s+[^>]*id=["']([^"']+)["'][^>]*>`)
var reMDHeading = regexp.MustCompile(`^(#{1,6})\s+(.+?)\s*$`)
var reBraceID = regexp.MustCompile(`\s*\{#([A-Za-z0-9._:-]+)\}\s*$`)
var reHTMLTag = regexp.MustCompile(`<[^>]+>`)

// BkzRef tek bir bkz(...) atifini temsil eder.
type BkzRef struct {
	Raw         string `json:"raw"`
	Target      string `json:"target"`      // dosya koku (.md olmadan, kucuk harf)
	Anchor      string `json:"anchor"`      // bos veya alt capa id (kucuk harf)
	SourceFile  string `json:"source_file"` // atfi yapan dosya koku
	SourceBlock string `json:"source_block"`
	Line        int    `json:"line"`
	Status      string `json:"status"` // "ok", "broken", "invalid"
	Error       string `json:"error,omitempty"`
}

// Section dosya icindeki tek bir capa/baslik blogudur (tembel okuma birimi).
type Section struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Level     int      `json:"level"`
	StartLine int      `json:"start_line"`
	EndLine   int      `json:"end_line"`
	Body      string   `json:"body"`
	Refs      []BkzRef `json:"refs"`
}

// DocFile bir Yol altindaki tek bir .md dosyasini temsil eder.
type DocFile struct {
	Stem     string             `json:"stem"`
	RelPath  string             `json:"rel_path"`
	AbsPath  string             `json:"abs_path"`
	Size     int64              `json:"size"`
	Lines    int                `json:"lines"`
	Content  string             `json:"content,omitempty"`
	Sections []Section          `json:"sections"`
	SecMap   map[string]Section `json:"-"`
	Refs     []BkzRef           `json:"refs"`
}

// Collision ayni Yol icinde tekil dosya adi cakismasini temsil eder.
type Collision struct {
	Stem  string   `json:"stem"`
	Paths []string `json:"paths"`
}

// Backlink bir dosya veya capaya gelen ters baglantidir (N:M).
type Backlink struct {
	FromFile  string `json:"from_file"`
	FromBlock string `json:"from_block"`
	FromTitle string `json:"from_title"`
	Line      int    `json:"line"`
	RawRef    string `json:"raw_ref"`
	Snippet   string `json:"snippet"`
}

// GraphEdge duz metin bkz() baglantilarindan cikan yonsuz/yonlu iliski kenaridir.
type GraphEdge struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Count int    `json:"count"`
}

// YolIndex bir Yol klasorunun (Graph DB olmadan) canli bellek ici indeksidir.
type YolIndex struct {
	Name        string                `json:"name"`
	Dir         string                `json:"dir"`
	Files       map[string]*DocFile   `json:"-"`
	FileOrder   []string              `json:"file_order"`
	Collisions  []Collision           `json:"collisions"`
	AllRefs     []BkzRef              `json:"all_refs"`
	OKRefs      int                   `json:"ok_refs"`
	BrokenRefs  int                   `json:"broken_refs"`
	InvalidRefs int                   `json:"invalid_refs"`
	Backlinks   map[string][]Backlink `json:"backlinks"`
	Edges       []GraphEdge           `json:"edges"`
}

// ParseBkzTarget yalniz bkz(x) veya bkz(x#id) kurallarini dogrular.
// Dizin yolu (/) ve .md uzantisi KESIN YASAKTIR.
func ParseBkzTarget(rawInner string) (stem string, anchor string, err error) {
	s := strings.TrimSpace(rawInner)
	if s == "" {
		return "", "", errors.New("bos bkz() hedefi")
	}
	if strings.ContainsAny(s, "/\\") {
		return "", "", fmt.Errorf("dizin yolu yasak: %s", s)
	}
	filePart := s
	if i := strings.IndexByte(s, '#'); i >= 0 {
		filePart = strings.TrimSpace(s[:i])
		anchor = strings.ToLower(strings.TrimSpace(s[i+1:]))
		if anchor == "" {
			return "", "", fmt.Errorf("bos capa id: %s", s)
		}
	}
	if filePart == "" {
		return "", "", fmt.Errorf("dosya adi eksik: %s", s)
	}
	lowerFile := strings.ToLower(filePart)
	if strings.HasSuffix(lowerFile, ".md") || strings.HasSuffix(lowerFile, ".markdown") {
		return "", "", fmt.Errorf(".md eki yasak; yalniz bkz(x) veya bkz(x#id): %s", s)
	}
	if strings.ContainsAny(lowerFile, " \t") {
		return "", "", fmt.Errorf("hedef adinda bosluk yasak: %s", s)
	}
	return lowerFile, anchor, nil
}

// Slugify baslik metninden deterministik ASCII/Turkce-uyumlu capa id uretir.
func Slugify(s string) string {
	s = reHTMLTag.ReplaceAllString(s, "")
	s = strings.TrimSpace(strings.ToLower(s))
	repl := strings.NewReplacer(
		"ç", "c", "ğ", "g", "ı", "i", "ö", "o", "ş", "s", "ü", "u",
		"Ç", "c", "Ğ", "g", "İ", "i", "Ö", "o", "Ş", "s", "Ü", "u",
	)
	s = repl.Replace(s)
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// IndexYol bir Yol-N klasorunu tarar, tekil dosya adi cakismalarini yakalar ve N:M bkz() agini kurar.
func IndexYol(name, yolDir string) (*YolIndex, error) {
	idx := &YolIndex{
		Name:      name,
		Dir:       yolDir,
		Files:     make(map[string]*DocFile),
		Backlinks: make(map[string][]Backlink),
	}

	if _, err := os.Stat(yolDir); os.IsNotExist(err) {
		return idx, nil
	}

	seenPaths := make(map[string][]string)

	err := filepath.WalkDir(yolDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && path != yolDir {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return nil
		}
		rel, _ := filepath.Rel(yolDir, path)
		rel = filepath.ToSlash(rel)
		base := d.Name()
		stem := strings.ToLower(strings.TrimSuffix(base, filepath.Ext(base)))
		seenPaths[stem] = append(seenPaths[stem], rel)
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Tekil dosya adi cakismasi denetimi (sessiz tahmin yasak -> acik hata listesi)
	stems := make([]string, 0, len(seenPaths))
	for st, paths := range seenPaths {
		sort.Strings(paths)
		if len(paths) > 1 {
			idx.Collisions = append(idx.Collisions, Collision{Stem: st, Paths: paths})
		}
		stems = append(stems, st)
	}
	sort.Slice(stems, func(i, j int) bool {
		if stems[i] == "ozet" {
			return true
		}
		if stems[j] == "ozet" {
			return false
		}
		return stems[i] < stems[j]
	})

	for _, st := range stems {
		rel := seenPaths[st][0]
		abs := filepath.Join(yolDir, filepath.FromSlash(rel))
		rawBytes, rerr := os.ReadFile(abs)
		if rerr != nil {
			return nil, rerr
		}
		info, _ := os.Stat(abs)
		content := string(rawBytes)
		df := parseDocFile(st, rel, abs, info.Size(), content)
		idx.Files[st] = df
		idx.FileOrder = append(idx.FileOrder, st)
	}

	// Tum bkz() atiflarini dogrula ve N:M ters baglanti + kenar grafigini kur
	edgeCount := make(map[string]int)
	for _, st := range idx.FileOrder {
		df := idx.Files[st]
		lines := strings.Split(df.Content, "\n")
		for i := range df.Refs {
			ref := &df.Refs[i]
			targetStem, anchor, perr := ParseBkzTarget(ref.Raw)
			if perr != nil {
				ref.Status = "invalid"
				ref.Error = perr.Error()
				idx.InvalidRefs++
				idx.AllRefs = append(idx.AllRefs, *ref)
				continue
			}
			ref.Target = targetStem
			ref.Anchor = anchor

			// Cakisan hedefe atif varsa hata say
			collided := false
			for _, c := range idx.Collisions {
				if c.Stem == targetStem {
					collided = true
					break
				}
			}
			if collided {
				ref.Status = "invalid"
				ref.Error = fmt.Sprintf("tekil-ad cakismasi: %s", targetStem)
				idx.InvalidRefs++
				idx.AllRefs = append(idx.AllRefs, *ref)
				continue
			}

			tDoc, ok := idx.Files[targetStem]
			if !ok {
				ref.Status = "broken"
				ref.Error = fmt.Sprintf("dosya yok: %s.md", targetStem)
				idx.BrokenRefs++
				idx.AllRefs = append(idx.AllRefs, *ref)
				continue
			}
			if anchor != "" {
				if _, okSec := tDoc.SecMap[anchor]; !okSec {
					ref.Status = "broken"
					ref.Error = fmt.Sprintf("capa yok: %s#%s", targetStem, anchor)
					idx.BrokenRefs++
					idx.AllRefs = append(idx.AllRefs, *ref)
					continue
				}
			}

			ref.Status = "ok"
			idx.OKRefs++
			idx.AllRefs = append(idx.AllRefs, *ref)

			// Kenar grafigi
			ek := st + "->" + targetStem
			edgeCount[ek]++

			// N:M ters baglanti
			snip := ""
			if ref.Line >= 1 && ref.Line <= len(lines) {
				snip = strings.TrimSpace(lines[ref.Line-1])
				if len(snip) > 180 {
					snip = snip[:180] + "..."
				}
			}
			fromTitle := df.Stem
			if sec, ok := df.SecMap[ref.SourceBlock]; ok && sec.Title != "" {
				fromTitle = sec.Title
			}
			bl := Backlink{
				FromFile:  st,
				FromBlock: ref.SourceBlock,
				FromTitle: fromTitle,
				Line:      ref.Line,
				RawRef:    "bkz(" + ref.Raw + ")",
				Snippet:   snip,
			}
			if anchor != "" {
				key := targetStem + "#" + anchor
				idx.Backlinks[key] = append(idx.Backlinks[key], bl)
			}
			idx.Backlinks[targetStem] = append(idx.Backlinks[targetStem], bl)
		}
		// Section icindeki ref kopyalarini guncel durumlarla senkronla
		for si := range df.Sections {
			sec := &df.Sections[si]
			sec.Refs = nil
			for _, r := range df.Refs {
				if r.Line >= sec.StartLine && r.Line <= sec.EndLine {
					sec.Refs = append(sec.Refs, r)
				}
			}
			df.SecMap[sec.ID] = *sec
		}
	}

	for ek, cnt := range edgeCount {
		parts := strings.SplitN(ek, "->", 2)
		idx.Edges = append(idx.Edges, GraphEdge{From: parts[0], To: parts[1], Count: cnt})
	}
	sort.Slice(idx.Edges, func(i, j int) bool {
		if idx.Edges[i].Count != idx.Edges[j].Count {
			return idx.Edges[i].Count > idx.Edges[j].Count
		}
		return idx.Edges[i].From+idx.Edges[i].To < idx.Edges[j].From+idx.Edges[j].To
	})

	return idx, nil
}

func parseDocFile(stem, rel, abs string, size int64, content string) *DocFile {
	lines := strings.Split(content, "\n")
	df := &DocFile{
		Stem:    stem,
		RelPath: rel,
		AbsPath: abs,
		Size:    size,
		Lines:   len(lines),
		Content: content,
		SecMap:  make(map[string]Section),
	}

	type headingHit struct {
		line  int
		level int
		id    string
		title string
	}
	var hits []headingHit
	inCode := false
	for i, ln := range lines {
		trim := strings.TrimSpace(ln)
		if strings.HasPrefix(trim, "```") {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		if m := reHTMLHeadingID.FindStringSubmatch(trim); m != nil {
			lvl := int(m[1][0] - '0')
			id := strings.ToLower(strings.TrimSpace(m[2]))
			title := strings.TrimSpace(reHTMLTag.ReplaceAllString(m[3], ""))
			hits = append(hits, headingHit{line: i + 1, level: lvl, id: id, title: title})
			continue
		}
		if m := reHTMLAnchorID.FindStringSubmatch(trim); m != nil {
			id := strings.ToLower(strings.TrimSpace(m[1]))
			hits = append(hits, headingHit{line: i + 1, level: 3, id: id, title: id})
			continue
		}
		if m := reMDHeading.FindStringSubmatch(trim); m != nil {
			lvl := len(m[1])
			rawTitle := m[2]
			id := ""
			if bm := reBraceID.FindStringSubmatch(rawTitle); bm != nil {
				id = strings.ToLower(strings.TrimSpace(bm[1]))
				rawTitle = strings.TrimSpace(reBraceID.ReplaceAllString(rawTitle, ""))
			} else {
				id = Slugify(rawTitle)
			}
			if id != "" {
				hits = append(hits, headingHit{line: i + 1, level: lvl, id: id, title: rawTitle})
			}
		}
	}

	// Bolum araliklari (ayni veya daha ust seviye basliga kadar)
	for hi, h := range hits {
		end := len(lines)
		for next := hi + 1; next < len(hits); next++ {
			if hits[next].level <= h.level {
				end = hits[next].line - 1
				break
			}
		}
		body := strings.TrimSpace(strings.Join(lines[h.line-1:end], "\n"))
		sec := Section{
			ID:        h.id,
			Title:     h.title,
			Level:     h.level,
			StartLine: h.line,
			EndLine:   end,
			Body:      body,
		}
		df.Sections = append(df.Sections, sec)
		if _, exists := df.SecMap[h.id]; !exists {
			df.SecMap[h.id] = sec
		}
	}

	// Satir bazli bkz(...) tarama
	inCode = false
	for i, ln := range lines {
		trim := strings.TrimSpace(ln)
		if strings.HasPrefix(trim, "```") {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		matches := reBkz.FindAllStringSubmatch(ln, -1)
		if len(matches) == 0 {
			continue
		}
		curBlock := ""
		for _, sec := range df.Sections {
			if i+1 >= sec.StartLine && i+1 <= sec.EndLine {
				curBlock = sec.ID
			}
		}
		for _, m := range matches {
			df.Refs = append(df.Refs, BkzRef{
				Raw:         m[1],
				SourceFile:  stem,
				SourceBlock: curBlock,
				Line:        i + 1,
			})
		}
	}

	return df
}

// ResolveResult tek bir bkz(x) veya bkz(x#id) tiklamasinin tembel donusudur.
type ResolveResult struct {
	Ref       string     `json:"ref"`
	Stem      string     `json:"stem"`
	RelPath   string     `json:"rel_path"`
	Anchor    string     `json:"anchor"`
	Title     string     `json:"title"`
	StartLine int        `json:"start_line"`
	EndLine   int        `json:"end_line"`
	Body      string     `json:"body"`
	Refs      []BkzRef   `json:"refs"`
	Backlinks []Backlink `json:"backlinks"`
}

// Resolve tembel okuma icin yalniz hedef dosyayi veya hedef capa blogunu dondurur.
func (idx *YolIndex) Resolve(rawRef string) (*ResolveResult, error) {
	cleaned := strings.TrimSpace(rawRef)
	if strings.HasPrefix(cleaned, "bkz(") && strings.HasSuffix(cleaned, ")") {
		cleaned = cleaned[4 : len(cleaned)-1]
	}
	stem, anchor, err := ParseBkzTarget(cleaned)
	if err != nil {
		return nil, err
	}
	for _, c := range idx.Collisions {
		if c.Stem == stem {
			return nil, fmt.Errorf("tekil-ad cakismasi (%s): %s", stem, strings.Join(c.Paths, " <-> "))
		}
	}
	df, ok := idx.Files[stem]
	if !ok {
		return nil, fmt.Errorf("dosya bulunamadi: %s.md", stem)
	}
	if anchor == "" {
		return &ResolveResult{
			Ref:       "bkz(" + stem + ")",
			Stem:      stem,
			RelPath:   df.RelPath,
			Anchor:    "",
			Title:     df.RelPath,
			StartLine: 1,
			EndLine:   df.Lines,
			Body:      df.Content,
			Refs:      df.Refs,
			Backlinks: idx.Backlinks[stem],
		}, nil
	}
	sec, ok := df.SecMap[anchor]
	if !ok {
		return nil, fmt.Errorf("capa bulunamadi: %s#%s", stem, anchor)
	}
	key := stem + "#" + anchor
	return &ResolveResult{
		Ref:       "bkz(" + key + ")",
		Stem:      stem,
		RelPath:   df.RelPath,
		Anchor:    anchor,
		Title:     sec.Title,
		StartLine: sec.StartLine,
		EndLine:   sec.EndLine,
		Body:      sec.Body,
		Refs:      sec.Refs,
		Backlinks: idx.Backlinks[key],
	}, nil
}

// ExportReferansMD referans.md biciminde GitHub-uyumlu tek dosya Markdown uretir
// (<details><summary> + #user-content-* tiklanabilir capalar).
func (idx *YolIndex) ExportReferansMD() (string, error) {
	if len(idx.Collisions) > 0 {
		return "", fmt.Errorf("tekil-ad cakismasi nedeniyle paketlenemez: %s", idx.Collisions[0].Stem)
	}
	if len(idx.FileOrder) == 0 {
		return "", errors.New("bu yol bos")
	}

	rewrite := func(src string) string {
		return reBkz.ReplaceAllStringFunc(src, func(full string) string {
			inner := full[4 : len(full)-1]
			stem, anchor, err := ParseBkzTarget(inner)
			if err != nil {
				return full
			}
			if anchor == "" {
				return fmt.Sprintf("[bkz(%s)](#user-content-%s)", stem, Slugify(stem))
			}
			return fmt.Sprintf("[bkz(%s#%s)](#user-content-%s--%s)", stem, anchor, Slugify(stem), Slugify(anchor))
		})
	}

	var b strings.Builder
	if ozet, ok := idx.Files["ozet"]; ok {
		b.WriteString(rewrite(ozet.Content))
		b.WriteString("\n\n---\n\n")
	}

	hasExtra := false
	for _, st := range idx.FileOrder {
		if st == "ozet" {
			continue
		}
		if !hasExtra {
			b.WriteString("## Bagli Kayitlar\n\n")
			hasExtra = true
		}
		df := idx.Files[st]
		fileSlug := Slugify(st)
		b.WriteString("<details>\n")
		b.WriteString(fmt.Sprintf("<summary><strong>%s.md</strong> (%d satir)</summary>\n", st, df.Lines))
		b.WriteString(fmt.Sprintf("<h3 id=\"%s\">%s.md</h3>\n\n", fileSlug, st))

		// Dosya icindeki id="..." capalarini tek-dosya cakismasiz bicime (stem--id) cevir
		body := reHTMLHeadingID.ReplaceAllStringFunc(df.Content, func(tag string) string {
			m := reHTMLHeadingID.FindStringSubmatch(tag)
			if m == nil {
				return tag
			}
			origID := Slugify(m[2])
			return fmt.Sprintf("<h%s id=\"%s--%s\">%s</h%s>", m[1], fileSlug, origID, m[3], m[1])
		})
		body = reMDHeading.ReplaceAllStringFunc(body, func(line string) string {
			m := reMDHeading.FindStringSubmatch(line)
			if m == nil {
				return line
			}
			if bm := reBraceID.FindStringSubmatch(m[2]); bm != nil {
				id := Slugify(bm[1])
				title := strings.TrimSpace(reBraceID.ReplaceAllString(m[2], ""))
				return fmt.Sprintf("<h%d id=\"%s--%s\">%s</h%d>", len(m[1]), fileSlug, id, title, len(m[1]))
			}
			return line
		})

		b.WriteString(rewrite(body))
		b.WriteString("\n\n</details>\n\n")
	}

	return b.String(), nil
}
