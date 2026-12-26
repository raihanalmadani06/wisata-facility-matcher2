// Package data membaca dan menyiapkan Indonesia Tourism Destination Dataset
// (Kaggle: aprabowo/indonesia-tourism-destination, file tourism_with_id.csv).
package data

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"wisata-facility-matcher/internal/matcher"
)

// Place adalah satu destinasi wisata.
type Place struct {
	ID          int
	Name        string
	Category    string
	City        string
	Description string // deskripsi yang sudah dibersihkan
	Original    []rune // Description dalam bentuk rune, untuk ditampilkan
	Lower       []rune // Description huruf kecil, teks T untuk pencarian
}

// Dataset berisi seluruh destinasi dan data turunannya.
type Dataset struct {
	Path       string
	Places     []Place
	Cities     []string
	Categories []string
	// Corpus adalah gabungan seluruh deskripsi (huruf kecil, dipisah satu spasi).
	// Dipakai sebagai teks "data nyata" pada benchmark agar n bisa diatur bebas.
	Corpus []rune
	// Skipped berisi catatan baris yang dilewati beserta alasannya.
	Skipped []string
}

var requiredColumns = []string{"Place_Id", "Place_Name", "Description", "Category", "City"}

// Load membaca file CSV dan memvalidasi kolom yang dibutuhkan.
func Load(path string) (*Dataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka dataset %q: %w", path, err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1 // jumlah kolom per baris tidak dipaksa sama

	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("gagal membaca header CSV: %w", err)
	}
	col := map[string]int{}
	for i, h := range header {
		col[strings.TrimPrefix(strings.TrimSpace(h), "\ufeff")] = i
	}
	for _, name := range requiredColumns {
		if _, ok := col[name]; !ok {
			return nil, fmt.Errorf("kolom wajib %q tidak ditemukan di %s", name, path)
		}
	}

	ds := &Dataset{Path: path}
	cities, categories := map[string]bool{}, map[string]bool{}
	seen := map[int]bool{}
	line := 1

	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		line++
		if err != nil {
			return nil, fmt.Errorf("baris %d: %w", line, err)
		}
		get := func(name string) string {
			i := col[name]
			if i >= len(rec) {
				return ""
			}
			return strings.TrimSpace(rec[i])
		}

		id, err := strconv.Atoi(get("Place_Id"))
		if err != nil {
			ds.Skipped = append(ds.Skipped, fmt.Sprintf("baris %d: Place_Id tidak valid", line))
			continue
		}
		if seen[id] {
			ds.Skipped = append(ds.Skipped, fmt.Sprintf("baris %d: Place_Id %d duplikat", line, id))
			continue
		}
		desc := CleanDescription(get("Description"))
		if desc == "" || get("Place_Name") == "" {
			ds.Skipped = append(ds.Skipped, fmt.Sprintf("baris %d: nama atau deskripsi kosong", line))
			continue
		}
		seen[id] = true

		p := Place{
			ID:          id,
			Name:        get("Place_Name"),
			Category:    get("Category"),
			City:        get("City"),
			Description: desc,
			Original:    []rune(desc),
			Lower:       matcher.ToLowerRunes(desc),
		}
		ds.Places = append(ds.Places, p)
		cities[p.City] = true
		categories[p.Category] = true
	}

	if len(ds.Places) == 0 {
		return nil, fmt.Errorf("dataset %s tidak berisi destinasi yang valid", path)
	}
	sort.Slice(ds.Places, func(i, j int) bool { return ds.Places[i].ID < ds.Places[j].ID })
	ds.Cities = sortedKeys(cities)
	ds.Categories = sortedKeys(categories)

	parts := make([]string, len(ds.Places))
	for i, p := range ds.Places {
		parts[i] = p.Description
	}
	ds.Corpus = matcher.ToLowerRunes(strings.Join(parts, " "))
	return ds, nil
}

// CleanDescription merapikan teks deskripsi.
// Sebagian deskripsi di dataset berisi tulisan "\n" secara harfiah
// (garis miring terbalik + huruf n), bukan baris baru. Tulisan itu diganti spasi,
// lalu spasi berlebih dirapikan.
func CleanDescription(s string) string {
	s = strings.ReplaceAll(s, `\n`, " ")
	return strings.Join(strings.Fields(s), " ")
}

// TotalCharacters menghitung jumlah karakter seluruh deskripsi.
func (d *Dataset) TotalCharacters() int {
	total := 0
	for _, p := range d.Places {
		total += len(p.Original)
	}
	return total
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		if k != "" {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
