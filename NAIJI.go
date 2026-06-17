package main

import (
	"fmt"
	"strconv"
	"strings"
)

const NMAX = 100

type Kost struct {
	nama   string
	harga  int
	jenis  string
	lokasi string
	rating float64
}

type DaftarKost struct {
	data [NMAX]Kost
	n    int
}

func formatHarga(harga int) string {
	s := strconv.Itoa(harga)
	hasil := ""
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			hasil += ","
		}
		hasil += string(c)
	}
	return "Rp" + hasil
}

func inputKost(dk *DaftarKost) {
	var jumlah int
	fmt.Print("Masukkan jumlah kost yang ingin ditambahkan: ")
	fmt.Scan(&jumlah)

	for i := 0; i < jumlah && dk.n < NMAX; i++ {
		fmt.Printf("\n--- Data Kost ke-%d ---\n", dk.n+1)
		var k Kost
		fmt.Print("Nama Kost      : ")
		fmt.Scan(&k.nama)
		fmt.Print("Harga/Bulan    : ")
		fmt.Scan(&k.harga)
		fmt.Print("Jenis (L/P/C)  : ")
		fmt.Scan(&k.jenis)
		fmt.Print("Lokasi         : ")
		fmt.Scan(&k.lokasi)
		fmt.Print("Rating (0-5)   : ")
		fmt.Scan(&k.rating)
		dk.data[dk.n] = k
		dk.n++
	}
	fmt.Println("\n[+] Data kost berhasil ditambahkan.")
}

func tampilkanSemua(dk DaftarKost) {
	if dk.n == 0 {
		fmt.Println("Belum ada data kost.")
		return
	}
	fmt.Println("╔════╦══════════════════════╦════════════════╦═════════╦════════════════╦════════╗")
	fmt.Printf("║ %-2s ║ %-20s ║ %-14s ║ %-7s ║ %-14s ║ %-6s ║\n",
		"No", "Nama Kost", "Harga/Bln", "Jenis", "Lokasi", "Rating")
	fmt.Println("╠════╬══════════════════════╬════════════════╬═════════╬════════════════╬════════╣")
	for i := 0; i < dk.n; i++ {
		k := dk.data[i]
		fmt.Printf("║ %-2d ║ %-20s ║ %-14s ║ %-7s ║ %-14s ║ %-6.1f ║\n",
			i+1, k.nama, formatHarga(k.harga), jenisLabel(k.jenis), k.lokasi, k.rating)
	}
	fmt.Println("╚════╩══════════════════════╩════════════════╩═════════╩════════════════╩════════╝")
}

func tampilkanSatu(k Kost) {
	fmt.Println("╔══════════════════════════════════════╗")
	fmt.Println("║           Detail Kost                ║")
	fmt.Println("╠══════════════════════════════════════╣")
	fmt.Printf("║ Nama    : %-27s║\n", k.nama)
	fmt.Printf("║ Harga   : %-27s║\n", formatHarga(k.harga)+"/bulan")
	fmt.Printf("║ Jenis   : %-27s║\n", jenisLabel(k.jenis))
	fmt.Printf("║ Lokasi  : %-27s║\n", k.lokasi)
	fmt.Printf("║ Rating  : %-27s║\n", fmt.Sprintf("%.1f / 5.0", k.rating))
	fmt.Println("╚══════════════════════════════════════╝")
}

func jenisLabel(kode string) string {
	if kode == "L" {
		return "Putra"
	} else if kode == "P" {
		return "Putri"
	}
	return "Campur"
}

func faktorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * faktorial(n-1)
}

func totalHargaRekursif(dk DaftarKost, idx int) int {
	if idx >= dk.n {
		return 0
	}
	return dk.data[idx].harga + totalHargaRekursif(dk, idx+1)
}

func jumlahRatingRekursif(dk DaftarKost, idx int) float64 {
	if idx >= dk.n {
		return 0
	}
	return dk.data[idx].rating + jumlahRatingRekursif(dk, idx+1)
}

func cariTermurah(dk DaftarKost) (Kost, int) {
	if dk.n == 0 {
		return Kost{}, -1
	}
	idxMin := 0
	for i := 1; i < dk.n; i++ {
		if dk.data[i].harga < dk.data[idxMin].harga {
			idxMin = i
		}
	}
	return dk.data[idxMin], idxMin
}

func cariTermahal(dk DaftarKost) (Kost, int) {
	if dk.n == 0 {
		return Kost{}, -1
	}
	idxMax := 0
	for i := 1; i < dk.n; i++ {
		if dk.data[i].harga > dk.data[idxMax].harga {
			idxMax = i
		}
	}
	return dk.data[idxMax], idxMax
}

