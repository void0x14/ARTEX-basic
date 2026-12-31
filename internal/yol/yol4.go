package yol

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

// Yol4Report VoidChrome --agent uzerinden gercek Google AI Bakisi + bagli taraf + bounty taramasinin olculmus sonucudur.
type Yol4Report struct {
	Target          string   `json:"target"`
	Display         string   `json:"display"`
	AIOverviewFound bool     `json:"ai_overview_found"`
	AIOverviewChars int      `json:"ai_overview_chars"`
	CitationsCount  int      `json:"citations_count"`
	OrganicCount    int      `json:"organic_count"`
	UsersLinksCount int      `json:"users_links_count"`
	BountyFound     bool     `json:"bounty_found"`
	HistoryCount    int      `json:"history_count"`
	FireSignalsCnt  int      `json:"fire_signals_count"`
	ElapsedMs       int64    `json:"elapsed_ms"`
	FilesWritten    []string `json:"files_written"`
}

type googleLink struct {
	Text    string `json:"text"`
	URL     string `json:"url"`
	Snippet string `json:"snippet"`
	Host    string `json:"host"`
}

type googleSearchExtract struct {
	URL        string       `json:"url"`
	Title      string       `json:"title"`
	HasCaptcha bool         `json:"hasCaptcha"`
	AIFound    bool         `json:"aiFound"`
	AIHeading  string       `json:"aiHeading"`
	AIText     string       `json:"aiText"`
	AILinks    []googleLink `json:"aiLinks"`
	Sitelinks  []googleLink `json:"sitelinks"`
	Results    []googleLink `json:"results"`
}

type cdpTabInfo struct {
	ID                   string `json:"id"`
	Type                 string `json:"type"`
	URL                  string `json:"url"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

var (
	reBountyDomain = regexp.MustCompile(`(?i)(hackerone\.com|bugcrowd\.com|intigriti\.com|yeswehack\.com|immunefi\.com|huntr\.com|openbugbounty\.org|synack\.com|cobalt\.io|zerodium\.com)`)
	reBountyText   = regexp.MustCompile(`(?i)(bug\s*bounty|vulnerability\s+disclosure|responsible\s+disclosure|security\.txt|reward\s+program|security\s+bounty|hall\s+of\s+fame)`)
	reHistoryText  = regexp.MustCompile(`(?i)(changelog|release\s+notes|what'?s\s+new|security\s+advisory|advisories|data\s+breach|security\s+incident|postmortem|cve-\d{4}|fixed\s+in|patched|update)`)
	reFireSignal   = regexp.MustCompile(`(?i)(sso|oauth|oidc|magic\s*link|passwordless|guest|anonymous|embed|widget|iframe|webhook|callback|redirect|token|api[-_\s]?key|partner|portal|sandbox|demo|trial|quick\s*login|one[-_\s]?click|sdk|terminal|bridge)`)
	reNonSlug      = regexp.MustCompile(`[^a-z0-9]+`)
)

func cleanYol4Target(raw string) (queryName, host, display string) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", "", ""
	}
	display = s
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		if u, err := url.Parse(s); err == nil && u.Hostname() != "" {
			host = strings.ToLower(strings.TrimPrefix(u.Hostname(), "www."))
		}
	} else if strings.Contains(s, ".") && !strings.Contains(s, " ") {
		if u, err := url.Parse("https://" + s); err == nil && u.Hostname() != "" {
			host = strings.ToLower(strings.TrimPrefix(u.Hostname(), "www."))
		}
	}
	if host != "" {
		parts := strings.Split(host, ".")
		if len(parts) >= 2 {
			queryName = parts[len(parts)-2]
			if queryName == "co" || queryName == "com" || queryName == "org" {
				if len(parts) >= 3 {
					queryName = parts[len(parts)-3]
				}
			}
		} else {
			queryName = host
		}
	} else {
		queryName = s
	}
	return strings.TrimSpace(queryName), host, display
}

