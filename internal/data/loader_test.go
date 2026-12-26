package data

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCleanDescription(t *testing.T) {
	got := CleanDescription(`Objek wisata di Jakarta Utara.\n\n  `)
	if got != "Objek wisata di Jakarta Utara." {
		t.Errorf("hasil = %q", got)
	}
}

func TestLoadSmallCSV(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mini.csv")
	content := "Place_Id,Place_Name,Description,Category,City,Price\n" +
		"2,Taman B,\"Ada parkir, toilet\",Taman Hiburan,Bandung,0\n" +
		"1,Pantai A,Pantai dengan area parkir,Bahari,Yogyakarta,5000\n" +
		"3,Tanpa Deskripsi,,Budaya,Jakarta,0\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	ds, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(ds.Places) != 2 || ds.Places[0].ID != 1 || len(ds.Skipped) != 1 {
		t.Fatalf("places=%d first=%d skipped=%v", len(ds.Places), ds.Places[0].ID, ds.Skipped)
	}
	if len(ds.Cities) != 2 || ds.Categories[0] != "Bahari" {
		t.Errorf("cities=%v categories=%v", ds.Cities, ds.Categories)
	}
}

// Memeriksa dataset asli jika tersedia di folder proyek.
func TestLoadRealDataset(t *testing.T) {
	path := filepath.Join("..", "..", "dataset", "raw", "tourism_with_id.csv")
	if _, err := os.Stat(path); err != nil {
		t.Skip("dataset asli belum ada di dataset/raw/")
	}
	ds, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(ds.Places) != 437 || len(ds.Cities) != 5 {
		t.Errorf("places=%d cities=%v", len(ds.Places), ds.Cities)
	}
}
