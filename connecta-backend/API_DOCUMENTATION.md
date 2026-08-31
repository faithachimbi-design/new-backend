# 🚀 CONNECTA API SPECIFICATION & REFERENCE MANUAL
**Complete Endpoints, Request Payloads, Headers & Sample JSON Responses**

---

## 📋 TABLE OF CONTENTS
1. [General Information & Proxy Configuration](#general-information)
2. [Authentication & Profile (`/api/auth`)](#1-authentication--profile-apiauth)
3. [User Management & Social Follows (`/api/users`)](#2-user-management--social-follows-apiusers)
4. [Posts, Media & Interactions (`/api/posts`)](#3-posts-media--interactions-apiposts)
5. [24-Hour Stories (`/api/stories`)](#4-24-hour-stories-apistories)
6. [Marketplace, Products, Boosts & Orders (`/api/marketplace`)](#5-marketplace-products-boosts--orders-apimarketplace)
7. [Seller Packages & Merchant Profile (`/api/seller`)](#6-seller-packages--merchant-profile-apiseller)
8. [Multi-Gateway Payments & M-Pesa STK (`/api/marketplace/payments`)](#7-multi-gateway-payments-mpesa-card-binance)
9. [Meta Audience Network Ads (`/api/meta-ads`)](#8-meta-audience-network-ads-apimeta-ads)
10. [Conversations & Chat Messaging (`/api/conversations`, `/api/messages`)](#9-conversations--chat-messaging)
11. [WebRTC Audio/Video Calls (`/api/calls` & WebSocket `/ws`)](#10-webrtc-audiovideo-calls--websocket-ws)
12. [Search & Discovery (`/api/search`)](#11-search--discovery-apisearch)
13. [Admin Control Center (`/api/admin`)](#12-admin-control-center-apiadmin)
14. [System Health & Diagnostics (`/health`, `/ping`)](#13-system-health--diagnostics-health-ping)

---

## GENERAL INFORMATION
- **Base Upstream Server:** `http://127.0.0.1:8080` (or configured via `CONNECTA_BACKEND_URL`)
- **PHP Reverse Proxy Bridge:** `http://localhost/proxy.php`
- **Default Auth Scheme:** `Authorization: Bearer <JWT_TOKEN>`
- **Content Type:** `application/json` (or `multipart/form-data` for media uploads)

---

## 1. AUTHENTICATION & PROFILE (`/api/auth`)

### 1.1 Register New User
- **Method:** `POST`
- **Endpoint:** `/api/auth/register`
- **Rate Limit:** Strict (10 req/min)
- **Headers:** `Content-Type: application/json`

#### Request Payload:
```json
{
  "username": "faithachimbi",
  "name": "Faith Achimbi",
  "email": "faithachimbi@gmail.com",
  "password": "SecurePassword@123",
  "phone": "+254700000001",
  "account_type": "CREATOR"
}
```

#### Sample Response (`201 Created`):
```json
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJleHAiOjE3MjUyODAwMDB9.sampleSignature",
    "user": {
      "id": 1,
      "username": "faithachimbi",
      "name": "Faith Achimbi",
      "email": "faithachimbi@gmail.com",
      "phone": "+254700000001",
      "account_type": "CREATOR",
      "verification_status": "NONE",
      "is_email_verified": false
    }
  }
}
```

---

### 1.2 User Login
- **Method:** `POST`
- **Endpoint:** `/api/auth/login`
- **Rate Limit:** Strict (10 req/min)
- **Headers:** `Content-Type: application/json`

#### Request Payload:
```json
{
  "email": "faithachimbi@gmail.com",
  "password": "SecurePassword@123"
}
```

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoxLCJleHAiOjE3MjUyODAwMDB9.sampleSignature",
    "user": {
      "id": 1,
      "username": "faithachimbi",
      "name": "Faith Achimbi",
      "email": "faithachimbi@gmail.com",
      "account_type": "CREATOR",
      "avatar_url": "https://images.unsplash.com/photo-1534528741775-53994a69daeb?w=400",
      "verification_status": "GOLD",
      "followers_count": 1420,
      "following_count": 240
    }
  }
}
```

---

### 1.3 Get Current Authenticated User Profile
- **Method:** `GET`
- **Endpoint:** `/api/auth/me`
- **Headers:** `Authorization: Bearer <token>`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "id": 1,
    "username": "faithachimbi",
    "name": "Faith Achimbi",
    "email": "faithachimbi@gmail.com",
    "account_type": "CREATOR",
    "verification_status": "GOLD",
    "bio": "Founder & Tech Lead @ Connecta",
    "location": "Nairobi, Kenya"
  }
}
```

---

## 2. USER MANAGEMENT & SOCIAL FOLLOWS (`/api/users`)

### 2.1 Get Public User Profile
- **Method:** `GET`
- **Endpoint:** `/api/users/:username` (e.g. `/api/users/faith`)

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "user": {
      "id": 1,
      "username": "faith",
      "name": "Faith Achimbi",
      "account_type": "CREATOR",
      "verification_status": "GOLD",
      "avatar_url": "https://images.unsplash.com/photo-1534528741775-53994a69daeb?w=400",
      "cover_url": "https://images.unsplash.com/photo-1579546929518-9e396f3cc809?w=1200",
      "bio": "Founder & Tech Lead @ Connecta",
      "posts_count": 12,
      "followers_count": 1420,
      "following_count": 240,
      "is_following": false
    }
  }
}
```

---

### 2.2 Follow / Unfollow User
- **Method:** `POST`
- **Endpoint:** `/api/users/:id/follow`
- **Headers:** `Authorization: Bearer <token>`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "message": "User followed successfully",
  "is_following": true
}
```

---

## 3. POSTS, MEDIA & INTERACTIONS (`/api/posts`)

### 3.1 Get Home Feed
- **Method:** `GET`
- **Endpoint:** `/api/posts/feed?page=1&limit=10`
- **Headers:** `Authorization: Bearer <token>`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "posts": [
      {
        "id": 101,
        "author": {
          "id": 1,
          "username": "faith",
          "name": "Faith Achimbi",
          "avatar_url": "https://images.unsplash.com/photo-1534528741775-53994a69daeb?w=400",
          "verification_status": "GOLD"
        },
        "content": "Connecta backend update: High performance Redis cache and WebRTC calling engine deployed! 🚀",
        "post_type": "TEXT",
        "likes_count": 89,
        "comments_count": 14,
        "is_liked": true,
        "created_at": "2026-08-31T06:15:00Z"
      }
    ],
    "pagination": { "page": 1, "limit": 10, "has_more": true }
  }
}
```

---

### 3.2 Create New Post
- **Method:** `POST`
- **Endpoint:** `/api/posts`
- **Headers:** `Authorization: Bearer <token>`, `Content-Type: application/json`

#### Request Payload:
```json
{
  "content": "Excited to share our new e-commerce and verification badge milestone on Connecta!",
  "visibility": "PUBLIC",
  "post_type": "IMAGE",
  "media_urls": [
    "https://images.unsplash.com/photo-1695048133142-1a20484d2569?w=800"
  ]
}
```

#### Sample Response (`201 Created`):
```json
{
  "success": true,
  "message": "Post created successfully",
  "data": {
    "id": 102,
    "user_id": 1,
    "content": "Excited to share our new e-commerce and verification badge milestone on Connecta!",
    "likes_count": 0,
    "comments_count": 0,
    "created_at": "2026-08-31T06:20:00Z"
  }
}
```

---

### 3.3 Like / React to Post
- **Method:** `POST`
- **Endpoint:** `/api/posts/:id/like`
- **Headers:** `Authorization: Bearer <token>`, `Content-Type: application/json`

#### Request Payload:
```json
{
  "reaction_type": "LOVE"
}
```

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "message": "Reaction recorded",
  "likes_count": 90,
  "user_reaction": "LOVE"
}
```

---

### 3.4 Add Comment to Post
- **Method:** `POST`
- **Endpoint:** `/api/posts/:id/comments`
- **Headers:** `Authorization: Bearer <token>`, `Content-Type: application/json`

#### Request Payload:
```json
{
  "comment_text": "Great progress team! Looking forward to testing WebRTC video calling.",
  "parent_comment_id": null
}
```

#### Sample Response (`201 Created`):
```json
{
  "success": true,
  "message": "Comment posted",
  "data": {
    "id": 405,
    "post_id": 101,
    "user_id": 2,
    "author_name": "Alex Mwangi",
    "comment_text": "Great progress team! Looking forward to testing WebRTC video calling.",
    "created_at": "2026-08-31T06:21:00Z"
  }
}
```

---

## 4. 24-HOUR STORIES (`/api/stories`)

### 4.1 Publish Story
- **Method:** `POST`
- **Endpoint:** `/api/stories`
- **Headers:** `Authorization: Bearer <token>`, `Content-Type: application/json`

#### Request Payload:
```json
{
  "media_url": "https://images.unsplash.com/photo-1546435770-a3e426bf472b?w=800",
  "media_type": "IMAGE",
  "caption": "Testing audio devices before the live call"
}
```

#### Sample Response (`201 Created`):
```json
{
  "success": true,
  "message": "Story published (expires in 24 hours)",
  "data": {
    "story_id": 18,
    "expires_at": "2026-09-01T06:20:00Z"
  }
}
```

---

## 5. MARKETPLACE, PRODUCTS, BOOSTS & ORDERS (`/api/marketplace`)

### 5.1 Browse Marketplace Catalog
- **Method:** `GET`
- **Endpoint:** `/api/marketplace/products?category=Phones%20%26%20Tablets&page=1&limit=20`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "products": [
      {
        "id": 1,
        "title": "Apple iPhone 15 Pro Max 256GB Natural Titanium",
        "description": "Brand new sealed with 1 year AppleCare warranty.",
        "price": 175000.00,
        "currency": "KES",
        "category": "Phones & Tablets",
        "stock_quantity": 8,
        "location": "Nairobi, Westlands",
        "is_featured": true,
        "seller": {
          "user_id": 2,
          "business_name": "Apex Gadgets Nairobi",
          "verification_status": "BLUE",
          "rating_average": 4.95,
          "rating_count": 38
        },
        "images": [
          "https://images.unsplash.com/photo-1695048133142-1a20484d2569?w=800"
        ]
      }
    ]
  }
}
```

---

### 5.2 Create Marketplace Product Listing
- **Method:** `POST`
- **Endpoint:** `/api/marketplace/products`
- **Headers:** `Authorization: Bearer <token>`, `Content-Type: application/json`

#### Request Payload:
```json
{
  "title": "Sony WH-1000XM5 Wireless Headphones",
  "description": "Active Noise Cancelling, 30hr battery life, untouched condition.",
  "price": 48500.00,
  "currency": "KES",
  "category": "Electronics",
  "stock_quantity": 15,
  "location": "Mombasa, Nyali",
  "delivery_options": "Courier / In-person pickup",
  "images": [
    "https://images.unsplash.com/photo-1546435770-a3e426bf472b?w=800"
  ]
}
```

#### Sample Response (`201 Created`):
```json
{
  "success": true,
  "message": "Product listing created successfully",
  "data": {
    "product_id": 2,
    "title": "Sony WH-1000XM5 Wireless Headphones",
    "price": 48500.00,
    "currency": "KES"
  }
}
```

---

### 5.3 Place Order (Checkout)
- **Method:** `POST`
- **Endpoint:** `/api/marketplace/orders`
- **Headers:** `Authorization: Bearer <token>`, `Content-Type: application/json`

#### Request Payload:
```json
{
  "product_id": 1,
  "quantity": 1,
  "delivery_address": "Kimathi House, 4th Floor, Suite 402, Nairobi",
  "delivery_phone": "+254700000001",
  "delivery_notes": "Please deliver before 4 PM",
  "payment_provider": "MPESA"
}
```

#### Sample Response (`201 Created`):
```json
{
  "success": true,
  "message": "Order placed successfully",
  "data": {
    "order_id": 1,
    "order_number": "ORD-17250001-9821",
    "subtotal": 175000.00,
    "delivery_fee": 350.00,
    "total_amount": 175350.00,
    "currency": "KES",
    "payment_status": "PENDING",
    "order_status": "PLACED"
  }
}
```

---

### 5.4 Boost Marketplace Product
- **Method:** `POST`
- **Endpoint:** `/api/marketplace/products/:id/boost`
- **Headers:** `Authorization: Bearer <token>`, `Content-Type: application/json`

#### Request Payload:
```json
{
  "duration_days": 7
}
```

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "message": "Product boosted and featured on marketplace discovery",
  "data": {
    "product_id": 1,
    "is_featured": true,
    "boost_expires_at": "2026-09-07T06:20:00Z"
  }
}
```

---

## 6. SELLER PACKAGES & MERCHANT PROFILE (`/api/seller`)

### 6.1 Get Available Seller Packages
- **Method:** `GET`
- **Endpoint:** `/api/seller/packages`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "packages": [
      {
        "id": 1,
        "name": "Starter Merchant",
        "price": 0.00,
        "currency": "KES",
        "products_limit": 15,
        "boosts_included": 1,
        "badge": "NONE"
      },
      {
        "id": 2,
        "name": "Pro Business Seller",
        "price": 4500.00,
        "currency": "KES",
        "products_limit": 60,
        "boosts_included": 5,
        "badge": "BLUE",
        "analytics_access": true
      },
      {
        "id": 3,
        "name": "Enterprise Brand",
        "price": 12000.00,
        "currency": "KES",
        "products_limit": 500,
        "boosts_included": 20,
        "badge": "GOLD",
        "dedicated_support": true
      }
    ]
  }
}
```

---

## 7. MULTI-GATEWAY PAYMENTS (M-PESA, CARD, BINANCE)

### 7.1 Initiate M-Pesa STK Push
- **Method:** `POST`
- **Endpoint:** `/api/marketplace/payments/mpesa/stk-push`
- **Headers:** `Authorization: Bearer <token>`, `Content-Type: application/json`

#### Request Payload:
```json
{
  "phone_number": "254700000001",
  "amount": 175350.00,
  "reference_id": "ORD-17250001-9821",
  "payment_for": "ORDER"
}
```

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "message": "M-Pesa payment prompt sent to your phone. Enter your MPESA PIN to complete.",
  "data": {
    "checkout_request_id": "ws_CO_310820260620194821",
    "merchant_request_id": "29103-99210-1",
    "response_code": "0"
  }
}
```

---

### 7.2 M-Pesa Callback Webhook (Safaricom Daraja)
- **Method:** `POST`
- **Endpoint:** `/api/marketplace/payments/mpesa/callback`
- **Headers:** `Content-Type: application/json`

#### Sample Response (`200 OK`):
```json
{
  "ResultCode": 0,
  "ResultDesc": "The service request is processed successfully."
}
```

---

## 8. META AUDIENCE NETWORK ADS (`/api/meta-ads`)

### 8.1 Fetch Feed / Marketplace Ads
- **Method:** `GET`
- **Endpoint:** `/api/meta-ads/placements?placement=FEED_INLINE`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "ad": {
      "id": 1,
      "title": "Meta Quest 3 - Next-Gen Mixed Reality",
      "headline": "Expand Your World with Mixed Reality",
      "description": "Transform your home into an interactive playground with thousands of immersive games.",
      "media_url": "https://images.unsplash.com/photo-1593508512255-86ab42a8e620?w=800",
      "target_url": "https://www.meta.com/quest/quest-3/",
      "format": "BANNER",
      "placement": "FEED_INLINE",
      "advertiser": "Meta Technologies"
    }
  }
}
```

---

### 8.2 Track Ad Click / Interaction
- **Method:** `POST`
- **Endpoint:** `/api/meta-ads/:id/click`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "message": "Click registered"
}
```

---

## 9. CONVERSATIONS & CHAT MESSAGING

### 9.1 Get Conversations List
- **Method:** `GET`
- **Endpoint:** `/api/conversations`
- **Headers:** `Authorization: Bearer <token>`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "conversations": [
      {
        "id": 5,
        "type": "DIRECT",
        "participant": {
          "id": 2,
          "name": "Alex Mwangi",
          "avatar_url": "https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=400"
        },
        "last_message": "Is the iPhone 15 Pro still available?",
        "last_message_at": "2026-08-31T06:12:00Z",
        "unread_count": 1
      }
    ]
  }
}
```

---

### 9.2 Send Chat Message
- **Method:** `POST`
- **Endpoint:** `/api/messages`
- **Headers:** `Authorization: Bearer <token>`, `Content-Type: application/json`

#### Request Payload:
```json
{
  "conversation_id": 5,
  "message_type": "TEXT",
  "message_text": "Yes, we have 8 units left in stock with same day dispatch."
}
```

#### Sample Response (`201 Created`):
```json
{
  "success": true,
  "data": {
    "message_id": 142,
    "conversation_id": 5,
    "sender_id": 1,
    "message_text": "Yes, we have 8 units left in stock with same day dispatch.",
    "status": "SENT",
    "created_at": "2026-08-31T06:22:00Z"
  }
}
```

---

## 10. WebRTC AUDIO/VIDEO CALLS & WEBSOCKET (`/ws`)

### 10.1 WebSocket Live Connection
- **URL:** `ws://127.0.0.1:8080/ws?token=<JWT_TOKEN>` (or `wss://...`)

