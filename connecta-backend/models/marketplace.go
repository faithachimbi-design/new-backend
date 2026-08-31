package models

import "time"

type Product struct {
	ID             uint64    `db:"id" json:"id"`
	SellerUserID   uint64    `db:"seller_user_id" json:"seller_user_id"`
	BusinessPageID *uint64   `db:"business_page_id" json:"business_page_id,omitempty"`
	Title          string    `db:"title" json:"title"`
	Description    string    `db:"description" json:"description"`
	Price          float64   `db:"price" json:"price"`
	Currency       string    `db:"currency" json:"currency"`
	Category       string    `db:"category" json:"category"`
	StockQuantity  int       `db:"stock_quantity" json:"stock_quantity"`
	Location       string    `db:"location" json:"location"`
	DeliveryOptions string   `db:"delivery_options" json:"delivery_options"`
	ViewsCount     uint32    `db:"views_count" json:"views_count"`
	OrdersCount    uint32    `db:"orders_count" json:"orders_count"`
	IsActive       bool      `db:"is_active" json:"is_active"`
	IsFeatured     bool      `db:"is_featured" json:"is_featured"`
	BoostExpiresAt *time.Time `db:"boost_expires_at" json:"boost_expires_at,omitempty"`
	Images         []string  `json:"images"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time `db:"updated_at" json:"updated_at"`
	Seller         *User     `json:"seller,omitempty"`
	IsBoosted      bool      `json:"is_boosted"`
}

type Seller struct {
	ID              uint64     `db:"id" json:"id"`
	UserID          uint64     `db:"user_id" json:"user_id"`
	PackageID       uint64     `db:"package_id" json:"package_id"`
	BusinessName    string     `db:"business_name" json:"business_name"`
	BusinessCategory string    `db:"business_category" json:"business_category"`
	MpesaPhoneNumber string    `db:"mpesa_phone_number" json:"mpesa_phone_number"`
	PhysicalAddress string     `db:"physical_address" json:"physical_address"`
	ProductsLimit   int        `db:"products_limit" json:"products_limit"`
	BoostsRemaining int        `db:"boosts_remaining" json:"boosts_remaining"`
	RatingAverage   float64    `db:"rating_average" json:"rating_average"`
	RatingCount     uint32     `db:"rating_count" json:"rating_count"`
	Status          string     `db:"status" json:"status"`
	ExpiresAt       *time.Time `db:"expires_at" json:"expires_at,omitempty"`
	CreatedAt       time.Time  `db:"created_at" json:"created_at"`
}

type SellerPackage struct {
	ID              uint64   `json:"id"`
	Name            string   `json:"name"`
	Slug            string   `json:"slug"`
	PriceKES        float64  `json:"price_kes"`
	PriceUSD        float64  `json:"price_usd"`
	DurationDays    int      `json:"duration_days"`
	ProductLimit    int      `json:"product_limit"`
	BoostQuota      int      `json:"boost_quota"`
	VerifiedBadge   bool     `json:"verified_badge"`
	AnalyticsAccess bool     `json:"analytics_access"`
	CommissionRate  float64  `json:"commission_rate"`
	Features        []string `json:"features"`
}

type Order struct {
	ID             uint64    `db:"id" json:"id"`
	OrderNumber    string    `db:"order_number" json:"order_number"`
	BuyerUserID    uint64    `db:"buyer_user_id" json:"buyer_user_id"`
	SellerUserID   uint64    `db:"seller_user_id" json:"seller_user_id"`
	ProductID      uint64    `db:"product_id" json:"product_id"`
	Quantity       int       `db:"quantity" json:"quantity"`
	Subtotal       float64   `db:"subtotal" json:"subtotal"`
	DeliveryFee    float64   `db:"delivery_fee" json:"delivery_fee"`
	TotalAmount    float64   `db:"total_amount" json:"total_amount"`
	Currency       string    `db:"currency" json:"currency"`
	DeliveryAddress string   `db:"delivery_address" json:"delivery_address"`
	DeliveryPhone  string    `db:"delivery_phone" json:"delivery_phone"`
	DeliveryNotes  string    `db:"delivery_notes" json:"delivery_notes"`
	PaymentStatus  string    `db:"payment_status" json:"payment_status"`
	OrderStatus    string    `db:"order_status" json:"order_status"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time `db:"updated_at" json:"updated_at"`
	Product        *Product  `json:"product,omitempty"`
}

type Payment struct {
	ID                   uint64    `db:"id" json:"id"`
	UserID               uint64    `db:"user_id" json:"user_id"`
	PaymentFor           string    `db:"payment_for" json:"payment_for"` // 'ORDER' | 'SELLER_PACKAGE' | 'VERIFICATION_BADGE' | 'PRODUCT_BOOST'
	ReferenceID          uint64    `db:"reference_id" json:"reference_id"`
	Provider             string    `db:"provider" json:"provider"` // 'MPESA' | 'CARD' | 'BINANCE'
	TransactionReference string    `db:"transaction_reference" json:"transaction_reference"`
	Amount               float64   `db:"amount" json:"amount"`
	Currency             string    `db:"currency" json:"currency"`
	Status               string    `db:"status" json:"status"` // 'PENDING' | 'SUCCESS' | 'FAILED'
	PaidAt               *time.Time `db:"paid_at" json:"paid_at,omitempty"`
	CreatedAt            time.Time `db:"created_at" json:"created_at"`
}

type VerificationBadgePlan struct {
	ID           uint64   `json:"id"`
	Type         string   `json:"type"` // 'BLUE' | 'GOLD'
	Title        string   `json:"title"`
	PriceKES     float64  `json:"price_kes"`
	PriceUSD     float64  `json:"price_usd"`
	DurationDays int      `json:"duration_days"`
	Perks        []string `json:"perks"`
}
