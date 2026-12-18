
package main

import "fmt"

const maks = 20

type Mahasiswa struct {
	Nama, NIM, Huruf string
	Tugas, UTS, UAS, Akhir float64
	Status string
}

var data [maks]Mahasiswa
var jumlah int

func hitung(i int) {
	data[i].Akhir = data[i].Tugas*0.3 + data[i].UTS*0.3 + data[i].UAS*0.4

	switch {
	case data[i].Akhir >= 85:
		data[i].Huruf = "A"
	case data[i].Akhir >= 75:
		data[i].Huruf = "B"
	case data[i].Akhir >= 65:
		data[i].Huruf = "C"
	case data[i].Akhir >= 50:
		data[i].Huruf = "D"
	default:
		data[i].Huruf = "E"
	}

	if data[i].Akhir >= 60 {
		data[i].Status = "Lulus"
	} else {
		data[i].Status = "Tidak Lulus"
	}
}

func tambah() {
	var n int

	fmt.Print("Jumlah mahasiswa yang ingin ditambahkan: ")
	fmt.Scan(&n)

	if n <= 0 || n > maks-jumlah {
		fmt.Println("Jumlah tidak valid! Maksimal 20 mahasiswa.")
		return
	}

	for i := 0; i < n; i++ {
		fmt.Println("\nMahasiswa ke-", i+1)

		fmt.Print("Nama: ")
		fmt.Scan(&data[jumlah].Nama)

		fmt.Print("NIM: ")
		fmt.Scan(&data[jumlah].NIM)

		fmt.Print("Nilai Tugas: ")
		fmt.Scan(&data[jumlah].Tugas)

		fmt.Print("Nilai UTS: ")
		fmt.Scan(&data[jumlah].UTS)

		fmt.Print("Nilai UAS: ")
		fmt.Scan(&data[jumlah].UAS)

		hitung(jumlah)
		jumlah++
	}

	fmt.Println("\nData berhasil ditambahkan!")
}

func urutkan() {
	if jumlah == 0 {
		fmt.Println("Belum ada data mahasiswa.")
		return
	}

	for i := 0; i < jumlah-1; i++ {
		for j := i+1; j < jumlah; j++ {
			if data[i].Akhir < data[j].Akhir {
				data[i], data[j] = data[j], data[i]
			}
		}
	}

	fmt.Println("\n=== PERINGKAT MAHASISWA ===")

	for i := 0; i < jumlah; i++ {
		fmt.Printf("%d. %s | NIM: %s | Nilai: %.2f | Predikat: %s\n",
			i+1, data[i].Nama, data[i].NIM,
			data[i].Akhir, data[i].Huruf)
	}
}

func statistik() {
	if jumlah == 0 {
		fmt.Println("Belum ada data mahasiswa.")
		return
	}

	var total, tertinggi, terendah float64
	var lulus int

	tertinggi = data[0].Akhir
	terendah = data[0].Akhir

	for i := 0; i < jumlah; i++ {
		total += data[i].Akhir

		if data[i].Akhir > tertinggi {
			tertinggi = data[i].Akhir
		}

		if data[i].Akhir < terendah {
			terendah = data[i].Akhir
		}

		if data[i].Status == "Lulus" {
			lulus++
		}
	}

	fmt.Println("\n=== STATISTIK MAHASISWA ===")
	fmt.Println("Jumlah mahasiswa:", jumlah)
	fmt.Printf("Rata-rata nilai: %.2f\n", total/float64(jumlah))
	fmt.Println("Nilai tertinggi:", tertinggi)
	fmt.Println("Nilai terendah:", terendah)
	fmt.Println("Jumlah lulus:", lulus)
	fmt.Println("Tidak lulus:", jumlah-lulus)
}

func predikat() {
	if jumlah == 0 {
		fmt.Println("Belum ada data mahasiswa.")
		return
	}

	fmt.Println("\n=== PREDIKAT NILAI ===")

	for i := 0; i < jumlah; i++ {
		fmt.Printf("%s | %s | Nilai: %.2f | Predikat: %s | %s\n",
			data[i].Nama, data[i].NIM,
			data[i].Akhir, data[i].Huruf, data[i].Status)
	}
}

func main() {
	var pilih int

	for {
		fmt.Println("\n=== PROGRAM NILAI MAHASISWA ===")
		fmt.Println("1. Tambah Data Mahasiswa")
		fmt.Println("2. Urutkan dan Peringkat")
		fmt.Println("3. Statistik Mahasiswa")
		fmt.Println("4. Predikat Nilai")
		fmt.Println("5. Keluar")
		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilih)

		switch pilih {
		case 1:
			tambah()
		case 2:
			urutkan()
		case 3:
			statistik()
		case 4:
			predikat()
		case 5:
			fmt.Println("Program selesai.")
			return
		default:
			fmt.Println("Pilihan tidak valid!")
		}
	}
}