#### Outgoing/Incoming Signal JSON Format:
```json
{
  "type": "call_signal",
  "data": {
    "action": "offer",
    "sdp": "v=0\r\no=- 4920194 2 IN IP4 127.0.0.1...",
    "call_type": "VIDEO"
  },
  "to": "2",
  "room": "call_room_48102"
}
```

---

### 10.2 Initiate Call Session (REST Backup)
- **Method:** `POST`
- **Endpoint:** `/api/calls/initiate`
- **Headers:** `Authorization: Bearer <token>`, `Content-Type: application/json`

#### Request Payload:
```json
{
  "receiver_id": 2,
  "call_type": "VIDEO"
}
```

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "call_id": 12,
    "room_id": "call_room_48102",
    "caller_id": 1,
    "receiver_id": 2,
    "call_type": "VIDEO",
    "status": "RINGING"
  }
}
```

---

## 11. SEARCH & DISCOVERY (`/api/search`)

### 11.1 Global Search
- **Method:** `GET`
- **Endpoint:** `/api/search/all?q=iphone`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "users": [
      { "id": 2, "username": "alex", "name": "Alex Mwangi", "account_type": "BUSINESS" }
    ],
    "products": [
      { "id": 1, "title": "Apple iPhone 15 Pro Max 256GB", "price": 175000.00, "currency": "KES" }
    ],
    "posts": []
  }
}
```

