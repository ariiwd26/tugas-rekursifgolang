package main

import "fmt"

func cetakHalo(n int) {
	if n == 0 {
		return
	}
	fmt.Println("Halo")
	cetakHalo(n - 1)
}

func main() {
	nama := "I Nyoman Ari Widyastika"
	nim := 42630012

	fmt.Println("Nama :", nama)
	fmt.Println("NIM  :", nim)
	fmt.Println("--------------------")

	var n int
	fmt.Print("Masukkan nilai n: ")
	fmt.Scan(&n)

	if n < 0 {
		fmt.Println("Input harus bilangan bulat >= 0")
		return
	}

	cetakHalo(n)
}