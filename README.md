# Sistem Manajemen Armada

Sistem manajemen armada dengan fitur pelacakan lokasi kendaraan dan geofencing menggunakan Go, PostgreSQL, RabbitMQ, dan MQTT.

## Persyaratan Sistem

- Docker dan Docker Compose
- Go 1.19 atau lebih tinggi (untuk pengembangan lokal)
- PostgreSQL 15
- RabbitMQ
- MQTT Broker (Eclipse Mosquitto)

## Cara Menjalankan Aplikasi

1. Clone repository ini
2. Masuk ke direktori project
3. Jalankan dengan Docker Compose:
```bash
docker-compose up -d
```

Aplikasi akan berjalan di `http://localhost:3000`

## Komponen Sistem

### 1. MQTT Subscriber
- Mendengarkan topik: `/fleet/vehicle/{vehicle_id}/location`
- Menerima data lokasi kendaraan dalam format JSON
- Memvalidasi dan menyimpan data ke PostgreSQL

### 2. Database PostgreSQL
- Menyimpan data lokasi kendaraan
- Menyimpan data geofence
- Tabel utama: vehicles, vehicle_locations, geofences

### 3. REST API (Fiber Framework)

#### Manajemen Kendaraan
```bash
# Mendapatkan daftar kendaraan
GET /vehicles

# Membuat kendaraan baru
POST /vehicles
{
    "name": "Truck A"
}

# Mendapatkan detail kendaraan
GET /vehicles/{id}

# Mendapatkan lokasi terakhir
GET /vehicles/{id}/location

# Mendapatkan riwayat lokasi
GET /vehicles/{id}/history?start=1672531200&end=1704067200
```

#### Manajemen Geofence
```bash
# Mendapatkan daftar geofence
GET /geofences

# Membuat geofence baru
POST /geofences
{
    "name": "Zona A",
    "latitude": -6.2088,
    "longitude": 106.8456,
    "radius": 100
}

# Mendapatkan detail geofence
GET /geofences/{id}

# Mengupdate geofence
PUT /geofences/{id}

# Menghapus geofence
DELETE /geofences/{id}
```

### 4. RabbitMQ Event System
- Exchange: fleet.events
- Queue: geofence_alerts
- Mengirim notifikasi saat kendaraan memasuki area geofence
- Format pesan:
```json
{
    "vehicle_id": "B1234XYZ",
    "event": "geofence_entry",
    "location": {
        "latitude": -6.2088,
        "longitude": 106.8456
    },
    "timestamp": 1715003456
}
```

## Pengujian Sistem

### 1. Menjalankan Publisher MQTT
```bash
# Menjalankan script publisher untuk simulasi data lokasi
go run scripts/mqtt_publisher/main.go
```

### 2. Memverifikasi Penyimpanan Data
```bash
# Cek data lokasi terakhir kendaraan
curl -X GET http://localhost:3000/vehicles/1/location

# Cek riwayat lokasi
curl -X GET "http://localhost:3000/vehicles/1/history?start=1672531200&end=1704067200"
```

### 3. Pengujian Geofence
1. Buat geofence baru:
```bash
curl -X POST http://localhost:3000/geofences \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Area Operasi Jakarta",
    "latitude": -6.2088,
    "longitude": 106.8456,
    "radius": 50
  }'
```

2. Verifikasi event di RabbitMQ saat kendaraan memasuki area

## Troubleshooting

### 1. Masalah Koneksi Database
- Periksa status container: `docker ps`
- Cek logs database: `docker logs fleet-management-postgres`
- Pastikan environment variables database sudah benar

### 2. Masalah MQTT/RabbitMQ
- Cek status broker MQTT: `docker logs fleet-management-mqtt`
- Periksa koneksi RabbitMQ: `docker logs fleet-management-rabbitmq`
- Pastikan topik dan queue sudah terkonfigurasi dengan benar

### 3. Masalah API
- Cek logs aplikasi: `docker logs fleet-management-app`
- Periksa route yang terdaftar
- Pastikan format request sudah sesuai

## Catatan Penting

- Timestamp menggunakan format Unix (dalam detik)
- Koordinat menggunakan format decimal degrees (DD)
- Radius geofence dalam satuan meter
- Pastikan semua environment variables sudah dikonfigurasi dengan benar
- Backup database secara berkala

## Struktur Project
```
.
├── app/
│   ├── models/         # Model database
│   └── services/       # Business logic
├── config/            # Konfigurasi aplikasi
├── database/          # Migrasi dan seeder
├── http/             # HTTP handlers
├── internal/         # Komponen internal
├── pkg/              # Shared packages
├── routes/           # Definisi route
└── scripts/          # Script utilitas