func resolveVoidChromeBase(ctx context.Context) (baseURL string, spawned *exec.Cmd, err error) {
	if custom := strings.TrimSpace(os.Getenv("ARTEX_VOIDCHROME_CDP")); custom != "" {
		custom = strings.TrimRight(custom, "/")
		if cdpAlive(ctx, custom) {
			return custom, nil, nil
		}
		return "", nil, fmt.Errorf("ARTEX_VOIDCHROME_CDP (%s) erisilemiyor", custom)
	}

	const agentBase = "http://127.0.0.1:9333"
	if cdpAlive(ctx, agentBase) {
		return agentBase, nil, nil
	}
	const mainBase = "http://127.0.0.1:9222"
	if cdpAlive(ctx, mainBase) {
		return mainBase, nil, nil
	}

	chromeBin := "/opt/google/chrome/google-chrome"
	if _, serr := os.Stat(chromeBin); serr != nil {
		chromeBin = "/opt/google/chrome/chrome"
	}
	if _, serr := os.Stat(chromeBin); serr != nil {
		return "", nil, fmt.Errorf("VoidChrome bulunamadi (/opt/google/chrome/google-chrome)")
	}

	homeDir, _ := os.UserHomeDir()
	agentProfile := filepath.Join(homeDir, ".config", "google-chrome-agent")
	_ = os.MkdirAll(agentProfile, 0o700)

	args := []string{
		"--agent",
		"--user-data-dir=" + agentProfile,
		"--remote-debugging-port=9333",
		"--no-first-run",
		"--no-default-browser-check",
		"about:blank",
	}
	cmd := exec.Command(chromeBin, args...)
	env := os.Environ()
	hasDisplay := false
	for _, kv := range env {
		if strings.HasPrefix(kv, "DISPLAY=") || strings.HasPrefix(kv, "WAYLAND_DISPLAY=") {
			hasDisplay = true
			break
		}
	}
	if !hasDisplay {
		env = append(env, "DISPLAY=:0")
	}
	cmd.Env = env
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if serr := cmd.Start(); serr != nil {
		return "", nil, fmt.Errorf("VoidChrome --agent baslatilamadi: %w", serr)
	}

	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			_ = cmd.Process.Kill()
			return "", nil, ctx.Err()
		}
		if cdpAlive(ctx, agentBase) {
			return agentBase, cmd, nil
		}
		if cdpAlive(ctx, mainBase) {
			return mainBase, nil, nil
		}
		time.Sleep(300 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
	return "", nil, fmt.Errorf("VoidChrome 15s icinde 9333/9222 portunda acilmadi")
}

func cdpAlive(ctx context.Context, baseURL string) bool {
	cctx, cancel := context.WithTimeout(ctx, 1200*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, baseURL+"/json/version", nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func cdpCreateTab(ctx context.Context, baseURL, startURL string) (*cdpTabInfo, error) {
	// Oncelik: browser-level CDP ile background:true sekme ac (aktif kullanici sekmesini bozma).
	if verReq, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/json/version", nil); err == nil {
		if verResp, err := http.DefaultClient.Do(verReq); err == nil {
			verBody, _ := io.ReadAll(verResp.Body)
			_ = verResp.Body.Close()
			var ver struct {
				WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
			}
			if json.Unmarshal(verBody, &ver) == nil && ver.WebSocketDebuggerURL != "" {
				if bsess, err := newCDPSession(ver.WebSocketDebuggerURL); err == nil {
					defer bsess.close()
					raw, cerr := bsess.call(ctx, "Target.createTarget", map[string]any{
						"url":        startURL,
						"background": true,
					})
					if cerr == nil {
						var created struct {
							TargetID string `json:"targetId"`
						}
						if json.Unmarshal(raw, &created) == nil && created.TargetID != "" {
							wsBase := strings.Replace(baseURL, "http://", "ws://", 1)
							wsBase = strings.Replace(wsBase, "https://", "wss://", 1)
							return &cdpTabInfo{
								ID:                   created.TargetID,
								Type:                 "page",
								URL:                  startURL,
								WebSocketDebuggerURL: wsBase + "/devtools/page/" + created.TargetID,
							}, nil
						}
					}
				}
			}
		}
	}

	u := baseURL + "/json/new?" + url.QueryEscape(startURL)
	for _, method := range []string{http.MethodPut, http.MethodGet} {
		req, err := http.NewRequestWithContext(ctx, method, u, nil)
		if err != nil {
			return nil, err
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			var tab cdpTabInfo
			if jerr := json.Unmarshal(body, &tab); jerr == nil && tab.WebSocketDebuggerURL != "" {
				return &tab, nil
			}
		}
	}
	return nil, fmt.Errorf("VoidChrome uzerinde yeni sekme acilamadi")
}

func cdpCloseTab(baseURL, tabID string) {
	if tabID == "" {
		return
	}
	cctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, baseURL+"/json/close/"+url.PathEscape(tabID), nil)
	if err != nil {
		return
	}
	if resp, err := http.DefaultClient.Do(req); err == nil {
		_ = resp.Body.Close()
	}
}

type cdpSession struct {
	conn   *websocket.Conn
	nextID int
}

func newCDPSession(wsURL string) (*cdpSession, error) {
	dialer := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
	conn, _, err := dialer.Dial(wsURL, nil)
	if err != nil {
		return nil, err
	}
	return &cdpSession{conn: conn}, nil
}

func (c *cdpSession) close() {
	if c != nil && c.conn != nil {
		_ = c.conn.Close()
	}
}

func (c *cdpSession) call(ctx context.Context, method string, params map[string]any) (json.RawMessage, error) {
	c.nextID++
	id := c.nextID
	if deadline, ok := ctx.Deadline(); ok {
		_ = c.conn.SetWriteDeadline(deadline)
		_ = c.conn.SetReadDeadline(deadline)
	} else {
		_ = c.conn.SetWriteDeadline(time.Now().Add(20 * time.Second))
		_ = c.conn.SetReadDeadline(time.Now().Add(20 * time.Second))
	}
	msg := map[string]any{"id": id, "method": method}
	if params != nil {
		msg["params"] = params
	}
	if err := c.conn.WriteJSON(msg); err != nil {
		return nil, err
	}
	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			return nil, err
		}
		var env struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(raw, &env); err != nil {
			continue
		}
		if env.ID != id {
			continue
		}
		if env.Error != nil {
			return nil, fmt.Errorf("CDP %s: %s", method, env.Error.Message)
		}
		return env.Result, nil
	}
}

