# Deployment Guide

This guide covers deploying the Webhook Testing Service backend to the Driven Solutions VPS.

## Prerequisites

- SSH access to VPS: `46.250.248.195`
- Domain configured: `webhooklab.drivensolutions.xyz` (or your chosen domain)
- Stripe account with API keys
- SMTP credentials for email

## VPS Setup

### 1. Connect to VPS

```bash
ssh asuna@46.250.248.195
```

### 2. Create Application Directory

```bash
sudo mkdir -p /opt/webhooklab
sudo chown asuna:asuna /opt/webhooklab
cd /opt/webhooklab
```

### 3. Clone/Upload Application

**Option A: Git Clone (if using Git)**
```bash
git clone <repository-url> .
```

**Option B: SCP from local machine**
```bash
# From your local machine
scp -r webhook-service/ asuna@46.250.248.195:/opt/webhooklab/
```

## Database Setup

### 1. Create PostgreSQL Database

```bash
sudo -u postgres psql
```

```sql
CREATE DATABASE webhooklab;
CREATE USER webhooklab WITH PASSWORD 'STRONG_PASSWORD_HERE';
GRANT ALL PRIVILEGES ON DATABASE webhooklab TO webhooklab;
\q
```

### 2. Run Migrations

```bash
cd /opt/webhooklab
psql -U webhooklab -d webhooklab -f migrations/001_initial_schema.sql
```

## Environment Configuration

### 1. Create Production .env File

```bash
nano /opt/webhooklab/.env
```

Add the following (replace with your actual values):

```env
# Server Configuration
PORT=8080
BASE_URL=https://webhooklab.drivensolutions.xyz

# Database
DATABASE_URL=postgres://webhooklab:YOUR_DB_PASSWORD@localhost:5432/webhooklab?sslmode=disable

# JWT Secret (generate with: openssl rand -hex 32)
JWT_SECRET=your-generated-secret-key-here

# SMTP Configuration
SMTP_HOST=mail.drivensolutions.xyz
SMTP_USERNAME=webhooklab@drivensolutions.xyz
SMTP_PASSWORD=your-smtp-password
SMTP_FROM=noreply@webhooklab.drivensolutions.xyz

# Stripe Configuration (use production keys)
STRIPE_SECRET_KEY=sk_live_...
STRIPE_PRICE_ID=price_...
STRIPE_WEBHOOK_SECRET=whsec_...
```

### 2. Secure the .env File

```bash
chmod 600 /opt/webhooklab/.env
```

## Docker Deployment

### 1. Install Docker (if not already installed)

```bash
sudo apt update
sudo apt install -y docker.io docker-compose
sudo systemctl enable docker
sudo systemctl start docker
sudo usermod -aG docker asuna
```

Log out and back in for group changes to take effect.

### 2. Build and Start Services

```bash
cd /opt/webhooklab
docker-compose up -d
```

### 3. Check Service Status

```bash
docker-compose ps
docker-compose logs -f api
```

## Nginx Reverse Proxy Setup

### 1. Create Nginx Configuration

```bash
sudo nano /etc/nginx/sites-available/webhooklab
```

Add the following:

```nginx
server {
    listen 80;
    server_name webhooklab.drivensolutions.xyz;

    # Redirect HTTP to HTTPS
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name webhooklab.drivensolutions.xyz;

    # SSL Configuration (adjust paths as needed)
    ssl_certificate /etc/letsencrypt/live/webhooklab.drivensolutions.xyz/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/webhooklab.drivensolutions.xyz/privkey.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;

    # Logging
    access_log /var/log/nginx/webhooklab-access.log;
    error_log /var/log/nginx/webhooklab-error.log;

    # Proxy settings
    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        # Timeouts
        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;
    }

    # Webhook capture endpoint - higher limits
    location /hook/ {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        # Larger body size for webhooks
        client_max_body_size 10M;
    }
}
```

### 2. Enable Site and Restart Nginx

```bash
sudo ln -s /etc/nginx/sites-available/webhooklab /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

## SSL Certificate Setup

### 1. Install Certbot

```bash
sudo apt install -y certbot python3-certbot-nginx
```

### 2. Obtain Certificate

```bash
sudo certbot --nginx -d webhooklab.drivensolutions.xyz
```

### 3. Setup Auto-Renewal

```bash
sudo systemctl enable certbot.timer
sudo systemctl start certbot.timer
```

## DNS Configuration

Add an A record for your domain:

```
Type: A
Name: webhooklab
Value: 46.250.248.195
TTL: 3600
```

Wait for DNS propagation (can take up to 24 hours, usually much faster).

## Stripe Configuration

### 1. Set Up Webhook Endpoint

In Stripe Dashboard:
1. Go to Developers → Webhooks
2. Add endpoint: `https://webhooklab.drivensolutions.xyz/api/billing/webhook`
3. Select events:
   - `checkout.session.completed`
   - `customer.subscription.deleted`
4. Copy the webhook signing secret
5. Add it to your `.env` file as `STRIPE_WEBHOOK_SECRET`

### 2. Create Product and Price

1. Go to Products in Stripe Dashboard
2. Create product: "WebhookLab Pro"
3. Add price: $12/month (recurring)
4. Copy the Price ID
5. Add it to your `.env` file as `STRIPE_PRICE_ID`

### 3. Restart Service

