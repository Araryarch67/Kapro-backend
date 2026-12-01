package models

import (
	"sync"
	"testing"
)

func TestTextArrayConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := TextArray{"go", "react"}.Value()
			if err != nil {
				t.Error(err)
				return
			}
			var got TextArray
			if err := got.Scan(v); err != nil || len(got) != 2 || got[1] != "react" {
				t.Errorf("scan %v: %v %v", v, got, err)
			}
		}()
	}
	wg.Wait()
}
