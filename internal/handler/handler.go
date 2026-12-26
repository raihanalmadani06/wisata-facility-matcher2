// Package handler menerima request HTTP, memvalidasi input,
// memanggil algoritma, dan mengirim respons JSON.
package handler

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"wisata-facility-matcher/internal/benchmark"
	"wisata-facility-matcher/internal/data"
	"wisata-facility-matcher/internal/matcher"
)

// Batas input agar server tetap responsif.
const (
	maxTextRunes    = 20000
	maxPatternRunes = 100
	maxTraceRunes   = 80 // visualisasi langkah hanya untuk teks pendek
	maxPlacesShown  = 500
	maxBodyBytes    = 1 << 20
	benchmarkBudget = 60 * time.Second
	snippetContext  = 60 // karakter di kiri-kanan kata yang ditemukan
	maxSnippets     = 3
)

// Server menyimpan dependensi yang dipakai handler.
type Server struct {
	DS   *data.Dataset
	Tmpl *template.Template
}

// Routes mendaftarkan seluruh endpoint.
func (s *Server) Routes(staticDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.index)
	mux.HandleFunc("GET /api/dataset/filters", s.filters)
	mux.HandleFunc("POST /api/search", s.searchManual)
	mux.HandleFunc("POST /api/search/dataset", s.searchDataset)
	mux.HandleFunc("POST /api/benchmark", s.benchmark)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir))))
	return logRequests(mux)
}

// ---------- Halaman utama ----------

type pageData struct {
	TotalPlaces     int
	TotalCities     int
	TotalCategories int
	TotalChars      int
	AvgChars        int
	Cities          []string
	CityShares      []cityShare
	DatasetPath     string
}

// cityShare adalah satu potongan diagram donat "destinasi per kota".
// Busur digambar dengan pathLength = 100, jadi Dash dan Offset dalam persen.
type cityShare struct {
	Name    string
	Count   int
	Percent string
	Dash    string
	Offset  string
}

func cityShares(ds *data.Dataset) []cityShare {
	counts := map[string]int{}
	for _, p := range ds.Places {
		counts[p.City]++
	}
	cities := slices.Clone(ds.Cities)
	slices.SortStableFunc(cities, func(a, b string) int { return counts[b] - counts[a] })

	const gap = 1.2 // celah antarpotongan donat
	total := float64(len(ds.Places))
	start := 0.0
	out := make([]cityShare, 0, len(cities))
	for _, c := range cities {
		pct := float64(counts[c]) / total * 100
		dash := max(pct-gap, 0.1)
		out = append(out, cityShare{
			Name:    c,
			Count:   counts[c],
			Percent: fmt.Sprintf("%.0f%%", pct),
			Dash:    fmt.Sprintf("%.2f %.2f", dash, 100-dash),
			Offset:  fmt.Sprintf("%.2f", -start),
		})
		start += pct
	}
	return out
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	chars := s.DS.TotalCharacters()
	d := pageData{
		TotalPlaces:     len(s.DS.Places),
		TotalCities:     len(s.DS.Cities),
		TotalCategories: len(s.DS.Categories),
		TotalChars:      chars,
		AvgChars:        chars / max(len(s.DS.Places), 1),
		Cities:          s.DS.Cities,
		CityShares:      cityShares(s.DS),
		DatasetPath:     s.DS.Path,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.Tmpl.ExecuteTemplate(w, "index.html", d); err != nil {
		log.Printf("render template: %v", err)
	}
}

// ---------- GET /api/dataset/filters ----------

func (s *Server) filters(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"cities":       s.DS.Cities,
		"categories":   s.DS.Categories,
		"total_places": len(s.DS.Places),
		"total_chars":  s.DS.TotalCharacters(),
		"max_text":     maxTextRunes,
		"max_pattern":  maxPatternRunes,
		"max_n":        benchmark.MaxN,
	})
}

// ---------- Bantuan bersama ----------

// methodResult adalah hasil satu metode beserta waktunya.
type methodResult struct {
	Positions   []int   `json:"positions,omitempty"`
	Comparisons int64   `json:"comparisons"`
	TimeNs      float64 `json:"time_ns"`
}

type methods struct{ iterative, recursive bool }

func parseMethod(s string) (methods, bool) {
	switch s {
	case "iterative":
		return methods{iterative: true}, true
	case "recursive":
		return methods{recursive: true}, true
	case "both", "":
		return methods{true, true}, true
	}
	return methods{}, false
}

func cleanPattern(raw string) ([]rune, string) {
	p := strings.TrimSpace(raw)
	if p == "" {
		return nil, "kata yang dicari tidak boleh kosong"
	}
	if utf8.RuneCountInString(p) > maxPatternRunes {
		return nil, "kata yang dicari terlalu panjang"
	}
	return matcher.ToLowerRunes(p), ""
}

// segment adalah potongan teks untuk penyorotan di halaman.
type segment struct {
	Text string `json:"text"`
	Hit  bool   `json:"hit"`
}

