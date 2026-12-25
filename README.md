# weather-cli

CLI prakiraan cuaca terminal menggunakan API publik tanpa key (**Open-Meteo**), dilengkapi **cache lokal** dan **penanganan offline**.

## Fitur
- Mengambil cuaca terkini dari Open-Meteo (tanpa API key).
- Cache lokal (`weather_cache.json`) dengan masa berlaku (TTL).
- Fallback otomatis ke data cache terakhir saat koneksi offline.

## Cara Instal
Pastikan Go 1.21+ sudah terpasang.

```bash
cd 29-weather-cli
go build -o weather-cli .
```

## Contoh Pakai
```bash
./weather-cli -city Jakarta -lat -6.2088 -lon 106.8456
```

Menjalankan unit test:
```bash
go test -v ./...
```
