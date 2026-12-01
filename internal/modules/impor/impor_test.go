package impor

import "testing"

func TestAngkatanFromNRP(t *testing.T) {
	if a := AngkatanFromNRP("5053241013"); a == nil || *a != 2024 {
		t.Fatalf("5053241013 → %v", a)
	}
	for _, nrp := range []string{"123", "5053xx1013", ""} {
		if a := AngkatanFromNRP(nrp); a != nil {
			t.Errorf("%q seharusnya nil, dapat %d", nrp, *a)
		}
	}
}
