package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Autumn-27/artex/config"
	"github.com/Autumn-27/artex/internal/yol"
	"github.com/Autumn-27/artex/server/perm"
)

type yolSlotMeta struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Mode        string `json:"mode"`
	Runnable    bool   `json:"runnable"`
}

var yolSlots = []yolSlotMeta{
	{
		Name:        "Yol-1",
		Title:       "Yol-1 · Modelsiz Yüzey",
		Description: "Modellerden bağımsız salt-okunur sayfa, JS, form, başlık ve uç nokta envanteri (Yol-2'den %100 yalıtık).",
		Mode:        "modelsiz",
		Runnable:    true,
	},
	{
		Name:        "Yol-2",
		Title:       "Yol-2 · Modelli Keşif",
		Description: "Modelli keşif ve ham aday izleri (Yol-1'den %100 bağımsız, birleştirme yok).",
		Mode:        "modelli",
		Runnable:    false,
	},
	{
		Name:        "Yol-3",
		Title:       "Yol-3 · CVE + CWE Örüntü",
		Description: "Onaylı 7 kaynaktan (NVD 2.0 yok) geçmiş CVE/CWE ve kök-neden örüntü haritası.",
		Mode:        "modelsiz-cve",
		Runnable:    true,
	},
	{
		Name:        "Yol-4",
		Title:       "Yol-4 · Google AI Bakışı & Dinamik",
		Description: "VoidChrome --agent ile Google AI Bakışı, bağlı taraflar, sıçrama haritası, bounty (yoksa atla) ve son güncellenenler.",
		Mode:        "voidchrome-agent",
		Runnable:    true,
	},
}

var (
	yol1RunMu sync.Mutex
	yol3RunMu sync.Mutex
	yol4RunMu sync.Mutex
)

func isValidYolName(name string) bool {
	for _, slot := range yolSlots {
		if slot.Name == name {
			return true
		}
	}
	return false
}

// yollarRoot resolves the Yollar directory holding Yol-1..Yol-4.
// Precedence: ARTEX_YOLLAR_DIR > ./Yollar (CWD) > <BaseDir>/Yollar.
func yollarRoot() string {
	if v := strings.TrimSpace(os.Getenv("ARTEX_YOLLAR_DIR")); v != "" {
		if abs, err := filepath.Abs(v); err == nil {
			return abs
		}
		return v
	}
	if cwd, err := os.Getwd(); err == nil {
		cand := filepath.Join(cwd, "Yollar")
		if info, serr := os.Stat(cand); serr == nil && info.IsDir() {
			return cand
		}
	}
	baseCand := filepath.Join(config.BaseDir(), "Yollar")
	if info, serr := os.Stat(baseCand); serr == nil && info.IsDir() {
		return baseCand
	}
	if cwd, err := os.Getwd(); err == nil {
		return filepath.Join(cwd, "Yollar")
	}
	return baseCand
}

func ensureYolDirs(root string) {
	for _, slot := range yolSlots {
		_ = os.MkdirAll(filepath.Join(root, slot.Name), 0o755)
	}
}

func (s *Server) registerYollarRoutes(mux *apiMux) {
	s.handle(mux, "GET /api/yollar/overview", perm.Authenticated, s.yollarOverview)
	s.handle(mux, "GET /api/yollar/{yol}/file", perm.Authenticated, s.yollarReadFile)
	s.handle(mux, "GET /api/yollar/{yol}/open", perm.Authenticated, s.yollarOpenBkz)
	s.handle(mux, "GET /api/yollar/{yol}/export", perm.Authenticated, s.yollarExportMD)
	s.handle(mux, "POST /api/yollar/run/yol1", perm.Authenticated, s.yollarRunYol1)
	s.handle(mux, "POST /api/yollar/run/yol3", perm.Authenticated, s.yollarRunYol3)
	s.handle(mux, "POST /api/yollar/run/yol4", perm.Authenticated, s.yollarRunYol4)
}

type yolFileSummary struct {
	Stem         string `json:"stem"`
	RelPath      string `json:"rel_path"`
	Size         int64  `json:"size"`
	Lines        int    `json:"lines"`
	SectionCount int    `json:"section_count"`
	RefCount     int    `json:"ref_count"`
	BacklinkCnt  int    `json:"backlink_count"`
}

type yolOverviewItem struct {
	yolSlotMeta
	Files       []yolFileSummary `json:"files"`
	Collisions  []yol.Collision  `json:"collisions"`
	OKRefs      int              `json:"ok_refs"`
	BrokenRefs  int              `json:"broken_refs"`
	InvalidRefs int              `json:"invalid_refs"`
	Edges       []yol.GraphEdge  `json:"edges"`
	Analytics   yol.YolAnalytics `json:"analytics"`
}

