# API Documentation

## Base URL

```
Production: https://webhooklab.io
Development: http://localhost:8080
```

## Authentication

Most endpoints require authentication using JWT tokens. Include the token in the Authorization header:

```
Authorization: Bearer YOUR_JWT_TOKEN
```

## Response Format

### Success Response

```json
{
  "data": { ... },
  "message": "Success message (optional)"
}
```

### Error Response

```json
{
  "error": "Error message"
}
```

## HTTP Status Codes

- `200 OK` - Request successful
- `201 Created` - Resource created successfully
- `400 Bad Request` - Invalid request data
- `401 Unauthorized` - Missing or invalid authentication
- `403 Forbidden` - Authenticated but not authorized
- `404 Not Found` - Resource not found
- `409 Conflict` - Resource conflict (e.g., email already exists)
- `429 Too Many Requests` - Rate limit exceeded
- `500 Internal Server Error` - Server error

---

## Authentication Endpoints

### 1. Sign Up

Create a new user account.

**Endpoint:** `POST /api/auth/signup`

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Validation:**
- Email must be valid format
- Password must be at least 8 characters

**Response:** `201 Created`
```json
{
  "message": "Account created. Please check your email to verify your account.",
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "email_verified": false,
    "subscription_tier": "free",
    "created_at": "2026-02-07T12:00:00Z",
    "updated_at": "2026-02-07T12:00:00Z"
  }
}
```

**Errors:**
- `409 Conflict` - Email already exists

---

### 2. Login

Authenticate and receive a JWT token.

**Endpoint:** `POST /api/auth/login`

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response:** `200 OK`
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "email_verified": true,
    "subscription_tier": "free",
    "created_at": "2026-02-07T12:00:00Z",
    "updated_at": "2026-02-07T12:00:00Z"
  }
}
```

**Errors:**
- `401 Unauthorized` - Invalid email or password
- `403 Forbidden` - Email not verified

**Notes:**
- Token expires in 7 days
- Store the token securely on the client side

---

### 3. Verify Email

Verify email address using the token sent via email.

**Endpoint:** `POST /api/auth/verify-email`

**Request Body:**
```json
{
  "token": "verification-token-from-email"
}
```

**Response:** `200 OK`
```json
{
  "message": "Email verified successfully"
}
```

**Errors:**
- `400 Bad Request` - Invalid or expired token

---

### 4. Forgot Password

Request a password reset email.

**Endpoint:** `POST /api/auth/forgot-password`

**Request Body:**
```json
{
  "email": "user@example.com"
}
```

**Response:** `200 OK`
```json
{
  "message": "If the email exists, a reset link has been sent"
}
```

**Notes:**
- Always returns success to prevent email enumeration
- Reset link expires in 1 hour

---

### 5. Reset Password

Reset password using the token from email.

**Endpoint:** `POST /api/auth/reset-password`

**Request Body:**
```json
{
  "token": "reset-token-from-email",
  "password": "newpassword123"
}
```

**Response:** `200 OK`
```json
{
  "message": "Password reset successfully"
}
```

**Errors:**
- `400 Bad Request` - Invalid or expired token
- Password must be at least 8 characters

---

### 6. Logout

Logout (client-side operation with JWT).

**Endpoint:** `POST /api/auth/logout`

**Authentication:** Required

**Response:** `200 OK`
```json
{
  "message": "Logged out successfully"
}
```

**Notes:**
- With JWT, logout is handled by the client removing the token

---

## User Endpoints

### 7. Get Current User

Get the authenticated user's profile.

**Endpoint:** `GET /api/user/me`

**Authentication:** Required

**Response:** `200 OK`
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "email": "user@example.com",
  "email_verified": true,
  "subscription_tier": "free",
  "created_at": "2026-02-07T12:00:00Z",
  "updated_at": "2026-02-07T12:00:00Z"
}
```

---

### 8. Get Usage Statistics

Get current month's webhook usage.

**Endpoint:** `GET /api/user/usage`

**Authentication:** Required

