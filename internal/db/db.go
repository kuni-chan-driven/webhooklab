package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"webhook-service/internal/models"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

type DB struct {
	conn *sql.DB
}

func New(connStr string) (*DB, error) {
	conn, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	if err := conn.Ping(); err != nil {
		return nil, err
	}

	return &DB{conn: conn}, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

// User operations
func (db *DB) CreateUser(email, passwordHash string) (*models.User, error) {
	verificationToken := uuid.New().String()
	user := &models.User{}

	err := db.conn.QueryRow(`
		INSERT INTO users (email, password_hash, verification_token)
		VALUES ($1, $2, $3)
		RETURNING id, email, email_verified, subscription_tier, created_at, updated_at
	`, email, passwordHash, verificationToken).Scan(
		&user.ID, &user.Email, &user.EmailVerified, &user.SubscriptionTier,
		&user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	user.VerificationToken = &verificationToken
	return user, nil
}

func (db *DB) GetUserByEmail(email string) (*models.User, error) {
	user := &models.User{}
	err := db.conn.QueryRow(`
		SELECT id, email, password_hash, email_verified, subscription_tier, 
		       stripe_customer_id, created_at, updated_at
		FROM users WHERE email = $1
	`, email).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.EmailVerified,
		&user.SubscriptionTier, &user.StripeCustomerID, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}
	return user, nil
}

func (db *DB) GetUserByID(id uuid.UUID) (*models.User, error) {
	user := &models.User{}
	err := db.conn.QueryRow(`
		SELECT id, email, password_hash, email_verified, subscription_tier,
		       stripe_customer_id, created_at, updated_at
		FROM users WHERE id = $1
	`, id).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.EmailVerified,
		&user.SubscriptionTier, &user.StripeCustomerID, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}
	return user, nil
}

func (db *DB) VerifyEmail(token string) error {
	result, err := db.conn.Exec(`
		UPDATE users SET email_verified = TRUE, verification_token = NULL
		WHERE verification_token = $1
	`, token)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil || rows == 0 {
		return fmt.Errorf("invalid verification token")
	}

	return nil
}

func (db *DB) CreateResetToken(email string) (string, error) {
	token := uuid.New().String()
	expiry := time.Now().Add(1 * time.Hour)

	result, err := db.conn.Exec(`
		UPDATE users SET reset_token = $1, reset_token_expiry = $2
		WHERE email = $3
	`, token, expiry, email)

	if err != nil {
		return "", err
	}

	rows, err := result.RowsAffected()
	if err != nil || rows == 0 {
		return "", fmt.Errorf("user not found")
	}

	return token, nil
}

func (db *DB) ResetPassword(token, passwordHash string) error {
	result, err := db.conn.Exec(`
		UPDATE users SET password_hash = $1, reset_token = NULL, reset_token_expiry = NULL
		WHERE reset_token = $2 AND reset_token_expiry > NOW()
	`, passwordHash, token)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil || rows == 0 {
		return fmt.Errorf("invalid or expired reset token")
	}

	return nil
}

func (db *DB) UpdateStripeCustomerID(userID uuid.UUID, customerID string) error {
	_, err := db.conn.Exec(`
		UPDATE users SET stripe_customer_id = $1 WHERE id = $2
	`, customerID, userID)
	return err
}

func (db *DB) UpdateSubscriptionTier(userID uuid.UUID, tier string) error {
	_, err := db.conn.Exec(`
		UPDATE users SET subscription_tier = $1, updated_at = NOW() WHERE id = $2
	`, tier, userID)
	return err
}

