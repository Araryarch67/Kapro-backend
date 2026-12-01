package csvreader

import "testing"

func TestRead(t *testing.T) {
	cols := []string{"kode_kelompok", "nrp", "nama"}
	rows, err := Read([]byte("\xef\xbb\xbfkode_kelompok,nrp,nama,angkatan\nK1, 1 ,A,2023\nK1,2,B,\n"), cols, "angkatan")
	if err != nil || len(rows) != 2 || rows[0].Cols["nrp"] != "1" || rows[1].Line != 3 {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
	if rows[1].Missing("nama", "angkatan") != "angkatan" {
		t.Error("Missing harus melaporkan kolom kosong pertama")
	}
	if _, err := Read([]byte("kode_kelompok,nrp,nama\n"), cols); err == nil {
		t.Error("CSV tanpa data seharusnya ditolak")
	}
	if _, err := Read([]byte("nrp,kode_kelompok,nama\nx,y,z\n"), cols); err == nil {
		t.Error("urutan header salah seharusnya ditolak")
	}
	rows, err = Read([]byte("kode_kelompok,nrp,nama\nK1,1,A,lebih\nK1,2\nK1,3,C\n"), cols)
	if err != nil || len(rows) != 3 || rows[0].Problem == "" || rows[1].Problem == "" || rows[2].Problem != "" {
		t.Errorf("jumlah kolom salah harus ditandai per baris: %+v %v", rows, err)
	}
	if _, err := Read([]byte("kode_kelompok,nrp,nama\n\"rusak,1,2\n"), cols); err == nil {
		t.Error("kutip tidak tertutup seharusnya ditolak")
	}
}
