// Package benchmark mengukur running time kedua algoritma pada berbagai
// ukuran input secara terkontrol.
package benchmark

import (
	"errors"
	"fmt"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"wisata-facility-matcher/internal/matcher"
)

// Skenario pengujian (lihat README bagian 11.2).
const (
	ScenarioBest       = "best"        // teks "aaa…a", pola diawali "b"
	ScenarioWorstFixed = "worst-fixed" // teks "aaa…a", pola "aa…ab" dengan m tetap
	ScenarioWorstHalf  = "worst-half"  // teks "aaa…a", pola "aa…ab" dengan m = ⌊n/2⌋
	ScenarioReal       = "real"        // potongan gabungan deskripsi dataset
)

// Batas agar server tetap aman.
const (
	MaxN           = 20000
	MaxSizes       = 40
	MaxRepetitions = 30
	MaxPatternLen  = 1000
)

// minSampleTime: jika satu panggilan lebih cepat dari ini, fungsi dipanggil
// berulang kali dalam satu sampel lalu dirata-rata per panggilan,
// supaya resolusi timer tidak mendominasi hasil.
const minSampleTime = 2 * time.Millisecond

// maxCallsPerSample membatasi jumlah panggilan dalam satu sampel.
const maxCallsPerSample = 1_000_000

// timerResolution adalah selang waktu terkecil yang bisa dibedakan time.Now
// di perangkat ini. Di Linux biasanya di bawah 1 µs, tetapi di Windows bisa
// ratusan mikrodetik, sehingga panggilan yang sangat cepat terbaca 0.
var timerResolution = sync.OnceValue(func() time.Duration {
	best := time.Hour
	for k := 0; k < 50; k++ {
		a := time.Now()
		b := time.Now()
		for b.Sub(a) <= 0 {
			b = time.Now()
		}
		best = min(best, b.Sub(a))
	}
	return best
})

// targetSampleTime adalah lama minimal satu sampel: paling sedikit
// minSampleTime dan 20 kali resolusi timer (galat pembulatan di bawah 5%).
func targetSampleTime() time.Duration {
	return max(minSampleTime, 20*timerResolution())
}

// Config adalah pengaturan satu sesi benchmark.
type Config struct {
	Sizes        []int
	Scenario     string
	PatternLen   int    // dipakai skenario best dan worst-fixed
	Pattern      []rune // dipakai skenario real (sudah huruf kecil)
	Corpus       []rune // teks sumber skenario real
	Repetitions  int
	RunIterative bool
	RunRecursive bool
	TimeBudget   time.Duration // 0 = tanpa batas
}

// Measurement adalah hasil pengukuran untuk satu ukuran input.
type Measurement struct {
	N            int      `json:"n"`
	M            int      `json:"m"`
	Comparisons  int64    `json:"comparisons"`
	Matches      int      `json:"matches"`
	IterativeNs  *float64 `json:"iterative_ns"` // median waktu per panggilan (nanodetik)
	RecursiveNs  *float64 `json:"recursive_ns"`
	CallsPerRun  int      `json:"calls_per_sample"`
	ResultsMatch *bool    `json:"results_match"`
}

