# Test

## 1. Piramit

| Katman | Ne | Nerede |
|---|---|---|
| Birim | Saf mantık: manifest, günlük, hash, v1 eşleme, CLI | `go test ./...` |
| Bütünleşme | Geçici klasörde gerçek dosya + manifest + `verify` | `internal/cli` testleri |
| Sistem | Platform API'leri: gerçek disk/imaj | CI + laboratuvar |
| Adli doğrulama | Bilinen imajlar, NIST CFTT benzeri senaryolar | Faz 3 |

## 2. Birim testleri (mevcut)

- `hash`: "abc" bilinen SHA-256; dosya özeti; hex doğrulama.
- `logchain`: ekleme, doğrulama, kurcalama (detail/prev/seq), boş günlük.
- `manifest`: geçerli/geçersiz alanlar, kimlik kuralları, VID/PID, günlük,
  dosya özeti doğrulama, atomik kaydet/yükle.
- `delilv1`: alan eşlemesi, birim harfi (`E` → `E:`), JSON şekli.
- `device`: sistem diski reddi, kimlik denetimi.
- `cli`: sürüm, yardım, bilinmeyen komut, `verify` başarı/başarısızlık,
  uygulanmamış komutların açık hatası.

## 3. CI matrisi

- `ubuntu-latest`, `windows-latest`, `macos-latest`.
- `gofmt -l .` boş, `go vet ./...`, `go test ./...`, `go build ./...`.
- Linux'ta ayrıca `go test -race ./...`.

## 4. Sistem testleri (platform katmanı gelince)

### Sentetik ortam

- **Windows:** `diskpart` ile VHD oluştur, bağla, FAT32/exFAT/NTFS biçimlendir.
- **Linux:** `truncate` + `mkfs` + loop device.
- **macOS:** `hdiutil` ile disk image bağla.

### Senaryolar

1. Tek dosya, tek klasör, boş klasör.
2. Derin dizin, Türkçe/boşluklu dosya adları, uzun adlar.
3. 0 bayt dosya; çok büyük dosya (> 4 GiB).
4. Salt-okunur doğrulaması; ayarın geri alınması.
5. Sistem diski reddi; aynı hedef reddi; boş alan yetersizliği.
6. İptal (Ctrl+C) → `incomplete`, yeniden çalıştırma.
7. Cihazın iş sırasında çıkarılması → açık hata, kısmi çıktı işaretli.
8. Bozuk sektör benzetimi (fault injection) → harita + devam.
9. Tier 2: imaj boyutu = kapasite; geri okuma özeti = yazma özeti.
10. `verify`: dosya/imaj değişince kırılır; günlük kurcalanınca kırılır.

## 5. Performans

- Tier 1: kaynak disk sıralı okuma hızının ≥ %80'i.
- Tier 2: sıralı okuma hızının ≥ %80'i; 1 MiB tampon.
- Bellek: sabit tavan (tampon + manifest); dosya boyuyla artmaz.

## 6. Adli doğrulama

- Bilinen özetli sentetik imajlarla tekrarlanabilirlik.
- NIST CFTT (Computer Forensics Tool Testing) benzeri senaryolar.
- Bağımsız ikinci gözle paket doğrulama.
- Sürüm sabitleme: aynı girdi + aynı sürüm → aynı çıktı özetleri.

## 7. Sürüm kontrol listesi

- [ ] `gofmt -l .` boş
- [ ] `go vet ./...` temiz
- [ ] `go test ./...` yeşil (üç OS)
- [ ] `go build ./...` başarılı
- [ ] Manifest şeması değiştiyse `docs/MANIFEST.md` + `delilv1` güncel
- [ ] Güvenlik kuralı değiştiyse `docs/SECURITY.md` güncel
- [ ] Örnek manifest `verify` ile geçiyor
- [ ] Binary sürümü/commit'i `version` çıktısında
