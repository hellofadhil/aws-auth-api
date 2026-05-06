# Deploy Guide

Panduan deploy `auth-api` ke AWS EC2 Ubuntu 24 menggunakan:

- Go
- Nginx
- systemd
- GitHub Actions

## 1. Buat EC2

Siapkan EC2 Ubuntu 24.

Security Group minimal:

- `22` untuk SSH
- `80` untuk HTTP
- `443` untuk HTTPS nanti kalau pakai SSL

## 2. Install dependency dasar di EC2

SSH ke EC2:

```bash
ssh -i "C:\Users\gaske\Downloads\simple-api.pem" ubuntu@ec2-54-255-157-60.ap-southeast-1.compute.amazonaws.com
```

Lalu install package dasar:

```bash
sudo apt update && sudo apt upgrade -y
sudo apt install -y git curl unzip nginx
```

Install Go:

```bash
cd /tmp
curl -LO https://go.dev/dl/go1.26.0.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.26.0.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
go version
```

## 3. Clone project ke server

Project disimpan di:

```bash
/home/ubuntu/auth-api
```

Clone repo:

```bash
cd /home/ubuntu
git clone https://github.com/hellofadhil/aws-auth-api.git auth-api
cd /home/ubuntu/auth-api
```

Kalau `auth-api` ada di dalam monorepo, sesuaikan URL repo dan folder targetnya.

## 4. Buat environment production

Buat file `.env`:

```bash
cat > /home/ubuntu/auth-api/.env <<'EOF'
APP_ENV=production
PORT=8080
DATABASE_URL=postgresql://YOUR_USER:YOUR_PASSWORD@YOUR_HOST/YOUR_DB?sslmode=verify-full&channel_binding=require
JWT_SECRET=replace-with-a-long-random-secret
JWT_EXPIRES_IN=24h
EOF
```

Edit jika perlu:

```bash
nano /home/ubuntu/auth-api/.env
```

## 5. Install dependency project dan build binary

```bash
cd /home/ubuntu/auth-api
go mod tidy
go build -o auth-api ./cmd/api
./auth-api migrate
```

Perintah `./auth-api migrate` akan menjalankan `AutoMigrate` untuk tabel `users`.

## 6. Buat service systemd

Buat file:

```bash
sudo tee /etc/systemd/system/auth-api.service > /dev/null <<'EOF'
[Unit]
Description=Auth API Gin service
After=network.target

[Service]
Type=simple
User=ubuntu
WorkingDirectory=/home/ubuntu/auth-api
EnvironmentFile=/home/ubuntu/auth-api/.env
ExecStart=/home/ubuntu/auth-api/auth-api serve
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF
```

Aktifkan service:

```bash
sudo systemctl daemon-reload
sudo systemctl enable auth-api
sudo systemctl start auth-api
sudo systemctl status auth-api --no-pager -l
```

Cek log kalau ada error:

```bash
journalctl -u auth-api -n 100 --no-pager
```

## 7. Setup Nginx

Hapus default site:

```bash
sudo rm -f /etc/nginx/sites-enabled/default
```

Buat config Nginx:

```bash
sudo tee /etc/nginx/sites-available/auth-api > /dev/null <<'EOF'
server {
    listen 80;
    server_name ec2-54-254-219-33.ap-southeast-1.compute.amazonaws.com;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
EOF
```

Enable Nginx config:

```bash
sudo ln -sf /etc/nginx/sites-available/auth-api /etc/nginx/sites-enabled/auth-api
sudo nginx -t
sudo systemctl restart nginx
sudo systemctl status nginx --no-pager
```

## 8. Test aplikasi

Test dari server:

```bash
curl http://127.0.0.1:8080/health
curl http://localhost/health
```

Test dari browser:

```text
http://54.254.219.33/
http://54.254.219.33/health
```

Expected:

```json
{"message":"auth-api is healthy"}
```

## 9. Buat akses sudo untuk deploy

Supaya GitHub Actions bisa restart service tanpa password:

```bash
sudo tee /etc/sudoers.d/auth-api-deploy > /dev/null <<'EOF'
ubuntu ALL=NOPASSWD: /bin/systemctl restart auth-api, /bin/systemctl status auth-api
EOF
sudo chmod 440 /etc/sudoers.d/auth-api-deploy
```

## 10. GitHub Actions secrets

Di GitHub repo:

`Settings -> Secrets and variables -> Actions`

Isi:

- `EC2_HOST` = `ec2-54-254-219-33.ap-southeast-1.compute.amazonaws.com`
- `EC2_USER` = `ubuntu`
- `EC2_PORT` = `22`
- `APP_DIR` = `/home/ubuntu/auth-api`
- `EC2_SSH_KEY` = isi file `auth-api.pem`

Kalau ambil isi `.pem` dari Windows PowerShell:

```powershell
Get-Content "C:\Users\gaske\Downloads\auth-api.pem" -Raw
```

Copy seluruh output ke secret `EC2_SSH_KEY`.

## 11. Workflow GitHub Actions

Workflow CI/CD saat ini ada di:

```text
.github/workflows/auth-api.yml
```

Kalau `auth-api` adalah subfolder dari repo yang lebih besar, file workflow harus ada di root repository, bukan di dalam subfolder project.

Flow deploy yang disarankan:

1. Push ke branch `main`
2. GitHub Actions jalan
3. Runner build dan test `auth-api`
4. Runner SSH ke EC2
5. Server update code
6. Server build ulang binary
7. Server jalankan `./auth-api migrate`
8. Service `auth-api` di-restart

## 12. Command deploy manual

Kalau mau deploy manual tanpa GitHub Actions:

```bash
cd /home/ubuntu/auth-api
git fetch origin main
git checkout main
git reset --hard origin/main
go mod tidy
go build -o auth-api ./cmd/api
./auth-api migrate
sudo systemctl restart auth-api
sudo systemctl status auth-api --no-pager -l
```

## 13. Troubleshooting

Kalau app error:

```bash
sudo systemctl status auth-api --no-pager -l
journalctl -u auth-api -n 100 --no-pager
```

Kalau Nginx error:

```bash
sudo nginx -t
sudo systemctl status nginx --no-pager
```

Kalau port 8080 tidak kebuka:

```bash
ss -ltnp | grep 8080
```

Kalau repo tidak bisa update:

```bash
cd /home/ubuntu/auth-api
git fetch origin main
```

## 14. Catatan penting

- Jangan edit code langsung di server kalau pakai flow deploy ini, karena deploy manual di atas memakai:

```bash
git reset --hard origin/main
```

- Jangan commit `.env` ke GitHub.
- Ganti `JWT_SECRET` production dengan value random yang panjang.
- Setelah setup selesai, rotasi credential database kalau sebelumnya pernah terekspos.
