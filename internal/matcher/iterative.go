package matcher

// Iterative menjalankan Naive String Matching versi iteratif.
//
// Pola digeser satu posisi demi satu posisi (perulangan luar, i = 0..n-m).
// Di setiap posisi, karakter dibandingkan dari kiri ke kanan (perulangan dalam)
// sampai ditemukan karakter yang berbeda atau seluruh pola cocok.
//
// Kompleksitas waktu:
//   - terbaik : Θ(n − m + 1)       (karakter pertama selalu langsung berbeda)
//   - terburuk: Θ((n − m + 1) · m) = O(n·m)
//
// Memori tambahan: O(1) di luar daftar hasil.
func Iterative(text, pattern []rune) Result {
	n, m := len(text), len(pattern)
	res := Result{Positions: []int{}}
	if m == 0 || m > n {
		return res
	}

	for i := 0; i <= n-m; i++ { // perulangan luar: n − m + 1 kali
		j := 0
		for j < m { // perulangan dalam: paling banyak m kali
			res.Comparisons++
			if text[i+j] != pattern[j] {
				break
			}
			j++
		}
		if j == m {
			res.Positions = append(res.Positions, i)
		}
	}
	return res
}
