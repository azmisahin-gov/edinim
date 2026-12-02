# Manifest v2 ve işlem günlüğü

Şema: **`akis.delil.v2`**. Örnek: [`../testdata/manifest.example.json`](../testdata/manifest.example.json).
AKİS uyumu için ayrıca `akis.delil.v1` kopyası üretilir.

## 1. Neden iki manifest?

- `delil.v2.json` — tam beyan: cihaz, yöntem, imaj/dosyalar, bozuk sektör, günlük.
- `delil.json` — AKİS'in bugün okuduğu v1 şeması; yeni alanlar korunur.

AKİS değişmeden paketi yükler; Tier 2 desteği geldiğinde v2 okunur.

## 2. Kök alanlar

| Alan | Tip | Zorunlu | Not |
|---|---|---|---|
| `schema` | string | evet | `akis.delil.v2` |
| `tool` | object | evet | `name`, `version`, isteğe bağlı `engine`, `sha256` |
| `acquiredAt` | string | evet | RFC3339 (UTC önerilir) |
| `operator` | object | evet | `name` zorunlu; `registry`, `organization` isteğe bağlı |
| `delivery` | object | hayır | Teslim eden; operatörden ayrı |
| `device` | object | evet | Aşağıdaki kimlik kuralları |
| `method` | object | evet | `copyType`, `readOnly`, `hardwareWriteBlocker`, `tool` |
| `content` | object | hayır | `root`, `fileCount` (v1 uyumu) |
| `image` | object | Tier 2'de evet | `path`, `sizeBytes`, `sha256`, `badSectors` |
| `files` | array | Tier 1'de evet | `name`, `relPath`, `sizeBytes`, `sha256` |
| `log` | array | evet | Hash zinciri; `verify` denetler |
| `notes` | string | hayır | Serbest not |

## 3. Cihaz kimliği

En az biri zorunlu:

- `model`, `serial` veya **`vid` + `pid`** birlikte.

Kurallar:

- `vid` ve `pid` **birlikte** yazılır; dördü de onaltılık (`0781`, `5567`).
- Okunamayan değer **boş** kalır; uydurulmaz.
- `VendorCo ProductCode` gibi yer tutucu model **normaldir**; VID/PID kimliği güçlendirir.
- Seri numarası tek başına benzersizlik kanıtı değildir.

## 4. Yöntem

| `copyType` | Anlam |
|---|---|
| `logical-file-copy` | Tier 1: erişilebilen dosyalar |
| `full-device-image` | Tier 2: tüm sektörler (ham `.dd`) |
| `used-block-image` | Dosya sistemi destekliyorsa kullanılan bloklar |

`method.readOnly` **yöntemin metnidir** (ör. `yalnız okuma (GENERIC_READ)`).
`method.hardwareWriteBlocker` yalnız gerçekten varsa `true` olur.
`method.tool` raporda ARAÇ sütununa yazılan addır (`Edinim v0.1.0`).

## 5. Dosya ve imaj

Dosya:

```json
{
  "name": "a.txt",
  "relPath": "ornek/a.txt",
  "packagePath": "icerik/ornek/a.txt",
  "sizeBytes": 3,
  "sha256": "ba7816bf…15ad",
  "modifiedAt": "2026-12-01T09:30:00Z"
}
```

- `sha256` küçük harfli 64 karakterdir.
- `packagePath` paket içindeki yoldur; yoksa `relPath` kullanılır.
- `modifiedAt` **kaynaktan gözlenen** zamandır; kayıt zamanı değildir.

İmaj:

```json
{
  "path": "imaj/disk.dd",
  "sizeBytes": 16000000000,
  "sha256": "…",
  "compression": "",
  "badSectors": [
    { "offsetBytes": 4096, "sizeBytes": 512, "attempts": 3, "error": "CRC" }
  ]
}
```

- Ham imajda `sizeBytes` cihaz kapasitesine eşit olmalıdır.
- Bozuk sektör **sessizce atlanmaz**; haritaya yazılır.
- Sıkıştırma varsa `compression` (ör. `zstd`) ve açılmış boyut ayrıca belirtilir.

## 6. İşlem günlüğü (hash zinciri)

Her kayıt:

```json
{
  "seq": 1,
  "at": "2026-12-02T10:00:00Z",
  "event": "acquire.start",
  "detail": "kaynak E:",
  "prev": "",
  "hash": "…"
}
```

Kural:

1. `seq` 1'den başlar ve artar.
2. `prev`, önceki kaydın `hash` değeridir (ilk kayıtta boş).
3. `hash` = SHA-256( `{seq, at, event, detail, prev}` alanlarının kanonik JSON'u ).
4. `verify`, sıra + `prev` + `hash` üçlüsünü denetler; tek alan değişse kırılır.

Örnek olaylar: `acquire.start`, `device.selected`, `readonly.set`,
`file.copied`, `file.error`, `image.started`, `image.bad-sector`,
`manifest.written`, `acquire.done`, `acquire.cancel`, `cleanup.done`.

## 7. Doğrulama kuralları

`Validate()` şunları reddeder:

- Yanlış şema, boş araç adı/sürümü, geçersiz `acquiredAt`.
- Kimliksiz cihaz; tek başına VID veya PID; dört haneli olmayan VID/PID.
- Bilinmeyen `copyType`; Tier 2'de imaj yokluğu.
- Geçersiz/eksik dosya özeti; negatif boyut.
- Bozuk günlük zinciri.

`VerifyFiles(baseDir)` tüm dosya ve imaj özetlerini yeniden hesaplar.

## 8. v1 uyum eşlemesi

| v2 | v1 |
|---|---|
| `schema: akis.delil.v2` | `schema: akis.delil.v1` |
| `device.volumes[].driveLetter` | `device.volumes: ["E:"]` |
| `method.tool` | `method.tool` |
| `content.fileCount` | `content.fileCount` |
| `files[]` | `files[]` |
| `log`, `image.badSectors`, `device.partitions` | v1'de yok (v2'de kalır) |

## 9. Komutlar

```bash
go run ./cmd/edinim verify testdata/manifest.example.json
# DOĞRULANDI: testdata/manifest.example.json (1 dosya, 5 günlük kaydı)
```
