package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"webhook-service/internal/db"
	"webhook-service/internal/middleware"
	"webhook-service/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/checkout/session"
	"github.com/stripe/stripe-go/v76/customer"
	portalsession "github.com/stripe/stripe-go/v76/billingportal/session"
	"github.com/stripe/stripe-go/v76/webhook"
)

type BillingHandler struct {
	db *db.DB
}

func NewBillingHandler(database *db.DB) *BillingHandler {
	stripe.Key = os.Getenv("STRIPE_SECRET_KEY")
	return &BillingHandler{db: database}
}

func (h *BillingHandler) CreateCheckoutSession(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "unauthorized"})
		return
	}

	user, err := h.db.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to fetch user"})
		return
	}

	// Check if already on pro
	if user.SubscriptionTier == "pro" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "already on pro plan"})
		return
	}

	priceID := os.Getenv("STRIPE_PRICE_ID") // Set this to your Stripe Price ID
	baseURL := os.Getenv("BASE_URL")

	params := &stripe.CheckoutSessionParams{
		Mode: stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(priceID),
				Quantity: stripe.Int64(1),
			},
		},
		SuccessURL: stripe.String(baseURL + "/billing/success?session_id={CHECKOUT_SESSION_ID}"),
		CancelURL:  stripe.String(baseURL + "/dashboard"),
		CustomerEmail: stripe.String(user.Email),
		ClientReferenceID: stripe.String(user.ID.String()),
		Metadata: map[string]string{
			"user_id": user.ID.String(),
		},
	}

	// Create or use existing customer
	if user.StripeCustomerID != nil {
		params.Customer = user.StripeCustomerID
	}

	sess, err := session.New(params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to create checkout session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"url": sess.URL,
		"session_id": sess.ID,
	})
}

func (h *BillingHandler) CreatePortalSession(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Error: "unauthorized"})
		return
	}

	user, err := h.db.GetUserByID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to fetch user"})
		return
	}

	if user.StripeCustomerID == nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "no subscription found"})
		return
	}

	baseURL := os.Getenv("BASE_URL")
	params := &stripe.BillingPortalSessionParams{
		Customer:  user.StripeCustomerID,
		ReturnURL: stripe.String(baseURL + "/dashboard"),
	}

	sess, err := portalsession.New(params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to create portal session"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"url": sess.URL})
}

func (h *BillingHandler) HandleStripeWebhook(c *gin.Context) {
	const MaxBodyBytes = int64(65536)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxBodyBytes)

	payload, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, models.ErrorResponse{Error: "error reading request body"})
		return
	}

	endpointSecret := os.Getenv("STRIPE_WEBHOOK_SECRET")
	event, err := webhook.ConstructEvent(payload, c.GetHeader("Stripe-Signature"), endpointSecret)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: fmt.Sprintf("webhook signature verification failed: %v", err)})
		return
	}

	switch event.Type {
	case "checkout.session.completed":
		var session stripe.CheckoutSession
		err := json.Unmarshal(event.Data.Raw, &session)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "error parsing webhook JSON"})
			return
		}

		// Get user ID from metadata
		userIDStr, ok := session.Metadata["user_id"]
		if !ok {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "missing user_id in metadata"})
			return
		}

		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "invalid user_id"})
			return
		}

		// Update user subscription
		err = h.db.UpdateStripeCustomerID(userID, session.Customer.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to update customer ID"})
			return
		}

		err = h.db.UpdateSubscriptionTier(userID, "pro")
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to update subscription"})
			return
		}

	case "customer.subscription.deleted":
		var subscription stripe.Subscription
		err := json.Unmarshal(event.Data.Raw, &subscription)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.ErrorResponse{Error: "error parsing webhook JSON"})
			return
		}

		// Find user by Stripe customer ID
		cust, err := customer.Get(subscription.Customer.ID, nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to fetch customer"})
			return
		}

		// Get user from email
		user, err := h.db.GetUserByEmail(cust.Email)
		if err != nil {
			c.JSON(http.StatusNotFound, models.ErrorResponse{Error: "user not found"})
			return
		}

		// Downgrade to free
		err = h.db.UpdateSubscriptionTier(user.ID, "free")
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.ErrorResponse{Error: "failed to update subscription"})
			return
		}

	default:
		// Unhandled event type
	}

	c.JSON(http.StatusOK, gin.H{"received": true})
}