---

## 12. ADMIN CONTROL CENTER (`/api/admin`)
*(All endpoints require `Authorization: Bearer <token>` with `account_type: "ADMIN"`)*

### 12.1 Get Admin Dashboard Stats
- **Method:** `GET`
- **Endpoint:** `/api/admin/dashboard` (or `/api/admin/stats`)

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "stats": {
      "total_users": 3420,
      "active_users": 2890,
      "new_users_today": 48,
      "verified_users": 182,
      "total_posts": 18450,
      "total_products": 1240,
      "total_orders": 892,
      "pending_orders": 24,
      "total_revenue_kes": 4850000.00,
      "total_revenue_usd": 37300.00,
      "pending_reports": 7,
      "pending_verifications": 5,
      "meta_ads_earnings_usd": 462.50
    }
  }
}
```

---

### 12.2 Get User List (Admin Moderation)
- **Method:** `GET`
- **Endpoint:** `/api/admin/users?page=1&limit=20&status=ACTIVE`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "users": [
      {
        "id": 1,
        "username": "faith",
        "name": "Faith Achimbi",
        "email": "faithachimbi@gmail.com",
        "phone": "+254700000001",
        "account_type": "CREATOR",
        "status": "ACTIVE",
        "verification_status": "GOLD",
        "posts_count": 12,
        "followers_count": 1420,
        "created_at": "2026-06-02T06:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 1
    }
  }
}
```

