# Docker dan Azure Deployment

Docker menjalankan frontend React, API Go, dan PostgreSQL lokal. Untuk Azure, gunakan Azure Container Apps untuk frontend/API dan Azure Database for PostgreSQL Flexible Server untuk database produksi; jangan gunakan container database lokal sebagai penyimpanan produksi.

## Jalankan lokal dengan Docker Compose

Prasyarat: Docker Engine dan Docker Compose v2.

```sh
cp .env.example .env
```

Ubah `DB_PASS` dan `JWT_SECRET` di `.env`. `ENCRYPTION_KEY` harus tepat 32 byte; nilai contoh hanya untuk penggunaan lokal. Kemudian:

```sh
docker compose up --build
```

- Dashboard: <http://localhost:8000> (port dapat diubah lewat `FRONTEND_LOCAL_PORT`)
- API health: <http://localhost:8080/health> (port dapat diubah lewat `API_LOCAL_PORT`)
- PostgreSQL di container tetap menggunakan port 5432; dari host lokal dapat diakses melalui `localhost:5433` (`DB_LOCAL_PORT` di `.env`, default 5433). API tetap terhubung ke `db:5432` di jaringan Docker.

Jika port host sudah digunakan, ubah `API_LOCAL_PORT`/`FRONTEND_LOCAL_PORT` di `.env` dan sesuaikan `VITE_API_URL` dengan port API yang dipilih.

API membuat dan menjalankan migrasi ketika mulai. Database lokal PostgreSQL 18 disimpan di volume `postgres18_data`; `docker compose down` mempertahankannya. **Jangan** gunakan `docker compose down -v` kecuali memang ingin menghapus seluruh data lokal. Volume lama PostgreSQL 16 (`postgres_data`) tidak dipakai atau dihapus oleh konfigurasi ini.

Untuk membuka PostgreSQL CLI di container: `docker compose exec db psql -U stock -d stock_api` (sesuaikan user/database jika `.env` diubah).

`GMAIL_CRON_ENABLED=false` digunakan untuk Compose lokal agar proses sinkronisasi latar belakang tidak berjalan tanpa konfigurasi Gmail. Aktifkan dan konfigurasi OAuth/Gmail secara terpisah bila perlu menguji fitur tersebut.

## Deploy ke Azure

Panduan ini memakai Azure Container Apps untuk menjalankan image Docker, Azure Container Registry (ACR) untuk menyimpan image, dan Azure Database for PostgreSQL Flexible Server untuk data persisten. Perintah CLI di bawah ditujukan untuk Bash/Azure Cloud Shell. Nama ACR harus unik secara global dan hanya berisi huruf/angka.

### 1. Siapkan Azure CLI dan resource

Login, pilih subscription, dan buat resource group. Pilih region yang mendukung Container Apps dan PostgreSQL Flexible Server di subscription Anda.

```sh
az login
az account set --subscription "<SUBSCRIPTION_ID>"
az extension add --name containerapp --upgrade

RG="stock-aggregator-rg"
LOCATION="southeastasia"
ACR="stockagg$(openssl rand -hex 4)"
PG_SERVER="stockagg-pg-$(openssl rand -hex 4)"
ACA_ENV="stock-aggregator-env"
IDENTITY="stock-aggregator-pull"

az group create --name "$RG" --location "$LOCATION"
az acr create --resource-group "$RG" --name "$ACR" --sku Basic
az containerapp env create \
  --name "$ACA_ENV" \
  --resource-group "$RG" \
  --location "$LOCATION"
```

Simpan nilai `ACR`, `PG_SERVER`, dan nama resource yang dibuat. Jangan membuat database PostgreSQL di container, karena filesystem container bersifat sementara.

### 2. Buat PostgreSQL terkelola

Generate password yang aman untuk admin PostgreSQL. Simpan dengan password manager; jangan commit atau menaruhnya di file repo.

```sh
PG_ADMIN="stockadmin"
PG_PASSWORD="$(openssl rand -hex 24)"

az postgres flexible-server create \
  --resource-group "$RG" \
  --name "$PG_SERVER" \
  --location "$LOCATION" \
  --admin-user "$PG_ADMIN" \
  --admin-password "$PG_PASSWORD" \
  --sku-name Standard_B1ms \
  --tier Burstable \
  --storage-size 32 \
  --version 18 \
  --public-access 0.0.0.0

az postgres flexible-server db create \
  --resource-group "$RG" \
  --server-name "$PG_SERVER" \
  --database-name stock_api
```

