package app

import (
	"regexp"
	"strings"
	"testing"

	"github.com/Araryarch67/Kapro-backend/api"
)

// BASE-07: setiap rute yang terpasang harus tercantum di openapi.yaml beserta metodenya, dan sebaliknya.
func TestOpenAPISesuaiRute(t *testing.T) {
	app := New(nil, Options{JWTSecret: secret, DisableLog: true})
	spec := strings.ReplaceAll(string(api.OpenAPI), "\r\n", "\n")
	param := regexp.MustCompile(`:(\w+)`)
	documented := map[string]bool{}
	for _, r := range app.GetRoutes(true) {
		if r.Method == "HEAD" || r.Path == "/openapi.yaml" {
			continue
		}
		path := param.ReplaceAllString(r.Path, "{$1}")
		path = regexp.MustCompile(`^/api/v1/impor/\w+$`).ReplaceAllString(path, "/api/v1/impor/{jenis}")
		block := pathBlock(spec, path)
		if block == "" {
			t.Errorf("%s %s tidak ada di openapi.yaml", r.Method, path)
			continue
		}
		if !strings.Contains(block, "\n    "+strings.ToLower(r.Method)+":") {
			t.Errorf("%s %s: metode tidak didokumentasikan", r.Method, path)
		}
		documented[path] = true
	}
	for _, m := range regexp.MustCompile(`(?m)^  (/\S+):$`).FindAllStringSubmatch(spec, -1) {
		if !documented[m[1]] {
			t.Errorf("openapi.yaml mencantumkan %s yang tidak ada di router", m[1])
		}
	}
}

// pathBlock mengembalikan teks di bawah kunci path sampai path berikutnya.
func pathBlock(spec, path string) string {
	i := strings.Index(spec, "\n  "+path+":\n")
	if i < 0 {
		return ""
	}
	rest := spec[i+len(path)+4:]
	if j := regexp.MustCompile(`\n  [/a-z]`).FindStringIndex(rest); j != nil {
		rest = rest[:j[0]]
	}
	return "\n" + rest
}
