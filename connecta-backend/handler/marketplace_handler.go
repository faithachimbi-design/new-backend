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

// In-memory or database marketplace store
var (
	productsStore = make(map[uint64]*models.Product)
	ordersStore   = make(map[uint64]*models.Order)
	nextProductID uint64 = 1
	nextOrderID   uint64 = 1
)

func init() {
	// Seed initial products
	now := time.Now()
	boostExp := now.Add(24 * 7 * time.Hour)
	productsStore[nextProductID] = &models.Product{
		ID:              nextProductID,
		SellerUserID:    1,
		Title:           "Apple iPhone 15 Pro Max 256GB Natural Titanium",
		Description:     "Brand new sealed with 1 year AppleCare warranty. Free delivery in Nairobi CBD.",
		Price:           175000,
		Currency:        "KES",
		Category:        "Phones & Tablets",
		StockQuantity:   8,
		Location:        "Nairobi, Westlands",
		DeliveryOptions: "Same day dispatch & In-person pickup",
		ViewsCount:      342,
		OrdersCount:     14,
		IsActive:        true,
		IsFeatured:      true,
		BoostExpiresAt:  &boostExp,
		Images:          []string{"https://images.unsplash.com/photo-1695048133142-1a20484d2569?w=800"},
		CreatedAt:       now,
		UpdatedAt:       now,
		IsBoosted:       true,
	}
	nextProductID++

	productsStore[nextProductID] = &models.Product{
		ID:              nextProductID,
		SellerUserID:    2,
		Title:           "Sony WH-1000XM5 Wireless Noise Cancelling Headphones",
		Description:     "Industry leading active noise cancellation with 30-hour battery life. Black edition.",
		Price:           48500,
		Currency:        "KES",
		Category:        "Electronics",
		StockQuantity:   15,
		Location:        "Mombasa, Nyali",
		DeliveryOptions: "Courier countrywide",
		ViewsCount:      189,
		OrdersCount:     7,
		IsActive:        true,
		IsFeatured:      true,
		BoostExpiresAt:  &boostExp,
		Images:          []string{"https://images.unsplash.com/photo-1546435770-a3e426bf472b?w=800"},
		CreatedAt:       now,
		UpdatedAt:       now,
		IsBoosted:       true,
	}
	nextProductID++
}

// GetMarketplaceProducts handles public and filtered product queries
func GetMarketplaceProducts(c *gin.Context) {
	category := c.Query("category")
	q := c.Query("q")
	featured := c.Query("featured")

	var list []*models.Product
	for _, p := range productsStore {
		if !p.IsActive {
			continue
		}
		if category != "" && p.Category != category {
			continue
		}
		if featured == "true" && !p.IsFeatured {
			continue
		}
		if q != "" {
			// filter query
		}
		list = append(list, p)
	}

	utils.SuccessResponse(c, gin.H{
		"products": list,
		"total":    len(list),
	})
}

// GetMarketplaceProductByID returns a single product
func GetMarketplaceProductByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid product ID")
		return
	}

	p, exists := productsStore[id]
	if !exists {
		utils.NotFound(c, "Product not found")
		return
	}

	p.ViewsCount++
	utils.SuccessResponse(c, p)
}

// CreateMarketplaceProduct creates a product item
func CreateMarketplaceProduct(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Authentication required")
		return
	}
	userID := userIDVal.(uint64)

	var req struct {
		Title           string   `json:"title" binding:"required"`
		Description     string   `json:"description" binding:"required"`
		Price           float64  `json:"price" binding:"required"`
		Currency        string   `json:"currency"`
		Category        string   `json:"category" binding:"required"`
		StockQuantity   int      `json:"stock_quantity"`
		Location        string   `json:"location"`
		DeliveryOptions string   `json:"delivery_options"`
		Images          []string `json:"images"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	if req.Currency == "" {
		req.Currency = "KES"
	}
	if req.StockQuantity <= 0 {
		req.StockQuantity = 1
	}

	now := time.Now()
	newProd := &models.Product{
		ID:              nextProductID,
		SellerUserID:    userID,
		Title:           req.Title,
		Description:     req.Description,
		Price:           req.Price,
		Currency:        req.Currency,
		Category:        req.Category,
		StockQuantity:   req.StockQuantity,
		Location:        req.Location,
		DeliveryOptions: req.DeliveryOptions,
		ViewsCount:      0,
		OrdersCount:     0,
		IsActive:        true,
		IsFeatured:      false,
		Images:          req.Images,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	productsStore[nextProductID] = newProd
	nextProductID++

	utils.SuccessCreated(c, newProd)
}

// BoostMarketplaceProduct activates featured placement
func BoostMarketplaceProduct(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid product ID")
		return
	}

	p, exists := productsStore[id]
	if !exists {
		utils.NotFound(c, "Product not found")
		return
	}

	exp := time.Now().Add(7 * 24 * time.Hour)
	p.IsFeatured = true
	p.BoostExpiresAt = &exp
	p.IsBoosted = true

	utils.SuccessWithMessage(c, "Product boosted successfully for 7 days", p)
}

// CreateMarketplaceOrder places an order
func CreateMarketplaceOrder(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		utils.Unauthorized(c, "Authentication required")
		return
	}
	buyerID := userIDVal.(uint64)

	var req struct {
		ProductID       uint64 `json:"product_id" binding:"required"`
		Quantity        int    `json:"quantity" binding:"required"`
		DeliveryAddress string `json:"delivery_address" binding:"required"`
		DeliveryPhone   string `json:"delivery_phone" binding:"required"`
		DeliveryNotes   string `json:"delivery_notes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	p, exists := productsStore[req.ProductID]
	if !exists || !p.IsActive {
		utils.NotFound(c, "Product not found or unavailable")
		return
	}

	subtotal := p.Price * float64(req.Quantity)
	deliveryFee := 350.0
	total := subtotal + deliveryFee
	now := time.Now()

	order := &models.Order{
		ID:              nextOrderID,
		OrderNumber:     fmt.Sprintf("ORD-%d-%04d", time.Now().Unix(), rand.Intn(10000)),
		BuyerUserID:     buyerID,
		SellerUserID:    p.SellerUserID,
		ProductID:       p.ID,
		Quantity:        req.Quantity,
		Subtotal:        subtotal,
		DeliveryFee:     deliveryFee,
		TotalAmount:     total,
		Currency:        p.Currency,
		DeliveryAddress: req.DeliveryAddress,
		DeliveryPhone:   req.DeliveryPhone,
		DeliveryNotes:   req.DeliveryNotes,
		PaymentStatus:   "PENDING",
		OrderStatus:     "PLACED",
		CreatedAt:       now,
		UpdatedAt:       now,
		Product:         p,
	}
	ordersStore[nextOrderID] = order
	nextOrderID++
	p.OrdersCount++

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Order created successfully. Proceed to payment.",
		"order":   order,
	})
}
