# راهنمای دیپلوی - SkyPardaz Portfolio

## روش ۱: دیپلوی روی سرور VPS (Ubuntu/Debian)

### مرحله ۱: ساخت باینری
```bash
# ساخت برای Linux
GOOS=linux GOARCH=amd64 go build -o portfolio-server main.go
```

### مرحله ۲: انتقال فایل‌ها به سرور
```bash
# انتقال با scp
scp -r portfolio-server index.html index-fa.html data.json static/ media/ user@your-server:/var/www/portfolio/
```

### مرحله ۳: نصب سرویس Systemd
```bash
# کپی فایل service
sudo cp deploy/skypardaz-portfolio.service /etc/systemd/system/

# فعال‌سازی و اجرا
sudo systemctl daemon-reload
sudo systemctl enable skypardaz-portfolio
sudo systemctl start skypardaz-portfolio

# چک کردن وضعیت
sudo systemctl status skypardaz-portfolio
```

### مرحله ۴: تنظیم Nginx (Reverse Proxy)
```nginx
server {
    listen 80;
    server_name yourdomain.com www.yourdomain.com;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
    }
}
```

### مرحله ۵: نصب SSL با Certbot
```bash
sudo apt install certbot python3-certbot-nginx
sudo certbot --nginx -d yourdomain.com -d www.yourdomain.com
```

---

## روش ۲: دیپلوی با Docker

### Dockerfile
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod .
COPY main.go .
RUN go build -o portfolio-server main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/portfolio-server .
COPY index.html index-fa.html data.json ./
COPY static/ ./static/
COPY media/ ./media/
EXPOSE 8080
CMD ["./portfolio-server"]
```

### اجرا با Docker
```bash
docker build -t skypardaz-portfolio .
docker run -d -p 8080:8080 --name portfolio skypardaz-portfolio
```

---

## روش ۳: دیپلوی روی پلتفرم‌های ابری

### Railway.app
1. حساب بسازید در [railway.app](https://railway.app)
2. پروژه را به GitHub push کنید
3. در Railway یک پروژه جدید بسازید و repo را انتخاب کنید
4. Railway خودکار Go را شناسایی و دیپلوی می‌کند

### Render.com
1. حساب بسازید در [render.com](https://render.com)
2. New Web Service بزنید
3. Repo را وصل کنید
4. Build Command: `go build -o main .`
5. Start Command: `./main`

### Fly.io
```bash
# نصب flyctl
curl -L https://fly.io/install.sh | sh

# لاگین
fly auth login

# ایجاد و دیپلوی
fly launch
fly deploy
```

---

## روش ۴: دیپلوی به عنوان سایت استاتیک

اگر نیاز به فرم تماس ندارید، می‌توانید فقط فایل‌های HTML را روی سرویس‌های رایگان مثل:
- **GitHub Pages**
- **Netlify**
- **Vercel**

آپلود کنید.

---

## نکات مهم

1. **متغیر محیطی PORT**: برنامه از متغیر `PORT` استفاده می‌کند
2. **فایل‌های استاتیک**: مطمئن شوید `static/` و `media/` همراه باینری باشند
3. **HTTPS**: حتماً SSL/TLS فعال کنید
4. **Firewall**: پورت مورد نیاز را باز کنید

## دستورات مفید

```bash
# چک کردن لاگ‌ها
sudo journalctl -u skypardaz-portfolio -f

# ریستارت سرویس
sudo systemctl restart skypardaz-portfolio

# توقف سرویس
sudo systemctl stop skypardaz-portfolio
```