`--public-access 0.0.0.0` mengizinkan koneksi dari Azure services; ini praktis untuk uji awal, tetapi bukan isolasi jaringan per aplikasi. Untuk produksi, gunakan private networking/VNet antara Container Apps dan PostgreSQL, atau batasi firewall PostgreSQL ke egress IP yang diperlukan. Jangan tambahkan akses database dari seluruh internet. PostgreSQL Flexible Server mewajibkan TLS; connection string di bawah menyetel `sslmode=require`.

Buat URL koneksi. Password di atas hanya memakai karakter hex sehingga aman dalam URL:

```sh
PG_HOST="$(az postgres flexible-server show \
  --resource-group "$RG" \
  --name "$PG_SERVER" \
  --query fullyQualifiedDomainName --output tsv)"
DB_URL="postgres://${PG_ADMIN}:${PG_PASSWORD}@${PG_HOST}:5432/stock_api?sslmode=require"
JWT_SECRET="$(openssl rand -hex 32)"
ENCRYPTION_KEY="$(openssl rand -hex 16)"
```

`ENCRYPTION_KEY` harus tepat 32 byte. Gunakan nilai baru yang persisten; menggantinya nanti dapat membuat token OAuth yang sudah tersimpan tidak dapat didekripsi.

### 3. Build dan push image ke ACR

Buat API terlebih dahulu agar mendapat URL publiknya. `az acr build` dapat digunakan jika fitur build ACR tersedia di region registry. Jika perintah gagal dengan `NoRegisteredProviderFound` untuk `registries/listBuildSourceUploadUrl`, build image dengan Docker lokal lalu push ke ACR:

```sh
az acr build \
  --registry "$ACR" \
  --image stock-api:latest \
  --file api/Dockerfile \
  .
```

Jika build ACR tidak tersedia di region, gunakan Docker lokal:

```sh
az acr login --name "$ACR"
docker build -f api/Dockerfile -t "$ACR.azurecr.io/stock-api:latest" .
docker push "$ACR.azurecr.io/stock-api:latest"

az identity create --resource-group "$RG" --name "$IDENTITY"
IDENTITY_ID="$(az identity show \
  --resource-group "$RG" --name "$IDENTITY" --query id --output tsv)"
IDENTITY_PRINCIPAL_ID="$(az identity show \
  --resource-group "$RG" --name "$IDENTITY" --query principalId --output tsv)"
ACR_ID="$(az acr show --resource-group "$RG" --name "$ACR" --query id --output tsv)"

az role assignment create \
  --assignee "$IDENTITY_PRINCIPAL_ID" \
  --scope "$ACR_ID" \
  --role AcrPull
```

Container Apps menggunakan managed identity untuk pull image. Pastikan ACR mengizinkan autentikasi token ARM:

```sh
az acr config authentication-as-arm show -r "$ACR" --output table
```

Jika statusnya `disabled`, aktifkan:

```sh
az acr config authentication-as-arm update -r "$ACR" --status enabled
```

Role assignment dapat memerlukan waktu singkat untuk berlaku. Deploy API dengan secret Azure Container Apps (secret tidak dimasukkan ke image):

```sh
az containerapp create \
  --name stock-aggregator-api \
  --resource-group "$RG" \
  --environment "$ACA_ENV" \
  --image "$ACR.azurecr.io/stock-api:latest" \
  --registry-server "$ACR.azurecr.io" \
  --registry-identity "$IDENTITY_ID" \
  --user-assigned "$IDENTITY_ID" \
  --ingress external \
  --target-port 8080 \
  --min-replicas 1 \
  --max-replicas 1 \
  --secrets "db-url=$DB_URL" "jwt-secret=$JWT_SECRET" "encryption-key=$ENCRYPTION_KEY" \
  --env-vars \
    ENV=production \
    PORT=8080 \
    DB_NAME=stock_api \
    DB_URL=secretref:db-url \
    JWT_SECRET=secretref:jwt-secret \
    ENCRYPTION_KEY=secretref:encryption-key \
    GMAIL_CRON_ENABLED=false
```

Simpan URL API:

```sh
API_FQDN="$(az containerapp show \
  --name stock-aggregator-api \
  --resource-group "$RG" \
  --query properties.configuration.ingress.fqdn --output tsv)"
API_URL="https://${API_FQDN}"
```

Pertahankan satu replika API: proses ini menjalankan scheduler dan cache/rate limit dalam memori. Jangan scale horizontal sebelum pekerjaan terjadwal dan state tersebut dibuat aman untuk banyak replika.

### 4. Build dan deploy frontend