const googleExtractJS = `(() => {
  const norm = (s) => (s || '').replace(/\u00a0/g, ' ').replace(/[ \t]+/g, ' ').replace(/\n{3,}/g, '\n\n').trim();
  const cleanAI = (s) => norm(s)
    .replace(/\[Vurgu başlangıcı\]/g, '')
    .replace(/\[Vurgu sonu\]/g, '')
    .replace(/⁠/g, '')
    .replace(/\n{3,}/g, '\n\n')
    .trim();
  const hostOf = (u) => { try { return new URL(u).hostname.replace(/^www\./, '').toLowerCase(); } catch { return ''; } };
  const isGoogle = (u) => {
    const h = hostOf(u);
    return !h || h === 'google.com' || h.endsWith('.google.com') || h.endsWith('.gstatic.com') || h.endsWith('.googleapis.com') || h.endsWith('.googleusercontent.com');
  };

  const url = location.href;
  const title = document.title || '';
  const bodyText = (document.body && document.body.innerText) ? document.body.innerText : '';
  const hasCaptcha = /sorry\/index|unusual traffic|detected unusual/i.test(url + ' ' + bodyText.slice(0, 1500));

  const headings = [...document.querySelectorAll('h1,h2,h3,div[role="heading"],span')];
  const aiHead = headings.find((el) => /^(AI Overview|Yapay Zeka Bakışı|AI Bakışı|Yapay Zeka Özeti)$/i.test((el.textContent || '').trim()));
  let aiText = '';
  const aiLinks = [];
  const seenAI = new Set();
  if (aiHead) {
    let cur = aiHead;
    let best = null;
    for (let i = 0; i < 10 && cur && cur.parentElement; i++) {
      cur = cur.parentElement;
      const t = norm(cur.innerText || '');
      if (t.length > 180 && t.length < 18000 && !cur.querySelector('#rso')) {
        best = cur;
      }
    }
    if (best) {
      aiText = cleanAI(best.innerText || '');
      for (const a of best.querySelectorAll('a[href^="http"]')) {
        if (!a.href || isGoogle(a.href)) continue;
        const cleanU = a.href.split('#:~:text=')[0];
        if (seenAI.has(cleanU)) continue;
        seenAI.add(cleanU);
        const txt = norm(a.innerText || a.getAttribute('aria-label') || a.title || '');
        aiLinks.push({ text: txt.slice(0, 140), url: cleanU, snippet: '', host: hostOf(cleanU) });
        if (aiLinks.length >= 20) break;
      }
    }
  }

  const results = [];
  const seenRes = new Set();
  const sitelinks = [];
  const seenSite = new Set();

  for (const h3 of document.querySelectorAll('#search h3, #rso h3')) {
    const a = h3.closest('a');
    if (!a || !a.href || isGoogle(a.href)) continue;
    const cleanU = a.href.split('#:~:text=')[0];
    if (seenRes.has(cleanU)) continue;
    seenRes.add(cleanU);
    const card = h3.closest('[data-hveid]') || h3.closest('.MjjYud') || a.parentElement;
    const snippet = norm(card ? card.innerText : '').slice(0, 360);
    results.push({ text: norm(h3.innerText || '').slice(0, 160), url: cleanU, snippet, host: hostOf(cleanU) });

    if (results.length <= 2 && card) {
      const rootHost = hostOf(cleanU);
      for (const sa of card.querySelectorAll('a[href^="http"]')) {
        if (!sa.href || isGoogle(sa.href)) continue;
        const su = sa.href.split('#:~:text=')[0];
        if (su === cleanU || seenSite.has(su)) continue;
        const sh = hostOf(su);
        if (rootHost && (sh === rootHost || sh.endsWith('.' + rootHost))) {
          const st = norm(sa.innerText || '');
          if (st.length >= 2 && st.length <= 90) {
            seenSite.add(su);
            sitelinks.push({ text: st, url: su, snippet: '', host: sh });
          }
        }
      }
    }
    if (results.length >= 12) break;
  }

  return JSON.stringify({
    url,
    title,
    hasCaptcha,
    aiFound: !!aiHead && aiText.length > 0,
    aiHeading: aiHead ? norm(aiHead.textContent || '') : '',
    aiText: aiText.slice(0, 6000),
    aiLinks,
    sitelinks: sitelinks.slice(0, 14),
    results
  });
})()`

