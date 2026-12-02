# Güvenlik

## 1. Varlıklar

- Kaynak ortam (delil) ve üzerindeki veri.
- Hedef paket, manifest ve işlem günlüğü.
- Operatör kimliği ve teslim zinciri.
- Aracın kendi bütünlüğü (sürüm, binary özeti).

## 2. Aktörler ve güven sınırları

| Aktör | Güven |
|---|---|
| Operatör (bilirkişi) | Yetkili; seçimi onaylar |
| Yerel kullanıcı | Aynı makinede kötü niyetli olabilir |
| Zararlı USB aygıtı | Firmware'i yalan/bozuk olabilir |
| Ağ/uzak hizmet | **Kullanılmaz** (telemetri yok) |

## 3. Tehditler ve kontroller

| Tehdit | Kontrol |
|---|---|
| Kaynağa yanlışlıkla yazma | Yalnız okuma tanıtıcısı; salt-okunur doğrulaması; sistem diski reddi |
| Yanlış disk seçimi | Kimlik + model + seri + kapasite onayı; ikinci onay |
| Hedefin kaynakla aynı olması | Fiziksel cihaz kimliği karşılaştırması |
| Sonradan veri değiştirme | SHA-256 + hash zincirli günlük |
| Sahte/yanlış kimlik | Okunamayan değer boş; VID/PID + kapasite + birim seri no birlikte |
| Zararlı aygıt firmware'i | Değerler **beyan** olarak işaretlenir; doğrulanmış kimlik iddiası yok |
| Yetki kötüye kullanımı | Sürekli yönetici servisi yok; yetki işlem süresince |
| Tedarik zinciri | Sürümlü, imzalı sürüm; SBOM; kaynak + derleme tekrarı |
| Gizlilik ihlali | Ağ yok; dosyalar yerelde; telemetri yok |

## 4. Ayrıcalık modeli

- **Sürekli açık yönetici servisi yok.** Gerekçe: saldırı yüzeyi, sessiz edinme,
  güncelleme riski, EDR çakışması (bkz. ADR-0001).
- CLI yalnız gerektiğinde yükseltilir (UAC/`sudo`).
- Tepsi/GUI (varsa) yönetici değildir; yalnız bildirir.
- Yükseltilmiş süreç, yükseltilmemiş süreçten gelen komutları **doğrular**.

## 5. Kaynak ve hedef güvenliği

- Kaynak yalnız `O_RDONLY`/`GENERIC_READ` ile açılır; yazma tanıtıcısı istenmez.
- Yazılımsal salt-okunur ayarı **doğrulanır**; doğrulanamazsa edinme durur.
- Hedef, kaynakla aynı fiziksel cihaz olamaz; boş alan önceden denetlenir.
- Mevcut dosyanın üzerine yazılmaz; paket adı çakışırsa yeni ad üretilir.
- `diskpart`, `mountvol` gibi dış araçlara **bağımlı olunmaz** (Win32 API).

## 6. Bütünlük

- Her dosya ve imaj SHA-256 ile kaydedilir; `verify` yeniden hesaplar.
- Günlük hash zinciri, tek alan değişimini bile ortaya çıkarır.
- Manifest atomik yazılır (geçici dosya + `fsync` + `rename`).
- İsteğe bağlı: manifestin ayrı imzası (araç imzası **değil**, çıktı imzası).

## 7. Tedarik zinciri

- Sürümler imzalı binary olarak yayımlanır (kod imzalama sertifikası ayrıca).
- `-ldflags` ile sürüm/commit sabitlenir; binary SHA-256'sı duyurulur.
- SBOM (`go version -m`) ve bağımlılık listesi sürümle yayımlanır.
- Yeniden üretilebilir derleme hedeflenir; fark varsa nedeni belgelenir.

## 8. Gizlilik

- Ağ çağrısı yok; güncelleme denetimi bile varsayılan kapalı olmalıdır.
- Dosya adları, seri numaraları ve paket içeriği makineden çıkmaz.
- Günlüklerde kişisel veri en aza indirilir; TCKN gibi alanlar istenmez.

## 9. Olay müdahalesi

- Bozuk/şüpheli aygıtta edinme durdurulur; kaynak çıkarılmaz, not düşülür.
- Salt-okunur kaldırılamazsa açık uyarı; disk elle kontrol edilir.
- Paket doğrulanamazsa "doğrulandı" denmez; yeniden edinme gerekir.
- Araç hatasında `delil.log` + manifest + binary sürümü saklanır.