`VITE_API_URL` dimasukkan ke bundle saat build, maka image frontend harus dibangun dengan URL API yang sudah aktif.

```sh
az acr build \
  --registry "$ACR" \
  --image stock-aggregator-frontend:latest \
  --file frontend/Dockerfile \
  --build-arg "VITE_API_URL=$API_URL" \
  .
```

Jika build ACR tidak tersedia di region, gunakan Docker lokal:

```sh
az acr login --name "$ACR"
docker build \
  --build-arg "VITE_API_URL=$API_URL" \
  -f frontend/Dockerfile \
  -t "$ACR.azurecr.io/stock-aggregator-frontend:latest" .
docker push "$ACR.azurecr.io/stock-aggregator-frontend:latest"

az containerapp create \
  --name stock-aggregator-web \
  --resource-group "$RG" \
  --environment "$ACA_ENV" \
  --image "$ACR.azurecr.io/stock-aggregator-frontend:latest" \
  --registry-server "$ACR.azurecr.io" \
  --registry-identity "$IDENTITY_ID" \
  --user-assigned "$IDENTITY_ID" \
  --ingress external \
  --target-port 80 \
  --min-replicas 1 \
  --max-replicas 2
```

Ambil URL frontend dan set konfigurasi API:

```sh
WEB_FQDN="$(az containerapp show \
  --name stock-aggregator-web \
  --resource-group "$RG" \
  --query properties.configuration.ingress.fqdn --output tsv)"
WEB_URL="https://${WEB_FQDN}"

az containerapp update \
  --name stock-aggregator-api \
  --resource-group "$RG" \
  --set-env-vars "FRONTEND_URL=$WEB_URL"
```

Frontend: `https://${WEB_FQDN}`. Periksa API dengan `curl "https://${API_FQDN}/health"`.

### 5. Konfigurasi OAuth dan secrets opsional

Jika menggunakan Google login atau Gmail sync, tambahkan domain API callback `https://${API_FQDN}/auth/google/callback` ke **Authorized redirect URIs** pada Google OAuth Client. Atur `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, dan `GOOGLE_REDIRECT_URL` di Container App API; simpan `GOOGLE_CLIENT_SECRET` sebagai Container Apps secret, bukan env value biasa. Untuk Gmail sync, konfigurasi credential dan scheduler yang diperlukan, lalu ubah `GMAIL_CRON_ENABLED` menjadi `true`.

Contoh menyimpan client secret tanpa menaruh nilainya di repo:

```sh
GOOGLE_CLIENT_ID="<GOOGLE_CLIENT_ID>"
read -rsp "Google client secret: " GOOGLE_CLIENT_SECRET
printf '\n'
az containerapp secret set \
  --name stock-aggregator-api \
  --resource-group "$RG" \
  --secrets "google-client-secret=$GOOGLE_CLIENT_SECRET"
az containerapp update \
  --name stock-aggregator-api \
  --resource-group "$RG" \
  --set-env-vars \
    "GOOGLE_CLIENT_ID=$GOOGLE_CLIENT_ID" \
    GOOGLE_CLIENT_SECRET=secretref:google-client-secret \
    "GOOGLE_REDIRECT_URL=$API_URL/auth/google/callback" \
    "FRONTEND_URL=$WEB_URL"
unset GOOGLE_CLIENT_SECRET
```

Opsional: atur `GEMINI_API_KEY` dan `GEMINI_MODEL` jika fitur Gemini digunakan.

### 6. Catatan sebelum membuka aplikasi ke pengguna

- Untuk database yang sudah berisi data, buat backup terlebih dahulu dan ikuti catatan deployment/migrasi di [api/README.md](./api/README.md). API menjalankan migrasi otomatis saat startup.
- Catatan [frontend/README.md](./frontend/README.md) menyebut endpoint holdings saat ini belum mengisolasi data berdasarkan `user_id`. Jangan mengekspos aplikasi ke internet atau mengizinkan pengguna lain mendaftar sebelum isolasi data diperbaiki dan diverifikasi; batasi akses aplikasi lewat jaringan tepercaya/auth gateway.
- Buat backup PostgreSQL terjadwal dan uji proses restore. Jangan mengandalkan filesystem container untuk data.
- Gunakan custom domain/HTTPS dari Container Apps atau Front Door bila diperlukan. Setelah domain berubah, perbarui `FRONTEND_URL`, Google OAuth redirect URI, lalu rebuild frontend jika URL API juga berubah.
- Perbarui image dengan tag versi unik, bukan `latest`, untuk deployments/rollbacks yang dapat dilacak.
