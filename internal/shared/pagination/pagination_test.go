package pagination

import "testing"

func TestCursorRoundTrip(t *testing.T) {
	type pos struct{ K string }
	got, ok, err := Decode[pos](Encode(pos{K: "PRJ-1"}))
	if err != nil || !ok || got.K != "PRJ-1" {
		t.Fatalf("got=%v ok=%v err=%v", got, ok, err)
	}
	if _, ok, err := Decode[pos](""); ok || err != nil {
		t.Fatal("cursor kosong = halaman pertama")
	}
	if _, _, err := Decode[pos]("%%%"); err == nil {
		t.Fatal("cursor rusak harus error")
	}
}

func TestLimitDanTrim(t *testing.T) {
	if n, ok := Limit(0, 20, 100); n != 20 || !ok {
		t.Fatal("bawaan")
	}
	if _, ok := Limit(101, 20, 100); ok {
		t.Fatal("melebihi maks")
	}
	rows, page := Trim([]int{1, 2, 3}, 2, 10, func(last int) string { return Encode(last) })
	if len(rows) != 2 || page.NextCursor == nil || page.Total != 10 {
		t.Fatalf("rows=%v page=%+v", rows, page)
	}
	if _, page := Trim([]int{1}, 2, 1, func(int) string { return "x" }); page.NextCursor != nil {
		t.Fatal("halaman terakhir tidak punya cursor berikut")
	}
}
