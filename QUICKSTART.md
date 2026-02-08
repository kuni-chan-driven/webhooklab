# Quick Start Guide

## Local Development (5 minutes)

```bash
cd webhook-service

# 1. Start services
docker-compose up -d

# 2. Check logs
docker-compose logs -f api

# 3. Test health endpoint
curl http://localhost:8080/health
# Should return: {"status":"ok"}

# 4. Create a test user
curl -X POST http://localhost:8080/api/auth/signup \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'

# 5. Get verification token from database
docker-compose exec postgres psql -U webhooklab -c \
  "SELECT verification_token FROM users WHERE email='test@example.com';"

# 6. Verify email (replace TOKEN)
curl -X POST http://localhost:8080/api/auth/verify-email \
  -H "Content-Type: application/json" \
  -d '{"token":"YOUR_TOKEN_HERE"}'

# 7. Login
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'
# Save the token from response

# 8. Create a project (replace YOUR_JWT_TOKEN)
curl -X POST http://localhost:8080/api/projects \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{"name":"Test Project"}'
# Save the hook_id from response

# 9. Send a test webhook (replace YOUR_HOOK_ID)
curl -X POST http://localhost:8080/hook/YOUR_HOOK_ID \
  -H "Content-Type: application/json" \
  -d '{"test":"hello world","timestamp":"2026-02-07"}'

# 10. List captured webhooks (replace PROJECT_ID and JWT_TOKEN)
curl http://localhost:8080/api/projects/PROJECT_ID/webhooks \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"

# Stop services
docker-compose down
```

## VPS Deployment (2-3 hours)

```bash
# 1. SSH to VPS
ssh asuna@46.250.248.195

# 2. Create directory
sudo mkdir -p /opt/webhooklab
sudo chown asuna:asuna /opt/webhooklab
cd /opt/webhooklab

# 3. Upload code (from local machine)
scp -r webhook-service/* asuna@46.250.248.195:/opt/webhooklab/

# 4. Create PostgreSQL database (on VPS)
sudo -u postgres psql << EOF
CREATE DATABASE webhooklab;
CREATE USER webhooklab WITH PASSWORD 'STRONG_PASSWORD_HERE';
GRANT ALL PRIVILEGES ON DATABASE webhooklab TO webhooklab;
\q
EOF

# 5. Run migrations
psql -U webhooklab -d webhooklab -f migrations/001_initial_schema.sql

# 6. Configure environment
cp .env.example .env
nano .env  # Edit with production values

# 7. Start services
docker-compose up -d

# 8. Check status
docker-compose ps
docker-compose logs -f api

# 9. Test locally
curl http://localhost:8080/health

# 10. Configure Nginx (see DEPLOYMENT.md for full config)
sudo nano /etc/nginx/sites-available/webhooklab
sudo ln -s /etc/nginx/sites-available/webhooklab /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx

# 11. Setup SSL
sudo certbot --nginx -d webhooklab.drivensolutions.xyz

# 12. Test public endpoint
curl https://webhooklab.drivensolutions.xyz/health
```

## Stripe Setup (30 minutes)

### 1. Create Product in Stripe Dashboard
- Go to Products → Add Product
- Name: "WebhookLab Pro"
- Price: $12/month (recurring)
- Copy the Price ID (starts with `price_`)

### 2. Create Webhook Endpoint
- Go to Developers → Webhooks → Add Endpoint
- URL: `https://webhooklab.drivensolutions.xyz/api/billing/webhook`
- Events to listen to:
  - `checkout.session.completed`
  - `customer.subscription.deleted`
- Copy the Webhook Signing Secret (starts with `whsec_`)

### 3. Update .env File
```bash
STRIPE_SECRET_KEY=sk_live_YOUR_SECRET_KEY
STRIPE_PRICE_ID=price_YOUR_PRICE_ID
STRIPE_WEBHOOK_SECRET=whsec_YOUR_WEBHOOK_SECRET
```

### 4. Restart Services
```bash
docker-compose restart api
```

## Useful Commands

### View logs
```bash
docker-compose logs -f api          # Follow API logs
docker-compose logs --tail=100 api  # Last 100 lines
```

### Database access
```bash
docker-compose exec postgres psql -U webhooklab

# Useful queries:
SELECT * FROM users;
SELECT * FROM projects WHERE user_id = 'USER_UUID';
SELECT * FROM webhooks WHERE project_id = 'PROJECT_UUID' ORDER BY created_at DESC LIMIT 10;
SELECT * FROM usage WHERE user_id = 'USER_UUID';
```

### Restart services
```bash
docker-compose restart api      # Restart API only
docker-compose restart          # Restart all services
docker-compose down && docker-compose up -d  # Full restart
```

### Check resource usage
```bash
docker stats                    # Real-time stats
docker-compose ps               # Service status
```

### Backup database
```bash
pg_dump -U webhooklab webhooklab > backup-$(date +%Y%m%d).sql
```

### Restore database
```bash
psql -U webhooklab webhooklab < backup-20260207.sql
```

### Update code
```bash
cd /opt/webhooklab
git pull  # or upload new files
docker-compose down
docker-compose build
docker-compose up -d
```

## Troubleshooting

### Service won't start
```bash
docker-compose logs api
# Check for configuration errors in .env
```

### Database connection failed
```bash
# Test connection
psql "postgresql://webhooklab:PASSWORD@localhost:5432/webhooklab"

# Check if PostgreSQL is running
docker-compose ps postgres
```

### Email not sending
```bash
# Check SMTP configuration in .env
# Test SMTP connection
telnet YOUR_SMTP_HOST 587
```

### Nginx 502 Bad Gateway
```bash
# Check if API is running
curl http://localhost:8080/health

# Check nginx logs
sudo tail -f /var/log/nginx/error.log
```

### Webhook not captured
```bash
# Check if hook_id is correct
# Check API logs for errors
docker-compose logs api | grep -i error

# Check usage limits
curl http://localhost:8080/api/user/usage \
  -H "Authorization: Bearer JWT_TOKEN"
```

## Environment Variables Reference

**Required:**
- `DATABASE_URL` - PostgreSQL connection string
- `JWT_SECRET` - Secret for JWT signing (32+ chars)
- `BASE_URL` - Public URL (e.g., https://webhooklab.io)
- `STRIPE_SECRET_KEY` - Stripe API key
- `STRIPE_PRICE_ID` - Stripe price ID for Pro plan
- `STRIPE_WEBHOOK_SECRET` - Stripe webhook signing secret
- `SMTP_HOST` - SMTP server hostname
- `SMTP_USERNAME` - SMTP username
- `SMTP_PASSWORD` - SMTP password
- `SMTP_FROM` - From email address

**Optional:**
- `PORT` - Server port (default: 8080)

## Support

- **Documentation:** See README.md, API.md, DEPLOYMENT.md
- **Issues:** Create GitHub issue
- **Infrastructure:** Contact Kuni-chan
- **Product:** Contact Rin

## Next Steps

1. **For Local Development:**
   - Follow "Local Development" section above
   - Read API.md for endpoint details
   - Test all endpoints

2. **For Production Deployment:**
   - Follow "VPS Deployment" section above
   - Complete "Stripe Setup" section
   - Read DEPLOYMENT.md for detailed instructions

3. **For Frontend Integration:**
   - API is available at `BASE_URL/api/*`
   - See API.md for complete endpoint reference
   - JWT tokens in `Authorization: Bearer TOKEN` header

---

**Quick Links:**
- [Complete Documentation](README.md)
- [API Reference](API.md)
- [Deployment Guide](DEPLOYMENT.md)
- [Project Status](PROJECT_STATUS.md)