---

### 12.3 Suspend / Ban User
- **Method:** `PUT`
- **Endpoint:** `/api/admin/users/:id/suspend`
- **Headers:** `Content-Type: application/json`

#### Request Payload:
```json
{
  "reason": "Violating community safety guidelines",
  "duration_days": 14
}
```

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "message": "User account suspended successfully",
  "data": {
    "user_id": "3",
    "status": "SUSPENDED",
    "reason": "Violating community safety guidelines",
    "duration_days": 14
  }
}
```

---

### 12.4 Approve Verification Badge
- **Method:** `POST`
- **Endpoint:** `/api/admin/verifications/:id/approve`
- **Headers:** `Content-Type: application/json`

#### Request Payload:
```json
{
  "badge_type": "GOLD",
  "duration_days": 365
}
```

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "message": "Verification badge granted successfully",
  "data": {
    "request_id": "1",
    "verification_status": "GOLD",
    "expires_at": "2027-08-31T06:20:00Z"
  }
}
```

---

### 12.5 Financial Audit & Transactions Log
- **Method:** `GET`
- **Endpoint:** `/api/admin/transactions`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "transactions": [
      {
        "id": 101,
        "transaction_reference": "TXN-MPESA-17250001-2311",
        "user_name": "Faith Achimbi",
        "payment_for": "ORDER",
        "provider": "MPESA",
        "amount": 175350.00,
        "currency": "KES",
        "status": "SUCCESS",
        "created_at": "2026-08-31T03:20:00Z"
      }
    ],
    "total": 1
  }
}
```

---

## 13. SYSTEM HEALTH & DIAGNOSTICS (`/health`, `/ping`)

### 13.1 Comprehensive Diagnostics
- **Method:** `GET`
- **Endpoint:** `/health`

#### Sample Response (`200 OK`):
```json
{
  "status": "healthy",
  "mysql": {
    "connected": true,
    "status": "HEALTHY",
    "latency_ms": 2,
    "open_connections": 8,
    "idle_connections": 6,
    "max_open_connections": 50,
    "max_idle_connections": 25,
    "pool_stats": {
      "wait_count": 0,
      "wait_duration_ms": 0,
      "max_idle_closed": 0,
      "max_lifetime_close": 0
    }
  },
  "redis": {
    "connected": true,
    "mode": "REDIS_LIVE",
    "latency_ms": 1,
    "pool_stats": {
      "hits": 1420,
      "misses": 42,
      "total_conns": 100,
      "idle_conns": 20
    }
  }
}
```

---

## 14. SETTINGS MANAGEMENT (`/api/settings` & `/api/admin/settings`)

### 14.1 Get Public Platform Settings
- **Method:** `GET`
- **Endpoint:** `/api/settings/public`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "settings": {
      "site_name": "Connecta Social & E-Commerce Network",
      "site_tagline": "Next-Gen Social Commerce & Live Networking",
      "maintenance_mode": false,
      "allow_registration": true,
      "default_currency": "KES",
      "currency_symbol": "KSh",
      "meta_ads_enabled": true,
      "max_upload_size_mb": 50,
      "verification_gold_fee_kes": 12000.00,
      "verification_blue_fee_kes": 4500.00
    }
  }
}
```

