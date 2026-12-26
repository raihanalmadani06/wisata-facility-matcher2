// Package matcher berisi implementasi Naive String Matching
// dalam dua versi: iteratif dan rekursif.
//
// Notasi yang dipakai di seluruh paket:
//   - T (text)    : teks yang dicari, panjang n
//   - P (pattern) : pola yang dicari, panjang m
//
// Kedua versi bekerja pada []rune sehingga indeks mengacu pada karakter,
// bukan byte (penting untuk huruf non-ASCII seperti "é").
package matcher

import "unicode"

// Result adalah hasil pencarian.
type Result struct {
	// Positions berisi indeks awal (berbasis 0) setiap kemunculan P di T.
	Positions []int `json:"positions"`
	// Comparisons adalah jumlah perbandingan karakter T[i+j] dengan P[j].
	// Nilai ini dipakai untuk memeriksa analisis kompleksitas secara langsung,
	// tanpa dipengaruhi kecepatan perangkat.
	Comparisons int64 `json:"comparisons"`
}

// Func adalah bentuk umum fungsi pencocokan (iteratif maupun rekursif).
type Func func(text, pattern []rune) Result

// ToLowerRunes mengubah string menjadi []rune huruf kecil.
// Setiap rune dipetakan satu-satu, sehingga panjang dan indeksnya
// tetap sama dengan teks asli. Ini memudahkan penyorotan (highlight)
// pada teks asli memakai posisi hasil pencarian.
func ToLowerRunes(s string) []rune {
	r := []rune(s)
	for i, c := range r {
		r[i] = unicode.ToLower(c)
	}
	return r
}

// WholeWordFilter hanya menyisakan kemunculan yang berdiri sebagai kata utuh,
// yaitu tidak diapit huruf atau angka. Contoh: pola "parkir" pada "parkiran"
// akan dibuang. Penyaringan ini dilakukan SETELAH algoritma berjalan,
// sehingga tidak mengubah kompleksitas algoritmanya.
func WholeWordFilter(text []rune, positions []int, m int) []int {
	out := make([]int, 0, len(positions))
	for _, p := range positions {
		leftOK := p == 0 || !isWordRune(text[p-1])
		rightOK := p+m == len(text) || !isWordRune(text[p+m])
		if leftOK && rightOK {
			out = append(out, p)
		}
	}
	return out
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// SamePositions memeriksa apakah dua daftar posisi identik.
func SamePositions(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
