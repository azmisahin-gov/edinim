# Yol haritası

Sürümleme: anlamsal (`0.x.y` iskelet, `1.0.0` ilk üretim). Her faz sonunda
`CHANGELOG.md` ve sürüm etiketi.

## Faz 0 — İskelet (TAMAMLANDI, v0.1.0)

- [x] Go modülü, paket sınırları, CI (üç OS)
- [x] Manifest v2 + doğrulama + atomik yazma
- [x] AKİS uyumlu v1 kopyası (`internal/delilv1`)
- [x] Hash zincirli günlük + `verify`
- [x] SHA-256 (akış) + testler
- [x] Cihaz/salt-okunur/edinme sözleşmeleri (uygulama yok)
- [x] PRD, mimari, manifest, güvenlik, test, devir, ADR
- [x] Kurgusal örnek manifest + `verify` testi

## Faz 0.5 — Windows çekirdeği (TAMAMLANDI, v0.2.0)

- [x] `device_windows.go`: disk/volume numaralandırma (SetupAPI/CfgMgr32 veya `Win32_DiskDrive`)
- [x] Model, seri, kapasite, bus türü, birim bilgisi (bölüm tablosu sınırlı)
- [x] Sistem/boot diski reddi + onay
- [x] `readonly_windows.go`: yalnız `GENERIC_READ` + attribute doğrulama
- [x] Tier 1: dosya ağacı, SHA-256, hedef yapısı, manifest + v1 kopyası
- [x] İptal, ilerleme, hata yolları (temel)
- [x] VHD ile uçtan uca CI testi
- [ ] AKİS'in paketi hatasız yüklemesi (elle doğrulama)

**Bitti ölçütü:** Kurgusal VHD'den Tier 1 paket üretilir; `verify` geçer;
sistem diski reddedilir; salt-okunur doğrulanmadan kopya başlamaz.

## Faz 1 — Tier 2 ve dayanıklılık

- [ ] Ham imaj (`.dd`), 1 MiB sektör hizalı okuma
- [ ] SHA-256 eşzamanlı; imaj geri okunarak doğrulama
- [ ] Bozuk sektör haritası + yeniden deneme politikası
- [ ] Yarım kalan işi `incomplete` işaretleme; devam (resume) tasarımı
- [ ] Boş alan kontrolü, aynı fiziksel cihaz reddi
- [ ] İsteğe bağlı zstd sıkıştırma
- [ ] Büyük dosya/4 GiB+ testleri

## Faz 2 — Arayüz ve dağıtım

- [ ] İnce GUI (Wails/Fyne) veya terminal ilerleme çubuğu
- [ ] **GUI ön inceleme/envanter:** davayı almadan önce cihazda ne var (ses/video/resim/metin sayıları, boyut, dizin ağacı); içerik analizi değil, rapora girmez
- [ ] Yönetici olmayan tepsi bildirimi (otomatik edinme yok)
- [ ] İmzalı MSI; sürüm/commit/binary SHA-256
- [ ] AKİS'te Tier 2 paket gösterimi (ayrı ürün işi)

## Faz 3 — Linux ve macOS

- [ ] `device_linux.go`, `readonly_linux.go`, `device_darwin.go`, `readonly_darwin.go`
- [ ] Loop device / `hdiutil` ile CI sistem testleri
- [ ] Paketleme (deb/rpm, notarized pkg)
- Not: `.bat` Linux/macOS'ta yok; native launcher gerekir.

## Faz 4 — Doğrulama ve olgunluk

- [ ] NIST CFTT benzeri doğrulama senaryoları
- [ ] Bağımsız gözden geçirme
- [ ] SBOM, yeniden üretilebilir derleme
- [ ] E01/AFF4 gereksinimi kararı (ADR)
- [ ] 1.0.0 sürümü

## Öncelik kuralı

Tek konu, tek sürüm. Bir faz maddesi bitmeden sonrakine geçilmez; her maddede
önce kıran test yazılır.
