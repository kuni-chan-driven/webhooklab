package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID                 uuid.UUID  `json:"id"`
	Email              string     `json:"email"`
	PasswordHash       string     `json:"-"`
	EmailVerified      bool       `json:"email_verified"`
	VerificationToken  *string    `json:"-"`
	ResetToken         *string    `json:"-"`
	ResetTokenExpiry   *time.Time `json:"-"`
	SubscriptionTier   string     `json:"subscription_tier"` // "free" or "pro"
	StripeCustomerID   *string    `json:"stripe_customer_id,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type Project struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	Name        string     `json:"name"`
	Description *string    `json:"description,omitempty"`
	HookID      string     `json:"hook_id"`
	WebhookURL  string     `json:"webhook_url"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type Webhook struct {
	ID          uuid.UUID   `json:"id"`
	ProjectID   uuid.UUID   `json:"project_id"`
	Method      string      `json:"method"`
	Headers     interface{} `json:"headers"`
	QueryParams interface{} `json:"query_params,omitempty"`
	Body        *string     `json:"body,omitempty"`
	ContentType *string     `json:"content_type,omitempty"`
	SourceIP    *string     `json:"source_ip,omitempty"`
	StatusCode  int         `json:"status_code"`
	CreatedAt   time.Time   `json:"created_at"`
}

type Usage struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	Month        time.Time `json:"month"`
	WebhookCount int       `json:"webhook_count"`
}

// Request/Response DTOs
type SignupRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type VerifyEmailRequest struct {
	Token string `json:"token" binding:"required"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type ResetPasswordRequest struct {
	Token    string `json:"token" binding:"required"`
	Password string `json:"password" binding:"required,min=8"`
}

type CreateProjectRequest struct {
	Name        string  `json:"name" binding:"required,max=50"`
	Description *string `json:"description,omitempty"`
}

type UsageResponse struct {
	CurrentCount int    `json:"current_count"`
	Limit        int    `json:"limit"`
	Tier         string `json:"tier"`
	PercentUsed  int    `json:"percent_used"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
