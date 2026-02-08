# Webhook Testing Service - Backend API

A comprehensive webhook testing and debugging service backend built with Go and Gin framework. This service allows developers to capture, inspect, and debug webhook requests from third-party services.

## Features

- **Webhook Capture**: Accept and store webhooks from any HTTP method (POST, GET, PUT, DELETE, PATCH)
- **User Authentication**: JWT-based authentication with email verification and password reset
- **Project Management**: Organize webhooks into projects with unique webhook URLs
- **Usage Tracking**: Track webhook usage with tier-based limits (Free: 5K/month, Pro: 50K/month)
- **Stripe Billing**: Integrated subscription management with Stripe Checkout and Customer Portal
- **Data Retention**: Automatic cleanup of old webhooks based on subscription tier

## Tech Stack

- **Language**: Go 1.21+
- **Framework**: Gin (HTTP web framework)
- **Database**: PostgreSQL
- **Authentication**: JWT tokens, bcrypt password hashing
- **Payments**: Stripe API
- **Email**: SMTP (configurable)

## Project Structure

```
webhook-service/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── api/                     # API handlers
│   │   ├── auth.go              # Authentication endpoints
│   │   ├── billing.go           # Stripe billing integration
│   │   ├── projects.go          # Project management
│   │   ├── user.go              # User profile endpoints
│   │   └── webhooks.go          # Webhook capture & management
│   ├── auth/                    # Authentication utilities
│   │   ├── jwt.go               # JWT token generation/validation
│   │   └── password.go          # Password hashing
│   ├── db/                      # Database layer
│   │   └── db.go                # PostgreSQL queries
│   ├── middleware/              # HTTP middleware
│   │   └── auth.go              # JWT authentication middleware
│   ├── models/                  # Data models
│   │   └── models.go            # Structs and DTOs
│   └── utils/                   # Utilities
│       └── email.go             # Email service
├── migrations/
│   └── 001_initial_schema.sql   # Database schema
├── .env.example                 # Environment variables template
├── docker-compose.yml           # Docker Compose configuration
├── Dockerfile                   # Docker build instructions
├── go.mod                       # Go module dependencies
└── README.md                    # This file
```

## Quick Start

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 12+
- Stripe account (for billing features)
- SMTP server (for email verification)

### Local Development

1. **Clone and navigate to the project:**
   ```bash
   cd webhook-service
   ```

2. **Install dependencies:**
   ```bash
   go mod download
   ```

3. **Set up PostgreSQL:**
   ```bash
   createdb webhooklab
   psql webhooklab < migrations/001_initial_schema.sql
   ```

4. **Configure environment variables:**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

5. **Run the server:**
   ```bash
   go run cmd/server/main.go
   ```

The API will be available at `http://localhost:8080`

### Docker Deployment

1. **Configure environment:**
   ```bash
   cp .env.example .env
   # Edit .env with production values
   ```

2. **Start services:**
   ```bash
   docker-compose up -d
   ```

3. **Check logs:**
   ```bash
   docker-compose logs -f api
   ```

## Configuration

### Environment Variables

Create a `.env` file based on `.env.example`:

