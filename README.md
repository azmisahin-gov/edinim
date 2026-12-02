# Edinim — adli delil edinme motoru

[![CI](https://github.com/azmisahin-gov/edinim/actions/workflows/ci.yml/badge.svg)](https://github.com/azmisahin-gov/edinim/actions/workflows/ci.yml)

USB, SD kart ve harici disklerden **delil edinme** için bağımsız, tek dosya,
çapraz platform motor. AKİS'in (bilirkişi raporlama uygulaması) yanında çalışır;
tarayıcıdan bağımsızdır ve hiçbir veriyi dışarı göndermez.

> **Durum: v0.2.2 — Windows Tier 1.** Cihaz numaralandırma, salt-okunur
> doğrulama, mantıksal dosya kopyası, SHA-256, manifest v2 + AKİS uyumlu v1,
> `disk.json`, hash zincirli günlük ve `verify` hazır. **Tier 2 (tam imaj) ve
> Linux/macOS henüz yok.** **Saha testi: 2026-12-02 gerçek USB ile geçti.** Yol haritası: [`docs/ROADMAP.md`](docs/ROADMAP.md).

## Neden ayrı araç?

Tarayıcı USB'yi göremez; delil edinme işletim sistemi düzeyinde, yükseltilmiş
yetkiyle ve denetlenebilir biçimde yapılmalıdır. AKİS yalnız paketi **doğrular
ve rapora yazar**. Bu ayrım, "sunucu yok / tarayıcıda çalışır" ilkesini bozmaz.

## Kapsam

| Kademe | Ne yapar | Durum |
|---|---|---|
| **Tier 1** | Mantıksal dosya kopyası + dosya SHA-256 | Planlı |
| **Tier 2** | Tam aygıt imajı (ham `.dd` veya sıkıştırılmış) + bozuk sektör haritası | Planlı |
| **Doğrulama** | Manifest + hash zinciri + dosya özetleri | **Hazır** (`verify`) |

Öncelik **Windows**; ardından Linux ve macOS. Ayrıntı: [`docs/PRD.md`](docs/PRD.md).

## Değişmez ilkeler

- **Kaynağa yazılmaz.** Salt-okunur doğrulanmadan edinme başlamaz.
- **Sistem/boot diski reddedilir.** Yanlış disk seçimi engellenir.
- **Ölçülmeyen değer yazılmaz.** Okunamayan kimlik/etiket uydurulmaz.
- **Sessiz hata yok.** Her hata kullanıcıya ve işlem günlüğüne yazılır.
- **E-imza üretilmez, UYAP'a gönderim yapılmaz.** Araç yalnız paket üretir.
- **Telemetri yok.** Dosyalar ve kimlik bilgileri makineden çıkmaz.
- **Araç sürümü sabittir.** Rapor, manifestteki ad + sürümü aynen yazar.

## Hızlı başlangıç

Gereksinim: Go 1.23+.

```bash
go build ./...
go test ./...
go run ./cmd/edinim version
go run ./cmd/edinim verify testdata/manifest.example.json
```

Örnek çıktı:

```
Edinim 0.1.0 (commit dev, unknown)
DOĞRULANDI: testdata/manifest.example.json (1 dosya, 5 günlük kaydı)
```

## Depo haritası

| Yol | Ne |
|---|---|
| `cmd/edinim/` | Komut giriş noktası |
| `internal/manifest/` | Manifest v2 şeması, doğrulama, atomik yazma |
| `internal/delilv1/` | AKİS'in okuduğu v1 şemasına uyum katmanı |
| `internal/logchain/` | Hash zincirli işlem günlüğü |
| `internal/hash/` | Akış hâlinde SHA-256 |
| `internal/device/` | Ortam tanımı ve güvenlik kuralları (platform katmanı eklenecek) |
| `internal/readonly/` | Salt-okunur koruma sözleşmesi |
| `internal/imaging/` | Edinme planı/sonucu (motor eklenecek) |
| `docs/` | PRD, mimari, manifest, güvenlik, test, yol haritası, devir |
| `testdata/` | Kurgusal örnek manifest |

## Belgeler

- [`docs/PRD.md`](docs/PRD.md) — ürün gereksinimleri ve kabul ölçütleri
- [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) — katmanlar, veri akışı, platform API'leri
- [`docs/MANIFEST.md`](docs/MANIFEST.md) — manifest v2 ve hash zinciri
- [`docs/SECURITY.md`](docs/SECURITY.md) — tehdit modeli ve güvenlik kuralları
- [`docs/TESTING.md`](docs/TESTING.md) — test matrisi ve adli doğrulama
- [`docs/ROADMAP.md`](docs/ROADMAP.md) — fazlar
- [`docs/DEVIR_NOTU.md`](docs/DEVIR_NOTU.md) — yeni ajan için devir
- [`docs/adr/`](docs/adr/) — mimari kararlar

## AKİS ile ilişki

Yeni motor iki manifest üretir:

- `delil.v2.json` — tam beyan (cihaz, yöntem, imaj/dosyalar, günlük).
- `delil.json` — AKİS'in bugün okuduğu `akis.delil.v1` uyumlu kopya.

Böylece AKİS tarafında değişiklik gerekmeden paket yüklenebilir. Tier 2 imajının
AKİS'te gösterimi ayrı bir ürün işidir.

## Lisans

Lisans henüz belirlenmedi (AKİS ile aynı kurumsal kullanım varsayılır).
Aksi yazılı olarak kararlaştırılana kadar **tüm hakları saklıdır**.