// buildSegments memotong original[from:to] menjadi bagian biasa dan bagian cocok.
func buildSegments(original []rune, positions []int, m, from, to int) []segment {
	marks := make([]bool, to-from)
	for _, p := range positions {
		for k := p; k < p+m; k++ {
			if k >= from && k < to {
				marks[k-from] = true
			}
		}
	}
	segs := []segment{}
	start := from
	for i := from + 1; i <= to; i++ {
		if i == to || marks[i-from] != marks[start-from] {
			segs = append(segs, segment{Text: string(original[start:i]), Hit: marks[start-from]})
			start = i
		}
	}
	return segs
}

// snippet adalah potongan deskripsi di sekitar kata yang ditemukan.
type snippet struct {
	Prefix   bool      `json:"prefix"` // ada teks sebelum potongan ("…")
	Suffix   bool      `json:"suffix"` // ada teks sesudah potongan ("…")
	Segments []segment `json:"segments"`
}

func buildSnippets(original []rune, positions []int, m int) []snippet {
	type window struct{ from, to int }
	wins := []window{}
	for _, p := range positions {
		from, to := max(0, p-snippetContext), min(len(original), p+m+snippetContext)
		if len(wins) > 0 && from <= wins[len(wins)-1].to {
			wins[len(wins)-1].to = to // gabungkan jendela yang bertumpuk
			continue
		}
		if len(wins) == maxSnippets {
			break
		}
		wins = append(wins, window{from, to})
	}
	out := make([]snippet, 0, len(wins))
	for _, wdw := range wins {
		out = append(out, snippet{
			Prefix:   wdw.from > 0,
			Suffix:   wdw.to < len(original),
			Segments: buildSegments(original, positions, m, wdw.from, wdw.to),
		})
	}
	return out
}

func timeIt(f matcher.Func, text, pattern []rune) (matcher.Result, float64) {
	t0 := time.Now()
	res := f(text, pattern)
	return res, float64(time.Since(t0).Nanoseconds())
}

// ---------- POST /api/search (mode manual) ----------

type manualRequest struct {
	Text      string `json:"text"`
	Pattern   string `json:"pattern"`
	Method    string `json:"method"`
	WholeWord bool   `json:"whole_word"`
}

type traceData struct {
	Text    []string       `json:"text"`
	Pattern []string       `json:"pattern"`
	Steps   []matcher.Step `json:"steps"`
}

func (s *Server) searchManual(w http.ResponseWriter, r *http.Request) {
	var req manualRequest
	if !readJSON(w, r, &req) {
		return
	}
	meth, ok := parseMethod(req.Method)
	if !ok {
		writeError(w, http.StatusBadRequest, "metode harus iterative, recursive, atau both")
		return
	}
	if strings.TrimSpace(req.Text) == "" {
		writeError(w, http.StatusBadRequest, "teks tidak boleh kosong")
		return
	}
	original := []rune(req.Text)
	if len(original) > maxTextRunes {
		writeError(w, http.StatusBadRequest, "teks maksimal 20.000 karakter")
		return
	}
	pattern, msg := cleanPattern(req.Pattern)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	text := matcher.ToLowerRunes(req.Text)

	resp := map[string]any{"n": len(text), "m": len(pattern)}
	var positions []int
	var itRes, recRes matcher.Result
	if meth.iterative {
		var ns float64
		itRes, ns = timeIt(matcher.Iterative, text, pattern)
		positions = itRes.Positions
		if req.WholeWord {
			itRes.Positions = matcher.WholeWordFilter(text, itRes.Positions, len(pattern))
			positions = itRes.Positions
		}
		resp["iterative"] = methodResult{Positions: itRes.Positions, Comparisons: itRes.Comparisons, TimeNs: ns}
	}
	if meth.recursive {
		var ns float64
		recRes, ns = timeIt(matcher.Recursive, text, pattern)
		if req.WholeWord {
			recRes.Positions = matcher.WholeWordFilter(text, recRes.Positions, len(pattern))
		}
		if positions == nil {
			positions = recRes.Positions
		}
		resp["recursive"] = methodResult{Positions: recRes.Positions, Comparisons: recRes.Comparisons, TimeNs: ns}
	}
	if meth.iterative && meth.recursive {
		resp["results_match"] = matcher.SamePositions(itRes.Positions, recRes.Positions) &&
			itRes.Comparisons == recRes.Comparisons
	}
	resp["count"] = len(positions)
	resp["segments"] = buildSegments(original, positions, len(pattern), 0, len(original))

	if len(text) <= maxTraceRunes && len(pattern) <= len(text) {
		resp["trace"] = traceData{
			Text:    runeStrings(text),
			Pattern: runeStrings(pattern),
			Steps:   matcher.Trace(text, pattern),
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func runeStrings(rs []rune) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = string(r)
	}
	return out
}

// ---------- POST /api/search/dataset ----------

type datasetRequest struct {
	Keyword   string `json:"keyword"`
	City      string `json:"city"`
	Category  string `json:"category"`
	Method    string `json:"method"`
	WholeWord bool   `json:"whole_word"`
}

type placeResult struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	City      string    `json:"city"`
	Category  string    `json:"category"`
	N         int       `json:"n"`
	Count     int       `json:"count"`
	Positions []int     `json:"positions"`
	Snippets  []snippet `json:"snippets"`
}

