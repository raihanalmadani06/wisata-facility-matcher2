// Program benchmark menjalankan seluruh skenario pengujian tanpa website
// dan menyimpan hasilnya ke CSV untuk grafik dan laporan.
//
//	go run ./cmd/benchmark
//	go run ./cmd/benchmark -reps 15 -out results/benchmark.csv
package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"

	"wisata-facility-matcher/internal/benchmark"
	"wisata-facility-matcher/internal/data"
	"wisata-facility-matcher/internal/matcher"
)

func main() {
	dataPath := flag.String("data", filepath.Join("dataset", "raw", "tourism_with_id.csv"), "lokasi file CSV dataset")
	out := flag.String("out", filepath.Join("results", "benchmark.csv"), "file CSV hasil")
	sizesText := flag.String("sizes", "1,10,20,50,100,200,500,1000,2000,5000,10000", "daftar ukuran input n")
	reps := flag.Int("reps", 10, "jumlah pengulangan per ukuran (median dilaporkan)")
	m := flag.Int("m", 6, "panjang pola untuk skenario best dan worst-fixed")
	pattern := flag.String("pattern", "parkir", "kata untuk skenario data nyata")
	flag.Parse()

	sizes, err := benchmark.ParseSizes(*sizesText)
	if err != nil {
		log.Fatal(err)
	}
	ds, err := data.Load(*dataPath)
	if err != nil {
		log.Fatal(err)
	}

	env := benchmark.CurrentEnvironment()
	fmt.Printf("Go %s | %s/%s | %d CPU | pengulangan %d\n\n", env.GoVersion, env.OS, env.Arch, env.CPUs, *reps)

	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		log.Fatal(err)
	}
	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()
	w.Write([]string{"scenario", "n", "m", "comparisons", "matches", "iterative_ns", "recursive_ns", "results_match"})

	scenarios := []string{benchmark.ScenarioBest, benchmark.ScenarioWorstFixed, benchmark.ScenarioWorstHalf, benchmark.ScenarioReal}
	for _, sc := range scenarios {
		rep, err := benchmark.Run(benchmark.Config{
			Sizes: sizes, Scenario: sc, PatternLen: *m,
			Pattern: matcher.ToLowerRunes(*pattern), Corpus: ds.Corpus,
			Repetitions: *reps, RunIterative: true, RunRecursive: true,
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Skenario %s\n%8s %6s %12s %14s %14s %7s\n", sc, "n", "m", "perbandingan", "iteratif(µs)", "rekursif(µs)", "cocok")
		for _, x := range rep.Measurements {
			fmt.Printf("%8d %6d %12d %14.3f %14.3f %7v\n", x.N, x.M, x.Comparisons, *x.IterativeNs/1000, *x.RecursiveNs/1000, *x.ResultsMatch)
			w.Write([]string{sc, strconv.Itoa(x.N), strconv.Itoa(x.M), strconv.FormatInt(x.Comparisons, 10),
				strconv.Itoa(x.Matches), fmt.Sprintf("%.1f", *x.IterativeNs), fmt.Sprintf("%.1f", *x.RecursiveNs),
				strconv.FormatBool(*x.ResultsMatch)})
		}
		fmt.Println()
	}
	fmt.Println("Hasil disimpan di", *out)
}
