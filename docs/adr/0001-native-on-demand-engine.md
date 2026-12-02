# ADR-0001 — Native, isteğe bağlı edinim motoru

**Durum:** Kabul edildi
**Tarih:** 2026-12-02

## Bağlam

Mevcut edinme aracı bir PowerShell betiğiydi. Windows sürümleri, yol
boşlukları, UTF-8/BOM ve PowerShell modül farkları nedeniyle kırılganlık
gösterdi. Kullanıcı, işletim sistemine göre çalışan daha sağlam bir araç istedi;
arka plan servisi seçeneği de gündeme geldi.

## Karar

1. **Dil: Go** (1.23+), tek statik binary, cgo yok.
2. **Native API**: Windows'ta Win32 (SetupAPI/CfgMgr32, `\\.\PhysicalDriveN`);
   PowerShell/`Get-Disk` yok.
3. **İsteğe bağlı yükseltme**: sürekli yönetici servisi **yok**; yetki yalnız
   işlem süresince. Tepsi/GUI (varsa) yönetici değildir.
4. **İki kademe**: Tier 1 mantıksal kopya; Tier 2 ham imaj.
5. **Kanıt modeli**: manifest v2 + hash zincirli günlük + SHA-256; AKİS için
   v1 kopyası.
6. **İlk hedef Windows**, sonra Linux/macOS.

## Gerekçe

- Sürekli yönetici servisi saldırı yüzeyini ve sessiz edinme riskini artırır;
  adli zincirde operatör niyetini zayıflatır.
- Native binary, PowerShell sürüm/modül farklarından bağımsızdır.
- Go, üç OS'a çapraz derleme ve tek dosya dağıtım sağlar.
- Ham imaj + SHA-256, lisans/uyum yükü olmadan tam kanıt sağlar.

## Sonuçlar

- Windows API bilgisi gerekir; ilk faz daha uzun.
- Kod imzalama ve sürüm dağıtımı ayrıca kurulmalı.
- E01 gerekirse libewf/AFF4 değerlendirmesi (yeni ADR).
- AKİS'te Tier 2 gösterimi ayrı iş; v1 kopyası geçişi kolaylaştırır.
