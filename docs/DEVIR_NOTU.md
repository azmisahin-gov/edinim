# Devir notu — Edinim

> Yeni ajanın ilk okuması. **v0.2.2 Windows Tier 1 sahada çalıştı.**
> Bu dosya kısa tutulur; ayrıntı `docs/` altındadır.

## 1. Durum

| | |
|---|---|
| Sürüm | **v0.2.2** (Windows Tier 1) |
| Testler | `go test ./...` yeşil; CI Ubuntu/Windows/macOS + `-race`; `windows-e2e` VHD yeşil |
| Hazır | Cihaz numaralandırma, salt-okunur + doğrulama, Tier 1 kopya, SHA-256, manifest v2 + v1, `disk.json`, ZIP, `verify`, USB VID/PID (SetupAPI) |
| Eksik | Tier 2 (tam imaj), Linux/macOS, GUI, kod imzalama/SBOM |
| Dil | Go 1.23+, stdlib önceliği, cgo yok |
| Platform | Windows 10/11 x64 (öncelik) |

## 2. Saha testi

- **2026-12-02:** Kullanıcı gerçek USB ile **Edinim 0.2.2**'yi çalıştırdı ve
  “çalışıyor” onayı verdi.
- Doğrulanan akış: indirme → `BASLAT.bat` → UAC → sihirbaz → Tier 1 paket →
  AKİS'te **Delil paketi yükle**.
- Cihaz modeli/seri/VID-PID bu nota **yazılmadı** (uydurma yok; değerler paketten
  gelir).
- Sınır: tek kullanıcı/cihaz. Farklı USB denetleyicileri (özellikle seri no
  bildirmeyenler) için ek saha testi önerilir.

## 3. Neler var

- `internal/device/enumerate_windows.go`: sürücü harfi, model/seri/kapasite,
  bus türü, birim etiketi/seri no, sistem diski işareti.
- `internal/device/usbids_windows.go`: SetupAPI ile USB VID/PID; seri eşleşmesi
  yoksa boş.
- `internal/readonly/guard_windows.go`: `diskpart` ile salt-okunur;
  `IOCTL_DISK_GET_DISK_ATTRIBUTES` ile doğrulama; iş sonunda temizlik.
- `internal/imaging/run.go`: Tier 1 kopya, akış SHA-256, dosya zamanları,
  `delil.v2.json` + `delil.json` + `disk.json` + `delil.log` + ZIP.
- `internal/cli`: `devices`, `acquire` (sihirbaz + bayraklar), `verify`.
- `packaging/BASLAT.bat`: `acquire -pause`; çift tıkla sihirbaz, bitince bekler.
- `.github/workflows`: `ci` (3 OS), `windows-e2e` (VHD), `release` (`v*` etiketi).
- AKİS v2.499: “Edinim 0.2.2'yi indir” GitHub Release asset'ini indirir;
  PowerShell 1.6 “Eski araç (1.6)” düğmesinde **yedek** durur.

## 4. Sıradaki işler (öncelik sırası)

1. **Tier 2 — tam aygıt imajı**: `\\.\PhysicalDriveN`, sektör hizalı okuma,
   SHA-256 (yazarken) + geri okuma doğrulaması, bozuk sektör haritası, iptal/
   devam, `incomplete` işareti. Ham `.dd`; zstd isteğe bağlı.
2. **GUI ön inceleme / envanter (kullanıcı fikri)**: dosyayı/davayı almadan önce
   cihazda **ne var** (ses/video/resim/metin sayıları, boyutlar, dizin ağacı)
   gösteren yönetici olmayan bir ön ekran. **İçerik analizi değildir**; rapora
   girmez. Envanterin manifest v2'ye opsiyonel alan olarak eklenmesi kararı
   verilmedi.
3. **Linux/macOS**: `.bat` bu platformlarda yok; native launcher/paketleme
   (MSI, .pkg, deb/rpm). Platform katmanı arayüzleri hazır; uygulama yok.
4. **Kod imzalama, SBOM, yeniden üretilebilir derleme**.
5. **E01/AFF4** gerekli mi? (Faz 3 kararı)

## 5. Kararlar bekliyor

- GUI envanteri yalnız çalışma ekranı mı, manifest/raporda da görünecek mi?
  (Öneri: yalnız çalışma ekranı; rapor kapsamı dışında.)
- Tier 2 imajının AKİS'te gösterimi (ayrı ürün işi).
- E01 zorunlu mu, ham `.dd` yeterli mi?
- Linux/macOS önceliği.
- PowerShell 1.6 yedeği ne zaman kaldırılacak? (Şimdilik dursun.)
- Kod imzalama sertifikası sağlanacak mı?

## 6. Tuzaklar

- **`DISK_ATTRIBUTE_READ_ONLY = 0x2`**; `0x1` **OFFLINE**'dır.
- `GET_DISK_ATTRIBUTES` 16 bayttır: `Version`, `Reserved1`, `Attributes`
  (`DWORDLONG`). `Version = sizeof` (16).
- `diskpart` yönetici ister; çıktısı yerelleştirilmiş olabilir. Güvenilir kapı
  **IOCTL doğrulamasıdır**.
- VHD testlerinde `--allow-non-removable` gerekir; gerçek delilde kullanılmaz.
- Yol boşlukları: UAC yeniden başlatmada yolu tırnakla.
- `-pause` yalnız `BASLAT.bat` içindir; CI'da kullanılmaz (asar).
- `WalkDir` “System Volume Information” gibi dizinlerde izin hatası verebilir;
  uyarı yaz ve devam et.
- Hedef, kaynak sürücünün içinde olamaz; aynı fiziksel disk reddedilir.
- VID/PID **en iyi çaba**dır; seri eşleşmezse boş kalır, uydurulmaz.

## 7. Hızlı doğrulama

```bash
gofmt -l . && go vet ./... && go test ./... && go build ./...
go run ./cmd/edinim verify testdata/manifest.example.json
```

Windows'ta:

```bat
edinim.exe devices
edinim.exe acquire -source E: -out D:\delil -operator "Ad Soyad"
edinim.exe verify D:\delil\Edinim_...\delil.v2.json
```

## 8. “Bitti” tanımı

- `gofmt -l .` boş, `go vet`, `go test`, `go build` temiz (üç OS).
- Yeni davranış için **önce kıran test**.
- Manifest/şema değiştiyse `docs/MANIFEST.md` + `internal/delilv1` + örnek güncel.
- Güvenlik kuralı değiştiyse `docs/SECURITY.md` güncel.
- Hata yolları sessiz değil; kullanıcı ne yapacağını görüyor.
- Commit Türkçe, tek konu.
