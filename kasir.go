package main

import "fmt"

func main() {
	var hargaBarang, uangPembeli int

	// Input harga 
	fmt.Print("Harga Barang: ")
	fmt.Scan(&hargaBarang)

	// Input uang pembeli
	fmt.Print("Uang Pembeli: ")
	fmt.Scan(&uangPembeli)

	// If-else uang cukup atau tidak 
	if uangPembeli < hargaBarang {
		kurang := hargaBarang - uangPembeli
		fmt.Printf("[SISTEM]: Transaksi Ditolak! Uang kurang %d.\n", kurang)
	} else {
		kembalian := uangPembeli - hargaBarang
		fmt.Printf("[SISTEM]: Transaksi Berhasil. Kembalian Anda: %d.\n", kembalian)
	}
}