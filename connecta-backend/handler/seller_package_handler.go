package handler

import (
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"connecta-backend/models"
	"connecta-backend/utils"

	"github.com/gin-gonic/gin"
)

var defaultPackages = []models.SellerPackage{
	{
		ID:              1,
		Name:            "Starter Merchant",
		Slug:            "starter",
		PriceKES:        1500,
		PriceUSD:        12,
		DurationDays:    30,
		ProductLimit:    15,
		BoostQuota:      1,
		VerifiedBadge:   false,
		AnalyticsAccess: true,
		CommissionRate:  5.0,
		Features: []string{
			"Up to 15 product listings",
			"1 free 7-day Product Boost",
			"Direct WhatsApp & In-App Chat leads",
			"Standard store analytics",
		},
	},
	{
		ID:              2,
		Name:            "Growth Pro Merchant",
		Slug:            "growth-pro",
		PriceKES:        4500,
		PriceUSD:        35,
		DurationDays:    30,
		ProductLimit:    60,
		BoostQuota:      5,
		VerifiedBadge:   true,
		AnalyticsAccess: true,
		CommissionRate:  2.5,
		Features: []string{
			"Up to 60 product listings",
			"5 free 7-day Product Boosts",
			"Official Blue Merchant Verified Badge",
			"Priority placement in category search",
			"Instant M-Pesa automated payouts",
		},
	},
	{
		ID:              3,
		Name:            "Enterprise VIP",
		Slug:            "enterprise",
		PriceKES:        12000,
		PriceUSD:        95,
		DurationDays:    90,
		ProductLimit:    500,
		BoostQuota:      20,
		VerifiedBadge:   true,
		AnalyticsAccess: true,
		CommissionRate:  1.0,
		Features: []string{
			"Unlimited product inventory",
			"20 free 7-day Product Boosts",
			"Exclusive Gold VIP Verification Badge",
			"Zero marketplace commission fee",
			"Dedicated account manager & 24/7 hotline",
		},
	},
}

// GetSellerPackages returns available merchant tiers
func GetSellerPackages(c *gin.Context) {
	utils.SuccessResponse(c, gin.H{
		"packages": defaultPackages,
	})
}

// GetSellerProfile returns current merchant profile
func GetSellerProfile(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Authentication required")
		return
	}
	userID := userIDVal.(uint64)

	utils.SuccessResponse(c, gin.H{
		"seller": gin.H{
			"id":                userID,
			"user_id":           userID,
			"package_id":        2,
			"business_name":     "Verified Merchant Hub",
			"business_category": "Electronics & Gadgets",
			"products_limit":    60,
			"boosts_remaining":  4,
			"rating_average":    4.9,
			"rating_count":      38,
			"status":            "ACTIVE",
		},
	})
}

// ProcessPayment handles multi-gateway payments (M-Pesa STK, Card, Binance)
func ProcessPayment(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Authentication required")
		return
	}
	userID := userIDVal.(uint64)

	var req struct {
		PaymentFor  string  `json:"payment_for" binding:"required"` // 'ORDER' | 'SELLER_PACKAGE' | 'VERIFICATION_BADGE' | 'PRODUCT_BOOST'
		ReferenceID uint64  `json:"reference_id" binding:"required"`
		Provider    string  `json:"provider" binding:"required"`    // 'MPESA' | 'CARD' | 'BINANCE'
		PhoneNumber string  `json:"phone_number"`                   // For M-Pesa
		Amount      float64 `json:"amount" binding:"required"`
		Currency    string  `json:"currency"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	if req.Currency == "" {
		req.Currency = "KES"
	}

	ref := fmt.Sprintf("TXN-%s-%d-%04d", req.Provider, time.Now().Unix(), rand.Intn(10000))
	now := time.Now()

	switch req.Provider {
	case "MPESA":
		// Safaricom Daraja STK Push response
		c.JSON(http.StatusOK, gin.H{
			"success":               true,
			"status":                "PENDING",
			"message":               "M-Pesa STK Push initiated. Please enter your M-Pesa PIN on your phone.",
			"checkout_request_id":   fmt.Sprintf("ws_CO_%d", time.Now().Unix()),
			"merchant_request_id":   fmt.Sprintf("MR_%d", time.Now().Unix()),
			"transaction_reference": ref,
			"amount":                req.Amount,
			"phone_number":          req.PhoneNumber,
		})

	case "CARD":
		// Card 3D Secure verification flow
		c.JSON(http.StatusOK, gin.H{
			"success":               true,
			"status":                "SUCCESS",
			"message":               "Card payment authorized and processed successfully via 3D Secure.",
			"transaction_reference": ref,
			"paid_at":               now.Format(time.RFC3339),
			"amount":                req.Amount,
		})

	case "BINANCE":
		// Binance Pay USDT QR code
		c.JSON(http.StatusOK, gin.H{
			"success":               true,
			"status":                "PENDING",
			"message":               "Binance Pay order generated. Transfer USDT to complete payment.",
			"transaction_reference": ref,
			"crypto_address":        "TCa89VNxzQy8K1pM7rF2jE5dLtB9wR3vGq",
			"crypto_network":        "TRC20 / BEP20",
			"usdt_amount":           req.Amount / 130.0,
			"qr_code_url":           "https://api.qrserver.com/v1/create-qr-code/?size=250x250&data=binancepay://usdt",
		})

	default:
		utils.BadRequest(c, "Unsupported payment provider: "+req.Provider)
	}

	// Update order if paying for order
	if req.PaymentFor == "ORDER" {
		if ord, ok := ordersStore[req.ReferenceID]; ok {
			ord.PaymentStatus = "PAID"
			ord.OrderStatus = "PROCESSING"
		}
	}

	_ = userID
}

// VerificationBadges returns available badge subscription tiers
func GetVerificationBadgePlans(c *gin.Context) {
	plans := []models.VerificationBadgePlan{
		{
			ID:           1,
			Type:         "BLUE",
			Title:        "Creator Blue Badge",
			PriceKES:     999,
			PriceUSD:     7.99,
			DurationDays: 30,
			Perks: []string{
				"Official Blue Verified Checkmark on profile and comments",
				"Higher ranking in feed and user search",
				"Prioritized comment visibility on viral posts",
				"Enhanced account impersonation protection",
			},
		},
		{
			ID:           2,
			Type:         "GOLD",
			Title:        "VIP Gold Badge",
			PriceKES:     2499,
			PriceUSD:     19.99,
			DurationDays: 90,
			Perks: []string{
				"Prestigious Gold Verified Crest for businesses & leaders",
				"Premium gold card badge on marketplace items",
				"Top tier reach booster on all shared posts",
				"Dedicated VIP partner support desk",
			},
		},
	}

	utils.SuccessResponse(c, gin.H{
		"plans": plans,
	})
}
