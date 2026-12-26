package main

import "fmt"

// Aplikasi Penentuan Kelayakan Penerima Beasiswa Mahasiswa
// Kriteria: IPK, penghasilan orang tua, prestasi, jumlah tanggungan.
// Hanya memakai paket fmt.

const NMAX = 100

// ---------- pembaca angka (tanpa library tambahan) ----------

func bacaToken() string {
	var s string
	c, err := fmt.Scan(&s)
	if err != nil || c == 0 {
		panic("input habis")
	}
	return s
}

func bacaInt() int {
	for {
		s := bacaToken()
		valid := len(s) > 0 && len(s) <= 10
		neg := false
		start := 0
		if valid && s[0] == '-' {
			neg = true
			start = 1
			valid = len(s) > 1
		}
		x := 0
		for i := start; i < len(s) && valid; i++ {
			if s[i] < '0' || s[i] > '9' {
				valid = false
			} else {
				x = x*10 + int(s[i]-'0')
			}
		}
		if valid {
			if neg {
				return -x
			}
			return x
		}
		fmt.Print("Error: masukkan angka yang valid: ")
	}
}

func bacaReal() float64 {
	for {
		s := bacaToken()
		valid := len(s) > 0
		titik := 0
		digit := 0
		var hasil, pembagi float64 = 0, 1
		for i := 0; i < len(s) && valid; i++ {
			c := s[i]
			if c >= '0' && c <= '9' {
				digit++
				if titik == 0 {
					hasil = hasil*10 + float64(c-'0')
				} else {
					pembagi *= 10
					hasil += float64(c-'0') / pembagi
				}
			} else if (c == '.' || c == ',') && titik == 0 {
				titik = 1
			} else {
				valid = false
			}
		}
		if valid && digit > 0 {
			return hasil
		}
		fmt.Print("Error: masukkan angka desimal yang valid: ")
	}
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("\nInput berakhir. Program selesai.")
		}
	}()

	var nim, nama, status [NMAX]string
	var ipk, skor [NMAX]float64
	var gaji, prestasi, tingkatPrestasi, tanggungan [NMAX]int
	var n, pilihan, jml int
	var sIPK, sGaji, sPrestasi, sTanggungan int
	sudahHitung := false
	n = 0

	for {
		fmt.Println()
		fmt.Println("menu: 0=keluar 1=input data 2=hitung & seleksi")
		fmt.Print("Pilihan: ")
		pilihan = bacaInt()
		for pilihan < 0 || pilihan > 2 {
			fmt.Println("Error: Masukan harus angka 0-2")
			fmt.Print("Pilihan: ")
			pilihan = bacaInt()
		}

		if pilihan == 1 {
			if n >= NMAX {
				fmt.Println("Error: Kapasitas penuh")
			} else {
				fmt.Print("Jumlah mahasiswa yang diinput: ")
				jml = bacaInt()
				for i := 0; i < jml; i++ {
					fmt.Print("NIM: ")
					nim[n] = bacaToken()
					fmt.Print("Nama (satu kata): ")
					nama[n] = bacaToken()
					fmt.Print("IPK: ")
					ipk[n] = bacaReal()
					fmt.Print("Penghasilan ortu per bulan: ")
					gaji[n] = bacaInt()
					fmt.Println("Jumlah Prestasi:")
					fmt.Println("Note: Pilihlah prestasi tingkat tertinggi yang dimiliki")
					prestasi[n] = bacaInt()
					fmt.Println("Tingkat Prestasi (0=Tidak Ada, 1=Kampus/kab, 2=Provinsi 3=Nasional/Internasional):")
					tingkatPrestasi[n] = bacaInt()
					fmt.Print("Jumlah tanggungan: ")
					tanggungan[n] = bacaInt()
					n++
				}
				sudahHitung = false
			}
		} else if pilihan == 2 {
			if n == 0 {
				fmt.Println("Error: Belum ada data.")
			} else {
				for i := 0; i < n; i++ {
					if ipk[i] >= 3.75 {
						sIPK = 40
					} else if ipk[i] >= 3.50 {
						sIPK = 30
					} else if ipk[i] >= 3.00 {
						sIPK = 20
					} else {
						sIPK = 0
					}

					if gaji[i] <= 2000000 {
						sGaji = 30
					} else if gaji[i] <= 4000000 {
						sGaji = 20
					} else if gaji[i] <= 6000000 {
						sGaji = 10
					} else {
						sGaji = 0
					}

					if tingkatPrestasi[i] == 3 {
						sPrestasi = 15
					} else if tingkatPrestasi[i] == 2 {
						sPrestasi = 10
					} else if tingkatPrestasi[i] == 1 {
						sPrestasi = 5
					} else {
						sPrestasi = 0
					}
					if prestasi[i] >= 2 {
						sPrestasi = sPrestasi + 5
					}
					if sPrestasi > 20 {
						sPrestasi = 20
					}

					if tanggungan[i] >= 4 {
						sTanggungan = 10
					} else if tanggungan[i] >= 2 {
						sTanggungan = 7
					} else if tanggungan[i] == 1 {
						sTanggungan = 4
					} else {
						sTanggungan = 0
					}

					skor[i] = float64(sIPK + sGaji + sPrestasi + sTanggungan)

					if ipk[i] < 3.00 {
						status[i] = "TIDAK LAYAK"
					} else if skor[i] >= 70 {
						status[i] = "LAYAK"
					} else if skor[i] >= 60 {
						status[i] = "CADANGAN"
					} else {
						status[i] = "TIDAK LAYAK"
					}

					fmt.Printf("%s | Skor: %.0f | Status: %s\n", nama[i], skor[i], status[i])
				}
				sudahHitung = true
				fmt.Println("Skor dan status berhasil dihitung.")
			}
		}

		if pilihan == 0 {
			break
		}
	}
	_ = sudahHitung
}
