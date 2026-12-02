# Edinim 0.2.2 — Hızlı kullanım

1. Zip'i **yeni ve boş** bir klasöre açın.
2. `BASLAT.bat` dosyasına çift tıklayın. Araç **yönetici iznini kendisi ister**.
3. Soruları yanıtlayın: kaynak sürücü (ör. `E`, `E:` veya `E:\`), hedef klasör,
   operatör, teslim zinciri.
4. Özette **E** deyin.
5. Oluşan `.zip` paketini AKİS'te **Delil paketi yükle** ile açın.

## Komut satırı

```bat
edinim.exe devices
edinim.exe acquire -source E: -out D:\delil -operator "Ad Soyad"
edinim.exe verify D:\delil\Edinim_...\delil.v2.json
```

## Güvenlik

- Kaynağa **yazılmaz**; salt-okunur yapılır ve doğrulanır.
- Sistem/boot diski **reddedilir**.
- Hata olursa pencere kapanmaz; `delil.log` ve ekran mesajı vardır.
- Donanım write-blocker yoksa çıktı **adli imaj değil**, belgelenmiş kopyadır.
- Telemetri yok; veri makineden çıkmaz.

## Sınır

Bu sürüm **Tier 1** (mantıksal dosya kopyası) yapar. Tam disk imajı (Tier 2)
henüz yoktur.
