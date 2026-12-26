package benchmark

import "testing"

func TestGenerateComparisons(t *testing.T) {
	cases := []struct {
		scenario string
		n, m     int
		want     int64
	}{
		{ScenarioBest, 100, 6, 95},                       // n − m + 1
		{ScenarioWorstFixed, 100, 6, 95 * 6},             // (n − m + 1)·m
		{ScenarioWorstHalf, 100, 0, (100 - 50 + 1) * 50}, // m = n/2
	}
	for _, c := range cases {
		rep, err := Run(Config{
			Sizes: []int{c.n}, Scenario: c.scenario, PatternLen: c.m,
			Repetitions: 1, RunIterative: true, RunRecursive: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		got := rep.Measurements[0]
		if got.Comparisons != c.want || got.ResultsMatch == nil || !*got.ResultsMatch {
			t.Errorf("%s: perbandingan %d, seharusnya %d (cocok=%v)", c.scenario, got.Comparisons, c.want, got.ResultsMatch)
		}
	}
}

func TestRealScenarioClampsToCorpus(t *testing.T) {
	rep, err := Run(Config{
		Sizes: []int{5, 1000}, Scenario: ScenarioReal, Pattern: []rune("ab"),
		Corpus: []rune("xxabxxab"), Repetitions: 1, RunIterative: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Measurements[1].N != 8 || rep.Measurements[1].Matches != 2 || rep.Measurements[1].RecursiveNs != nil {
		t.Errorf("hasil: %+v", rep.Measurements[1])
	}
}

func TestValidate(t *testing.T) {
	bad := []Config{
		{Sizes: []int{10}, Scenario: ScenarioBest, PatternLen: 3, Repetitions: 1},                    // tanpa metode
		{Sizes: []int{0}, Scenario: ScenarioBest, PatternLen: 3, Repetitions: 1, RunIterative: true}, // n = 0
		{Sizes: []int{10}, Scenario: "x", Repetitions: 1, RunIterative: true},                        // skenario salah
		{Sizes: []int{MaxN + 1}, Scenario: ScenarioWorstHalf, Repetitions: 1, RunIterative: true},    // n terlalu besar
	}
	for i, c := range bad {
		if err := c.Validate(); err == nil {
			t.Errorf("konfigurasi %d seharusnya ditolak", i)
		}
	}
}

func TestParseSizes(t *testing.T) {
	got, err := ParseSizes("1, 10;20 10.000")
	if err != nil || len(got) != 4 || got[3] != 10000 {
		t.Errorf("hasil %v, err %v", got, err)
	}
	if _, err := ParseSizes("1, dua"); err == nil {
		t.Error("teks bukan angka seharusnya ditolak")
	}
}