---

### 14.2 Get User Preferences
- **Method:** `GET`
- **Endpoint:** `/api/settings/user`
- **Headers:** `Authorization: Bearer <token>`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "user_settings": {
      "user_id": 1,
      "theme": "DARK",
      "language": "en",
      "notifications_email": true,
      "notifications_push": true,
      "notifications_sms": false,
      "sound_effects_enabled": true,
      "autoplay_videos": true,
      "two_factor_auth_enabled": true,
      "allow_tagging": "EVERYONE",
      "currency_preference": "KES",
      "updated_at": "2026-08-31T06:55:00Z"
    }
  }
}
```

---

### 14.3 Update User Preferences
- **Method:** `PUT`
- **Endpoint:** `/api/settings/user`
- **Headers:** `Authorization: Bearer <token>`, `Content-Type: application/json`

#### Request Payload:
```json
{
  "theme": "DARK",
  "language": "en",
  "notifications_email": true,
  "notifications_push": true,
  "sound_effects_enabled": true,
  "autoplay_videos": false,
  "two_factor_auth_enabled": true,
  "currency_preference": "KES"
}
```

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "message": "User settings updated successfully",
  "data": {
    "user_id": 1,
    "theme": "DARK",
    "updated": true
  }
}
```

---

### 14.4 Admin - Get All System Configurations
- **Method:** `GET`
- **Endpoint:** `/api/admin/settings`
- **Headers:** `Authorization: Bearer <admin_token>`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "settings": [
      {
        "id": 1,
        "setting_key": "site_name",
        "setting_value": "Connecta Social & E-Commerce Network",
        "setting_type": "STRING",
        "category": "GENERAL",
        "is_public": true
      },
      {
        "id": 2,
        "setting_key": "maintenance_mode",
        "setting_value": "false",
        "setting_type": "BOOLEAN",
        "category": "SECURITY",
        "is_public": true
      },
      {
        "id": 3,
        "setting_key": "platform_commission_percent",
        "setting_value": "2.5",
        "setting_type": "NUMBER",
        "category": "PAYMENTS",
        "is_public": false
      },
      {
        "id": 4,
        "setting_key": "mpesa_environment",
        "setting_value": "sandbox",
        "setting_type": "STRING",
        "category": "PAYMENTS",
        "is_public": false
      }
    ],
    "total": 4
  }
}
```

---

### 14.5 Admin - Update System Setting
- **Method:** `PUT`
- **Endpoint:** `/api/admin/settings`
- **Headers:** `Authorization: Bearer <admin_token>`, `Content-Type: application/json`

#### Request Payload:
```json
{
  "setting_key": "maintenance_mode",
  "setting_value": "false"
}
```

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "message": "System setting updated successfully",
  "data": {
    "setting_key": "maintenance_mode",
    "setting_value": "false"
  }
}
```

