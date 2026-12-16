package nikutil

import (
	"errors"
	"strconv"
	"strings"
)

var provinceNames = map[string]string{
	"11": "Aceh",
	"12": "Sumatera Utara",
	"13": "Sumatera Barat",
	"14": "Riau",
	"15": "Jambi",
	"16": "Sumatera Selatan",
	"17": "Bengkulu",
	"18": "Lampung",
	"19": "Kepulauan Bangka Belitung",
	"21": "Kepulauan Riau",
	"31": "DKI Jakarta",
	"32": "Jawa Barat",
	"33": "Jawa Tengah",
	"34": "DI Yogyakarta",
	"35": "Jawa Timur",
	"36": "Banten",
	"51": "Bali",
	"52": "Nusa Tenggara Barat",
	"53": "Nusa Tenggara Timur",
	"61": "Kalimantan Barat",
	"62": "Kalimantan Tengah",
	"63": "Kalimantan Selatan",
	"64": "Kalimantan Timur",
	"65": "Kalimantan Utara",
	"71": "Sulawesi Utara",
	"72": "Sulawesi Tengah",
	"73": "Sulawesi Selatan",
	"74": "Sulawesi Tenggara",
	"75": "Gorontalo",
	"76": "Sulawesi Barat",
	"81": "Maluku",
	"82": "Maluku Utara",
	"91": "Papua",
	"92": "Papua Barat",
	"93": "Papua Selatan",
	"94": "Papua Tengah",
	"95": "Papua Pegunungan",
	"96": "Papua Barat Daya",
}

func Validate(raw string) (string, error) {
	nik := strings.TrimSpace(raw)
	if len(nik) != 16 {
		return "", errors.New("NIK harus terdiri dari tepat 16 digit angka")
	}
	for i := 0; i < len(nik); i++ {
		if nik[i] < '0' || nik[i] > '9' {
			return "", errors.New("NIK hanya boleh berisi angka")
		}
	}

	if _, ok := provinceNames[nik[0:2]]; !ok {
		return "", errors.New("kode provinsi pada NIK tidak valid")
	}
	if nik[2:4] == "00" || nik[4:6] == "00" {
		return "", errors.New("kode kabupaten/kota atau kecamatan pada NIK tidak valid")
	}

	day, _ := strconv.Atoi(nik[6:8])
	month, _ := strconv.Atoi(nik[8:10])
	if day > 40 {
		// Perempuan ditambah 40 pada digit tanggal lahir
		day -= 40
	}
	if month < 1 || month > 12 || day < 1 || day > daysInMonth(month) {
		return "", errors.New("tanggal lahir pada NIK tidak valid")
	}
	if nik[12:16] == "0000" {
		return "", errors.New("nomor urut NIK tidak valid")
	}

	return nik, nil
}

func daysInMonth(month int) int {
	switch month {
	case 2:
		return 29
	case 4, 6, 9, 11:
		return 30
	default:
		return 31
	}
}

func ProvinceName(nik string) string {
	if len(nik) < 2 {
		return ""
	}
	return provinceNames[nik[0:2]]
}

func Mask(nik string) string {
	if len(nik) != 16 {
		return ""
	}
	return nik[:6] + "********" + nik[14:]
}
