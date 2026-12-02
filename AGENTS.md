# Edinim — ajan notları

Bu repo, AKİS'in yanında çalışan **bağımsız delil edinme motorunu** barındırır.
Bu dosya gelecek ajanlar için kısa ve güncel bağlamdır.

## Durum

| | |
|---|---|
| Sürüm | **v0.2.2** (Windows Tier 1) |
| Testler | `go test ./...` yeşil; CI Ubuntu/Windows/macOS + `-race`; `windows-e2e` VHD yeşil |
| Hazır | Windows cihaz, salt-okunur + doğrulama, Tier 1 kopya, SHA-256, manifest v2/v1, `disk.json`, ZIP, `verify`, USB VID/PID |
| Eksik | Tier 2 (tam imaj), Linux/macOS, GUI, kod imzalama |
| Saha testi | **2026-12-02 gerçek USB ile geçti** (v0.2.2) |
| Devir | [`docs/DEVIR_NOTU.md`](docs/DEVIR_NOTU.md) |

## Değişmez ürün kuralları

- **Kaynağa yazılmaz.** Salt-okunur doğrulanmadan edinme başlamaz.
- **Sistem/boot diski reddedilir.** Kaynak seçimi iki onay ister.
- **Uydurma yok.** Okunamayan model/seri/etiket/VID-PID boş kalır.
- **Sessiz hata yok.** Hata kullanıcıya ve hash zincirli günlüğe yazılır.
- **E-imza üretilmez; UYAP'a gönderim yapılmaz.**
- **Telemetri yok.** Ağ çağrısı yalnız güncelleme için ve kullanıcı onayıyla olabilir.
- **Rapor ürün adı taşımaz;** araç adı ve sürümü manifestte sabittir.
- **Doğrulanmayan paket "doğrulandı" sayılmaz.**

## Değişmez teknik kurallar

- Go 1.23+; `gofmt`, `go vet`, `go test` zorunlu.
- **Stdlib önceliği**; yeni bağımlılık gerekçelendirilir ve `go.sum`'a işlenir.
- Platforma özgü kod **build tag** ile ayrılır (`device_windows.go`, `device_linux.go`, `device_darwin.go`).
- `cgo` varsayılan kapalı; zorunluysa ADR yazılır.
- Hatalar `%w` ile sarılır; `errors.Is` ile sınanır.
- Uzun işler `context.Context` ile iptal edilebilir.
- **Birim testi olmayan iş bitmiş sayılmaz.** Güvenlik kuralı eklenirse testi de eklenir.
- Mesajlar Türkçe, commit'ler tek konu.

## Komutlar

```bash
gofmt -l .          # boş olmalı
go vet ./...
go test ./...
go build ./...
go run ./cmd/edinim version
go run ./cmd/edinim verify testdata/manifest.example.json
```

## Dosya haritası

| Yol | Ne |
|---|---|
| `cmd/edinim/` | giriş noktası |
| `internal/manifest/` | v2 şema + doğrulama + atomik yazma |
| `internal/delilv1/` | v1 uyum katmanı |
| `internal/logchain/` | hash zinciri |
| `internal/hash/` | SHA-256 |
| `internal/device/` | ortam modeli + güvenlik |
| `internal/readonly/` | salt-okunur sözleşmesi |
| `internal/imaging/` | edinme planı/sonucu |
| `docs/` | PRD, mimari, manifest, güvenlik, test, yol haritası |

## "Bitti" tanımı

- `gofmt -l .` boş, `go vet ./...` temiz, `go test ./...` yeşil.
- Yeni davranış için **önce kıran test** yazıldı.
- Manifest değiştiyse `docs/MANIFEST.md` ve `internal/delilv1` birlikte güncellendi.
- Güvenlik kuralı değiştiyse `docs/SECURITY.md` güncellendi.
- Hata yolları sessiz değil; kullanıcı ne yapacağını görüyor.
- Commit Türkçe ve tek konu.

## Sıradaki iş

`docs/DEVIR_NOTU.md` → “Sıradaki işler”. Öncelik: **Tier 2 tam imaj**.
Ardından GUI ön inceleme/envanter fikri ve Linux/macOS. Ayrıntılı kabul
ölçütleri `docs/PRD.md` ve `docs/ROADMAP.md` içinde.
