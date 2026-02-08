# WebhookLab Frontend Deployment Guide

Quick deployment checklist for getting the frontend live on the VPS.

## Prerequisites

- [x] Backend API running on port 8080
- [x] Domain: webhooklab.drivensolutions.xyz configured in DNS
- [ ] Nginx installed
- [ ] SSL certificate (Let's Encrypt)

## Deployment Steps

### 1. Create Web Directory

```bash
sudo mkdir -p /var/www/webhooklab
sudo chown $USER:$USER /var/www/webhooklab
```

### 2. Copy Frontend Files

```bash
# From your workspace
cd /home/openclaw/.openclaw/workspace/agents/productmgr/webhook-service/frontend
cp -r *.html *.js *.md /var/www/webhooklab/

# Or if deploying from remote:
scp -r frontend/* user@46.250.248.195:/var/www/webhooklab/
```

### 3. Configure Nginx

```bash
# Copy example config
sudo cp nginx.conf.example /etc/nginx/sites-available/webhooklab

# Enable site
sudo ln -s /etc/nginx/sites-available/webhooklab /etc/nginx/sites-enabled/

# Test configuration
sudo nginx -t

# Reload Nginx
sudo systemctl reload nginx
```

### 4. Setup SSL (Let's Encrypt)

```bash
# Install Certbot (if not already installed)
sudo apt update
sudo apt install certbot python3-certbot-nginx

# Get certificate
sudo certbot --nginx -d webhooklab.drivensolutions.xyz

# Certbot will automatically configure SSL in Nginx
```

### 5. Verify Deployment

```bash
# Check if site is accessible
curl -I https://webhooklab.drivensolutions.xyz

# Should return: 200 OK

# Check backend proxy
curl https://webhooklab.drivensolutions.xyz/api/health
```

### 6. Test Frontend

Open in browser: https://webhooklab.drivensolutions.xyz

**Test checklist:**
- [ ] Landing page loads
- [ ] Sign up form works
- [ ] Login redirects work
- [ ] Dashboard requires auth
- [ ] Static files load (no 404s in console)

## File Permissions

```bash
# Set correct permissions
sudo chown -R www-data:www-data /var/www/webhooklab
sudo chmod -R 755 /var/www/webhooklab
```

## Troubleshooting

### Issue: 502 Bad Gateway

**Cause**: Backend not running or wrong port

**Solution**:
```bash
# Check if backend is running
sudo systemctl status webhook-api  # or whatever your backend service is called

# Check if port 8080 is listening
sudo netstat -tlnp | grep 8080
```

### Issue: 404 on API calls

**Cause**: Nginx proxy not configured correctly

**Solution**:
```bash
# Check Nginx error log
sudo tail -f /var/log/nginx/webhooklab-error.log

# Verify proxy_pass in nginx config
sudo nano /etc/nginx/sites-available/webhooklab
```

### Issue: CORS errors in browser console

**Cause**: Backend not allowing frontend domain

**Solution**: Update backend CORS settings:
```go
// Allow frontend domain
router.Use(cors.New(cors.Config{
    AllowOrigins:     []string{"https://webhooklab.drivensolutions.xyz"},
    AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
    AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
    AllowCredentials: true,
}))
```

### Issue: SSL certificate not renewing

**Solution**:
```bash
# Test renewal
sudo certbot renew --dry-run

# Force renewal
sudo certbot renew --force-renewal
```

## Updating Frontend

When you make changes to frontend files:

```bash
# 1. Copy updated files
cp frontend/*.html /var/www/webhooklab/
cp frontend/*.js /var/www/webhooklab/

# 2. Clear browser cache or use hard refresh (Ctrl+F5)
```

No server restart needed for static file changes!

## Monitoring

### Check Nginx Logs

```bash
# Access log (successful requests)
sudo tail -f /var/log/nginx/webhooklab-access.log

# Error log (failed requests)
sudo tail -f /var/log/nginx/webhooklab-error.log
```

### Check Backend Logs

```bash
# Assuming systemd service
sudo journalctl -u webhook-api -f
```

### Monitor Resource Usage

```bash
# Check disk space
df -h /var/www/webhooklab

# Check Nginx processes
ps aux | grep nginx
```

## Security Checklist

- [x] HTTPS enabled (SSL certificate)
- [x] HTTP redirects to HTTPS
- [x] API only accessible via proxy (not directly on 8080)
- [ ] Rate limiting configured (optional)
- [ ] Fail2ban setup (optional)
- [ ] Regular backups scheduled

## DNS Configuration

Ensure DNS A record points to VPS:

```
webhooklab.drivensolutions.xyz. IN A 46.250.248.195
```

Test DNS:
```bash
dig webhooklab.drivensolutions.xyz +short
# Should return: 46.250.248.195
```

## Rollback Plan

If deployment fails:

```bash
# 1. Disable site
sudo rm /etc/nginx/sites-enabled/webhooklab

# 2. Reload Nginx
sudo systemctl reload nginx

# 3. Fix issues in staging, then re-deploy
```

---

## Quick Commands Reference

```bash
# Reload Nginx (after config changes)
sudo systemctl reload nginx

# Restart Nginx (if reload doesn't work)
sudo systemctl restart nginx

# Test Nginx config
sudo nginx -t

# View Nginx status
sudo systemctl status nginx

# Copy frontend files
cp frontend/*.html /var/www/webhooklab/

# Check SSL certificate expiry
sudo certbot certificates
```

---

**Deployment Owner**: Kuni-chan (SysAdmin)  
**Frontend Developer**: Rin (Product Manager)  
**Last Updated**: 2026-02-08
