# Ürün Gereksinim Belgesi (PRD) — Edinim

**Sürüm:** 0.1 (iskelet)
**Durum:** Taslak; Faz 0 kapsamı bağlayıcı, sonrası öneri.

## 1. Amaç

Bilirkişinin USB, SD kart ve harici disklerden **hukuken savunulabilir** delil
edinmesini sağlayan; kaynağa yazmayan, her adımı kaydeden, çıktısı sonradan
doğrulanabilen bir araç üretmek.

AKİS raporu yazar; **Edinim** delili alır. İki araç birbirinden bağımsızdır.

## 2. Kullanıcılar

| Kullanıcı | İhtiyaç |
|---|---|
| Bilirkişi (56.12) | Ses/video dosyalarını ve gerektiğinde tam imajı almak, kanıtı korumak |
| Yardımcı/ikinci göz | Aynı paketi bağımsız doğrulamak |
| Denetleyen kurum | Aracın sürümünü, yöntemini ve bütünlüğünü denetlemek |
| Geliştirici/ajan | Test edilebilir, küçük, belgelenmiş kod tabanı |

## 3. Kapsam

### İçinde

- Tier 1: mantıksal dosya kopyası + dosya SHA-256 + manifest.
- Tier 2: tam aygıt imajı (ham `.dd`, isteğe bağlı zstd) + bozuk sektör haritası.
- Salt-okunur koruma ve doğrulaması.
- Hash zincirli işlem günlüğü.
- Manifest v2 + AKİS uyumlu v1 kopyası.
- `verify` ile sonradan doğrulama.
- Windows (öncelik), Linux, macOS.

### Dışında (bilinçli)

- E01/EnCase zorunlu değilse (libewf lisans/uyumluluk yükü) — Faz 3'te değerlendirilir.
- Silinmiş veri kurtarma, dosya sistemi ayrıştırma, içerik analizi.
- Montaj tespiti, konuşmacı kimliği, otomatik hukuki değerlendirme.
- E-imza üretimi, UYAP'a gönderim.
- Bulut, telemetri, uzaktan yönetim.
- Sürekli açık yönetici servisi (bkz. ADR-0001).

## 4. İşlevsel gereksinimler

| No | Gereksinim | Kabul ölçütü |
|---|---|---|
| FR-01 | Ortamları listeler | Her satırda kimlik, tür, model, seri, kapasite; sistem diski işaretli |
| FR-02 | Sistem/boot diskini reddeder | Kaynak sistem diskiyse edinme başlamaz, açık hata verir |
| FR-03 | Salt-okunur yapar ve doğrular | Doğrulanamazsa edinme durur; yöntem manifeste yazılır |
| FR-04 | Tier 1 kopyalar | Dosya yapısı korunur; her dosya SHA-256 ile kaydedilir |
| FR-05 | Tier 2 imaj alır | Ham imaj boyutu = cihaz kapasitesi; okunan bayt sayısı raporlanır |
| FR-06 | Bozuk sektörü kaydeder | Okunamayan aralıklar offset/boyut/deneme ile manifeste girer |
| FR-07 | İlerleme gösterir | Faz, dosya/offset, okunan/toplam bayt; iptal edilebilir |
| FR-08 | Manifest yazar | v2 doğrulanır; v1 kopyası AKİS tarafından okunur |
| FR-09 | Günlüğü zincirler | Her kayıt öncekinin hash'ini taşır; `verify` bozulmayı yakalar |
| FR-10 | Sonradan doğrular | `verify` dosya/imaj özetlerini yeniden hesaplar |
| FR-11 | Yanlış hedefi engeller | Hedef kaynakla aynı fiziksel cihaz olamaz; boş alan kontrolü |
| FR-12 | Yarım işi "tamam" saymaz | İptal/hata sonrası paket tamamlanmış sayılmaz; durum yazılır |
| FR-13 | Kimliği uydurmaz | Okunamayan model/seri/etiket/VID-PID boş kalır |
| FR-14 | Hata görünür | Her hata kullanıcıya ve günlüğe yazılır; sessiz atlama yok |
| FR-15 | Sürümü sabitler | Araç adı/sürümü manifestte; rapor aynen yazar |

## 5. İşlevsel olmayan gereksinimler

- **Güvenlik:** kaynağa yazma yok; en az yetki; sürekli yönetici servisi yok.
- **Dayanıklılık:** bozuk sektör, cihaz çıkarma, iptal; kısmi çıktı işaretlenir.
- **Performans:** Tier 1 disk hızına yakın; Tier 2 sıralı okuma hızına yakın.
- **Boyut:** tek statik binary (cgo'suz), < 20 MB hedef.
- **Taşınabilirlik:** Windows 10/11 x64 öncelik; Linux/macOS sonra.
- **Gözlemlenebilirlik:** hash zincirli günlük; makine-okunur manifest.
- **Gizlilik:** ağ yok, telemetri yok.
- **Bakım:** stdlib önceliği, küçük paketler, testli davranış.

## 6. Kısıtlar ve bağımlılıklar

- Yönetici/root yetkisi ham disk okuma için zorunludur.
- Yazılımsal salt-okunur, donanım write-blocker'ın yerine geçmez.
- Windows'ta bazı USB denetleyicileri model/seri/etiket bildirmez.
- Uzun imajlarda hedef diskte yeterli boş alan gerekir.
- Kurumsal imza sertifikası ve sürüm dağıtımı ayrıca kararlaştırılacaktır.

## 7. Varsayımlar

- Operatör, kaynağı fiziksel olarak tanır ve seçimi onaylar.
- Hedef, kaynaktan farklı fiziksel ortamdır.
- Paket AKİS'e yüklendiğinde özetler yeniden hesaplanır.

## 8. Açık sorular

1. Tier 2 imajı AKİS'te nasıl gösterilecek (yeni bölüm/alan)?
2. E01 zorunlu mu, ham `.dd` + zstd yeterli mi?
3. Linux/macOS hangi fazda?
4. Kurumsal kod imzalama sertifikası sağlanacak mı?
5. Otomatik cihaz algılama (tepsi) gerekli mi, yoksa isteğe bağlı mı?
6. GUI ön inceleme/envanter (davayı almadan önce cihazda ne var) gerekli mi;
   yalnız çalışma ekranı mı, manifest/raporda da görünecek mi?
7. Linux/macOS hangi fazda, `.bat` yerine native launcher nasıl paketlenecek?

## 9. MVP kabul ölçütleri

- Windows'ta USB bellekten Tier 1 paket üretilir; AKİS paketi hatasız yükler.
- Aynı paket `verify` ile doğrulanır; bir dosya değişirse doğrulama kırılır.
- Sistem diski kaynak seçilemez.
- Salt-okunur doğrulanmadan kopya başlamaz.
- Manifestte cihaz kimliği (VID/PID dahil), yöntem, operatör ve günlük vardır.
- Tüm birim testleri ve CI matrisi yeşildir.
