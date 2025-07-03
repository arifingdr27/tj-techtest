# Sistem Manajemen Armada

Sistem manajemen armada real-time yang dibangun dengan Go, dilengkapi dengan fitur pelacakan kendaraan, riwayat lokasi, dan kemampuan geofencing.

## Stack Teknologi

- **Backend**: Go dengan framework Fiber
- **Database**: PostgreSQL
- **Message Broker**: RabbitMQ
- **Komunikasi Real-time**: MQTT
- **Kontainerisasi**: Docker & Docker Compose

## Prasyarat

- Go 1.22 atau lebih tinggi
- Docker dan Docker Compose
- PostgreSQL 15
- RabbitMQ
- Eclipse Mosquitto (MQTT Broker)

## Memulai

### Pengaturan Environment

1. Clone repository ini
2. Buat file `.env` di direktori root dengan variabel berikut:

```env
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=fleet_management
DB_PORT=5432
RABBITMQ_URL=amqp://guest:guest@localhost:5672/
```

### Menjalankan dengan Docker

Cara termudah untuk menjalankan aplikasi adalah menggunakan Docker Compose:

```bash
# Build dan jalankan semua service
docker-compose up -d

# atau jalankan dengan golang terpisah,saya biasa menggunakan ini (disarankan)
sudo docker-compose up -d postgres rabbitmq mqtt 

# Hentikan semua service
docker-compose down
```

### Menjalankan Secara Lokal menggunakan docker yang disarankan saya

1. Jalankan Golang
   ```bash
   go run main.go
    ```

2. Jalankan Seeder untuk insert data vehicle dummy
   ```bash
   go run database/seeders/main.go
    ```

3.  Jalankan MQTT Broker
    ```bash
    docker exec -it fleet-management-mqtt /bin/sh
    ```
    - mosquitto_pub -h localhost -p 1883 -t /fleet/vehicle/1/location -m '{"vehicle_id":"1","latitude":-6.2088,"longitude":106.8456,"timestamp":1715000000}'


## Endpoint API

### Kendaraan

- **GET** `/api/vehicles` - Daftar semua kendaraan
- **POST** `/api/vehicles` - Buat kendaraan baru
  ```json
  {
    "name": "Bus 001"
  }
  ```
- **GET** `/api/vehicles/:id` - Detail kendaraan
- **GET** `/api/vehicles/:id/location` - Lokasi terakhir kendaraan
- **GET** `/api/vehicles/:id/history` - Riwayat lokasi kendaraan
  - Query params: 
    - start (timestamp)
    - end (timestamp)

### Geofence

- **POST** `/api/geofences` - Buat geofence baru
curl --location 'http://localhost:3000/api/geofences' \
--header 'Content-Type: application/json' \
--data '{
    "name": "TJ Halte Blok M",
    "latitude": -6.2,
    "longitude": 106.8,
    "radius": 500
}'
- **GET** `/api/geofences` - Daftar semua geofence
- **POST** `/api/geofences` - Buat geofence baru
  ```json
  {
    "name": "Terminal Pulogadung",
    "latitude": -6.2088,
    "longitude": 106.8456,
    "radius": 50
  }
  ```
- **GET** `/api/geofences/:id` - Detail geofence
- **PUT** `/api/geofences/:id` - Update geofence
- **DELETE** `/api/geofences/:id` - Hapus geofence

## Skema Database

### Tabel

1. **vehicles**
   - id (SERIAL PRIMARY KEY)
   - name (VARCHAR)
   - latitude (DOUBLE PRECISION)
   - longitude (DOUBLE PRECISION)
   - last_seen (TIMESTAMP WITH TIME ZONE)
   - created_at, updated_at, deleted_at

2. **vehicle_locations**
   - id (SERIAL PRIMARY KEY)
   - vehicle_id (INTEGER, FK)
   - latitude (DOUBLE PRECISION)
   - longitude (DOUBLE PRECISION)
   - timestamp (TIMESTAMP WITH TIME ZONE)

3. **geofences**
   - id (SERIAL PRIMARY KEY)
   - name (VARCHAR)
   - latitude (DOUBLE PRECISION)
   - longitude (DOUBLE PRECISION)
   - radius (DOUBLE PRECISION, dalam meter)
   - created_at, updated_at, deleted_at

## Arsitektur

Sistem terdiri dari beberapa komponen:

1. **HTTP Server**: Menangani request REST API menggunakan framework Fiber
2. **MQTT Client**: Subscribe ke update lokasi kendaraan secara real-time
3. **RabbitMQ Client**: Memproses update lokasi secara asinkron
4. **PostgreSQL**: Menyimpan data kendaraan, riwayat lokasi, dan geofence

### Testing

Koleksi Postman tersedia di direktori `postman` untuk testing API.

## Monitoring

- Interface Management RabbitMQ: http://localhost:15672
  - Username: guest
  - Password: guest

## Troubleshooting

1. Jika koneksi database gagal:
   - Pastikan PostgreSQL berjalan
   - Verifikasi kredensial database di file .env
   - Pastikan database sudah dibuat

2. Jika koneksi MQTT gagal:
   - Pastikan broker Mosquitto berjalan
   - Verifikasi pengaturan koneksi MQTT

3. Jika koneksi RabbitMQ gagal:
   - Pastikan service RabbitMQ berjalan
   - Verifikasi kredensial dan URL RabbitMQ

## Fitur Utama

- **Pelacakan Real-time**: Menerima update lokasi kendaraan melalui MQTT
- **Riwayat Lokasi**: Menyimpan dan mengambil riwayat pergerakan kendaraan
- **Geofencing**: Membuat dan mengelola area geografis untuk monitoring
- **REST API**: Interface lengkap untuk manajemen kendaraan dan geofence
- **Scalable Architecture**: Menggunakan message queue untuk pemrosesan asinkron