func (s *Server) searchDataset(w http.ResponseWriter, r *http.Request) {
	var req datasetRequest
	if !readJSON(w, r, &req) {
		return
	}
	meth, ok := parseMethod(req.Method)
	if !ok {
		writeError(w, http.StatusBadRequest, "metode harus iterative, recursive, atau both")
		return
	}
	pattern, msg := cleanPattern(req.Keyword)
	if msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	m := len(pattern)

	var itTotal, recTotal methodResult
	allMatch := true
	searched, totalChars, totalOcc := 0, 0, 0
	places := []placeResult{}

	for _, p := range s.DS.Places {
		if req.City != "" && p.City != req.City {
			continue
		}
		if req.Category != "" && p.Category != req.Category {
			continue
		}
		searched++
		totalChars += len(p.Lower)

		// Setiap deskripsi dicari terpisah: T = satu deskripsi.
		var positions []int
		var itRes, recRes matcher.Result
		if meth.iterative {
			var ns float64
			itRes, ns = timeIt(matcher.Iterative, p.Lower, pattern)
			itTotal.TimeNs += ns
			itTotal.Comparisons += itRes.Comparisons
			positions = itRes.Positions
		}
		if meth.recursive {
			var ns float64
			recRes, ns = timeIt(matcher.Recursive, p.Lower, pattern)
			recTotal.TimeNs += ns
			recTotal.Comparisons += recRes.Comparisons
			if positions == nil {
				positions = recRes.Positions
			}
		}
		if meth.iterative && meth.recursive && !matcher.SamePositions(itRes.Positions, recRes.Positions) {
			allMatch = false
		}
		if req.WholeWord {
			positions = matcher.WholeWordFilter(p.Lower, positions, m)
		}
		if len(positions) == 0 {
			continue
		}
		totalOcc += len(positions)
		places = append(places, placeResult{
			ID: p.ID, Name: p.Name, City: p.City, Category: p.Category,
			N: len(p.Lower), Count: len(positions), Positions: positions,
			Snippets: buildSnippets(p.Original, positions, m),
		})
	}

	matched := len(places)
	if len(places) > maxPlacesShown {
		places = places[:maxPlacesShown]
	}
	resp := map[string]any{
		"keyword":           string(pattern),
		"m":                 m,
		"searched_places":   searched,
		"searched_chars":    totalChars,
		"matched_places":    matched,
		"total_occurrences": totalOcc,
		"places":            places,
	}
	if meth.iterative {
		resp["iterative"] = itTotal
	}
	if meth.recursive {
		resp["recursive"] = recTotal
	}
	if meth.iterative && meth.recursive {
		resp["results_match"] = allMatch && itTotal.Comparisons == recTotal.Comparisons
	}
	writeJSON(w, http.StatusOK, resp)
}

// ---------- POST /api/benchmark ----------

type benchmarkRequest struct {
	Sizes       []int  `json:"sizes"`
	Scenario    string `json:"scenario"`
	PatternLen  int    `json:"pattern_len"`
	Pattern     string `json:"pattern"`
	Repetitions int    `json:"repetitions"`
	Method      string `json:"method"`
}

func (s *Server) benchmark(w http.ResponseWriter, r *http.Request) {
	var req benchmarkRequest
	if !readJSON(w, r, &req) {
		return
	}
	meth, ok := parseMethod(req.Method)
	if !ok {
		writeError(w, http.StatusBadRequest, "metode harus iterative, recursive, atau both")
		return
	}
	cfg := benchmark.Config{
		Sizes:        req.Sizes,
		Scenario:     req.Scenario,
		PatternLen:   req.PatternLen,
		Repetitions:  req.Repetitions,
		RunIterative: meth.iterative,
		RunRecursive: meth.recursive,
		Corpus:       s.DS.Corpus,
		TimeBudget:   benchmarkBudget,
	}
	if req.Scenario == benchmark.ScenarioReal {
		pattern, msg := cleanPattern(req.Pattern)
		if msg != "" {
			writeError(w, http.StatusBadRequest, msg)
			return
		}
		cfg.Pattern = pattern
	}
	rep, err := benchmark.Run(cfg)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

// ---------- Utilitas JSON ----------

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "format request tidak valid: "+err.Error())
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("tulis JSON: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t0 := time.Now()
		next.ServeHTTP(w, r)
		if strings.HasPrefix(r.URL.Path, "/api/") {
			log.Printf("%s %s (%v)", r.Method, r.URL.Path, time.Since(t0).Round(time.Millisecond))
		}
	})
}
