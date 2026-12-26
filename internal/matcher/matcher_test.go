package matcher

import (
	"math/rand"
	"strings"
	"testing"
)

// reference adalah pembanding sederhana memakai strings.HasPrefix,
// hanya untuk pengujian.
func reference(text, pattern string) []int {
	t, p := []rune(text), []rune(pattern)
	out := []int{}
	if len(p) == 0 {
		return out
	}
	for i := 0; i+len(p) <= len(t); i++ {
		if strings.HasPrefix(string(t[i:]), pattern) {
			out = append(out, i)
		}
	}
	return out
}

var methods = map[string]Func{
	"iteratif": Iterative,
	"rekursif": Recursive,
}

func TestKnownCases(t *testing.T) {
	cases := []struct {
		name, text, pattern string
		want                []int
	}{
		{"di awal", "parkir luas", "parkir", []int{0}},
		{"di tengah", "area parkir luas", "parkir", []int{5}},
		{"di akhir", "tersedia parkir", "parkir", []int{9}},
		{"lebih dari sekali", "parkir motor dan parkir mobil", "parkir", []int{0, 17}},
		{"tumpang tindih", "aaaa", "aa", []int{0, 1, 2}},
		{"tidak ditemukan", "pantai indah", "parkir", []int{}},
		{"m sama dengan n", "toilet", "toilet", []int{0}},
		{"m lebih dari n", "wc", "toilet", []int{}},
		{"pola kosong", "parkir", "", []int{}},
		{"teks kosong", "", "parkir", []int{}},
		{"huruf non-ASCII", "café dan café", "café", []int{0, 9}},
	}
	for name, f := range methods {
		for _, c := range cases {
			got := f([]rune(c.text), []rune(c.pattern))
			if !SamePositions(got.Positions, c.want) {
				t.Errorf("%s / %s: posisi = %v, seharusnya %v", name, c.name, got.Positions, c.want)
			}
		}
	}
}

// Contoh pada README bagian 7.
func TestReadmeExample(t *testing.T) {
	text := []rune("tersedia area parkir dan penginapan murah")
	cases := []struct {
		pattern     string
		pos         []int
		comparisons int64
	}{
		{"parkir", []int{14}, 44},
		{"penginapan", []int{25}, 42},
		{"toilet", []int{}, 37},
	}
	for name, f := range methods {
		for _, c := range cases {
			got := f(text, []rune(c.pattern))
			if !SamePositions(got.Positions, c.pos) || got.Comparisons != c.comparisons {
				t.Errorf("%s / %q: dapat %v (%d perbandingan), seharusnya %v (%d)",
					name, c.pattern, got.Positions, got.Comparisons, c.pos, c.comparisons)
			}
		}
	}
}

// Jumlah perbandingan harus sesuai rumus kasus terbaik dan terburuk.
func TestComparisonCounts(t *testing.T) {
	n, m := 1000, 6
	text := []rune(strings.Repeat("a", n))
	best := []rune("b" + strings.Repeat("a", m-1))
	worst := []rune(strings.Repeat("a", m-1) + "b")

	for name, f := range methods {
		if got := f(text, best).Comparisons; got != int64(n-m+1) {
			t.Errorf("%s terbaik: %d perbandingan, seharusnya %d", name, got, n-m+1)
		}
		if got := f(text, worst).Comparisons; got != int64((n-m+1)*m) {
			t.Errorf("%s terburuk: %d perbandingan, seharusnya %d", name, got, (n-m+1)*m)
		}
	}
}

// Iteratif dan rekursif harus selalu memberi hasil identik dengan pembanding.
func TestRandomAgainstReference(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for k := 0; k < 3000; k++ {
		text := randomString(rng, rng.Intn(40))
		pattern := randomString(rng, 1+rng.Intn(5))
		want := reference(text, pattern)
		it := Iterative([]rune(text), []rune(pattern))
		rec := Recursive([]rune(text), []rune(pattern))
		if !SamePositions(it.Positions, want) || !SamePositions(rec.Positions, want) {
			t.Fatalf("T=%q P=%q: iteratif %v, rekursif %v, seharusnya %v",
				text, pattern, it.Positions, rec.Positions, want)
		}
		if it.Comparisons != rec.Comparisons {
			t.Fatalf("T=%q P=%q: perbandingan berbeda %d vs %d", text, pattern, it.Comparisons, rec.Comparisons)
		}
	}
}

// Rekursi sedalam n = 20.000 harus tetap berjalan.
func TestRecursiveLargeInput(t *testing.T) {
	text := []rune(strings.Repeat("a", 20000))
	got := Recursive(text, []rune("aab"))
	if len(got.Positions) != 0 || got.Comparisons != int64((20000-3+1)*3) {
		t.Fatalf("hasil tidak sesuai: %d posisi, %d perbandingan", len(got.Positions), got.Comparisons)
	}
}

func TestWholeWordFilter(t *testing.T) {
	text := []rune("parkiran, parkir. diparkir parkir")
	res := Iterative(text, []rune("parkir"))
	got := WholeWordFilter(text, res.Positions, 6)
	if !SamePositions(got, []int{10, 27}) {
		t.Errorf("kata utuh = %v, seharusnya [10 27] (semua = %v)", got, res.Positions)
	}
}

func TestTrace(t *testing.T) {
	steps := Trace([]rune("abab"), []rune("ab"))
	if len(steps) != 3 || !steps[0].Matched || steps[1].Matched || steps[1].Compared != 1 || !steps[2].Matched {
		t.Errorf("trace tidak sesuai: %+v", steps)
	}
}

func randomString(rng *rand.Rand, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = "ab"[rng.Intn(2)]
	}
	return string(b)
}

// Benchmark standar Go: go test ./internal/matcher -bench=. -benchmem
func benchWorst(b *testing.B, f Func, n int) {
	text := []rune(strings.Repeat("a", n))
	pattern := []rune(strings.Repeat("a", 5) + "b")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f(text, pattern)
	}
}

func BenchmarkIterative1000(b *testing.B)  { benchWorst(b, Iterative, 1000) }
func BenchmarkRecursive1000(b *testing.B)  { benchWorst(b, Recursive, 1000) }
func BenchmarkIterative10000(b *testing.B) { benchWorst(b, Iterative, 10000) }
func BenchmarkRecursive10000(b *testing.B) { benchWorst(b, Recursive, 10000) }
