package main

import "fmt"

// Latihan 1: Mencetak "Halo" sebanyak n kali
func cetakHalo(n int) {
	if n <= 0 {
		return
	}
	fmt.Println("Halo")
	cetakHalo(n - 1)
}

// Latihan 2: Penjumlahan berurutan 1 + 2 + ... + n
func jumlah(n int) int {
	if n <= 1 {
		return n
	}
	return n + jumlah(n-1)
}

// Latihan 3: Menghitung banyak digit bilangan bulat positif
func hitungDigit(n int) int {
	if n < 10 {
		return 1
	}
	return 1 + hitungDigit(n/10)
}

func main() {
	nama := "I Nyoman Ari Widyastika"
	nim := 42630012

	fmt.Println("Nama :", nama)
	fmt.Println("NIM  :", nim)

	var n1 int
	fmt.Println("\n=== Latihan 1: Cetak Halo ===")
	fmt.Print("Masukkan nilai n: ")
	fmt.Scan(&n1)
	cetakHalo(n1)

	var n2 int
	fmt.Println("\n=== Latihan 2: Penjumlahan Berurutan ===")
	fmt.Print("Masukkan nilai n: ")
	fmt.Scan(&n2)
	fmt.Printf("Hasil penjumlahan 1 sampai %d = %d\n", n2, jumlah(n2))

	var n3 int
	fmt.Println("\n=== Latihan 3: Hitung Digit ===")
	fmt.Print("Masukkan bilangan bulat positif: ")
	fmt.Scan(&n3)
	fmt.Printf("Jumlah digit dari %d = %d\n", n3, hitungDigit(n3))
}