# Mimari

## 1. İlkeler

1. **Kaynağa yazma yok.** Salt-okunur doğrulanmadan okuma başlamaz.
2. **Küçük çekirdek, platform kabuğu.** İş mantığı saf Go; OS çağrıları build tag'li dosyalarda.
3. **Her şey kanıt.** Manifest ve hash zincirli günlük, işin ayrılmaz parçasıdır.
4. **Sessiz hata yok.** Hata ya işi durdurur ya da açıkça kaydedilir.
5. **İsteğe bağlı yetki.** Yönetici izni yalnız işlem süresince; sürekli servis yok.
6. **Test edilebilirlik.** Platform katmanı arayüz ardında; sentetik ortamla test.

## 2. Katmanlar

```mermaid
flowchart TD
  CLI[cmd/edinim<br/>CLI] --> CORE[internal/cli]
  CORE --> IMG[internal/imaging]
  CORE --> MAN[internal/manifest]
  CORE --> DEV[internal/device]
  IMG --> RO[internal/readonly]
  IMG --> DEV
  IMG --> HASH[internal/hash]
  IMG --> LOG[internal/logchain]
  MAN --> LOG
  MAN --> HASH
  CORE --> V1[internal/delilv1]
```

| Paket | Sorumluluk |
|---|---|
| `cmd/edinim` | Giriş noktası; yalnız `cli.Run` çağırır |
| `internal/cli` | Komut yönlendirme, çıktı, çıkış kodları |
| `internal/device` | Ortam modeli, güvenlik kuralları, platform numaralandırma |
| `internal/readonly` | Salt-okunur yap/doğrula/kaldır sözleşmesi |
| `internal/imaging` | Tier 1/Tier 2 planı, ilerleme, sonuç |
| `internal/hash` | Akış hâlinde SHA-256 |
| `internal/logchain` | Hash zincirli günlük |
| `internal/manifest` | v2 şema, doğrulama, atomik yazma, özet doğrulama |
| `internal/delilv1` | AKİS uyumlu v1 kopyası |

## 3. Platform katmanı

Platform kodları **build tag** ile ayrılır. Arayüzler `device`, `readonly` ve
`imaging` paketlerinde tanımlıdır; uygulamalar ayrı dosyalardadır.

| İş | Windows | Linux | macOS |
|---|---|---|---|
| Disk listesi | SetupAPI/CfgMgr32 veya `Win32_DiskDrive` | `/sys/block` + `ioctl` | DiskArbitration |
| Ham cihaz | `\\.\PhysicalDriveN` | `/dev/sdX`, `/dev/nvmeXnY` | `/dev/rdiskN` |
| Salt-okunur | yalnız `GENERIC_READ`; disk attribute doğrula | `O_RDONLY` + `BLKROSET` | `O_RDONLY` + `diskutil` |
| Boyut/sektör | `IOCTL_DISK_GET_DRIVE_GEOMETRY_EX` | `BLKGETSIZE64`, `BLKSSZGET` | `DKIOCGETBLOCKCOUNT` |
| Bozuk sektör | `ERROR_CRC`, yeniden deneme | `EIO`, yeniden deneme | `EIO`, yeniden deneme |

> Not: Windows'ta `Get-Disk`/PowerShell **kullanılmaz**; motor doğrudan Win32
> API'lerini çağırır. Böylece araç PowerShell sürümüne bağımlı olmaz.

## 4. Veri akışı

### Tier 1

1. Cihaz seçilir ve `SafeSource` denetlenir.
2. Salt-okunur yapılır, doğrulanır.
3. Dosya ağacı gezilir; her dosya hedefe kopyalanırken SHA-256 hesaplanır.
4. Her adım günlüğe yazılır (kopyala, özet, hata).
5. Manifest v2 yazılır; v1 kopyası üretilir.
6. Paket kapatılır; salt-okunur (araç açtıysa) kaldırılır.

### Tier 2

1. Cihaz seçilir; kapasite/sektör boyu okunur.
2. Salt-okunur yapılır, doğrulanır.
3. Sektör hizalı tamponla sıralı okuma; imaj yazılırken SHA-256 hesaplanır.
4. Bozuk sektörde N deneme; başarısız aralık haritaya yazılır.
5. İmaj geri okunarak özet doğrulanır.
6. Manifest v2 yazılır; v1 kopyası üretilir.

## 5. Ayrıcalık modeli

- Sürekli yönetici servisi **yok**.
- CLI, gerekiyorsa kendini yükseltir (Windows UAC / `sudo` / macOS yetki).
- Yalnız işlem süresince yüksek yetki.
- GUI/tepsi (varsa) **yönetici değildir**; yalnız bildirir, işlemi başlatmaz.

## 6. Hata modeli

| Durum | Davranış |
|---|---|
| Sistem diski | Durdur, açık hata |
| Salt-okunur kurulamadı/doğrulanamadı | Durdur; kaynağa yazma riski |
| Hedef aynı fiziksel cihaz | Durdur |
| Boş alan yetersiz | Durdur |
| Bozuk sektör | Kaydet, devam et (politika: `record-and-continue`) |
| Cihaz çıkarıldı | Durdur; kısmi çıktı `incomplete` işaretlenir |
| İptal (Ctrl+C) | Durdur; kısmi çıktı `incomplete` işaretlenir |
| Manifest yazılamadı | Durdur; paket "tamam" sayılmaz |

## 7. İptal ve ilerleme

- Tüm uzun işler `context.Context` alır.
- İlerleme geri çağrısı: `Phase`, `Current`, `BytesDone`, `BytesTotal`.
- İptalde tampon boşaltılır, dosya kapatılır, günlüğe `acquire.cancel` yazılır.

## 8. Sürümleme

- Araç sürümü `internal/buildinfo` ve `-ldflags` ile sabitlenir.
- Manifestte `tool.name` + `tool.version` + isteğe bağlı `tool.sha256` bulunur.
- Şema sürümü ayrıdır (`akis.delil.v2`); araç sürümüyle karıştırılmaz.
