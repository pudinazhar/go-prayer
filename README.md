# go-prayer

Production-ready prayer time calculation library for Go.

## Install

go get github.com/pudinazhar/go-prayer

## Features

- Prayer time calculation
- Multiple calculation methods
- Timezone support
- Extensible architecture
- Unit tested

## Example
See cmd/example
```
go run ./cmd/example
```

Hasil :
```
Imsak   : 04:23
Fajr    : 04:33
Sunrise : 05:55
Duha    : 06:15
Dhuhr   : 11:49
Asr     : 20:03
Maghrib : 17:43
Isha    : 18:57
```

## Penambahan API.
Run
```
go run ./cmd/api
```

Docker
```
docker compose up --build
```
```
docker compose up -d
```

Endpoint Hari Ini
```
http://localhost:8087/api/v1/prayer/today
```

Output
```
{
  "fajr": "04:33",
  "sunrise": "05:55",
  "dhuhr": "11:49",
  "asr": "15:11",
  "maghrib": "17:43",
  "isha": "19:13"
}
```
Endpoint Bulan Ini
```
http://localhost:8087/api/v1/prayer/month
```

## Hubungi Saya
- https://t.me/pudin_ira
- https://instagram.com/pudin.ira