package routes

import (
	"github.com/gin-gonic/gin"
	"connecta-backend/admin"
	"connecta-backend/config"
	"connecta-backend/database"
	"connecta-backend/handler"
	"connecta-backend/middleware"
	"connecta-backend/websocket"
)

func Setup(cfg *config.Config, hub *websocket.Hub) *gin.Engine {
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// Global security and resilience middleware
	r.Use(middleware.SafeRecovery())
	r.Use(gin.Logger())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.MaxBodySize(10 * 1024 * 1024))
	r.Use(middleware.SanitizeQueryParams())
	r.Use(middleware.CORS())
	r.Use(middleware.RateLimiter())

	// Serve static files
	r.Static("/uploads", "./uploads")

	// Comprehensive System Health check (MySQL, Redis, WebSocket)
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
			"status":  "Connecta Backend Running",
			"version": "1.0.0",
		})
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":   "healthy",
			"mysql":    database.HealthCheck(),
			"redis":    database.RedisHealthCheck(),
			"time":     c.GetHeader("Date"),
		})
	})

	// WebSocket
	r.GET("/ws", handler.HandleWebSocket(hub))

	// Auth routes with strict brute-force protection
	auth := r.Group("/api/auth")
	auth.Use(middleware.StrictAuthRateLimiter())
	{
		auth.POST("/register", handler.Register)
		auth.POST("/login", handler.Login)
		auth.POST("/refresh", handler.RefreshToken)
		auth.POST("/logout", handler.Logout)
	}

	// Protected routes
	api := r.Group("/api")
	api.Use(middleware.Auth())
	{
		// User routes
		users := api.Group("/users")
		{
			users.GET("/me", handler.GetCurrentUser)
			users.GET("/me/debug", handler.GetCurrentUserDebug)
			users.PUT("/me", handler.UpdateCurrentUser)
			users.PUT("/me/password", handler.ChangePassword)
			users.GET("/:id", handler.GetUserByID)
			users.POST("/:id/follow", handler.FollowUser)
			users.DELETE("/:id/follow", handler.UnfollowUser)
			users.GET("/:id/followers", handler.GetUserFollowers)
			users.GET("/:id/following", handler.GetUserFollowing)
			users.GET("/:id/friends", handler.GetUserFriends)
		}

		// Friend & Friendship routes
		friends := api.Group("/friends")
		{
			friends.GET("", handler.GetMyFriends)
			friends.GET("/requests/pending", handler.GetPendingFriendRequests)
			friends.GET("/status/:user_id", handler.GetFriendshipStatus)
			friends.POST("/request/:user_id", handler.SendFriendRequest)
			friends.POST("/accept/:user_id", handler.AcceptFriendRequest)
			friends.POST("/decline/:user_id", handler.DeclineFriendRequest)
			friends.DELETE("/request/:user_id", handler.CancelFriendRequest)
			friends.DELETE("/:user_id", handler.RemoveFriend)
		}

		// Post routes
		posts := api.Group("/posts")
		{
			posts.POST("", handler.CreatePost)
			posts.GET("", handler.GetPosts)
			posts.GET("/:id", handler.GetPostByID)
			posts.PUT("/:id", handler.UpdatePost)
			posts.DELETE("/:id", handler.DeletePost)
		}

		// Comment routes
		comments := api.Group("/posts/:id/comments")
		{
			comments.POST("", handler.CreateComment)
			comments.GET("", handler.GetComments)
			comments.GET("/:comment_id/replies", handler.GetCommentReplies)
		}
		api.DELETE("/comments/:id", handler.DeleteComment)

		// Like routes
		api.POST("/posts/:id/like", handler.LikePost)
		api.DELETE("/posts/:id/like", handler.UnlikePost)
		api.GET("/posts/:id/likes", handler.GetPostLikes)

		// Feed routes
		// Story routes

		stories := api.Group("/stories")

		{

			stories.POST("", handler.CreateStory)

			stories.GET("", handler.GetStories)

			stories.GET("/user/:id", handler.GetUserStories)

			stories.DELETE("/:id", handler.DeleteStory)

		// Story Comment routes
		storyComments := api.Group("/stories/:id/comments")
		{
			storyComments.POST("", handler.CreateStoryComment)
			storyComments.GET("", handler.GetStoryComments)
		}
		api.DELETE("/story/comments/:comment_id", handler.DeleteStoryComment)

		}
		feed := api.Group("/feed")
		{
			feed.GET("", handler.GetFeed)
		}

		// Upload routes
		upload := api.Group("/upload")
		{
			// Images - use ImgBB
			upload.POST("/image", handler.UploadImage)
			upload.POST("/avatar", handler.UploadAvatar)
			upload.POST("/image/temp", handler.UploadImageWithExpiration)

			// Videos - use Local Storage
			upload.POST("/video", handler.UploadVideo)

			// Documents & Files - use Local Storage
			upload.POST("/file", handler.UploadFile)
		}

		// Notification routes
		notifications := api.Group("/notifications")
		{
			notifications.GET("", handler.GetNotifications)
			notifications.GET("/unread-count", handler.GetUnreadCount)
			notifications.PUT("/:id/read", handler.MarkNotificationAsRead)
			notifications.PUT("/read-all", handler.MarkAllNotificationsAsRead)
			notifications.DELETE("/:id", handler.DeleteNotification)
		}

		// Messenger routes
		messenger := api.Group("/messenger")
		{
			messenger.GET("/conversations", handler.GetConversations)
			messenger.POST("/conversations", handler.CreateConversation)
			messenger.GET("/conversations/:id", handler.GetConversation)
			messenger.DELETE("/conversations/:id", handler.DeleteConversation)
			messenger.POST("/conversations/:id/members", handler.AddConversationMember)
			messenger.DELETE("/conversations/:id/members/:user_id", handler.RemoveConversationMember)
			messenger.GET("/conversations/:id/messages", handler.GetMessages)
			messenger.POST("/conversations/:id/messages", handler.SendMessage)
			messenger.PUT("/messages/:id/read", handler.MarkMessageAsRead)
			messenger.DELETE("/messages/:id", handler.DeleteMessage)
			messenger.POST("/conversations/:id/typing", handler.SetTypingIndicator)
		}

		// Search routes
		search := api.Group("/search")
		{
			search.GET("/users", handler.SearchUsers)
			search.GET("/posts", handler.SearchPosts)
			search.GET("/products", handler.SearchProducts)
			search.GET("/all", handler.SearchAll)
		}

		// Mount Admin routes from /connecta-backend/admin folder
		admin.RegisterAdminRoutes(api)

		// Seller routes
		seller := api.Group("/seller")
		seller.Use(middleware.SellerAuth())
		{
			seller.GET("/packages", handler.GetSellerPackages)
			seller.GET("/profile", handler.GetSellerProfile)
			seller.GET("/products", handler.SellerGetProducts)
			seller.POST("/products", handler.SellerCreateProduct)
			seller.PUT("/products/:id", handler.SellerUpdateProduct)
			seller.DELETE("/products/:id", handler.SellerDeleteProduct)
			seller.GET("/orders", handler.SellerGetOrders)
			seller.PUT("/orders/:id/status", handler.SellerUpdateOrderStatus)
			seller.GET("/dashboard", handler.SellerDashboard)
			seller.GET("/analytics", handler.SellerAnalytics)
		}

		// Marketplace routes
		marketplace := api.Group("/marketplace")
		{
			marketplace.GET("/products", handler.GetMarketplaceProducts)
			marketplace.GET("/products/:id", handler.GetMarketplaceProductByID)
			marketplace.POST("/products", handler.CreateMarketplaceProduct)
			marketplace.POST("/products/:id/boost", handler.BoostMarketplaceProduct)
			marketplace.POST("/orders", handler.CreateMarketplaceOrder)
		}

		// Payment processing routes (M-Pesa STK, Card, Binance Pay)
		payments := api.Group("/payments")
		{
			payments.POST("/process", handler.ProcessPayment)
		}

		// Verification Badge routes
		verification := api.Group("/verification")
		{
			verification.GET("/plans", handler.GetVerificationBadgePlans)
		}

		// Meta Ads monetization routes
		ads := api.Group("/ads")
		{
			ads.GET("", handler.GetMetaAds)
			ads.GET("/stats", handler.GetMetaAdsStats)
			ads.POST("/:id/impression", handler.TrackAdImpression)
			ads.POST("/:id/click", handler.TrackAdClick)
		}

		// WebRTC Voice & Video Call routes
		calls := api.Group("/calls")
		{
			calls.POST("", handler.InitiateCall)
			calls.POST("/:id/respond", handler.RespondCall)
			calls.GET("/history", handler.GetCallHistory)
		}

		// User & App Settings routes
		settings := api.Group("/settings")
		{
			settings.GET("/public", handler.GetPublicSettings)
			settings.GET("/user", handler.GetUserSettings)
			settings.PUT("/user", handler.UpdateUserSettings)
		}
	}

	return r
}