func cariRatingTertinggi(dk DaftarKost) (Kost, int) {
	if dk.n == 0 {
		return Kost{}, -1
	}
	idxMax := 0
	for i := 1; i < dk.n; i++ {
		if dk.data[i].rating > dk.data[idxMax].rating {
			idxMax = i
		}
	}
	return dk.data[idxMax], idxMax
}

func sequentialSearchNama(dk DaftarKost, target string) int {
	for i := 0; i < dk.n; i++ {
		if dk.data[i].nama == target {
			return i
		}
	}
	return -1
}

func sequentialSearchJenis(dk DaftarKost, jenis string) {
	ditemukan := false
	fmt.Printf("\nDaftar kost tipe %s:\n", jenisLabel(jenis))
	for i := 0; i < dk.n; i++ {
		if dk.data[i].jenis == jenis {
			tampilkanSatu(dk.data[i])
			ditemukan = true
		}
	}
	if !ditemukan {
		fmt.Println("Tidak ada kost dengan tipe tersebut.")
	}
}

func selectionSortHarga(dk *DaftarKost) {
	for i := 0; i < dk.n-1; i++ {
		idxMin := i
		for j := i + 1; j < dk.n; j++ {
			if dk.data[j].harga < dk.data[idxMin].harga {
				idxMin = j
			}
		}
		if idxMin != i {
			dk.data[i], dk.data[idxMin] = dk.data[idxMin], dk.data[i]
		}
	}
}

func insertionSortRating(dk *DaftarKost) {
	for i := 1; i < dk.n; i++ {
		key := dk.data[i]
		j := i - 1
		for j >= 0 && (dk.data[j].rating < key.rating ||
			(dk.data[j].rating == key.rating && dk.data[j].harga > key.harga)) {
			dk.data[j+1] = dk.data[j]
			j--
		}
		dk.data[j+1] = key
	}
}