// Environment mencatat kondisi eksperimen untuk laporan.
type Environment struct {
	GoVersion string `json:"go_version"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	CPUs      int    `json:"cpus"`
}

// Report adalah hasil satu sesi benchmark.
type Report struct {
	Scenario     string        `json:"scenario"`
	Pattern      string        `json:"pattern,omitempty"`
	Repetitions  int           `json:"repetitions"`
	Measurements []Measurement `json:"measurements"`
	Environment  Environment   `json:"environment"`
	Truncated    bool          `json:"truncated"`
	Note         string        `json:"note,omitempty"`
	ElapsedMs    float64       `json:"elapsed_ms"`
}

// CurrentEnvironment mengembalikan informasi perangkat yang menjalankan benchmark.
func CurrentEnvironment() Environment {
	return Environment{
		GoVersion: runtime.Version(),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		CPUs:      runtime.NumCPU(),
	}
}

// Validate memeriksa konfigurasi.
func (c *Config) Validate() error {
	if !c.RunIterative && !c.RunRecursive {
		return errors.New("pilih minimal satu metode")
	}
	if len(c.Sizes) == 0 {
		return errors.New("ukuran input belum diisi")
	}
	if len(c.Sizes) > MaxSizes {
		return fmt.Errorf("maksimal %d ukuran input", MaxSizes)
	}
	for _, n := range c.Sizes {
		if n < 1 || n > MaxN {
			return fmt.Errorf("ukuran input harus 1 sampai %d (dapat %d)", MaxN, n)
		}
	}
	if c.Repetitions < 1 || c.Repetitions > MaxRepetitions {
		return fmt.Errorf("pengulangan harus 1 sampai %d", MaxRepetitions)
	}
	switch c.Scenario {
	case ScenarioBest, ScenarioWorstFixed:
		if c.PatternLen < 1 || c.PatternLen > MaxPatternLen {
			return fmt.Errorf("panjang pola m harus 1 sampai %d", MaxPatternLen)
		}
	case ScenarioWorstHalf:
	case ScenarioReal:
		if len(c.Pattern) == 0 {
			return errors.New("pola untuk skenario data nyata belum diisi")
		}
		if len(c.Corpus) == 0 {
			return errors.New("teks dataset tidak tersedia")
		}
	default:
		return fmt.Errorf("skenario %q tidak dikenal", c.Scenario)
	}
	return nil
}

// Generate membuat pasangan teks dan pola untuk ukuran n.
func Generate(c *Config, n int) (text, pattern []rune) {
	switch c.Scenario {
	case ScenarioBest:
		return repeat('a', n), append([]rune{'b'}, repeat('a', c.PatternLen-1)...)
	case ScenarioWorstFixed:
		return repeat('a', n), append(repeat('a', c.PatternLen-1), 'b')
	case ScenarioWorstHalf:
		m := n / 2
		if m < 1 {
			m = 1
		}
		return repeat('a', n), append(repeat('a', m-1), 'b')
	default: // ScenarioReal
		if n > len(c.Corpus) {
			n = len(c.Corpus)
		}
		return c.Corpus[:n], c.Pattern
	}
}

// Run menjalankan benchmark sesuai konfigurasi.
func Run(c Config) (Report, error) {
	if err := c.Validate(); err != nil {
		return Report{}, err
	}
	start := time.Now()
	rep := Report{
		Scenario:     c.Scenario,
		Repetitions:  c.Repetitions,
		Environment:  CurrentEnvironment(),
		Measurements: []Measurement{},
	}
	if c.Scenario == ScenarioReal {
		rep.Pattern = string(c.Pattern)
	}

	sizes := append([]int(nil), c.Sizes...)
	sort.Ints(sizes)
	sizes = unique(sizes)

	for _, n := range sizes {
		if c.TimeBudget > 0 && time.Since(start) > c.TimeBudget {
			rep.Truncated = true
			rep.Note = fmt.Sprintf("Dihentikan setelah %.0f detik agar server tidak terbebani. "+
				"Kurangi ukuran input atau pengulangan, atau jalankan go run ./cmd/benchmark.", c.TimeBudget.Seconds())
			break
		}
		text, pattern := Generate(&c, n)
		rep.Measurements = append(rep.Measurements, measureSize(c, text, pattern))
	}
	rep.ElapsedMs = float64(time.Since(start).Microseconds()) / 1000
	return rep, nil
}

func measureSize(c Config, text, pattern []rune) Measurement {
	m := Measurement{N: len(text), M: len(pattern)}
	runtime.GC() // mulai dari kondisi memori yang bersih

	var itRes, recRes matcher.Result
	itCalls, recCalls := 1, 1
	if c.RunIterative {
		itRes, itCalls = calibrate(matcher.Iterative, text, pattern)
	}
	if c.RunRecursive {
		recRes, recCalls = calibrate(matcher.Recursive, text, pattern)
	}
	calls := itCalls
	if recCalls > calls {
		calls = recCalls // kedua metode memakai jumlah panggilan yang sama per sampel
	}
	m.CallsPerRun = calls

	itSamples := make([]float64, 0, c.Repetitions)
	recSamples := make([]float64, 0, c.Repetitions)
	for r := 0; r < c.Repetitions; r++ {
		// Urutan dibalik tiap pengulangan agar tidak ada metode yang
		// selalu diuntungkan oleh cache atau frekuensi CPU.
		if r%2 == 0 {
			if c.RunIterative {
				itSamples = append(itSamples, sample(matcher.Iterative, text, pattern, calls))
			}
			if c.RunRecursive {
				recSamples = append(recSamples, sample(matcher.Recursive, text, pattern, calls))
			}
		} else {
			if c.RunRecursive {
				recSamples = append(recSamples, sample(matcher.Recursive, text, pattern, calls))
			}
			if c.RunIterative {
				itSamples = append(itSamples, sample(matcher.Iterative, text, pattern, calls))
			}
		}
	}

	if c.RunIterative {
		v := median(itSamples)
		m.IterativeNs = &v
		m.Comparisons, m.Matches = itRes.Comparisons, len(itRes.Positions)
	}
	if c.RunRecursive {
		v := median(recSamples)
		m.RecursiveNs = &v
		m.Comparisons, m.Matches = recRes.Comparisons, len(recRes.Positions)
	}
	if c.RunIterative && c.RunRecursive {
		ok := matcher.SamePositions(itRes.Positions, recRes.Positions) && itRes.Comparisons == recRes.Comparisons
		m.ResultsMatch = &ok
	}
	return m
}

// calibrate menjalankan fungsi untuk pemanasan dan verifikasi hasil,
// lalu menentukan berapa kali fungsi perlu dipanggil per sampel.
//
// Jumlah panggilan dinaikkan bertahap sampai satu sampel benar-benar
// memakan waktu targetSampleTime. Menebak dari satu panggilan saja tidak
// aman: di Windows panggilan beberapa mikrodetik terbaca 0, sehingga
// tebakan melonjak ke batas maksimum dan benchmark berjalan bermenit-menit.
func calibrate(f matcher.Func, text, pattern []rune) (matcher.Result, int) {
	res := f(text, pattern) // pemanasan: panggilan pertama sering lebih lambat
	target := targetSampleTime()
	calls := 1
	for {
		t0 := time.Now()
		for i := 0; i < calls; i++ {
			sink += f(text, pattern).Comparisons
		}
		d := time.Since(t0)
		if d >= target || calls >= maxCallsPerSample {
			return res, calls
		}
		next := calls * 2
		if d > 0 { // waktu sudah terbaca: lompat ke perkiraan jumlah yang cukup
			next = max(next, int(float64(calls)*float64(target)/float64(d)*1.2))
		}
		calls = min(next, maxCallsPerSample)
	}
}

var sink int64 // mencegah compiler membuang pemanggilan fungsi

func sample(f matcher.Func, text, pattern []rune, calls int) float64 {
	t0 := time.Now()
	for i := 0; i < calls; i++ {
		sink += f(text, pattern).Comparisons
	}
	return float64(time.Since(t0).Nanoseconds()) / float64(calls)
}

func median(xs []float64) float64 {
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	k := len(s)
	if k%2 == 1 {
		return s[k/2]
	}
	return (s[k/2-1] + s[k/2]) / 2
}

func repeat(r rune, n int) []rune {
	if n <= 0 {
		return []rune{}
	}
	return []rune(strings.Repeat(string(r), n))
}

func unique(sorted []int) []int {
	out := sorted[:0]
	for i, v := range sorted {
		if i == 0 || v != sorted[i-1] {
			out = append(out, v)
		}
	}
	return out
}

// ParseSizes mengubah teks "1, 10, 20" menjadi daftar bilangan.
func ParseSizes(s string) ([]int, error) {
	fields := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\n' })
	out := []int{}
	for _, f := range fields {
		f = strings.ReplaceAll(f, ".", "") // izinkan penulisan 10.000
		var v int
		if _, err := fmt.Sscan(f, &v); err != nil {
			return nil, fmt.Errorf("%q bukan bilangan bulat", f)
		}
		out = append(out, v)
	}
	return out, nil
}