func (s *Server) yollarOverview(w http.ResponseWriter, r *http.Request) {
	root := yollarRoot()
	ensureYolDirs(root)

	out := make([]yolOverviewItem, 0, len(yolSlots))
	for _, slot := range yolSlots {
		dir := filepath.Join(root, slot.Name)
		idx, err := yol.IndexYol(slot.Name, dir)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, fmt.Sprintf("%s indekslenemedi: %v", slot.Name, err))
			return
		}
		files := make([]yolFileSummary, 0, len(idx.FileOrder))
		for _, st := range idx.FileOrder {
			df := idx.Files[st]
			files = append(files, yolFileSummary{
				Stem:         df.Stem,
				RelPath:      df.RelPath,
				Size:         df.Size,
				Lines:        df.Lines,
				SectionCount: len(df.Sections),
				RefCount:     len(df.Refs),
				BacklinkCnt:  len(idx.Backlinks[st]),
			})
		}
		collisions := idx.Collisions
		if collisions == nil {
			collisions = []yol.Collision{}
		}
		edges := idx.Edges
		if edges == nil {
			edges = []yol.GraphEdge{}
		}
		out = append(out, yolOverviewItem{
			yolSlotMeta: slot,
			Files:       files,
			Collisions:  collisions,
			OKRefs:      idx.OKRefs,
			BrokenRefs:  idx.BrokenRefs,
			InvalidRefs: idx.InvalidRefs,
			Edges:       edges,
			Analytics:   yol.ExtractAnalytics(idx),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"root":   root,
		"yollar": out,
	})
}

func (s *Server) yollarReadFile(w http.ResponseWriter, r *http.Request) {
	yolName := r.PathValue("yol")
	if !isValidYolName(yolName) {
		writeErr(w, http.StatusBadRequest, "gecersiz yol adi (yalniz Yol-1..Yol-4)")
		return
	}
	stem := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("stem")))
	if stem == "" {
		stem = "ozet"
	}
	if strings.ContainsAny(stem, "/\\") || strings.HasSuffix(stem, ".md") {
		writeErr(w, http.StatusBadRequest, "stem dizin yolu veya .md uzantisi iceremez")
		return
	}
	root := yollarRoot()
	idx, err := yol.IndexYol(yolName, filepath.Join(root, yolName))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	df, ok := idx.Files[stem]
	if !ok {
		writeErr(w, http.StatusNotFound, fmt.Sprintf("%s icinde %s.md bulunamadi", yolName, stem))
		return
	}
	backlinks := idx.Backlinks[stem]
	if backlinks == nil {
		backlinks = []yol.Backlink{}
	}
	refs := df.Refs
	if refs == nil {
		refs = []yol.BkzRef{}
	}
	sections := df.Sections
	if sections == nil {
		sections = []yol.Section{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"yol":       yolName,
		"stem":      df.Stem,
		"rel_path":  df.RelPath,
		"size":      df.Size,
		"lines":     df.Lines,
		"content":   df.Content,
		"sections":  sections,
		"refs":      refs,
		"backlinks": backlinks,
	})
}

func (s *Server) yollarOpenBkz(w http.ResponseWriter, r *http.Request) {
	yolName := r.PathValue("yol")
	if !isValidYolName(yolName) {
		writeErr(w, http.StatusBadRequest, "gecersiz yol adi (yalniz Yol-1..Yol-4)")
		return
	}
	ref := strings.TrimSpace(r.URL.Query().Get("ref"))
	if ref == "" {
		writeErr(w, http.StatusBadRequest, "ref parametresi bos olamaz")
		return
	}
	root := yollarRoot()
	idx, err := yol.IndexYol(yolName, filepath.Join(root, yolName))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	res, err := idx.Resolve(ref)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if res.Refs == nil {
		res.Refs = []yol.BkzRef{}
	}
	if res.Backlinks == nil {
		res.Backlinks = []yol.Backlink{}
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) yollarExportMD(w http.ResponseWriter, r *http.Request) {
	yolName := r.PathValue("yol")
	if !isValidYolName(yolName) {
		writeErr(w, http.StatusBadRequest, "gecersiz yol adi (yalniz Yol-1..Yol-4)")
		return
	}
	root := yollarRoot()
	idx, err := yol.IndexYol(yolName, filepath.Join(root, yolName))
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	md, err := idx.ExportReferansMD()
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	filename := strings.ToLower(yolName) + "-referans.md"
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(md))
}

func (s *Server) yollarRunYol1(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Target string `json:"target"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	target := strings.TrimSpace(req.Target)
	if target == "" {
		writeErr(w, http.StatusBadRequest, "hedef URL veya domain bos olamaz")
		return
	}
	yol1RunMu.Lock()
	defer yol1RunMu.Unlock()

	root := yollarRoot()
	dir := filepath.Join(root, "Yol-1")
	_ = os.MkdirAll(dir, 0o755)
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	rep, err := yol.RunYol1(ctx, target, dir)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func (s *Server) yollarRunYol3(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Target string `json:"target"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	target := strings.TrimSpace(req.Target)
	if target == "" {
		writeErr(w, http.StatusBadRequest, "hedef urun veya URL bos olamaz")
		return
	}
	yol3RunMu.Lock()
	defer yol3RunMu.Unlock()

	root := yollarRoot()
	dir := filepath.Join(root, "Yol-3")
	_ = os.MkdirAll(dir, 0o755)
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	rep, err := yol.RunYol3(ctx, target, dir)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func (s *Server) yollarRunYol4(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Target string `json:"target"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	target := strings.TrimSpace(req.Target)
	if target == "" {
		writeErr(w, http.StatusBadRequest, "hedef urun veya domain bos olamaz")
		return
	}
	yol4RunMu.Lock()
	defer yol4RunMu.Unlock()

	root := yollarRoot()
	dir := filepath.Join(root, "Yol-4")
	_ = os.MkdirAll(dir, 0o755)
	ctx, cancel := context.WithTimeout(r.Context(), 150*time.Second)
	defer cancel()
	rep, err := yol.RunYol4(ctx, target, dir)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rep)
}
