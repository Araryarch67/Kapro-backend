package preferensi

import "testing"

func TestPreferensiRequestValidate(t *testing.T) {
	if errs := (&PreferensiRequest{KodeProyek: []string{"A", "B", "C", "D"}}).Validate(); errs == nil {
		t.Error("lebih dari 3 harus ditolak")
	}
	if errs := (&PreferensiRequest{KodeProyek: []string{"A", " A"}}).Validate(); errs == nil {
		t.Error("ganda harus ditolak")
	}
	if errs := (&PreferensiRequest{KodeProyek: []string{"A", "B"}}).Validate(); errs != nil {
		t.Errorf("sah ditolak: %v", errs)
	}
}