func binarySearchHarga(dk DaftarKost, target int) int {
	kiri := 0
	kanan := dk.n - 1
	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		if dk.data[tengah].harga == target {
			return tengah
		} else if dk.data[tengah].harga < target {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

func menuUtama() {
	fmt.Println("\n╔════════════════════════════════════════════╗")
	fmt.Println("║        NAIJI KOST FINDER - Bandung         ║")
	fmt.Println("╠════════════════════════════════════════════╣")
	fmt.Println("║  1. Input Data Kost                        ║")
	fmt.Println("║  2. Tampilkan Semua Kost                   ║")
	fmt.Println("║  3. Cari Kost (Nama Kost)                  ║")
	fmt.Println("║  4. Tipe Kos (Putra/Putri/Campur)          ║")
	fmt.Println("║  5. Cari Harga Kost yang Diinginkan        ║")
	fmt.Println("║  6. Sortir Harga Kost dari yang Terendah   ║")
	fmt.Println("║  7. Sortir Rating Tertinggi                ║")
	fmt.Println("║  8. Harga Tertinggi/Terendah & Rating      ║")
	fmt.Println("║  9. Statistik Kost Naiji                   ║")
	fmt.Println("║  0. Keluar                                 ║")
	fmt.Println("╚════════════════════════════════════════════╝")
	fmt.Print("Pilih menu: ")
}

func isiDataAwal(dk *DaftarKost) {
	sampel := [10]Kost{
		{"KostMelati", 800000, "P", "Dago", 4.5},
		{"KostAlfath", 600000, "L", "Cibeunying", 3.8},
		{"KostBougenvil", 1200000, "C", "Buahbatu", 4.7},
		{"KostCempaka", 750000, "P", "Antapani", 4.2},
		{"KostDelima", 500000, "L", "Gedebage", 3.5},
		{"KostElora", 950000, "C", "Setiabudhi", 4.6},
		{"KostFirdaus", 650000, "L", "Sukajadi", 3.9},
		{"KostGaruda", 1100000, "C", "Pasteur", 4.3},
		{"KostHarmoni", 700000, "P", "Neglasari", 4.0},
		{"KostIndah", 850000, "P", "Dago", 4.8},
	}
	for i := 0; i < 10; i++ {
		dk.data[i] = sampel[i]
	}
	dk.n = 10
	fmt.Println("[+] 10 data kost sampel berhasil dimuat.")
}

func tampilkanStatistik(dk DaftarKost) {
	totalHarga := totalHargaRekursif(dk, 0)
	totalRating := jumlahRatingRekursif(dk, 0)
	rataHarga := totalHarga / dk.n
	rataRating := totalRating / float64(dk.n)
	k1, _ := cariTermurah(dk)
	k2, _ := cariTermahal(dk)
	k3, _ := cariRatingTertinggi(dk)

	batas := strings.Repeat("═", 42)
	fmt.Println("╔" + batas + "╗")
	fmt.Println("║          Statistik Kost Naiji            ║")
	fmt.Println("╠" + batas + "╣")
	fmt.Printf("║ Jumlah Kost Terdaftar : %-17d║\n", dk.n)
	fmt.Printf("║ Total Pendapatan      : %-17s║\n", formatHarga(totalHarga)+"/bln")
	fmt.Printf("║ Rata-rata Harga       : %-17s║\n", formatHarga(rataHarga)+"/bln")
	fmt.Printf("║ Rata-rata Rating      : %-17s║\n", fmt.Sprintf("%.2f / 5.0", rataRating))
	fmt.Println("╠" + batas + "╣")
	fmt.Printf("║ Kost Termurah         : %-17s║\n", k1.nama)
	fmt.Printf("║   Harga               : %-17s║\n", formatHarga(k1.harga)+"/bln")
	fmt.Println("╠" + batas + "╣")
	fmt.Printf("║ Kost Termahal         : %-17s║\n", k2.nama)
	fmt.Printf("║   Harga               : %-17s║\n", formatHarga(k2.harga)+"/bln")
	fmt.Println("╠" + batas + "╣")
	fmt.Printf("║ Rating Terbaik        : %-17s║\n", k3.nama)
	fmt.Printf("║   Rating              : %-17s║\n", fmt.Sprintf("%.1f / 5.0", k3.rating))
	fmt.Println("╚" + batas + "╝")
}

func main() {
	var dk DaftarKost
	var pilihan int

	fmt.Println("Selamat datang di Naiji Kost Finder!")
	fmt.Print("Muat data sampel otomatis? (1=Ya / 0=Tidak): ")
	var loadSampel int
	fmt.Scan(&loadSampel)
	if loadSampel == 1 {
		isiDataAwal(&dk)
	}

	for {
		menuUtama()
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			inputKost(&dk)

		case 2:
			tampilkanSemua(dk)

		case 3:
			var nama string
			fmt.Print("Masukkan nama kost yang dicari: ")
			fmt.Scan(&nama)
			idx := sequentialSearchNama(dk, nama)
			if idx == -1 {
				fmt.Println("[-] Kost tidak ditemukan.")
			} else {
				fmt.Println("[+] Kost ditemukan!")
				tampilkanSatu(dk.data[idx])
			}

		case 4:
			var jenis string
			fmt.Print("Masukkan tipe kost (L=Putra / P=Putri / C=Campur): ")
			fmt.Scan(&jenis)
			sequentialSearchJenis(dk, jenis)

		case 5:
			selectionSortHarga(&dk)
			var harga int
			fmt.Print("Masukkan harga kost yang dicari: ")
			fmt.Scan(&harga)
			idx := binarySearchHarga(dk, harga)
			if idx == -1 {
				fmt.Println("[-] Kost dengan harga tersebut tidak ditemukan.")
			} else {
				fmt.Println("[+] Kost ditemukan!")
				tampilkanSatu(dk.data[idx])
			}

		case 6:
			selectionSortHarga(&dk)
			fmt.Println("[+] Kost berhasil diurutkan dari harga terendah.")
			tampilkanSemua(dk)

		case 7:
			insertionSortRating(&dk)
			fmt.Println("[+] Kost berhasil diurutkan dari rating tertinggi.")
			tampilkanSemua(dk)

		case 8:
			k1, i1 := cariTermurah(dk)
			k2, i2 := cariTermahal(dk)
			k3, i3 := cariRatingTertinggi(dk)
			if i1 >= 0 {
				fmt.Println("\n[ HARGA TERENDAH ]")
				tampilkanSatu(k1)
			}
			if i2 >= 0 {
				fmt.Println("\n[ HARGA TERTINGGI ]")
				tampilkanSatu(k2)
			}
			if i3 >= 0 {
				fmt.Println("\n[ RATING TERTINGGI ]")
				tampilkanSatu(k3)
			}

		case 9:
			if dk.n == 0 {
				fmt.Println("Belum ada data kost.")
			} else {
				tampilkanStatistik(dk)
			}

		case 0:
			fmt.Println("Terima kasih telah menggunakan Naiji Kost Finder. Sampai jumpa!")
			return

		default:
			fmt.Println("[-] Pilihan tidak valid.")
		}
	}
}
