# E10 — Deploy VPS

- URL publik: `http://77.216.195.90:8105`
- Health: `GET /healthz` → `200 {"status":"ok"}`
- OpenAPI: `GET /openapi.yaml`
- Environment Bruno: `docs/bruno/environments/Produksi.bru` (`baseUrl` = URL publik)

## Verifikasi

```bash
curl -s http://77.216.195.90:8105/healthz
curl -s -o /dev/null -w "%{http_code}" http://77.216.195.90:8105/openapi.yaml
```

Login koordinator (dari luar VPS) memakai akun yang dibuat lewat `KOORDINATOR_PASSWORD` (bukan seed demo). Data awal diisi lewat impor CSV (`docs/bruno/contoh/`).