| Variable | Description | Required |
|----------|-------------|----------|
| `PORT` | Server port (default: 8080) | No |
| `BASE_URL` | Public base URL (e.g., https://webhooklab.io) | Yes |
| `DATABASE_URL` | PostgreSQL connection string | Yes |
| `JWT_SECRET` | Secret key for JWT signing | Yes |
| `SMTP_HOST` | SMTP server hostname | Yes |
| `SMTP_USERNAME` | SMTP username | Yes |
| `SMTP_PASSWORD` | SMTP password | Yes |
| `SMTP_FROM` | From email address | Yes |
| `STRIPE_SECRET_KEY` | Stripe secret key | Yes |
| `STRIPE_PRICE_ID` | Stripe price ID for Pro plan | Yes |
| `STRIPE_WEBHOOK_SECRET` | Stripe webhook signing secret | Yes |

### Database Setup

The initial schema is in `migrations/001_initial_schema.sql`. Run it manually or use the Docker setup which applies it automatically.

**Tables:**
- `users` - User accounts and subscription info
- `projects` - Webhook projects
- `webhooks` - Captured webhook requests
- `usage` - Monthly usage tracking

## API Documentation

See [API.md](API.md) for complete API documentation.

### Quick Reference

**Authentication:**
- `POST /api/auth/signup` - Create account
- `POST /api/auth/login` - Login
- `POST /api/auth/verify-email` - Verify email
- `POST /api/auth/forgot-password` - Request password reset
- `POST /api/auth/reset-password` - Reset password

**Projects:**
- `GET /api/projects` - List projects
- `POST /api/projects` - Create project
- `GET /api/projects/:id` - Get project details
- `DELETE /api/projects/:id` - Delete project

**Webhooks:**
- `GET /api/projects/:project_id/webhooks` - List webhooks
- `GET /api/webhooks/:id` - Get webhook details
- `DELETE /api/webhooks/:id` - Delete webhook
- `POST /hook/:hook_id` - Capture webhook (public endpoint)

**User:**
- `GET /api/user/me` - Get current user
- `GET /api/user/usage` - Get usage statistics

**Billing:**
- `POST /api/billing/create-checkout` - Create Stripe Checkout session
- `POST /api/billing/portal` - Access Stripe Customer Portal
- `POST /api/billing/webhook` - Stripe webhook handler

## Usage Limits

### Free Tier
- 5,000 webhooks per month
- 7-day data retention
- 3 projects maximum

### Pro Tier ($12/month)
- 50,000 webhooks per month
- 30-day data retention
- Unlimited projects

## Testing

### Manual Testing

1. **Create an account:**
   ```bash
   curl -X POST http://localhost:8080/api/auth/signup \
     -H "Content-Type: application/json" \
     -d '{"email":"test@example.com","password":"password123"}'
   ```

2. **Verify email** (use token from email)

3. **Login:**
   ```bash
   curl -X POST http://localhost:8080/api/auth/login \
     -H "Content-Type: application/json" \
     -d '{"email":"test@example.com","password":"password123"}'
   ```

4. **Create a project:**
   ```bash
   curl -X POST http://localhost:8080/api/projects \
     -H "Content-Type: application/json" \
     -H "Authorization: Bearer YOUR_JWT_TOKEN" \
     -d '{"name":"Test Project"}'
   ```

5. **Send a test webhook:**
   ```bash
   curl -X POST http://localhost:8080/hook/YOUR_HOOK_ID \
     -H "Content-Type: application/json" \
     -d '{"test":"data"}'
   ```

## Security Considerations

1. **Always use HTTPS in production** - Set `BASE_URL` to https://
2. **Strong JWT secret** - Use a cryptographically secure random string
3. **CORS configuration** - Update allowed origins in `main.go` for production
4. **Database credentials** - Use strong passwords and restrict access
5. **Rate limiting** - Consider adding rate limiting middleware for production
6. **Stripe webhook verification** - Always verify webhook signatures

## Monitoring & Maintenance

### Health Check

```bash
curl http://localhost:8080/health
```

### Database Cleanup

Old webhooks are automatically deleted based on retention policy. To manually trigger cleanup:

```sql
-- Delete webhooks older than 7 days for free users
DELETE FROM webhooks 
WHERE project_id IN (
  SELECT p.id FROM projects p 
  JOIN users u ON p.user_id = u.id 
  WHERE u.subscription_tier = 'free'
) 
AND created_at < NOW() - INTERVAL '7 days';
```

## Deployment

### Production Checklist

- [ ] Set strong `JWT_SECRET`
- [ ] Configure production `BASE_URL`
- [ ] Set up production PostgreSQL database
- [ ] Configure SMTP for email delivery
- [ ] Set up Stripe production keys
- [ ] Configure CORS for your frontend domain
- [ ] Set up SSL/TLS certificates
- [ ] Configure reverse proxy (Nginx)
- [ ] Set up monitoring and logging
- [ ] Configure database backups
- [ ] Set up rate limiting

### Reverse Proxy (Nginx)

Example Nginx configuration:

```nginx
server {
    listen 80;
    server_name api.webhooklab.io;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

## Troubleshooting

### Database Connection Issues

```bash
# Test PostgreSQL connection
psql $DATABASE_URL

# Check if tables exist
\dt
```

### Email Not Sending

- Verify SMTP credentials
- Check if port 587 is open
- For Gmail, use an App Password

### Stripe Webhooks Not Working

- Verify webhook secret matches Stripe dashboard
- Check Stripe webhook logs in dashboard
- Ensure webhook endpoint is publicly accessible

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

[Add license information]

## Support

For issues and questions:
- Create an issue in the repository
- Email: support@webhooklab.io

## Roadmap

- [ ] Real-time webhook notifications (WebSockets/SSE)
- [ ] Webhook replay functionality
- [ ] CLI tool for webhook management
- [ ] Team collaboration features
- [ ] Custom response configuration
- [ ] Webhook forwarding/proxying
- [ ] Request filtering and search
- [ ] API rate limiting per user
