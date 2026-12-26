package matcher

// Recursive menjalankan Naive String Matching versi rekursif.
//
// Kedua perulangan pada versi iteratif diganti dengan dua fungsi rekursif:
//
//	cocok(i, j)  : apakah P[j..m-1] cocok dengan T mulai posisi i+j?
//	               (pengganti perulangan dalam)
//	telusuri(i)  : periksa posisi awal i, lalu lanjut ke i+1
//	               (pengganti perulangan luar)
//
// Relasi rekurens, dengan k = banyaknya posisi awal yang tersisa:
//
//	R(0) = c0
//	R(k) ≤ R(k−1) + c·m   →   R(k) = O(k·m) = O((n − m + 1)·m) = O(n·m)
//
// Kompleksitas waktunya sama dengan versi iteratif, tetapi setiap langkah
// berupa pemanggilan fungsi. Kedalaman rekursi mencapai (n − m + 1) + m,
// sehingga memori tambahan untuk call stack adalah O(n).
// Di Go, stack goroutine membesar otomatis, sehingga n = 10.000 tetap aman.
func Recursive(text, pattern []rune) Result {
	s := recursiveSearch{
		text:    text,
		pattern: pattern,
		n:       len(text),
		m:       len(pattern),
		res:     Result{Positions: []int{}},
	}
	if s.m == 0 || s.m > s.n {
		return s.res
	}
	s.scan(0)
	return s.res
}

// recursiveSearch menyimpan data bersama agar parameter fungsi rekursif
// cukup indeks i dan j saja.
type recursiveSearch struct {
	text, pattern []rune
	n, m          int
	res           Result
}

// match adalah pengganti perulangan dalam.
func (s *recursiveSearch) match(i, j int) bool {
	if j == s.m { // basis: seluruh pola sudah cocok
		return true
	}
	s.res.Comparisons++
	if s.text[i+j] != s.pattern[j] { // basis: ada karakter yang berbeda
		return false
	}
	return s.match(i, j+1) // langkah rekursif: karakter berikutnya
}

// scan adalah pengganti perulangan luar.
func (s *recursiveSearch) scan(i int) {
	if i > s.n-s.m { // basis: tidak ada posisi awal tersisa
		return
	}
	if s.match(i, 0) {
		s.res.Positions = append(s.res.Positions, i)
	}
	s.scan(i + 1) // langkah rekursif: geser pola satu posisi
}
