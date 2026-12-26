package matcher

// Step mencatat apa yang terjadi pada satu pergeseran pola.
type Step struct {
	Shift    int  `json:"shift"`    // posisi awal i
	Compared int  `json:"compared"` // jumlah karakter yang dibandingkan pada posisi ini
	Matched  bool `json:"matched"`  // true jika seluruh pola cocok
}

// Trace mengembalikan langkah-langkah pergeseran untuk visualisasi.
// Logikanya sama dengan Iterative; fungsi ini hanya dipakai untuk tampilan
// dan tidak ikut diukur waktunya.
func Trace(text, pattern []rune) []Step {
	n, m := len(text), len(pattern)
	steps := []Step{}
	if m == 0 || m > n {
		return steps
	}
	for i := 0; i <= n-m; i++ {
		j, compared := 0, 0
		for j < m {
			compared++
			if text[i+j] != pattern[j] {
				break
			}
			j++
		}
		steps = append(steps, Step{Shift: i, Compared: compared, Matched: j == m})
	}
	return steps
}
