# Wisata Facility Matcher

Aplikasi web untuk mendeteksi kemunculan nama fasilitas (misalnya "parkir" atau "penginapan") pada deskripsi destinasi wisata Indonesia menggunakan **Naive String Matching**, sekaligus membandingkan versi **iteratif** dan **rekursif**.

| Informasi | Keterangan |
|---|---|
| Mata kuliah | Analisis Kompleksitas Algoritma, Ganjil 2026/2027 |
| Nomor topik | 115 |
| Kelas | IF-49-12 (kode dosen: FFS) |
| Algoritma | Pencocokan String (Naive String Matching), O(n·m) |
| Domain | Pariwisata |
| Dataset | [Indonesia Tourism Destination (Kaggle)](https://www.kaggle.com/datasets/aprabowo/indonesia-tourism-destination) |

> Dokumen ini berisi desain dan cara kerja aplikasi. Lihat **bagian 14** untuk cara menjalankannya.

## Anggota

| Nama | NIM |
|---|---|
| Edelweis Celesta Venesia | 103012500376 |
| Muhammad Raehan Almadani | 103012500289 |

---

## 1. Ringkasan Proyek

### 1.1 Permasalahan

Informasi fasilitas sebuah destinasi sering hanya tersirat di dalam teks deskripsi. Membaca ratusan deskripsi satu per satu tidak praktis. Aplikasi ini mencari kata fasilitas di setiap deskripsi, lalu menampilkan destinasi yang menyebutnya beserta posisi kemunculannya.

### 1.2 Tujuan

1. Mendeteksi semua posisi kemunculan pola `P` di dalam teks `T`.
2. Mengimplementasikan Naive String Matching secara iteratif dan rekursif.
3. Membandingkan running time keduanya pada berbagai ukuran input.
4. Mencocokkan hasil pengukuran dengan kelas kompleksitas teoretis.

### 1.3 Alasan Pemilihan Algoritma

- Pola yang dicari pendek (satu nama fasilitas), sehingga pencocokan langsung sudah memadai.
- Tidak memerlukan praproses pola maupun struktur data tambahan.
- Setiap langkahnya mudah ditelusuri, baik sebagai perulangan maupun sebagai rekurensi.

### 1.4 Batasan Makna Hasil

Yang dideteksi adalah **kemunculan kata**, bukan ketersediaan fasilitas.

- Kalimat "tidak tersedia tempat parkir" tetap dihitung cocok.
- Pola `parkir` juga cocok di dalam `parkiran` atau `diparkir`.
- Deskripsi yang tidak menyebut "parkir" belum tentu berarti destinasinya tidak punya parkir.

---

## 2. Ruang Lingkup Fitur

### 2.1 Fitur wajib (sesuai ketentuan tugas)

| No | Ketentuan | Wujud di aplikasi |
|---|---|---|
| 1 | Antarmuka utama | Halaman dashboard |
| 2 | Pilihan iteratif atau rekursif | Selektor: Iteratif, Rekursif, atau Keduanya |
| 3 | Pengaturan ukuran input | Input nilai n (panjang teks) dan m (panjang pola) |
| 4 | Tabel perbandingan running time | Tabel hasil benchmark |
| 5 | Grafik running time | Grafik garis n terhadap waktu |

### 2.2 Fitur pendukung

- Pencarian fasilitas pada dataset, dengan filter kota dan kategori.
- Penyorotan (highlight) kata yang cocok pada deskripsi.
- Mode manual: pengguna memasukkan teks dan pola sendiri.
- Jumlah perbandingan karakter sebagai pelengkap data waktu.

### 2.3 Di luar ruang lingkup

- Algoritma lain seperti KMP atau Boyer-Moore.
- Pemahaman makna kalimat (negasi, sinonim).
- Akun pengguna dan database.

---

## 3. Teknologi

| Bagian | Teknologi |
|---|---|
| Algoritma dan backend | Go, `net/http` |
| Template halaman | `html/template` |
| Pembacaan dataset | `encoding/csv` |
| Frontend | HTML, CSS, JavaScript |
| Grafik | Chart.js |
| Pengujian | `testing` |

Chart.js versi 4.6.3 sudah disertakan di `static/vendor/`, sehingga grafik tetap tampil tanpa internet (berguna saat presentasi).

Stack goroutine di Go membesar otomatis (batas bawaan 1 GB pada sistem 64-bit), sehingga rekursi sedalam puluhan ribu panggilan masih aman.

---

## 4. Arsitektur

```text
Browser (HTML + CSS + JS)
  form | hasil pencarian | tabel | grafik
                 │  HTTP / JSON
                 ▼
Backend Go
  handler  ──► validasi input
  data     ──► baca CSV, normalisasi teks
  matcher  ──► iteratif | rekursif
  benchmark──► ukur waktu
```

Paket `matcher` tidak bergantung pada HTTP maupun CSV, sehingga dapat diuji sendiri.

## 5. Struktur Folder

```text
wisata-facility-matcher/
├── cmd/
│   ├── server/main.go           # menjalankan website
│   └── benchmark/main.go        # benchmark tanpa website, hasil ke CSV
├── internal/
│   ├── matcher/
│   │   ├── matcher.go           # tipe Result, huruf kecil, filter kata utuh
│   │   ├── iterative.go         # ALGORITMA ITERATIF
│   │   ├── recursive.go         # ALGORITMA REKURSIF
│   │   ├── trace.go             # langkah pergeseran untuk visualisasi
│   │   └── matcher_test.go
│   ├── benchmark/
│   │   ├── benchmark.go         # skenario, pengukuran, median
│   │   └── benchmark_test.go
│   ├── data/
│   │   ├── loader.go            # membaca dan membersihkan CSV
│   │   └── loader_test.go
│   └── handler/handler.go       # endpoint HTTP dan validasi
├── templates/index.html
├── static/
│   ├── css/style.css
│   ├── js/app.js
│   └── vendor/chart.umd.min.js
├── dataset/raw/tourism_with_id.csv
├── results/                     # hasil go run ./cmd/benchmark
├── go.mod
└── README.md
```

---

## 6. Desain Algoritma

Notasi:

- `T` = teks dengan panjang `n`
- `P` = pola dengan panjang `m`, dengan `m ≥ 1`
- Indeks dimulai dari 0
- Posisi awal yang mungkin: `0` sampai `n − m`. Jika `m > n`, hasilnya kosong.

### 6.1 Iteratif

Pola digeser satu posisi demi satu posisi. Di setiap posisi, karakter dibandingkan sampai ada yang berbeda atau seluruh pola cocok.

```text
NAIVE_ITERATIF(T, P):
    hasil = []
    for i = 0 sampai n - m:
        j = 0
        while j < m dan T[i+j] == P[j]:
            j = j + 1
        if j == m:
            tambahkan i ke hasil
    return hasil
```

### 6.2 Rekursif

Kedua perulangan diganti dengan rekursi.

```text
COCOK(i, j):                       // apakah P[j..] cocok mulai T[i+j]?
    if j == m:
        return true
    if T[i+j] != P[j]:
        return false
    return COCOK(i, j+1)

NAIVE_REKURSIF(i):                 // periksa posisi i sampai n-m
    if i > n - m:
        return
    if COCOK(i, 0):
        tambahkan i ke hasil
    NAIVE_REKURSIF(i+1)
```

### 6.3 Analisis Kompleksitas

**Iteratif.** Perulangan luar berjalan `n − m + 1` kali dan perulangan dalam paling banyak `m` kali:

```text
T(n, m) ≤ (n − m + 1) · m  =  O(n·m)
```

**Rekursif.** Misalkan `k` = banyaknya posisi awal yang tersisa (`k = n − m + 1` di awal):

```text
R(0) = c0
R(k) ≤ R(k − 1) + c · m

Substitusi:
R(k) ≤ R(k − 2) + 2·c·m
     ≤ R(k − i) + i·c·m
     ≤ c0 + c·m·k

Sehingga R = O(m · (n − m + 1)) = O(n·m)
```

| Aspek | Iteratif | Rekursif |
|---|---|---|
| Waktu, kasus terbaik | Θ(n − m + 1) | Θ(n − m + 1) |
| Waktu, kasus terburuk | Θ((n − m + 1) · m) | Θ((n − m + 1) · m) |
| Memori tambahan (di luar hasil) | O(1) | O(n) untuk call stack |

> **Penting untuk eksperimen:** jika `m` tetap (misalnya `parkir`, m = 6), waktu terburuk hanya tumbuh **linear** terhadap n. Pengaruh faktor `m` baru terlihat jika `m` ikut membesar, misalnya `m = n/2`, sehingga jumlah perbandingan mendekati `n²/4`.

---

## 7. Contoh Input dan Hasil

Contoh buatan untuk pengujian, bukan data dari dataset.

```text
T = "tersedia area parkir dan penginapan murah"   (n = 41)
```

| Pola | m | Posisi ditemukan | Jumlah perbandingan |
|---|---:|---|---:|
| `parkir` | 6 | 14 | 44 |
| `penginapan` | 10 | 25 | 42 |
| `toilet` | 6 | tidak ada | 37 |

Kedua versi harus menghasilkan posisi dan jumlah perbandingan yang sama.

---

## 8. Dataset

### 8.1 Sumber

Dataset berisi 437 destinasi wisata dari Jakarta, Yogyakarta, Semarang, Bandung, dan Surabaya. File yang dipakai adalah `tourism_with_id.csv`. Lisensi di halaman Kaggle tertulis "Data files © Original Authors". Bagian *Acknowledgements* menyatakan dataset bebas digunakan, dengan kredit kepada tim GetLoc dan rujukan ke dataset saat dipakai atau dipublikasikan.

### 8.2 Kolom yang Digunakan

| Kolom | Penggunaan |
|---|---|
| `Place_Id` | Identitas destinasi |
| `Place_Name` | Ditampilkan di hasil |
| `Description` | Teks `T` yang dicari |
| `Category` | Filter |
| `City` | Filter |

Kolom di atas sudah dicocokkan dengan pratinjau file di halaman Kaggle. File juga memuat kolom lain (misalnya `Rating`, `Time_Minutes`, `Coordinate`) yang tidak dipakai.

### 8.3 Praproses

1. Baca CSV dengan `encoding/csv` (deskripsi bisa mengandung koma dan baris baru).
2. Sebanyak 61 deskripsi berisi tulisan `\n` secara harfiah (garis miring terbalik + huruf n). Tulisan itu diganti spasi, lalu spasi berlebih dirapikan.
3. Ubah teks dan pola menjadi huruf kecil, karakter demi karakter, sehingga posisi tetap sama dengan teks asli.
4. Ubah ke `[]rune` agar indeks mengacu pada karakter, bukan byte.
5. Lewati dan catat di log baris dengan ID tidak valid, ID duplikat, atau deskripsi kosong. Pada dataset ini tidak ada baris yang dilewati.

Praproses dilakukan **di luar** pengukuran waktu.

### 8.4 Pencarian pada Dataset

- Setiap deskripsi dicari **terpisah**, sehingga tidak ada kecocokan yang melintasi dua destinasi.
- Frekuensi kata fasilitas pada 437 deskripsi (hasil pemeriksaan dataset):

| Kata | Destinasi yang menyebut | Total kemunculan |
|---|---:|---:|
| parkir | 11 | 14 |
| hotel | 11 | 26 |
| warung | 8 | 10 |
| camping | 8 | 11 |
| restoran | 7 | 8 |
| toilet | 3 | 3 |
| penginapan | 2 | 2 |
| mushola | 0 | 0 |

- `parkir` menjadi contoh utama. `mushola` tidak dipakai karena tidak muncul.
- Opsi "kata utuh" dapat ditambahkan untuk menyaring `parkiran` dan sejenisnya.

---

## 9. API Backend

| Endpoint | Fungsi |
|---|---|
| `GET /` | Halaman utama |
| `POST /api/search` | Pencarian pada teks manual |
| `POST /api/search/dataset` | Pencarian kata fasilitas pada dataset |
| `GET /api/dataset/filters` | Daftar kota dan kategori |
| `POST /api/benchmark` | Menjalankan pengukuran waktu |

Contoh request `POST /api/search` (mode manual):

```json
{
  "text": "tersedia area parkir dan penginapan murah",
  "pattern": "parkir",
  "method": "both"
}
```

Contoh response:

```json
{
  "n": 41,
  "m": 6,
  "iterative": { "positions": [14], "comparisons": 44 },
  "recursive": { "positions": [14], "comparisons": 44 },
  "results_match": true
}
```

Respons sebenarnya juga memuat `time_ns`, `segments` (potongan teks untuk highlight), dan `trace` (langkah pergeseran, hanya jika n ≤ 80).

Contoh request `POST /api/search/dataset`:

```json
{ "keyword": "parkir", "city": "", "category": "", "method": "both", "whole_word": false }
```

Contoh request `POST /api/benchmark`:

```json
{
  "sizes": [1, 10, 20, 50, 100, 200, 500, 1000, 2000, 5000, 10000],
  "scenario": "worst-fixed",
  "pattern_len": 6,
  "pattern": "parkir",
  "repetitions": 10,
  "method": "both"
}
```

`scenario` berisi `best`, `worst-fixed`, `worst-half`, atau `real`. `pattern_len` dipakai `best` dan `worst-fixed`, sedangkan `pattern` dipakai `real`.

Validasi:

| Input | Batas |
|---|---|
| Pola | 1–100 karakter, tidak boleh kosong |
| Teks mode manual | maksimal 20.000 karakter |
| Ukuran input n | 1–20.000, maksimal 40 nilai |
| Pengulangan | 1–30 |
| `method` | `iterative`, `recursive`, atau `both` |
| Lama benchmark | dihentikan setelah 60 detik, hasil yang sudah ada tetap dikirim |

---

## 10. Desain Halaman

| Tab | Isi |
|---|---|
| Ringkasan | Statistik dataset, tabel kompleksitas, sebaran destinasi per kota, cara kerja, sumber data |
| Cari Fasilitas | Kata fasilitas, filter kota dan kategori, pilihan metode, opsi kata utuh, daftar destinasi dengan highlight, waktu kedua metode |
| Mode Manual | Teks dan pola sendiri, highlight, visualisasi langkah pergeseran pola |
| Running Time | Skenario, ukuran input n, pengulangan, metode, grafik (waktu, rasio, atau jumlah perbandingan; skala linear atau log), analisis otomatis, tabel, unduh CSV |

Grafik membedakan iteratif (garis ungu utuh) dan rekursif (garis hijau putus-putus), jadi kedua metode tetap bisa dibedakan walau dicetak hitam putih. Grafik juga dilengkapi legenda, label sumbu, dan satuan waktu.

Di bawah grafik ada kartu **Analisis hasil pengukuran** yang dihitung otomatis dari data tabel:

- **Perbandingan vs rumus**: jumlah perbandingan karakter dicocokkan dengan rumus teoretis (kolom *Teoretis* di tabel). Kasus terbaik memakai n − m + 1 dan kasus terburuk memakai (n − m + 1)·m. Data nyata tidak punya satu rumus, jadi diperiksa apakah nilainya berada di antara kedua batas itu.
- **Pertumbuhan waktu**: kemiringan garis regresi log(waktu) terhadap log(n) untuk n ≥ 1.000 (atau n ≥ 100 jika titiknya kurang dari tiga), karena waktu pada n kecil didominasi biaya tetap seperti pemanggilan fungsi. Nilai sekitar 1 berarti linear dan sekitar 2 berarti kuadratik. Hasilnya dibandingkan dengan teori.
- **Rekursif dibanding iteratif**: median rasio waktu rekursif terhadap iteratif.
- **Hasil kedua metode**: apakah posisi yang ditemukan sama di semua ukuran input.

Kartu ini juga menuliskan kesimpulan singkat yang bisa dijadikan bahan bab analisis di laporan. Baris dengan n < m ditandai `*` dan diberi catatan, karena pada ukuran itu tidak ada posisi yang bisa diperiksa: waktu yang tercatat hanya biaya memanggil fungsi.

---

## 11. Rencana Benchmark

### 11.1 Ukuran Input

```text
n = 1, 10, 20, 50, 100, 200, 500, 1.000, 2.000, 5.000, 10.000
```

`n` adalah jumlah karakter. Teks berukuran n dibuat dari gabungan deskripsi (dipisah spasi) yang dipotong sepanjang n, atau dari data sintetis untuk kasus terbaik dan terburuk. Jika `n < m`, tidak ada perbandingan karakter yang dilakukan.

### 11.2 Skenario

| Skenario | Teks | Pola | Harapan |
|---|---|---|---|
| Terbaik | `aaaa…a` | diawali `b` | n − m + 1 perbandingan |
| Terburuk, m tetap | `aaaa…a` | `aaaaab` | tumbuh linear |
| Terburuk, m = ⌊n/2⌋ | `aaaa…a` | `a…ab` | tumbuh kuadratik (untuk n ≥ 2) |
| Data nyata | gabungan deskripsi | `parkir` | mendekati kasus terbaik |

### 11.3 Prosedur

1. Siapkan teks dan pola sebelum timer dimulai.
2. Gunakan input yang sama untuk kedua algoritma.
3. Untuk n kecil, jalankan berulang kali dalam satu pengukuran lalu ambil rata-rata per panggilan.
4. Ulangi pengukuran minimal 10 kali dan laporkan median.
5. Jangan sertakan waktu HTTP, pembacaan CSV, atau render grafik.
6. Catat versi Go, sistem operasi, dan spesifikasi perangkat.

---

## 12. Risiko dan Mitigasi

| Risiko | Mitigasi |
|---|---|
| Kata fasilitas jarang muncul di deskripsi | Periksa frekuensi lebih dulu, lalu pilih kata yang relevan |
| Waktu terlalu kecil untuk diukur | Ulangi pemanggilan dalam satu pengukuran |
| Grafik berfluktuasi | Median dari beberapa pengulangan, tutup aplikasi lain |
| Grafik terlihat linear padahal O(n·m) | Tambahkan skenario m = ⌊n/2⌋ |
| Rekursif lebih lambat dan boros memori | Jelaskan sebagai overhead pemanggilan fungsi dan call stack |

---

## 13. Tahapan Pengerjaan

- [x] Unduh dataset dan periksa kolom serta frekuensi kata fasilitas
- [x] Implementasi iteratif dan rekursif beserta unit test
- [x] Benchmark dan ekspor hasil ke CSV
- [x] Backend HTTP
- [x] Halaman web, tabel, dan grafik
- [ ] Jalankan benchmark final di perangkat sendiri
- [ ] Laporan dan presentasi

Unit test sudah mencakup pola di awal, di tengah, di akhir, muncul lebih dari sekali, tumpang tindih, tidak ditemukan, `m = n`, `m > n`, pola kosong, huruf non-ASCII, contoh bagian 7, rumus jumlah perbandingan, 3.000 input acak, dan rekursi sedalam n = 20.000.

## 14. Cara Menjalankan

**Persiapan (sekali saja):** pasang [Go](https://go.dev/dl/) versi 1.22 atau lebih baru, lalu cek dengan `go version`.

Semua perintah dijalankan dari folder utama proyek (`wisata-facility-matcher`). Proyek tidak memakai library luar, jadi tidak perlu `go mod init` atau `go get`.

```bash
# 1. Jalankan semua unit test
go test ./...

# 2. Jalankan website, lalu buka http://localhost:8080
go run ./cmd/server

# 3. (untuk laporan) Benchmark semua skenario tanpa website, hasil ke results/benchmark.csv
go run ./cmd/benchmark

# 4. (opsional) Benchmark standar Go
go test ./internal/matcher -bench=. -benchmem
```

Hentikan server dengan `Ctrl+C`. Jika port 8080 sudah terpakai, gunakan `go run ./cmd/server -addr :9090`.

Kesalahan yang sering terjadi:

| Pesan | Penyebab |
|---|---|
| `gagal membuka dataset` | Perintah tidak dijalankan dari folder utama proyek, atau CSV tidak ada di `dataset/raw/` |
| `go: command not found` / `'go' is not recognized` | Go belum terpasang, atau terminal belum dibuka ulang setelah pemasangan |
| `address already in use` | Port 8080 dipakai program lain. Gunakan `-addr :9090` |

**Untuk laporan:** angka benchmark tergantung perangkat. Jalankan `go run ./cmd/benchmark` di laptop sendiri dengan aplikasi lain ditutup, lalu catat versi Go, sistem operasi, dan prosesor yang tercetak di baris pertama.

---

## 15. Kesesuaian dengan Rubrik

| Komponen | Bobot | Bagian terkait |
|---|---:|---|
| Implementasi iteratif | 25% | 6.1 |
| Implementasi rekursif | 25% | 6.2 |
| Variasi ukuran input | 15% | 11.1 dan 11.2 |
| Grafik running time | 10% | 10 (tab Running Time) |
| Analisis perbandingan | 15% | 6.3, kartu analisis otomatis (bagian 10), dan hasil benchmark |
| Kualitas laporan/presentasi | 10% | 16 |

## 16. Kerangka Laporan

1. Judul: *Deteksi Nama Fasilitas pada Deskripsi Destinasi Wisata Menggunakan Naive String Matching Iteratif dan Rekursif*
2. Nama anggota
3. Deskripsi studi kasus
4. Deskripsi algoritma iteratif dan rekursif
5. Grafik perbandingan running time
6. Analisis perbandingan
7. Referensi

## 17. Yang Masih Perlu Dicek

- NIM Edelweis: README memakai 103012500376, sedangkan LMS menampilkan 1012500376. Pastikan mana yang benar.
- Deadline dan templat laporan (cek LMS).
- Kredit dataset (tim GetLoc) dicantumkan di referensi laporan.
- Angka benchmark final diambil dari perangkat kelompok dengan `go run ./cmd/benchmark` (hasil ke `results/benchmark.csv`).