---

## 15. FRIEND & FRIENDSHIP MANAGEMENT (`/api/friends`)

### 15.1 Send Friend Request (Add Friend)
- **Method:** `POST`
- **Endpoint:** `/api/friends/request/:user_id`
- **Headers:** `Authorization: Bearer <token>`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "message": "Friend request sent successfully",
  "data": {
    "target_user_id": 2,
    "target_name": "Alex Mwangi",
    "status": "PENDING"
  }
}
```

---

### 15.2 Accept Friend Request
- **Method:** `POST`
- **Endpoint:** `/api/friends/accept/:user_id`
- **Headers:** `Authorization: Bearer <token>`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "message": "Friend request accepted successfully",
  "data": {
    "friend_user_id": 2,
    "status": "ACCEPTED"
  }
}
```

---

### 15.3 Decline Friend Request
- **Method:** `POST`
- **Endpoint:** `/api/friends/decline/:user_id`
- **Headers:** `Authorization: Bearer <token>`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "message": "Friend request declined",
  "data": {
    "declined_user_id": 2
  }
}
```

---

### 15.4 Cancel Sent Friend Request
- **Method:** `DELETE`
- **Endpoint:** `/api/friends/request/:user_id`
- **Headers:** `Authorization: Bearer <token>`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "message": "Friend request cancelled",
  "data": {
    "cancelled_user_id": 2
  }
}
```

