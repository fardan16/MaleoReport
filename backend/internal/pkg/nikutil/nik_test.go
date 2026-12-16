package nikutil

import "testing"

func TestValidateNIK(t *testing.T) {
	validCases := []string{
		"7271022005980001", // Laki-laki Sulawesi Tengah
		"7271026005980002", // Perempuan (20+40=60) Sulawesi Tengah
	}
	for _, nik := range validCases {
		if _, err := Validate(nik); err != nil {
			t.Errorf("NIK %s seharusnya valid, error: %v", nik, err)
		}
	}

	invalidCases := []string{
		"12345",
		"727102200598000a",
		"9971022005980001", // Kode provinsi tidak ada
		"7200022005980001", // Kode kab 00
		"7271023205980001", // Tanggal 32
		"7271022013980001", // Bulan 13
		"7271022005980000", // Nomor urut 0000
	}
	for _, nik := range invalidCases {
		if _, err := Validate(nik); err == nil {
			t.Errorf("NIK %s seharusnya ditolak", nik)
		}
	}

	if got := Mask("7271022005980001"); got != "727102********01" {
		t.Fatalf("hasil mask salah: %s", got)
	}
	if got := ProvinceName("7271022005980001"); got != "Sulawesi Tengah" {
		t.Fatalf("nama provinsi salah: %s", got)
	}
}
