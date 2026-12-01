package proyek

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/Araryarch67/Kapro-backend/internal/models"
	"github.com/Araryarch67/Kapro-backend/internal/shared/pagination"
	"github.com/Araryarch67/Kapro-backend/internal/shared/response"
	"github.com/Araryarch67/Kapro-backend/internal/shared/validate"
	"gorm.io/gorm"
)

type katalogCursor struct {
	Urut  string `json:"u"`
	Value string `json:"v"`
	Kode  string `json:"k"`
}

var sortOptions = map[string]struct{ order, key, cmp, cast string }{
	"terbaru":    {"p.diterbitkan_pada DESC, p.kode_proyek DESC", "p.diterbitkan_pada", "<", "::timestamptz"},
	"judul":      {"p.judul ASC, p.kode_proyek ASC", "p.judul", ">", "::text"},
	"sisa_kuota": {"(p.kuota_kelompok - p.terpakai) DESC, p.kode_proyek DESC", "(p.kuota_kelompok - p.terpakai)", "<", "::int"},
}

func EscapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func NormalizeKatalog(q *KatalogQuery) (*katalogCursor, error) {
	if q.Urut == "" {
		q.Urut = "terbaru"
	}
	if _, ok := sortOptions[q.Urut]; !ok {
		return nil, response.Validation("urut tidak dikenal", map[string]string{"urut": "terbaru | judul | sisa_kuota"})
	}
	limit, ok := pagination.Limit(q.Limit, 20, 100)
	if !ok {
		return nil, response.Validation("limit harus 1–100", map[string]string{"limit": "1–100"})
	}
	q.Limit = limit
	q.Q = strings.TrimSpace(q.Q)
	if !validate.Length(q.Q, 0, 100) {
		return nil, response.Validation("q maksimal 100 karakter", map[string]string{"q": "maks. 100 karakter"})
	}
	tech := []string{}
	for _, t := range q.Teknologi {
		for _, x := range strings.Split(t, ",") {
			if x = strings.ToLower(strings.TrimSpace(x)); x != "" {
				tech = append(tech, x)
			}
		}
	}
	q.Teknologi = tech
	cur, found, err := pagination.Decode[katalogCursor](q.Cursor)
	if !found && err == nil {
		return nil, nil
	}
	if err != nil || !cur.matches(q.Urut) {
		return nil, response.Validation("cursor rusak atau tidak cocok dengan urut", map[string]string{"cursor": "tidak valid"})
	}
	return &cur, nil
}

func (c katalogCursor) matches(urut string) bool {
	if c.Urut != urut || c.Kode == "" {
		return false
	}
	switch urut {
	case "terbaru":
		_, err := time.Parse(time.RFC3339Nano, c.Value)
		return err == nil
	case "sisa_kuota":
		_, err := strconv.Atoi(c.Value)
		return err == nil
	}
	return true
}

func (s *Service) Katalog(ctx context.Context, q KatalogQuery) ([]models.Proyek, *pagination.Page, error) {
	cur, err := NormalizeKatalog(&q)
	if err != nil {
		return nil, nil, err
	}
	filtered := func() *gorm.DB {
		db := s.DB.WithContext(ctx).Table("proyek p").Where("p.status = 'terbit'")
		if len(q.Teknologi) > 0 {
			db = db.Where("p.teknologi && ?::text[]", models.TextArray(q.Teknologi))
		}
		if q.KodeMitra != "" {
			db = db.Where("p.kode_mitra = ?", q.KodeMitra)
		}
		if q.Q != "" {
			db = db.Where("(p.judul || ' ' || p.deskripsi) ILIKE ?", "%"+EscapeLike(q.Q)+"%")
		}
		return db
	}
	var total int64
	if err := filtered().Count(&total).Error; err != nil {
		return nil, nil, err
	}
	opt := sortOptions[q.Urut]
	db := filtered().Joins("JOIN mitra m ON m.kode_mitra = p.kode_mitra").
		Select("p.*, m.nama AS nama_mitra, p.kuota_kelompok - p.terpakai AS sisa_kuota")
	if cur != nil {
		db = db.Where("("+opt.key+", p.kode_proyek) "+opt.cmp+" (?"+opt.cast+", ?)", cur.Value, cur.Kode)
	}
	rows := []models.Proyek{}
	if err := db.Order(opt.order).Limit(q.Limit + 1).Scan(&rows).Error; err != nil {
		return nil, nil, err
	}
	rows, page := pagination.Trim(rows, q.Limit, total, func(last models.Proyek) string {
		var v string
		switch q.Urut {
		case "terbaru":
			v = last.DiterbitkanPada.Format(time.RFC3339Nano)
		case "judul":
			v = last.Judul
		case "sisa_kuota":
			v = strconv.Itoa(int(last.SisaKuota))
		}
		return pagination.Encode(katalogCursor{Urut: q.Urut, Value: v, Kode: last.KodeProyek})
	})
	return rows, page, nil
}