func runGoogleQuery(ctx context.Context, sess *cdpSession, query string, waitAI bool) (*googleSearchExtract, error) {
	searchURL := "https://www.google.com/search?q=" + url.QueryEscape(query) + "&hl=tr"
	if _, err := sess.call(ctx, "Page.navigate", map[string]any{"url": searchURL}); err != nil {
		return nil, err
	}

	// Wait for DOM ready and (optionally) AI Overview expansion.
	maxWait := 4500 * time.Millisecond
	if waitAI {
		maxWait = 7500 * time.Millisecond
	}
	deadline := time.Now().Add(maxWait)
	var last googleSearchExtract
	time.Sleep(1800 * time.Millisecond)

	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		raw, err := sess.call(ctx, "Runtime.evaluate", map[string]any{
			"expression":    googleExtractJS,
			"returnByValue": true,
		})
		if err == nil {
			var evalResp struct {
				Result struct {
					Value string `json:"value"`
				} `json:"result"`
			}
			if json.Unmarshal(raw, &evalResp) == nil && evalResp.Result.Value != "" {
				var ex googleSearchExtract
				if json.Unmarshal([]byte(evalResp.Result.Value), &ex) == nil {
					last = ex
					if ex.HasCaptcha {
						return &last, fmt.Errorf("Google dogrulama/engel sayfasi tespit edildi")
					}
					if ex.AIFound && len(ex.Results) > 0 {
						break
					}
					if !waitAI && len(ex.Results) >= 3 {
						break
					}
				}
			}
		}
		time.Sleep(700 * time.Millisecond)
	}
	return &last, nil
}

func hostFromURL(u string) string {
	pu, err := url.Parse(u)
	if err != nil {
		return ""
	}
	return strings.ToLower(strings.TrimPrefix(pu.Hostname(), "www."))
}

func isSameTargetHost(candidateHost, targetHost string) bool {
	if candidateHost == "" || targetHost == "" {
		return false
	}
	return candidateHost == targetHost || strings.HasSuffix(candidateHost, "."+targetHost)
}

func dedupLinks(in []googleLink) []googleLink {
	seen := make(map[string]bool, len(in))
	out := make([]googleLink, 0, len(in))
	for _, it := range in {
		u := strings.TrimSpace(it.URL)
		if u == "" || seen[u] {
			continue
		}
		seen[u] = true
		if it.Host == "" {
			it.Host = hostFromURL(u)
		}
		out = append(out, it)
	}
	return out
}

func slugAnchor(prefix, raw string, idx int) string {
	s := strings.ToLower(reNonSlug.ReplaceAllString(raw, "-"))
	s = strings.Trim(s, "-")
	if len(s) > 36 {
		s = strings.Trim(s[:36], "-")
	}
	if s == "" {
		return fmt.Sprintf("%s-%d", prefix, idx)
	}
	return fmt.Sprintf("%s-%d-%s", prefix, idx, s)
}

