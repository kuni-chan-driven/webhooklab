# WebhookLab Frontend

Modern, responsive frontend for WebhookLab webhook testing service. Built with HTML, Alpine.js, and Tailwind CSS for fast loading and minimal dependencies.

## 🚀 Features

- **Landing Page** - Marketing site with pricing and features
- **Authentication** - Sign up, log in, email verification, password reset
- **Dashboard** - Projects overview with usage statistics
- **Project View** - Webhook list with search and pagination
- **Webhook Details** - Full request inspection with syntax highlighting
- **Settings** - Profile management and Stripe billing integration
- **Responsive Design** - Mobile-first, works on all devices
- **Fast Loading** - CDN-hosted dependencies, minimal JavaScript

## 📁 File Structure

```
frontend/
├── index.html              # Landing page (public)
├── signup.html             # User registration
├── login.html              # User login
├── forgot-password.html    # Password reset request
├── reset-password.html     # Password reset form
├── verify-email.html       # Email verification
├── dashboard.html          # Main dashboard (auth required)
├── project.html            # Project detail view (auth required)
├── webhook.html            # Webhook detail view (auth required)
├── settings.html           # User settings & billing (auth required)
├── billing-success.html    # Post-checkout success page
├── app.js                  # Shared utilities & API client
└── README.md               # This file
```

## 🛠 Tech Stack

- **HTML5** - Semantic markup
- **Tailwind CSS** (CDN) - Utility-first styling
- **Alpine.js** (CDN) - Lightweight reactive framework
- **Highlight.js** (CDN) - Syntax highlighting for JSON/XML

**Why these choices?**
- No build step required
- Fast page loads (CDN caching)
- Easy to deploy (static files)
- SEO-friendly (server-side rendering not needed for app pages)

## 🔧 Configuration

### API Endpoint

Edit `app.js` line 2 to change the backend API URL:

```javascript
const API_BASE = 'https://webhooklab.drivensolutions.xyz/api';
```

For local development:
```javascript
const API_BASE = 'http://localhost:8080/api';
```

## 📦 Deployment

### Option 1: Nginx (Recommended)

1. Copy all files to your web root:
   ```bash
   cp -r frontend/* /var/www/webhooklab/
   ```

2. Configure Nginx:
   ```nginx
   server {
       listen 80;
       server_name webhooklab.drivensolutions.xyz;
       root /var/www/webhooklab;
       index index.html;

       # Serve static files
       location / {
           try_files $uri $uri/ =404;
       }

       # API proxy (backend on port 8080)
       location /api/ {
           proxy_pass http://localhost:8080/api/;
           proxy_set_header Host $host;
           proxy_set_header X-Real-IP $remote_addr;
       }

       # Webhook capture endpoint
       location /hook/ {
           proxy_pass http://localhost:8080/hook/;
           proxy_set_header Host $host;
           proxy_set_header X-Real-IP $remote_addr;
       }
   }
   ```

3. Enable SSL (Let's Encrypt):
   ```bash
   certbot --nginx -d webhooklab.drivensolutions.xyz
   ```

### Option 2: Any Static Host

Deploy to Netlify, Vercel, or any static hosting service. You'll need to:

1. Update `API_BASE` in `app.js` to point to your backend
2. Configure CORS on your backend to allow requests from your frontend domain
3. Deploy the `frontend/` directory

### Option 3: Local Development

1. Start a simple HTTP server:
   ```bash
   cd frontend
   python3 -m http.server 8000
   ```

2. Open http://localhost:8000 in your browser

3. Make sure your backend is running on http://localhost:8080

## 🔐 Authentication

The frontend uses JWT tokens stored in `localStorage`:

- **Token Storage**: `localStorage.getItem('token')`
- **Auto-Redirect**: Unauthenticated users redirected to `/login.html`
- **Token Expiry**: 7 days (handled by backend)

### Protected Routes

These pages require authentication (checked via `requireAuth()` in `app.js`):
- dashboard.html
- project.html
- webhook.html
- settings.html

### Guest-Only Routes

These pages redirect authenticated users to dashboard (checked via `requireGuest()`):
- login.html
- signup.html

## 🎨 Customization

### Brand Colors

Tailwind CSS is used throughout. To change the primary color from indigo:

**Find and replace in all HTML files:**
- `bg-indigo-600` → `bg-blue-600` (or any Tailwind color)
- `text-indigo-600` → `text-blue-600`
- `border-indigo-600` → `border-blue-600`
- `hover:bg-indigo-700` → `hover:bg-blue-700`

### Logo

Replace the SVG lightning bolt icon in the navigation with your own logo:

```html
<svg class="h-8 w-8 text-indigo-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z"/>
</svg>
```

### Pricing

Update pricing in:
- `index.html` (landing page pricing section)
- `settings.html` (billing tab)

## 🧪 Testing

### Manual Testing Checklist

- [ ] Sign up flow (check email for verification)
- [ ] Email verification
- [ ] Log in with verified account
- [ ] Create project
- [ ] Send test webhook (curl or Postman)
- [ ] View webhook in project list
- [ ] Click webhook to see details
- [ ] Copy webhook as cURL
- [ ] Delete webhook
- [ ] Delete project
- [ ] Upgrade to Pro (test mode)
- [ ] View settings
- [ ] Log out

### Test Webhook

```bash
curl -X POST https://webhooklab.drivensolutions.xyz/hook/{your-hook-id} \
  -H "Content-Type: application/json" \
  -d '{"event":"test","message":"Hello WebhookLab!"}'
```

## 🐛 Common Issues

### 1. CORS Errors

**Problem**: "Access to fetch at ... has been blocked by CORS policy"

**Solution**: Backend must allow requests from your frontend domain:
```go
// In your Go backend
c.Header("Access-Control-Allow-Origin", "https://webhooklab.drivensolutions.xyz")
c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
```

### 2. 401 Unauthorized on Dashboard

**Problem**: Dashboard immediately redirects to login

**Solution**: 
- Check if token is stored: Open DevTools → Application → Local Storage
- Token may be expired (7 days)
- Backend might not be accepting the token

### 3. Webhooks Not Appearing

**Problem**: Sent webhook but not showing in UI

**Solution**:
- Check backend logs for errors
- Verify project_id in URL matches the webhook's project
- Click "Refresh" button on project page
- Check browser console for API errors

### 4. Stripe Checkout Redirect Not Working

**Problem**: "Upgrade to Pro" button doesn't redirect

**Solution**:
- Backend must return `{url: "https://checkout.stripe.com/..."}` from `/api/billing/create-checkout`
- Check browser console for errors
- Verify Stripe API keys are set in backend

## 📊 Browser Support

- Chrome/Edge 90+
- Firefox 88+
- Safari 14+
- Mobile browsers (iOS Safari, Chrome Android)

**Note**: Alpine.js requires modern JavaScript support. IE11 is NOT supported.

## 🔄 Future Enhancements

Potential features for v1.1+:
- Real-time webhook updates (WebSocket/SSE)
- Dark mode toggle
- Webhook search/filtering
- Export webhooks to JSON/CSV
- CLI integration
- Team collaboration (invite users)

## 📝 License

Part of WebhookLab. See main project LICENSE.

## 🤝 Contributing

This is the MVP frontend. Keep it simple! When adding features:

1. Minimize dependencies (prefer vanilla JS + Alpine.js)
2. Keep pages fast (<100KB total page weight)
3. Mobile-first responsive design
4. Follow existing code patterns
5. Test all authentication flows

---

**Built by Rin (Product Manager) for Driven Solutions**  
**Last Updated**: 2026-02-08
