# Değişiklik günlüğü

## v0.1.0 — 2026-12-02

İlk iskelet.

- Go modülü ve paket sınırları (`cmd`, `manifest`, `delilv1`, `logchain`, `hash`,
  `device`, `readonly`, `imaging`, `cli`).
- Manifest v2 (`akis.delil.v2`): doğrulama, atomik yazma, dosya/imaj özeti denetimi.
- AKİS uyumlu v1 kopyası (`akis.delil.v1`), VID/PID ve birim harfleri dahil.
- Hash zincirli işlem günlüğü + kurcalama testleri.
- Akış hâlinde SHA-256 + bilinen vektör testi.
- CLI: `version`, `devices`, `verify`, `acquire`; uygulanmayanlar açık hata verir.
- CI: Ubuntu/Windows/macOS + Linux `-race`.
- Belgeler: PRD, mimari, manifest, güvenlik, test, yol haritası, devir, ADR-0001.
- Kurgusal örnek manifest ve `verify` testi.

Henüz yok: cihaz numaralandırma, salt-okunur koruma, Tier 1/Tier 2 motoru.

## v0.2.2 — 2026-12-02

- **USB kimliği:** USB VID/PID, SetupAPI ile seri numarası eşleştirilerek okunur;
  bulunamazsa boş kalır (uydurulmaz).
- **Test:** `parseUSBInstance` ve `serialMatches` Windows birim testleri.

## v0.2.1 — 2026-12-02

- **Başlatma:** `BASLAT.bat` artık `acquire -pause` çağırır; çift tıkla sihirbaz
  açılır, iş bitince pencere kapanmaz.
- **İptal:** Ctrl+C iptalinde salt-okunurluk temizliği çalışır (`signal` bağlamı).
- **Sürüm:** kaynak `0.2.1`; Release etiketi `v0.2.1`.

## v0.2.0 — 2026-12-02

Windows Tier 1 edinme motoru.

- **Cihaz:** sürücü harfiyle numaralandırma; model, seri, kapasite, bus türü,
  birim etiketi/seri no; sistem diski işareti.
- **Salt-okunur:** `diskpart` ile ayarlanır, `IOCTL_DISK_GET_DISK_ATTRIBUTES`
  ile doğrulanır; kaldırılması garanti edilir.
- **Tier 1:** dosya ağacı korunarak kopyalama; akış SHA-256; dosya zamanları.
- **Paket:** `delil.v2.json`, AKİS uyumlu `delil.json`, `disk.json`, `delil.log`
  ve ZIP.
- **Güvenlik:** sistem/boot diski reddi; hedefin kaynakta olması reddi; boş alan
  kontrolü; sessiz hata yok.
- **CLI:** `devices`, `acquire` (sihirbaz + bayraklar), `verify`.
- **Windows uçtan uca test:** VHD ile CI'da Tier 1 + `verify` + sistem reddi.
- **Paketleme:** `edinim.exe` + `BASLAT.bat`; sürümlü GitHub Release.