// Project operations
func (db *DB) CreateProject(userID uuid.UUID, name string, description *string) (*models.Project, error) {
	// Check project count for free tier
	var count int
	err := db.conn.QueryRow(`
		SELECT COUNT(*) FROM projects WHERE user_id = $1 AND deleted_at IS NULL
	`, userID).Scan(&count)

	if err != nil {
		return nil, err
	}

	// Get user tier
	user, err := db.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	if user.SubscriptionTier == "free" && count >= 3 {
		return nil, fmt.Errorf("free tier allows maximum 3 projects")
	}

	hookID := uuid.New().String()
	project := &models.Project{}

	err = db.conn.QueryRow(`
		INSERT INTO projects (user_id, name, description, hook_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, user_id, name, description, hook_id, created_at, updated_at
	`, userID, name, description, hookID).Scan(
		&project.ID, &project.UserID, &project.Name, &project.Description,
		&project.HookID, &project.CreatedAt, &project.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return project, nil
}

func (db *DB) GetProjectsByUserID(userID uuid.UUID) ([]models.Project, error) {
	rows, err := db.conn.Query(`
		SELECT p.id, p.user_id, p.name, p.description, p.hook_id, p.created_at, p.updated_at,
		       COUNT(w.id) as webhook_count
		FROM projects p
		LEFT JOIN webhooks w ON p.id = w.project_id
		WHERE p.user_id = $1 AND p.deleted_at IS NULL
		GROUP BY p.id
		ORDER BY p.created_at DESC
	`, userID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := []models.Project{}
	for rows.Next() {
		var p models.Project
		var webhookCount int
		err := rows.Scan(
			&p.ID, &p.UserID, &p.Name, &p.Description, &p.HookID,
			&p.CreatedAt, &p.UpdatedAt, &webhookCount,
		)
		if err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}

	return projects, nil
}

func (db *DB) GetProjectByID(id uuid.UUID) (*models.Project, error) {
	project := &models.Project{}
	err := db.conn.QueryRow(`
		SELECT id, user_id, name, description, hook_id, created_at, updated_at
		FROM projects WHERE id = $1 AND deleted_at IS NULL
	`, id).Scan(
		&project.ID, &project.UserID, &project.Name, &project.Description,
		&project.HookID, &project.CreatedAt, &project.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}
	return project, nil
}

func (db *DB) GetProjectByHookID(hookID string) (*models.Project, error) {
	project := &models.Project{}
	err := db.conn.QueryRow(`
		SELECT id, user_id, name, description, hook_id, created_at, updated_at
		FROM projects WHERE hook_id = $1 AND deleted_at IS NULL
	`, hookID).Scan(
		&project.ID, &project.UserID, &project.Name, &project.Description,
		&project.HookID, &project.CreatedAt, &project.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}
	return project, nil
}

func (db *DB) DeleteProject(id uuid.UUID) error {
	result, err := db.conn.Exec(`
		UPDATE projects SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL
	`, id)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil || rows == 0 {
		return fmt.Errorf("project not found")
	}

	return nil
}

// Webhook operations
func (db *DB) CreateWebhook(projectID uuid.UUID, method string, headers, queryParams interface{}, body, contentType, sourceIP *string) (*models.Webhook, error) {
	webhook := &models.Webhook{}

	headersJSON, _ := json.Marshal(headers)
	queryParamsJSON, _ := json.Marshal(queryParams)

	err := db.conn.QueryRow(`
		INSERT INTO webhooks (project_id, method, headers, query_params, body, content_type, source_ip)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, project_id, method, headers, query_params, body, content_type, source_ip, status_code, created_at
	`, projectID, method, headersJSON, queryParamsJSON, body, contentType, sourceIP).Scan(
		&webhook.ID, &webhook.ProjectID, &webhook.Method, &webhook.Headers,
		&webhook.QueryParams, &webhook.Body, &webhook.ContentType, &webhook.SourceIP,
		&webhook.StatusCode, &webhook.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return webhook, nil
}

func (db *DB) GetWebhooksByProjectID(projectID uuid.UUID, limit, offset int) ([]models.Webhook, error) {
	rows, err := db.conn.Query(`
		SELECT id, project_id, method, headers, query_params, body, content_type, source_ip, status_code, created_at
		FROM webhooks
		WHERE project_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, projectID, limit, offset)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	webhooks := []models.Webhook{}
	for rows.Next() {
		var w models.Webhook
		err := rows.Scan(
			&w.ID, &w.ProjectID, &w.Method, &w.Headers, &w.QueryParams,
			&w.Body, &w.ContentType, &w.SourceIP, &w.StatusCode, &w.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		webhooks = append(webhooks, w)
	}

	return webhooks, nil
}

func (db *DB) GetWebhookByID(id uuid.UUID) (*models.Webhook, error) {
	webhook := &models.Webhook{}
	err := db.conn.QueryRow(`
		SELECT id, project_id, method, headers, query_params, body, content_type, source_ip, status_code, created_at
		FROM webhooks WHERE id = $1
	`, id).Scan(
		&webhook.ID, &webhook.ProjectID, &webhook.Method, &webhook.Headers,
		&webhook.QueryParams, &webhook.Body, &webhook.ContentType, &webhook.SourceIP,
		&webhook.StatusCode, &webhook.CreatedAt,
	)

	if err != nil {
		return nil, err
	}
	return webhook, nil
}

func (db *DB) DeleteWebhook(id uuid.UUID) error {
	result, err := db.conn.Exec(`DELETE FROM webhooks WHERE id = $1`, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil || rows == 0 {
		return fmt.Errorf("webhook not found")
	}

	return nil
}

func (db *DB) DeleteOldWebhooks(userID uuid.UUID, days int) error {
	_, err := db.conn.Exec(`
		DELETE FROM webhooks
		WHERE project_id IN (SELECT id FROM projects WHERE user_id = $1)
		AND created_at < NOW() - INTERVAL '1 day' * $2
	`, userID, days)
	return err
}

// Usage operations
func (db *DB) IncrementUsage(userID uuid.UUID) error {
	now := time.Now()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	_, err := db.conn.Exec(`
		INSERT INTO usage (user_id, month, webhook_count)
		VALUES ($1, $2, 1)
		ON CONFLICT (user_id, month) DO UPDATE
		SET webhook_count = usage.webhook_count + 1
	`, userID, month)

	return err
}

func (db *DB) GetCurrentUsage(userID uuid.UUID) (int, error) {
	now := time.Now()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	var count int
	err := db.conn.QueryRow(`
		SELECT COALESCE(webhook_count, 0) FROM usage
		WHERE user_id = $1 AND month = $2
	`, userID, month).Scan(&count)

	if err == sql.ErrNoRows {
		return 0, nil
	}

	return count, err
}

func (db *DB) GetUsageLimit(tier string) int {
	if tier == "pro" {
		return 50000
	}
	return 5000
}