**Response:** `200 OK`
```json
{
  "current_count": 1234,
  "limit": 5000,
  "tier": "free",
  "percent_used": 24
}
```

**Notes:**
- `limit` is based on subscription tier (5000 for free, 50000 for pro)
- Usage resets on the 1st of each month

---

## Project Endpoints

### 9. List Projects

Get all projects for the authenticated user.

**Endpoint:** `GET /api/projects`

**Authentication:** Required

**Response:** `200 OK`
```json
[
  {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Stripe Webhooks",
    "description": "Webhooks from Stripe payments",
    "hook_id": "abc123def456",
    "webhook_url": "https://webhooklab.io/hook/abc123def456",
    "created_at": "2026-02-07T12:00:00Z",
    "updated_at": "2026-02-07T12:00:00Z"
  }
]
```

---

### 10. Create Project

Create a new webhook project.

**Endpoint:** `POST /api/projects`

**Authentication:** Required

**Request Body:**
```json
{
  "name": "My Webhook Project",
  "description": "Optional description"
}
```

**Validation:**
- Name is required, max 50 characters
- Description is optional, max 200 characters
- Free tier: maximum 3 projects
- Pro tier: unlimited projects

**Response:** `201 Created`
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "My Webhook Project",
  "description": "Optional description",
  "hook_id": "abc123def456",
  "webhook_url": "https://webhooklab.io/hook/abc123def456",
  "created_at": "2026-02-07T12:00:00Z",
  "updated_at": "2026-02-07T12:00:00Z"
}
```

**Errors:**
- `403 Forbidden` - Free tier limit reached (3 projects)

---

### 11. Get Project

Get details of a specific project.

**Endpoint:** `GET /api/projects/:id`

**Authentication:** Required

**Response:** `200 OK`
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "My Webhook Project",
  "description": "Optional description",
  "hook_id": "abc123def456",
  "webhook_url": "https://webhooklab.io/hook/abc123def456",
  "created_at": "2026-02-07T12:00:00Z",
  "updated_at": "2026-02-07T12:00:00Z"
}
```

**Errors:**
- `404 Not Found` - Project doesn't exist
- `403 Forbidden` - Project belongs to another user

---

### 12. Delete Project

Delete a project and all its webhooks.

**Endpoint:** `DELETE /api/projects/:id`

**Authentication:** Required

**Response:** `200 OK`
```json
{
  "message": "Project deleted successfully"
}
```

**Errors:**
- `404 Not Found` - Project doesn't exist
- `403 Forbidden` - Project belongs to another user

**Notes:**
- This is a soft delete (sets `deleted_at` timestamp)
- All webhooks associated with the project are also deleted

---

## Webhook Endpoints

### 13. Capture Webhook (Public)

Receive and store a webhook request. This endpoint accepts all HTTP methods.

**Endpoint:** `POST|GET|PUT|DELETE|PATCH /hook/:hook_id`

**Authentication:** None (public endpoint)

**Request:**
- Any HTTP method
- Any content type (JSON, form-data, XML, raw text)
- Any headers, query parameters, and body

**Response:** `200 OK`
```json
{
  "message": "Webhook received"
}
```

**Errors:**
- `404 Not Found` - Invalid hook_id
- `429 Too Many Requests` - User exceeded monthly limit

**Example:**
```bash
curl -X POST https://webhooklab.io/hook/abc123def456 \
  -H "Content-Type: application/json" \
  -d '{"event":"payment.succeeded","amount":1000}'
```

**Notes:**
- Rate limited to 100 requests per minute per project
- Counts towards user's monthly limit
- Stores full request details (headers, body, query params, IP, timestamp)

---

### 14. List Webhooks

Get all webhooks for a specific project.

**Endpoint:** `GET /api/projects/:project_id/webhooks`

**Authentication:** Required

**Query Parameters:**
- `page` (optional, default: 1) - Page number
- `page_size` (optional, default: 20, max: 100) - Items per page

