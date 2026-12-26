// Program server menjalankan website Wisata Facility Matcher.
//
// Jalankan dari folder utama proyek:
//
//	go run ./cmd/server
//
// lalu buka http://localhost:8080 di browser.
package main

import (
	"flag"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"wisata-facility-matcher/internal/data"
	"wisata-facility-matcher/internal/handler"
)

func main() {
	// Layanan hosting seperti Render memberi tahu port lewat variabel lingkungan PORT.
	defaultAddr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		defaultAddr = ":" + port
	}
	addr := flag.String("addr", defaultAddr, "alamat server")
	dataPath := flag.String("data", filepath.Join("dataset", "raw", "tourism_with_id.csv"), "lokasi file CSV dataset")
	templatesDir := flag.String("templates", "templates", "folder template HTML")
	staticDir := flag.String("static", "static", "folder file statis (CSS, JS)")
	flag.Parse()

	ds, err := data.Load(*dataPath)
	if err != nil {
		log.Fatalf("%v\nPastikan perintah dijalankan dari folder utama proyek dan file CSV ada di %s", err, *dataPath)
	}
	log.Printf("Dataset dimuat: %d destinasi, %d kota, %d kategori, %d karakter deskripsi",
		len(ds.Places), len(ds.Cities), len(ds.Categories), ds.TotalCharacters())
	for _, s := range ds.Skipped {
		log.Printf("Baris dilewati: %s", s)
	}

	tmpl, err := template.ParseGlob(filepath.Join(*templatesDir, "*.html"))
	if err != nil {
		log.Fatalf("gagal memuat template: %v", err)
	}

	srv := &handler.Server{DS: ds, Tmpl: tmpl}
	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           srv.Routes(*staticDir),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("Server berjalan. Buka http://localhost%s di browser (Ctrl+C untuk berhenti).", *addr)
	log.Fatal(httpServer.ListenAndServe())
}