---

### 15.5 Remove Friend (Unfriend)
- **Method:** `DELETE`
- **Endpoint:** `/api/friends/:user_id`
- **Headers:** `Authorization: Bearer <token>`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "message": "Friend removed successfully",
  "data": {
    "removed_user_id": 2
  }
}
```

---

### 15.6 Get My Friends List
- **Method:** `GET`
- **Endpoint:** `/api/friends?page=1&limit=20`
- **Headers:** `Authorization: Bearer <token>`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "friends": [
      {
        "id": 2,
        "username": "alex",
        "name": "Alex Mwangi",
        "avatar_url": "https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=400",
        "bio": "Verified Merchant & Apple Reseller.",
        "verification_status": "BLUE",
        "friends_since": "2026-08-31T07:20:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 1
    }
  }
}
```

---

### 15.7 Get Pending Received Friend Requests
- **Method:** `GET`
- **Endpoint:** `/api/friends/requests/pending`
- **Headers:** `Authorization: Bearer <token>`

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "pending_requests": [
      {
        "id": 14,
        "status": "PENDING",
        "created_at": "2026-08-31T07:15:00Z",
        "sender": {
          "id": 3,
          "username": "sarah",
          "name": "Sarah Jenkins",
          "avatar_url": "https://images.unsplash.com/photo-1494790108377-be9c29b29330?w=400",
          "bio": "Creative photographer",
          "verification_status": "NONE"
        }
      }
    ],
    "total": 1
  }
}
```

---

### 15.8 Check Friendship Status With a User
- **Method:** `GET`
- **Endpoint:** `/api/friends/status/:user_id`
- **Headers:** `Authorization: Bearer <token>`

#### Status Values:
- `NONE` — No relationship (Show "Add Friend" button)
- `PENDING_SENT` — You sent a request (Show "Cancel Request" / "Requested")
- `PENDING_RECEIVED` — They sent you a request (Show "Accept" / "Decline" buttons)
- `FRIENDS` — Already friends (Show "Friends" / "Message" / "Unfriend")
- `SELF` — Viewing your own profile

#### Sample Response (`200 OK`):
```json
{
  "success": true,
  "data": {
    "status": "NONE"
  }
}
```

---
*End of Connecta API Reference Documentation.*
