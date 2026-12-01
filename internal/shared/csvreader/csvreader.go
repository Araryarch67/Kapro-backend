// Package csvreader membaca berkas CSV unggahan: header persis, UTF-8 (BOM diabaikan), maks. 5 MB.
package csvreader

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"strings"

	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/gofiber/fiber/v2"
)

const MaxSize = 5 << 20

type Row struct {
	Line int // nomor baris di berkas (header = baris 1)
	Cols map[string]string
}

// Missing mengembalikan nama kolom pertama yang kosong, atau "".
func (r Row) Missing(cols ...string) string {
	for _, k := range cols {
		if r.Cols[k] == "" {
			return k
		}
	}
	return ""
}

// FromForm mengambil isi berkas dari field multipart.
func FromForm(c *fiber.Ctx, field string) ([]byte, error) {
	fh, err := c.FormFile(field)
	if err != nil {
		return nil, response.Validation("Unggah berkas CSV pada field multipart '"+field+"'", map[string]string{field: "wajib"})
	}
	if fh.Size > MaxSize {
		return nil, response.Validation("Berkas CSV maksimal 5 MB", map[string]string{field: "maks. 5 MB"})
	}
	f, err := fh.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

// Read memeriksa header (kolom wajib lalu opsional, berurutan) dan mengembalikan baris yang sudah di-trim.
func Read(data []byte, required []string, optional ...string) ([]Row, error) {
	if len(data) > MaxSize {
		return nil, response.Validation("Berkas CSV maksimal 5 MB", nil)
	}
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))))
	header, err := r.Read()
	if err != nil {
		return nil, response.Validation("Berkas CSV kosong atau rusak", nil)
	}
	for i := range header {
		header[i] = strings.ToLower(strings.TrimSpace(header[i]))
	}
	all := append(append([]string{}, required...), optional...)
	if len(header) < len(required) || len(header) > len(all) || strings.Join(header, ",") != strings.Join(all[:len(header)], ",") {
		return nil, response.Validation("Header CSV harus: "+strings.Join(required, ","), map[string]string{"header": strings.Join(header, ",")})
	}
	var rows []Row
	for line := 2; ; line++ {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, response.ValidationRows("Format CSV rusak", []response.RowError{{Line: line, Reason: err.Error()}})
		}
		row := Row{Line: line, Cols: map[string]string{}}
		for i, h := range header {
			row.Cols[h] = strings.TrimSpace(rec[i])
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return nil, response.Validation("Berkas CSV tidak berisi data", nil)
	}
	return rows, nil
}