// RunYol4 VoidChrome --agent ile hedefi Google'lar; AI Bakisi, alt sayfalar,
// kimler/nerede kullaniyor, bagimlilik & sicrama izleri, bounty (yoksa atla)
// ve dis gecmis/son guncellenenleri Yollar/Yol-4/ icine katı bkz(x) duz metni olarak yazar.
func RunYol4(ctx context.Context, rawTarget, yol4Dir string) (*Yol4Report, error) {
	start := time.Now()
	queryName, targetHost, display := cleanYol4Target(rawTarget)
	if queryName == "" {
		return nil, fmt.Errorf("hedef adi veya domain bos")
	}

	baseURL, spawned, err := resolveVoidChromeBase(ctx)
	if err != nil {
		return nil, err
	}
	if spawned != nil {
		defer func() {
			if spawned.Process != nil {
				_ = spawned.Process.Kill()
				_, _ = spawned.Process.Wait()
			}
		}()
	}

	tab, err := cdpCreateTab(ctx, baseURL, "about:blank")
	if err != nil {
		return nil, err
	}
	defer cdpCloseTab(baseURL, tab.ID)

	sess, err := newCDPSession(tab.WebSocketDebuggerURL)
	if err != nil {
		return nil, fmt.Errorf("VoidChrome CDP baglantisi kurulamadi: %w", err)
	}
	defer sess.close()
	_, _ = sess.call(ctx, "Page.enable", nil)

	// 1) Ana sorgu: Hedefi googlela -> AI Bakisi + alt sayfalar (sitelinks) + organik sonuclar
	mainQ := queryName
	if targetHost != "" && !strings.EqualFold(targetHost, queryName) {
		mainQ = queryName
	}
	qMain, err := runGoogleQuery(ctx, sess, mainQ, true)
	if err != nil {
		return nil, err
	}

	// Ilk organik sonuctan hedef ana host'u ogren (eger kullanici sadece urun adi verdiyse)
	if targetHost == "" {
		for _, r := range qMain.Results {
			h := hostFromURL(r.URL)
			if h != "" && strings.Contains(h, strings.ToLower(reNonSlug.ReplaceAllString(queryName, ""))) {
				targetHost = h
				break
			}
		}
		if targetHost == "" && len(qMain.AILinks) > 0 {
			for _, l := range qMain.AILinks {
				h := hostFromURL(l.URL)
				if h != "" && strings.Contains(h, strings.ToLower(reNonSlug.ReplaceAllString(queryName, ""))) {
					targetHost = h
					break
				}
			}
		}
	}

	// 2) Kimler kullaniyor / nerede ve hangi hizmetlerini kullaniyor (bagli taraflar + entegrasyon)
	usersQuery := fmt.Sprintf(`"%s" (uses OR "powered by" OR integration OR docs OR partner OR SDK)`, queryName)
	if targetHost != "" {
		usersQuery += " -site:" + targetHost
	}
	qUsers, _ := runGoogleQuery(ctx, sess, usersQuery, true)

	// 3) Bounty programi var mi? (yoksa atla)
	bountyQuery := fmt.Sprintf(`"%s" ("bug bounty" OR hackerone OR bugcrowd OR intigriti OR yeswehack OR "vulnerability disclosure" OR "security.txt")`, queryName)
	qBounty, _ := runGoogleQuery(ctx, sess, bountyQuery, false)

	// 4) Dis gecmis kayit / son guncellenenler + guvenlik/surtunme akisi izleri
	histQuery := fmt.Sprintf(`"%s" (changelog OR "release notes" OR "security advisory" OR incident OR SSO OR login OR API OR webhook)`, queryName)
	qHist, _ := runGoogleQuery(ctx, sess, histQuery, false)

	// Bagli taraflari ve sicrama noktalarini ayir (sifir varsayim: yalniz canli gorulen dis hostlar)
	var allExternal []googleLink
	for _, l := range qMain.AILinks {
		if !isSameTargetHost(l.Host, targetHost) {
			allExternal = append(allExternal, l)
		}
	}
	for _, l := range qMain.Results {
		if !isSameTargetHost(l.Host, targetHost) {
			allExternal = append(allExternal, l)
		}
	}
	if qUsers != nil {
		for _, l := range qUsers.AILinks {
			if !isSameTargetHost(l.Host, targetHost) {
				allExternal = append(allExternal, l)
			}
		}
		for _, l := range qUsers.Results {
			if !isSameTargetHost(l.Host, targetHost) {
				allExternal = append(allExternal, l)
			}
		}
	}
	externalLinks := dedupLinks(allExternal)

	// Dis host gruplama (sicrama haritasi)
	hostGroups := make(map[string][]googleLink)
	for _, l := range externalLinks {
		if l.Host == "" {
			continue
		}
		hostGroups[l.Host] = append(hostGroups[l.Host], l)
	}
	extHosts := make([]string, 0, len(hostGroups))
	for h := range hostGroups {
		extHosts = append(extHosts, h)
	}
	sort.Slice(extHosts, func(i, j int) bool {
		if len(hostGroups[extHosts[i]]) != len(hostGroups[extHosts[j]]) {
			return len(hostGroups[extHosts[i]]) > len(hostGroups[extHosts[j]])
		}
		return extHosts[i] < extHosts[j]
	})

	// Bounty eslesmesi kontrolu (katı: yalniz gercek bounty/VDP izi varsa)
	var bountyLinks []googleLink
	if qBounty != nil {
		qnLower := strings.ToLower(queryName)
		for _, l := range dedupLinks(append(qBounty.AILinks, qBounty.Results...)) {
			hay := strings.ToLower(l.Text + " " + l.URL + " " + l.Snippet)
			if !strings.Contains(hay, qnLower) && (targetHost == "" || !strings.Contains(hay, targetHost)) {
				continue
			}
			if reBountyDomain.MatchString(l.URL) || reBountyText.MatchString(l.Text+" "+l.Snippet) {
				bountyLinks = append(bountyLinks, l)
			}
		}
	}
	bountyFound := len(bountyLinks) > 0

	// Gecmis / son guncellenenler + guvenlik firesi olasi akis izleri (yalniz gozlenen URL/basliklar)
	var historyLinks []googleLink
	var fireLinks []googleLink
	combinedForSignals := dedupLinks(append(append([]googleLink{}, qMain.Results...), qMain.Sitelinks...))
	if qHist != nil {
		combinedForSignals = dedupLinks(append(combinedForSignals, qHist.Results...))
	}
	if qUsers != nil {
		combinedForSignals = dedupLinks(append(combinedForSignals, qUsers.Results...))
	}
	for _, l := range combinedForSignals {
		hay := l.Text + " " + l.URL + " " + l.Snippet
		if reHistoryText.MatchString(hay) {
			historyLinks = append(historyLinks, l)
		}
		if reFireSignal.MatchString(hay) {
			fireLinks = append(fireLinks, l)
		}
	}
	historyLinks = dedupLinks(historyLinks)
	fireLinks = dedupLinks(fireLinks)

	// Once eski Yol-4 .md dosyalarini temizle (bounty.md artik kalmasin vb.)
	if err := os.MkdirAll(yol4Dir, 0o755); err != nil {
		return nil, err
	}
	if entries, rerr := os.ReadDir(yol4Dir); rerr == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
				_ = os.Remove(filepath.Join(yol4Dir, e.Name()))
			}
		}
	}

	nowStr := time.Now().Format("2006-01-02 15:04:05")
	elapsedMs := time.Since(start).Milliseconds()
	aiLinks := dedupLinks(qMain.AILinks)
	sitelinks := dedupLinks(qMain.Sitelinks)
	orgResults := dedupLinks(qMain.Results)

	// 1) ai-bakisi.md
	var aiBuf strings.Builder
	aiBuf.WriteString(fmt.Sprintf("# Google AI Bakisi & Alt Sayfalar — %s\n\n", display))
	aiBuf.WriteString(fmt.Sprintf("- **Sorgu:** `%s` · **Tarih:** `%s` · **Tarayici:** `VoidChrome --agent`\n", mainQ, nowStr))
	aiBuf.WriteString("- **Geri donus:** bkz(ozet)\n\n")

	aiBuf.WriteString("## AI Bakisi Tam Metni {#ai-ozet}\n\n")
	if qMain.AIFound && strings.TrimSpace(qMain.AIText) != "" {
		aiBuf.WriteString(qMain.AIText + "\n\n")
	} else {
		aiBuf.WriteString("_Bu sorguda Google AI Bakisi blogu gorunmedi; organik sonuclar ve alt sayfalar kayda alindi._\n\n")
	}

	aiBuf.WriteString("## AI Bakisi Kaynak Linkleri {#kaynaklar}\n\n")
	if len(aiLinks) == 0 {
		aiBuf.WriteString("_AI Bakisi kaynak linki bulunamadi._\n\n")
	} else {
		for i, l := range aiLinks {
			label := l.Text
			if label == "" {
				label = l.Host
			}
			aiBuf.WriteString(fmt.Sprintf("- `%d.` **%s** (`%s`) — %s\n", i+1, label, l.Host, l.URL))
		}
		aiBuf.WriteString("\n")
	}

	aiBuf.WriteString("## Organik Sonuclar & Alt Sayfalar {#organik}\n\n")
	if len(sitelinks) > 0 {
		aiBuf.WriteString("### Site Alt Linkleri (Products / About / Docs vb.) {#sitelinks}\n\n")
		for _, sl := range sitelinks {
			aiBuf.WriteString(fmt.Sprintf("- **%s** — %s\n", sl.Text, sl.URL))
		}
		aiBuf.WriteString("\n")
	}
	for i, r := range orgResults {
		aiBuf.WriteString(fmt.Sprintf("### %d. %s {#org-%d}\n\n", i+1, r.Text, i+1))
		aiBuf.WriteString(fmt.Sprintf("- **Host:** `%s` · **URL:** %s\n", r.Host, r.URL))
		if r.Snippet != "" {
			aiBuf.WriteString(fmt.Sprintf("- **Ozet:** %s\n", trimText(r.Snippet, 280)))
		}
		aiBuf.WriteString("\n")
	}

	// 2) kullananlar.md
	var kulBuf strings.Builder
	kulBuf.WriteString(fmt.Sprintf("# Hedefi Kimler Kullaniyor & Sicrama Haritasi — %s\n\n", display))
	kulBuf.WriteString(fmt.Sprintf("- **Sorgu:** `%s`\n", usersQuery))
	kulBuf.WriteString("- **Geri donus:** bkz(ozet) · **Bagimlilik analizi:** bkz(bagimlilik)\n\n")

	if qUsers != nil && qUsers.AIFound && strings.TrimSpace(qUsers.AIText) != "" {
		kulBuf.WriteString("## AI Bakisi — Kullananlar & Entegrasyonlar {#kullanan-ozet}\n\n")
		kulBuf.WriteString(qUsers.AIText + "\n\n")
	}

	kulBuf.WriteString("## Gozlenen Bagli Taraflar (Dis Hostlar) {#bagli-taraflar}\n\n")
	if len(extHosts) == 0 {
		kulBuf.WriteString("_Bu sorguda hedef disi bagli taraf hostu gorunmedi._\n\n")
	} else {
		kulBuf.WriteString("| # | Bagli Host | Link Sayisi | Detay |\n|---:|---|---:|---|\n")
		for i, h := range extHosts {
			if i >= 20 {
				break
			}
			aid := slugAnchor("taraf", h, i+1)
			kulBuf.WriteString(fmt.Sprintf("| %d | `%s` | %d | bkz(kullananlar#%s) |\n", i+1, h, len(hostGroups[h]), aid))
		}
		kulBuf.WriteString("\n## Sicrama Noktalari (Alt-Domain / API / Entegrasyon Izleri) {#sicrama-izleri}\n\n")
		for i, h := range extHosts {
			if i >= 20 {
				break
			}
			aid := slugAnchor("taraf", h, i+1)
			kulBuf.WriteString(fmt.Sprintf("### %s {#%s}\n\n", h, aid))
			for _, l := range hostGroups[h] {
				lbl := l.Text
				if lbl == "" {
					lbl = l.URL
				}
				kulBuf.WriteString(fmt.Sprintf("- **%s** — %s\n", lbl, l.URL))
				if l.Snippet != "" {
					kulBuf.WriteString(fmt.Sprintf("  - %s\n", trimText(l.Snippet, 220)))
				}
			}
			kulBuf.WriteString("\n")
		}
	}

	// 3) bagimlilik.md
	var bagBuf strings.Builder
	bagBuf.WriteString(fmt.Sprintf("# Bagimlilik Yonu, Akan Deger & Guvenlik Firesi Izleri — %s\n\n", display))
	bagBuf.WriteString("- **Geri donus:** bkz(ozet) · **Bagli taraflar:** bkz(kullananlar#bagli-taraflar) · **AI Bakisi:** bkz(ai-bakisi#ai-ozet)\n\n")

	bagBuf.WriteString("## Bagimlilik Yonu & Akan Deger Cercevesi {#bagimlilik-yonu}\n\n")
	bagBuf.WriteString(fmt.Sprintf("- **Hedef ana host:** `%s` (gozlenen dis bagli taraf: `%d` host — bkz(kullananlar#sicrama-izleri))\n", nonEmptyOr(targetHost, "belirlenmedi"), len(extHosts)))
	bagBuf.WriteString("- **Sifir varsayim sorulari (canli veriden cevaplanacak):**\n")
	bagBuf.WriteString("  1. Hedef kime bagli, kim hedefe bagli? Hangi bag kirilirsa karsi tarafin isi aksar?\n")
	bagBuf.WriteString("  2. Bu bagda ne akiyor (veri, kimlik/oturum, islem)?\n")
	bagBuf.WriteString("  3. Hedef kirilirsa karsi tarafta hangi guven siniri devrilir?\n\n")

	bagBuf.WriteString("## Guvenlikten Fire Verilebilecek Akis Izleri {#fire-izleri}\n\n")
	bagBuf.WriteString("_Kullanici/musteri kacmasin diye surtunmesizlestirilmis (SSO, login, guest, embed, webhook, SDK, API) gozlenen gercek sayfalar:_\n\n")
	if len(fireLinks) == 0 {
		bagBuf.WriteString("_Ilk taramada bu anahtarlarla eslesen ozel sayfa gorunmedi._\n\n")
	} else {
		for i, l := range fireLinks {
			if i >= 18 {
				break
			}
			lbl := l.Text
			if lbl == "" {
				lbl = l.Host
			}
			bagBuf.WriteString(fmt.Sprintf("- **%s** (`%s`) — %s\n", lbl, l.Host, l.URL))
			if l.Snippet != "" {
				bagBuf.WriteString(fmt.Sprintf("  - %s\n", trimText(l.Snippet, 220)))
			}
		}
		bagBuf.WriteString("\n")
	}

	// 4) gecmis.md
	var gecBuf strings.Builder
	gecBuf.WriteString(fmt.Sprintf("# Dis Gecmis Kayit & Son Guncellenenler — %s\n\n", display))
	gecBuf.WriteString(fmt.Sprintf("- **Sorgu:** `%s`\n", histQuery))
	gecBuf.WriteString("- **Geri donus:** bkz(ozet)\n\n")

	gecBuf.WriteString("## Son Guncellenenler / Changelog / Olay Izleri {#son-guncellenenler}\n\n")
	if len(historyLinks) == 0 {
		gecBuf.WriteString("_Dis gecmis/changelog izi bulunamadi; eldeki canli verilerle devam edilecek._\n\n")
	} else {
		for i, l := range historyLinks {
			if i >= 15 {
				break
			}
			lbl := l.Text
			if lbl == "" {
				lbl = l.Host
			}
			gecBuf.WriteString(fmt.Sprintf("- **%s** (`%s`) — %s\n", lbl, l.Host, l.URL))
			if l.Snippet != "" {
				gecBuf.WriteString(fmt.Sprintf("  - %s\n", trimText(l.Snippet, 240)))
			}
		}
		gecBuf.WriteString("\n")
	}

	// 5) bounty.md (YALNIZ bounty bulunduysa — yoksa atla!)
	var filesWritten []string
	if bountyFound {
		var bntBuf strings.Builder
		bntBuf.WriteString(fmt.Sprintf("# Bounty / Guvenlik Programi Izleri — %s\n\n", display))
		bntBuf.WriteString(fmt.Sprintf("- **Sorgu:** `%s`\n", bountyQuery))
		bntBuf.WriteString("- **Geri donus:** bkz(ozet)\n\n")
		bntBuf.WriteString("## Tespit Edilen Program & Politika Linkleri {#program}\n\n")
		for i, l := range bountyLinks {
			lbl := l.Text
			if lbl == "" {
				lbl = l.Host
			}
			bntBuf.WriteString(fmt.Sprintf("- `%d.` **%s** (`%s`) — %s\n", i+1, lbl, l.Host, l.URL))
			if l.Snippet != "" {
				bntBuf.WriteString(fmt.Sprintf("  - %s\n", trimText(l.Snippet, 240)))
			}
		}
		bntBuf.WriteString("\n## Program Istatistik & Erisim Notlari {#istatistik}\n\n")
		bntBuf.WriteString("- Program `Private` ise erisim sorulur; herkese aciksa kapsam, odul hizi, aktiflik ve public rapor durumu bu linklerden incelenir.\n")
		if err := os.WriteFile(filepath.Join(yol4Dir, "bounty.md"), []byte(bntBuf.String()), 0o644); err != nil {
			return nil, err
		}
		filesWritten = append(filesWritten, "bounty.md")
	}

	// 6) ozet.md (Tembel okuma giris noktasi)
	var oz strings.Builder
	oz.WriteString(fmt.Sprintf("# Yol-4 Ozet — %s (VoidChrome --agent · Google AI Bakisi & Dinamik)\n\n", display))
	oz.WriteString(fmt.Sprintf("- **Hedef:** `%s` | **Ana Host:** `%s` | **Tarih:** `%s` | **Sure:** `%d ms`\n", display, nonEmptyOr(targetHost, "-"), nowStr, elapsedMs))
	oz.WriteString("- **Izolasyon:** Yol-1, Yol-2 ve Yol-3'ten %100 bagimsiz; hicbir yola otomatik beslenmez.\n")
	bountyLine := "Yok — atlandi"
	if bountyFound {
		bountyLine = fmt.Sprintf("Var (%d iz) — bkz(bounty#program)", len(bountyLinks))
	}
	oz.WriteString(fmt.Sprintf("- **Hizli Durum:** AI Bakisi `%v` (%d karakter, %d kaynak) bkz(ai-bakisi#ai-ozet) · Bagli dis taraf `%d` host bkz(kullananlar#bagli-taraflar) · Bounty: %s · Fire izi `%d` bkz(bagimlilik#fire-izleri) · Gecmis/Guncelleme `%d` bkz(gecmis#son-guncellenenler)\n\n",
		qMain.AIFound, len(qMain.AIText), len(aiLinks), len(extHosts), bountyLine, len(fireLinks), len(historyLinks)))

	if qMain.AIFound && strings.TrimSpace(qMain.AIText) != "" {
		oz.WriteString("## AI Bakisi Kisa Ozet\n\n")
		oz.WriteString(trimText(strings.ReplaceAll(qMain.AIText, "\n", " "), 520) + " — tam metin: bkz(ai-bakisi#ai-ozet)\n\n")
	}

	if len(extHosts) > 0 {
		oz.WriteString("## One Cikan Bagli Taraflar (Ilk 8)\n\n")
		oz.WriteString("| # | Bagli Host | Link | Detay |\n|---:|---|---:|---|\n")
		for i, h := range extHosts {
			if i >= 8 {
				break
			}
			aid := slugAnchor("taraf", h, i+1)
			oz.WriteString(fmt.Sprintf("| %d | `%s` | %d | bkz(kullananlar#%s) |\n", i+1, h, len(hostGroups[h]), aid))
		}
		oz.WriteString("\n")
	}

	oz.WriteString("## Bagli Dosyalar\n\n")
	oz.WriteString("- Google AI Bakisi, kaynak linkleri ve alt sayfalar: bkz(ai-bakisi)\n")
	oz.WriteString("- Kimler kullaniyor & sicrama haritasi: bkz(kullananlar)\n")
	oz.WriteString("- Bagimlilik yonu, akan deger & guvenlik firesi izleri: bkz(bagimlilik)\n")
	if bountyFound {
		oz.WriteString("- Bounty / guvenlik programi izleri: bkz(bounty)\n")
	}
	oz.WriteString("- Dis gecmis kayit / son guncellenenler: bkz(gecmis)\n")

	writeMap := []struct {
		name string
		body string
	}{
		{"ozet.md", oz.String()},
		{"ai-bakisi.md", aiBuf.String()},
		{"kullananlar.md", kulBuf.String()},
		{"bagimlilik.md", bagBuf.String()},
		{"gecmis.md", gecBuf.String()},
	}
	for _, f := range writeMap {
		if err := os.WriteFile(filepath.Join(yol4Dir, f.name), []byte(f.body), 0o644); err != nil {
			return nil, err
		}
		filesWritten = append(filesWritten, f.name)
	}
	sort.Strings(filesWritten)

	return &Yol4Report{
		Target:          rawTarget,
		Display:         display,
		AIOverviewFound: qMain.AIFound,
		AIOverviewChars: len(qMain.AIText),
		CitationsCount:  len(aiLinks),
		OrganicCount:    len(orgResults),
		UsersLinksCount: len(externalLinks),
		BountyFound:     bountyFound,
		HistoryCount:    len(historyLinks),
		FireSignalsCnt:  len(fireLinks),
		ElapsedMs:       elapsedMs,
		FilesWritten:    filesWritten,
	}, nil
}

func nonEmptyOr(v, fb string) string {
	if strings.TrimSpace(v) == "" {
		return fb
	}
	return v
}
