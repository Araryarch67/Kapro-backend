package csvreader

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/gofiber/fiber/v2"
)

const MaxSize = 5 << 20

type Row struct {
	Line    int
	Cols    map[string]string
	Problem string
}

func (r Row) Missing(cols ...string) string {
	for _, k := range cols {
		if r.Cols[k] == "" {
			return k
		}
	}
	return ""
}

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

func Read(data []byte, required []string, optional ...string) ([]Row, error) {
	if len(data) > MaxSize {
		return nil, response.Validation("Berkas CSV maksimal 5 MB", nil)
	}
	withoutBOM := bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	r := csv.NewReader(bytes.NewReader(withoutBOM))
	r.FieldsPerRecord = -1

	header, err := r.Read()
	if err != nil {
		return nil, response.Validation("Berkas CSV kosong atau rusak", nil)
	}
	for i := range header {
		header[i] = strings.ToLower(strings.TrimSpace(header[i]))
	}
	if !validHeader(header, required, optional) {
		return nil, response.Validation("Header CSV harus: "+strings.Join(required, ","), map[string]string{"header": strings.Join(header, ",")})
	}

	var rows []Row
	for line := 2; ; line++ {
		record, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, response.ValidationRows("Format CSV rusak", []response.RowError{{Line: line, Reason: err.Error()}})
		}
		row := Row{Line: line, Cols: map[string]string{}}
		if len(record) != len(header) {
			row.Problem = fmt.Sprintf("jumlah kolom %d, seharusnya %d", len(record), len(header))
		}
		for i, name := range header {
			if i < len(record) {
				row.Cols[name] = strings.TrimSpace(record[i])
			}
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return nil, response.Validation("Berkas CSV tidak berisi data", nil)
	}
	return rows, nil
}

func validHeader(header, required, optional []string) bool {
	allowed := append(append([]string{}, required...), optional...)
	if len(header) < len(required) || len(header) > len(allowed) {
		return false
	}
	for i, name := range header {
		if name != allowed[i] {
			return false
		}
	}
	return true
}