**Response:** `200 OK`
```json
{
  "webhooks": [
    {
      "id": "789e0123-e45b-67d8-a901-234567890abc",
      "project_id": "123e4567-e89b-12d3-a456-426614174000",
      "method": "POST",
      "headers": {
        "Content-Type": "application/json",
        "User-Agent": "Stripe/1.0"
      },
      "query_params": {},
      "body": "{\"event\":\"payment.succeeded\"}",
      "content_type": "application/json",
      "source_ip": "192.168.1.1",
      "status_code": 200,
      "created_at": "2026-02-07T12:30:00Z"
    }
  ],
  "page": 1,
  "pageSize": 20
}
```

**Errors:**
- `404 Not Found` - Project doesn't exist
- `403 Forbidden` - Project belongs to another user

---

### 15. Get Webhook Details

Get full details of a specific webhook.

**Endpoint:** `GET /api/webhooks/:id`

**Authentication:** Required

**Response:** `200 OK`
```json
{
  "id": "789e0123-e45b-67d8-a901-234567890abc",
  "project_id": "123e4567-e89b-12d3-a456-426614174000",
  "method": "POST",
  "headers": {
    "Content-Type": "application/json",
    "User-Agent": "Stripe/1.0",
    "Stripe-Signature": "t=1234567890,v1=..."
  },
  "query_params": {
    "source": "stripe"
  },
  "body": "{\"event\":\"payment.succeeded\",\"amount\":1000}",
  "content_type": "application/json",
  "source_ip": "192.168.1.1",
  "status_code": 200,
  "created_at": "2026-02-07T12:30:00Z"
}
```

**Errors:**
- `404 Not Found` - Webhook doesn't exist
- `403 Forbidden` - Webhook belongs to another user's project

---

### 16. Delete Webhook

Delete a specific webhook.

**Endpoint:** `DELETE /api/webhooks/:id`

**Authentication:** Required

**Response:** `200 OK`
```json
{
  "message": "Webhook deleted successfully"
}
```

**Errors:**
- `404 Not Found` - Webhook doesn't exist
- `403 Forbidden` - Webhook belongs to another user's project

---

## Billing Endpoints

### 17. Create Checkout Session

Create a Stripe Checkout session to upgrade to Pro.

**Endpoint:** `POST /api/billing/create-checkout`

**Authentication:** Required

**Response:** `200 OK`
```json
{
  "url": "https://checkout.stripe.com/pay/cs_test_...",
  "session_id": "cs_test_..."
}
```

**Errors:**
- `400 Bad Request` - Already on pro plan

**Notes:**
- Redirects user to Stripe Checkout page
- After successful payment, user is automatically upgraded to Pro
- Returns to `BASE_URL/billing/success?session_id={CHECKOUT_SESSION_ID}` on success
- Returns to `BASE_URL/dashboard` on cancel

---

### 18. Create Customer Portal Session

Create a Stripe Customer Portal session for subscription management.

**Endpoint:** `POST /api/billing/portal`

**Authentication:** Required

**Response:** `200 OK`
```json
{
  "url": "https://billing.stripe.com/session/..."
}
```

**Errors:**
- `400 Bad Request` - No active subscription

**Notes:**
- Allows users to manage their subscription (cancel, update payment method, view invoices)
- Returns to `BASE_URL/dashboard` after session

---

### 19. Stripe Webhook Handler

Handle Stripe webhook events.

**Endpoint:** `POST /api/billing/webhook`

**Authentication:** None (verified via Stripe signature)

**Headers:**
- `Stripe-Signature` - Stripe webhook signature (required)

**Handled Events:**
- `checkout.session.completed` - Upgrade user to Pro
- `customer.subscription.deleted` - Downgrade user to Free

**Response:** `200 OK`
```json
{
  "received": true
}
```

**Notes:**
- This endpoint must be registered in your Stripe Dashboard
- Webhook signature is verified for security
- Endpoint URL: `https://yourdomain.com/api/billing/webhook`

---

## Rate Limiting

### Webhook Capture Rate Limits

- **Per project:** 100 requests per minute
- **Per user (monthly):**
  - Free tier: 5,000 webhooks/month
  - Pro tier: 50,000 webhooks/month

