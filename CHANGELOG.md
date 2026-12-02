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
