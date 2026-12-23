package main

import "fmt"

func rataRata(nilai [5]int) float64 {
	total := 0
	for _, n := range nilai {
		total += n
	}
	return float64(total) / 5
}
func jumlahRemedial(nilai [5]int) int {
	jumlah := 0
	for _, n := range nilai {
		if n < 65 {
			jumlah++
		}
	}
	return jumlah
}

func main() {
	nilai := [5]int{70, 55, 80, 60, 93}
	fmt.Printf("Rata-rata: %.2f\n", rataRata(nilai))
	fmt.Printf("Jumlah Remedial: %d\n", jumlahRemedial(nilai))

	for i, n := range nilai {
		if n < 65 {
			fmt.Printf("Nomor %d, Nilai: %d\n", i+1, n)
		}
	}
}