When limit is exceeded, returns `429 Too Many Requests`:
```json
{
  "error": "Monthly webhook limit exceeded. Please upgrade your plan."
}
```

---

## Data Retention

### Automatic Cleanup

Webhooks are automatically deleted based on subscription tier:

- **Free tier:** 7 days
- **Pro tier:** 30 days

Cleanup runs daily at midnight UTC.

---

## Example Workflows

### Complete User Registration Flow

1. **Sign up:**
   ```bash
   POST /api/auth/signup
   Body: {"email":"user@example.com","password":"password123"}
   ```

2. **Verify email** (check email for token):
   ```bash
   POST /api/auth/verify-email
   Body: {"token":"verification-token"}
   ```

3. **Login:**
   ```bash
   POST /api/auth/login
   Body: {"email":"user@example.com","password":"password123"}
   Response: {"token":"jwt-token","user":{...}}
   ```

### Create and Use a Webhook Endpoint

1. **Create project:**
   ```bash
   POST /api/projects
   Headers: Authorization: Bearer jwt-token
   Body: {"name":"My API Webhooks"}
   Response: {"webhook_url":"https://webhooklab.io/hook/abc123"}
   ```

2. **Configure third-party service** to send webhooks to the URL

3. **List captured webhooks:**
   ```bash
   GET /api/projects/{project_id}/webhooks
   Headers: Authorization: Bearer jwt-token
   ```

4. **View webhook details:**
   ```bash
   GET /api/webhooks/{webhook_id}
   Headers: Authorization: Bearer jwt-token
   ```

### Upgrade to Pro

1. **Check current usage:**
   ```bash
   GET /api/user/usage
   Headers: Authorization: Bearer jwt-token
   ```

2. **Create checkout session:**
   ```bash
   POST /api/billing/create-checkout
   Headers: Authorization: Bearer jwt-token
   Response: {"url":"https://checkout.stripe.com/..."}
   ```

3. **User completes payment** on Stripe Checkout page

4. **Stripe webhook** automatically upgrades user to Pro

5. **Manage subscription:**
   ```bash
   POST /api/billing/portal
   Headers: Authorization: Bearer jwt-token
   Response: {"url":"https://billing.stripe.com/..."}
   ```

---

## Error Handling Best Practices

### Client-Side Error Handling

```javascript
async function apiCall() {
  try {
    const response = await fetch('/api/endpoint', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token}`
      },
      body: JSON.stringify(data)
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.error || 'Request failed');
    }

    return await response.json();
  } catch (error) {
    console.error('API Error:', error.message);
    // Handle error appropriately
  }
}
```

### Common Error Scenarios

| Status Code | Scenario | Action |
|-------------|----------|--------|
| 401 | Token expired or invalid | Redirect to login |
| 403 | Access denied | Show permission error |
| 404 | Resource not found | Show not found page |
| 429 | Rate limit exceeded | Show upgrade prompt |
| 500 | Server error | Retry or contact support |

---

## Webhook Security

### Verifying Webhook Requests

When receiving webhooks from third-party services, verify signatures if provided:

**Example: Stripe signature verification**
```go
event, err := webhook.ConstructEvent(
    payload, 
    signatureHeader, 
    webhookSecret
)
```

### Best Practices

1. **Store webhook secrets securely** in your application
2. **Verify signatures** before processing webhooks
3. **Use HTTPS** for all webhook endpoints
4. **Implement idempotency** to handle duplicate webhooks
5. **Log all webhook events** for debugging

---

## Support & Additional Resources

- **GitHub Repository:** [https://github.com/kuni-chan-driven/webhooklab](https://github.com/kuni-chan-driven/webhooklab)
- **Support:** [GitHub Issues](https://github.com/kuni-chan-driven/webhooklab/issues)
- **Changelog:** [GitHub Releases](https://github.com/kuni-chan-driven/webhooklab/releases)
- **Hosted Service:** [webhooklab.drivensolutions.xyz](https://webhooklab.drivensolutions.xyz)

For bugs and feature requests, please create an issue on GitHub.
