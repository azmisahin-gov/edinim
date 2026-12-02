# Devir notu — Edinim

> Bu dosya yeni ajanın ilk okumasıdır. Repo iskeleti hazır; sıradaki iş
> Windows çekirdeğidir.

## 1. Durum

| | |
|---|---|
| Sürüm | **v0.2.2** (Windows Tier 1) |
| Testler | `go test ./...` yeşil; CI üç OS |
| Hazır | Windows cihaz, salt-okunur, Tier 1 kopya, manifest v2/v1, `disk.json`, `verify` |
| Eksik | Tier 2, Linux/macOS, GUI, gerçek USB saha testi |
| Dil | Go 1.23+, stdlib önceliği, cgo yok |

Hızlı doğrulama:

```bash
gofmt -l . && go vet ./... && go test ./... && go build ./...
go run ./cmd/edinim verify testdata/manifest.example.json
```

## 2. Neler yapıldı

- Repo yapısı, CI matrisi, `.gitignore`, PR şablonu.
- `internal/manifest`: v2 şema, doğrulama, atomik kayıt, dosya özeti denetimi.
- `internal/delilv1`: AKİS'in okuduğu v1 kopyası (VID/PID ve birim harfleri dahil).
- `internal/logchain`: hash zinciri + kurcalama testleri.
- `internal/hash`: akış SHA-256 + bilinen vektör.
- `internal/device`, `internal/readonly`, `internal/imaging`: sözleşmeler (uygulama yok).
- `internal/cli`: `version`, `devices`, `verify`, `acquire`; uygulanmayanlar açık hata verir.
- Belgeler: PRD, mimari, manifest, güvenlik, test, yol haritası, ADR-0001.
- Kurgusal örnek manifest ve `testdata/icerik/ornek/a.txt`.

## 3. Sıradaki adımlar (sırayla)

1. **Windows cihaz numaralandırma** (`internal/device/device_windows.go`)
   - `\\.\PhysicalDriveN` + SetupAPI/CfgMgr32 veya `Win32_DiskDrive`.
   - Model, seri, VID/PID, kapasite, bölüm tablosu, birim seri no.
   - `IsSystem`/`IsBoot` doğru doldurulmalı; `SafeSource` testi genişletilmeli.
   - PowerShell/`Get-Disk` **kullanılmayacak**.
2. **Salt-okunur** (`internal/readonly/readonly_windows.go`)
   - Yalnız `GENERIC_READ`; yazma tanıtıcısı yok.
   - `Set` + `Verify` + `Release`; `Method()` rapora yazılacak metni döndürür.
   - Doğrulanamazsa edinme durmalı.
3. **Tier 1 kopya** (`internal/imaging`)
   - Dosya ağacı, hedef yapısı (`icerik/<cihaz-kökü>/<kaynak yol>`).
   - Akış SHA-256, ilerleme, iptal, hata yolları.
   - Manifest v2 + v1 kopyası; `verify` ile doğrulanabilir paket.
4. **Uçtan uca Windows testi** (CI'da VHD)
   - VHD oluştur/bağla; FAT32/exFAT; Tier 1; `verify`.
5. **AKİS uyum kontrolü**
   - Üretilen `delil.json` AKİS'e yüklenmeli; VID/PID görünmeli.

## 4. Kararlar bekliyor

- Tier 2 imajının AKİS'te gösterimi (ayrı ürün işi).
- E01/AFF4 gerekli mi? (Faz 3)
- Linux/macOS zamanlaması.
- Kod imzalama sertifikası.
- Otomatik algılama (tepsi) gerekli mi? (Öneri: yalnız bildirim.)

## 5. Tuzaklar

- **PowerShell'e bağımlılık yok.** Win32 API kullanın; sürüm/ortam farkı azalır.
- **UTF-8**: Türkçe metinler; Windows konsolu için çıktı kodlaması ayarlanmalı.
- **Yol boşlukları**: tüm süreç başlatmalarda yolu tırnaklayın.
- **Sessiz hata yok**: bozuk sektör, izin hatası, çıkarılan cihaz görünür olmalı.
- **Test önce**: yeni davranış için kıran test yazın.
- **Manifest değişirse** `docs/MANIFEST.md` + `delilv1` + örnek manifest birlikte.

## 6. "Bitti" tanımı

- `gofmt -l .` boş, `go vet ./...` temiz, `go test ./...` yeşil (üç OS).
- Yeni güvenlik kuralı testli; hata yolları sessiz değil.
- Manifest/şema değiştiyse belge + v1 eşlemesi güncel.
- Commit Türkçe, tek konu; PR açıklaması ne/neden/test içerir.
