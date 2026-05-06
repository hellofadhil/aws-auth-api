# Auth API

Auth microservice sederhana menggunakan `Gin`, `GORM`, dan `PostgreSQL`.

## Setup

1. Copy `.env.example` menjadi `.env`
2. Isi `DATABASE_URL` sesuai koneksi PostgreSQL kamu
3. Isi `JWT_SECRET` untuk kebutuhan signing JWT
4. Download dependency:

```bash
go mod tidy
```

5. Jalankan migration:

```bash
go run ./cmd/api migrate
```

6. Jalankan service:

```bash
go run ./cmd/api serve
```

Jika command tidak diisi, default-nya adalah `serve`.

## Endpoint

- `GET /`
- `GET /health`
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `GET /api/v1/auth/me` requires bearer token JWT

## Contoh body register

```json
{
  "name": "Gaske",
  "email": "gaske@example.com",
  "password": "supersecret123"
}
```

## Contoh body login

```json
{
  "email": "gaske@example.com",
  "password": "supersecret123"
}
```

## Catatan GORM

Project ini memakai pola `Gin` + `GORM`:

- koneksi database ada di `internal/database/postgres.go`
- config environment ada di `internal/config/config.go`
- migrate dijalankan manual lewat `go run ./cmd/api migrate`
- auth memakai JWT dan password di-hash dengan `bcrypt`

## CI/CD

Workflow GitHub Actions ada di `.github/workflows/auth-api.yml`.

- Pull request atau perubahan ke `auth-api/**` akan menjalankan format check, `go test ./...`, dan `go build ./...`
- Push ke branch `main` akan lanjut build dan publish Docker image ke `ghcr.io/<github-username>/auth-api`

Untuk CD, pastikan repository ada di GitHub dan GitHub Packages/GHCR aktif.