```bash
cd /opt/webhooklab
docker-compose restart api
```

## Systemd Service (Alternative to Docker Compose)

If you prefer systemd over Docker Compose:

### 1. Build Binary

```bash
cd /opt/webhooklab
go build -o server ./cmd/server
```

### 2. Create Systemd Service

```bash
sudo nano /etc/systemd/system/webhooklab.service
```

```ini
[Unit]
Description=WebhookLab API Service
After=network.target postgresql.service

[Service]
Type=simple
User=asuna
WorkingDirectory=/opt/webhooklab
ExecStart=/opt/webhooklab/server
EnvironmentFile=/opt/webhooklab/.env
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

### 3. Enable and Start Service

```bash
sudo systemctl daemon-reload
sudo systemctl enable webhooklab
sudo systemctl start webhooklab
sudo systemctl status webhooklab
```

## Monitoring and Maintenance

### View Logs

**Docker Compose:**
```bash
docker-compose logs -f api
```

**Systemd:**
```bash
sudo journalctl -u webhooklab -f
```

### Check Service Health

```bash
curl https://webhooklab.drivensolutions.xyz/health
```

### Database Backup

```bash
# Create backup
pg_dump -U webhooklab webhooklab > backup-$(date +%Y%m%d).sql

# Restore backup
psql -U webhooklab webhooklab < backup-20260207.sql
```

### Update Application

```bash
cd /opt/webhooklab
git pull  # or upload new files

# With Docker
docker-compose down
docker-compose build
docker-compose up -d

# With systemd
go build -o server ./cmd/server
sudo systemctl restart webhooklab
```

## Troubleshooting

### Service Won't Start

```bash
# Check logs
docker-compose logs api
# or
sudo journalctl -u webhooklab -n 50

# Check environment variables
cat /opt/webhooklab/.env

# Test database connection
psql $DATABASE_URL
```

### Nginx 502 Bad Gateway

```bash
# Check if API is running
curl http://localhost:8080/health

# Check nginx error logs
sudo tail -f /var/log/nginx/webhooklab-error.log
```

### Email Not Sending

```bash
# Test SMTP connection
telnet mail.drivensolutions.xyz 587

# Check logs for email errors
docker-compose logs api | grep -i smtp
```

### Stripe Webhooks Failing

1. Check webhook logs in Stripe Dashboard
2. Verify webhook secret in `.env` matches Stripe
3. Ensure endpoint is publicly accessible
4. Check application logs for webhook processing errors

## Security Checklist

- [ ] Strong database password set
- [ ] JWT secret is cryptographically secure (min 32 characters)
- [ ] `.env` file has restricted permissions (600)
- [ ] SSL/TLS certificate installed and auto-renewal working
- [ ] Firewall configured (allow 80, 443, 22)
- [ ] Regular database backups scheduled
- [ ] Nginx configured to limit request body size
- [ ] CORS properly configured for your frontend domain
- [ ] Stripe webhook signature verification enabled
- [ ] PostgreSQL remote access disabled (or secured)

## Performance Optimization

### Database Indexes

The migration includes necessary indexes, but verify they exist:

```sql
-- Check indexes
\di

-- Additional indexes for performance (if needed)
CREATE INDEX CONCURRENTLY idx_webhooks_user_id 
  ON webhooks(project_id) WHERE created_at > NOW() - INTERVAL '30 days';
```

### Database Connection Pooling

PostgreSQL is configured for connection pooling by default. Monitor connections:

```sql
SELECT count(*) FROM pg_stat_activity;
```

### Nginx Caching (Optional)

For static content, add to nginx config:

```nginx
location ~* \.(jpg|jpeg|png|gif|ico|css|js)$ {
    expires 1y;
    add_header Cache-Control "public, immutable";
}
```

## Monitoring Setup (Optional)

### Prometheus Metrics

Add prometheus client to Go app for metrics collection.

### Uptime Monitoring

Use a service like UptimeRobot to monitor:
- `https://webhooklab.drivensolutions.xyz/health`

### Log Aggregation

Consider setting up:
- Logrotate for nginx logs
- Centralized logging (ELK stack, Loki, etc.)

## Scaling Considerations

### Current Setup Limitations

- Single server (no high availability)
- PostgreSQL on same server
- No caching layer

### Future Scaling Options

1. **Add Redis for rate limiting and caching**
2. **Separate database server**
3. **Load balancer with multiple API instances**
4. **CDN for static assets**
5. **Horizontal scaling with Kubernetes**

## Backup Strategy

### Automated Daily Backups

```bash
# Create backup script
sudo nano /opt/scripts/backup-webhooklab.sh
```

```bash
#!/bin/bash
BACKUP_DIR="/opt/backups/webhooklab"
DATE=$(date +%Y%m%d-%H%M%S)

mkdir -p $BACKUP_DIR
pg_dump -U webhooklab webhooklab | gzip > $BACKUP_DIR/db-$DATE.sql.gz

# Keep only last 7 days
find $BACKUP_DIR -name "db-*.sql.gz" -mtime +7 -delete
```

```bash
# Make executable
sudo chmod +x /opt/scripts/backup-webhooklab.sh

# Add to crontab (daily at 2 AM)
crontab -e
# Add: 0 2 * * * /opt/scripts/backup-webhooklab.sh
```

## Support

For deployment assistance, contact Kuni-chan (infrastructure) or check the main README.md.
