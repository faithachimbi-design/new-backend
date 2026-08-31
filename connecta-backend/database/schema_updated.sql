-- ============================================================
-- CONNECTA DATABASE SCHEMA & INITIAL SEED DATA (FULL COMPLETE)
-- Pure MySQL 8.0+ / MariaDB compatible
-- ============================================================

CREATE DATABASE IF NOT EXISTS `connecta_db` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE `connecta_db`;

SET FOREIGN_KEY_CHECKS = 0;

-- -------------------------------------------------------------
-- 1. USERS & AUTHENTICATION
-- -------------------------------------------------------------
DROP TABLE IF EXISTS `users`;
CREATE TABLE `users` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `username` VARCHAR(50) NOT NULL UNIQUE,
  `name` VARCHAR(120) NOT NULL,
  `email` VARCHAR(191) NOT NULL UNIQUE,
  `phone` VARCHAR(30) DEFAULT NULL,
  `password_hash` VARCHAR(255) NOT NULL,
  `account_type` ENUM('PERSONAL', 'BUSINESS', 'CREATOR', 'ADMIN') NOT NULL DEFAULT 'PERSONAL',
  `status` ENUM('ACTIVE', 'SUSPENDED', 'BANNED', 'DEACTIVATED') NOT NULL DEFAULT 'ACTIVE',
  `avatar_url` TEXT DEFAULT NULL,
  `cover_url` TEXT DEFAULT NULL,
  `is_email_verified` TINYINT(1) NOT NULL DEFAULT 0,
  `is_phone_verified` TINYINT(1) NOT NULL DEFAULT 0,
  `is_identity_verified` TINYINT(1) NOT NULL DEFAULT 0,
  `verification_status` ENUM('NONE', 'PENDING', 'BLUE', 'GOLD', 'REJECTED', 'EXPIRED') NOT NULL DEFAULT 'NONE',
  `verified_at` DATETIME DEFAULT NULL,
  `verification_expires_at` DATETIME DEFAULT NULL,
  `last_seen_at` DATETIME DEFAULT NULL,
  `posts_count` INT UNSIGNED NOT NULL DEFAULT 0,
  `followers_count` INT UNSIGNED NOT NULL DEFAULT 0,
  `following_count` INT UNSIGNED NOT NULL DEFAULT 0,
  `friends_count` INT UNSIGNED NOT NULL DEFAULT 0,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_users_username` (`username`),
  KEY `idx_users_email` (`email`),
  KEY `idx_users_status` (`status`),
  KEY `idx_users_verification` (`verification_status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `password_resets`;
CREATE TABLE `password_resets` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `email` VARCHAR(191) NOT NULL,
  `token` VARCHAR(255) NOT NULL,
  `expires_at` DATETIME NOT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_pwd_email` (`email`),
  KEY `idx_pwd_token` (`token`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- -------------------------------------------------------------
-- 2. USER PROFILES, PRIVACY & BLOCKS
-- -------------------------------------------------------------
DROP TABLE IF EXISTS `user_profiles`;
CREATE TABLE `user_profiles` (
  `user_id` BIGINT UNSIGNED NOT NULL,
  `bio` TEXT DEFAULT NULL,
  `education` VARCHAR(255) DEFAULT NULL,
  `work` VARCHAR(255) DEFAULT NULL,
  `location` VARCHAR(255) DEFAULT NULL,
  `website` VARCHAR(255) DEFAULT NULL,
  `interests` TEXT DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`user_id`),
  CONSTRAINT `fk_profiles_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `user_privacy`;
CREATE TABLE `user_privacy` (
  `user_id` BIGINT UNSIGNED NOT NULL,
  `profile_visibility` ENUM('PUBLIC', 'FRIENDS', 'PRIVATE') NOT NULL DEFAULT 'PUBLIC',
  `message_permission` ENUM('EVERYONE', 'FRIENDS', 'NOBODY') NOT NULL DEFAULT 'EVERYONE',
  `friend_request_permission` ENUM('EVERYONE', 'FRIENDS_OF_FRIENDS') NOT NULL DEFAULT 'EVERYONE',
  `show_email` TINYINT(1) NOT NULL DEFAULT 0,
  `show_phone` TINYINT(1) NOT NULL DEFAULT 0,
  `show_last_seen` TINYINT(1) NOT NULL DEFAULT 1,
  PRIMARY KEY (`user_id`),
  CONSTRAINT `fk_privacy_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `user_blocks`;
CREATE TABLE `user_blocks` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `blocker_id` BIGINT UNSIGNED NOT NULL,
  `blocked_id` BIGINT UNSIGNED NOT NULL,
  `reason` VARCHAR(255) DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_block` (`blocker_id`, `blocked_id`),
  CONSTRAINT `fk_block_blocker` FOREIGN KEY (`blocker_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_block_blocked` FOREIGN KEY (`blocked_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- -------------------------------------------------------------
-- 3. SOCIAL GRAPH: FOLLOWS & FRIENDSHIPS
-- -------------------------------------------------------------
DROP TABLE IF EXISTS `follows`;
CREATE TABLE `follows` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `follower_id` BIGINT UNSIGNED NOT NULL,
  `following_id` BIGINT UNSIGNED NOT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_follows` (`follower_id`, `following_id`),
  CONSTRAINT `fk_follows_follower` FOREIGN KEY (`follower_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_follows_following` FOREIGN KEY (`following_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `friendships`;
CREATE TABLE `friendships` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `requester_id` BIGINT UNSIGNED NOT NULL,
  `addressee_id` BIGINT UNSIGNED NOT NULL,
  `status` ENUM('PENDING', 'ACCEPTED', 'DECLINED', 'BLOCKED') NOT NULL DEFAULT 'PENDING',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_friendships` (`requester_id`, `addressee_id`),
  CONSTRAINT `fk_friends_requester` FOREIGN KEY (`requester_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_friends_addressee` FOREIGN KEY (`addressee_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- -------------------------------------------------------------
-- 4. POSTS, MEDIA, REACTIONS, COMMENTS & BOOKMARKS
-- -------------------------------------------------------------
DROP TABLE IF EXISTS `posts`;
CREATE TABLE `posts` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `business_page_id` BIGINT UNSIGNED DEFAULT NULL,
  `post_type` ENUM('TEXT', 'IMAGE', 'VIDEO', 'POLL', 'PRODUCT_SHARE') NOT NULL DEFAULT 'TEXT',
  `content` TEXT DEFAULT NULL,
  `visibility` ENUM('PUBLIC', 'FRIENDS', 'ONLY_ME') NOT NULL DEFAULT 'PUBLIC',
  `likes_count` INT UNSIGNED NOT NULL DEFAULT 0,
  `comments_count` INT UNSIGNED NOT NULL DEFAULT 0,
  `shares_count` INT UNSIGNED NOT NULL DEFAULT 0,
  `views_count` BIGINT UNSIGNED NOT NULL DEFAULT 0,
  `is_sponsored` TINYINT(1) NOT NULL DEFAULT 0,
  `is_deleted` TINYINT(1) NOT NULL DEFAULT 0,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_posts_user` (`user_id`),
  KEY `idx_posts_created` (`created_at`),
  CONSTRAINT `fk_posts_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `post_media`;
CREATE TABLE `post_media` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `post_id` BIGINT UNSIGNED NOT NULL,
  `media_type` ENUM('IMAGE', 'VIDEO', 'AUDIO', 'DOC') NOT NULL DEFAULT 'IMAGE',
  `media_url` TEXT NOT NULL,
  `thumbnail_url` TEXT DEFAULT NULL,
  `width` INT UNSIGNED DEFAULT NULL,
  `height` INT UNSIGNED DEFAULT NULL,
  `duration_seconds` INT UNSIGNED DEFAULT NULL,
  `sort_order` INT NOT NULL DEFAULT 0,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_post_media_post` (`post_id`),
  CONSTRAINT `fk_media_post` FOREIGN KEY (`post_id`) REFERENCES `posts` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `post_reactions`;
CREATE TABLE `post_reactions` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `post_id` BIGINT UNSIGNED NOT NULL,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `reaction_type` VARCHAR(20) NOT NULL DEFAULT 'LIKE', -- LIKE, LOVE, FIRE, HAHA, WOW, SAD, ANGRY
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_post_user_reaction` (`post_id`, `user_id`),
  CONSTRAINT `fk_react_post` FOREIGN KEY (`post_id`) REFERENCES `posts` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_react_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `post_comments`;
CREATE TABLE `post_comments` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `post_id` BIGINT UNSIGNED NOT NULL,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `parent_comment_id` BIGINT UNSIGNED DEFAULT NULL,
  `comment_text` TEXT NOT NULL,
  `likes_count` INT UNSIGNED NOT NULL DEFAULT 0,
  `is_deleted` TINYINT(1) NOT NULL DEFAULT 0,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_comments_post` (`post_id`),
  CONSTRAINT `fk_comments_post` FOREIGN KEY (`post_id`) REFERENCES `posts` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_comments_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_comments_parent` FOREIGN KEY (`parent_comment_id`) REFERENCES `post_comments` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `post_bookmarks`;
CREATE TABLE `post_bookmarks` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `post_id` BIGINT UNSIGNED NOT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_post_bookmark` (`user_id`, `post_id`),
  CONSTRAINT `fk_bookmark_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_bookmark_post` FOREIGN KEY (`post_id`) REFERENCES `posts` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- -------------------------------------------------------------
-- 5. 24-HOUR EPHEMERAL STORIES & STORY INTERACTIONS
-- -------------------------------------------------------------
DROP TABLE IF EXISTS `stories`;
CREATE TABLE `stories` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `media_type` ENUM('IMAGE', 'VIDEO', 'TEXT') NOT NULL DEFAULT 'IMAGE',
  `media_url` TEXT NOT NULL,
  `caption` TEXT DEFAULT NULL,
  `background_color` VARCHAR(20) DEFAULT '#000000',
  `views_count` INT UNSIGNED NOT NULL DEFAULT 0,
  `comments_count` INT UNSIGNED NOT NULL DEFAULT 0,
  `replies_count` INT UNSIGNED NOT NULL DEFAULT 0,
  `expires_at` DATETIME NOT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_stories_user` (`user_id`),
  KEY `idx_stories_expires` (`expires_at`),
  CONSTRAINT `fk_stories_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `story_views`;
CREATE TABLE `story_views` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `story_id` BIGINT UNSIGNED NOT NULL,
  `viewer_id` BIGINT UNSIGNED NOT NULL,
  `viewed_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_story_view` (`story_id`, `viewer_id`),
  CONSTRAINT `fk_story_view_story` FOREIGN KEY (`story_id`) REFERENCES `stories` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_story_view_user` FOREIGN KEY (`viewer_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `story_comments`;
CREATE TABLE `story_comments` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `story_id` BIGINT UNSIGNED NOT NULL,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `content` TEXT NOT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_story_comment_story` (`story_id`),
  CONSTRAINT `fk_story_comment_story` FOREIGN KEY (`story_id`) REFERENCES `stories` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_story_comment_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- -------------------------------------------------------------
-- 6. MARKETPLACE: CATEGORIES, PACKAGES, PRODUCTS, REVIEWS & ORDERS
-- -------------------------------------------------------------
DROP TABLE IF EXISTS `product_categories`;
CREATE TABLE `product_categories` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(100) NOT NULL UNIQUE,
  `slug` VARCHAR(100) NOT NULL UNIQUE,
  `icon` VARCHAR(100) DEFAULT 'package',
  `description` VARCHAR(255) DEFAULT NULL,
  `sort_order` INT NOT NULL DEFAULT 0,
  `is_active` TINYINT(1) NOT NULL DEFAULT 1,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_cat_slug` (`slug`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `seller_packages`;
CREATE TABLE `seller_packages` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(100) NOT NULL,
  `slug` VARCHAR(100) NOT NULL UNIQUE,
  `price_kes` DECIMAL(12, 2) NOT NULL DEFAULT 0.00,
  `price_usd` DECIMAL(12, 2) NOT NULL DEFAULT 0.00,
  `duration_days` INT NOT NULL DEFAULT 30,
  `product_limit` INT NOT NULL DEFAULT 15,
  `boost_quota` INT NOT NULL DEFAULT 1,
  `verified_badge` TINYINT(1) NOT NULL DEFAULT 0,
  `analytics_access` TINYINT(1) NOT NULL DEFAULT 1,
  `commission_rate` DECIMAL(5, 2) NOT NULL DEFAULT 5.00,
  `features_json` JSON DEFAULT NULL,
  `is_active` TINYINT(1) NOT NULL DEFAULT 1,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `seller_profiles`;
CREATE TABLE `seller_profiles` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL UNIQUE,
  `package_id` BIGINT UNSIGNED NOT NULL DEFAULT 1,
  `business_name` VARCHAR(191) NOT NULL,
  `business_category` VARCHAR(100) NOT NULL,
  `mpesa_phone_number` VARCHAR(30) DEFAULT NULL,
  `physical_address` VARCHAR(255) DEFAULT NULL,
  `products_limit` INT NOT NULL DEFAULT 15,
  `boosts_remaining` INT NOT NULL DEFAULT 1,
  `rating_average` DECIMAL(3,2) NOT NULL DEFAULT 5.00,
  `rating_count` INT UNSIGNED NOT NULL DEFAULT 0,
  `status` ENUM('ACTIVE', 'PENDING_APPROVAL', 'SUSPENDED') NOT NULL DEFAULT 'ACTIVE',
  `expires_at` DATETIME DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_seller_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_seller_package` FOREIGN KEY (`package_id`) REFERENCES `seller_packages` (`id`) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `products`;
CREATE TABLE `products` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `seller_user_id` BIGINT UNSIGNED NOT NULL,
  `business_page_id` BIGINT UNSIGNED DEFAULT NULL,
  `title` VARCHAR(255) NOT NULL,
  `description` TEXT NOT NULL,
  `price` DECIMAL(12, 2) NOT NULL,
  `currency` VARCHAR(10) NOT NULL DEFAULT 'KES',
  `category` VARCHAR(100) NOT NULL,
  `stock_quantity` INT NOT NULL DEFAULT 1,
  `location` VARCHAR(255) DEFAULT 'Nairobi, Kenya',
  `delivery_options` VARCHAR(255) DEFAULT 'In-person / Courier',
  `views_count` INT UNSIGNED NOT NULL DEFAULT 0,
  `orders_count` INT UNSIGNED NOT NULL DEFAULT 0,
  `is_active` TINYINT(1) NOT NULL DEFAULT 1,
  `is_featured` TINYINT(1) NOT NULL DEFAULT 0,
  `boost_expires_at` DATETIME DEFAULT NULL,
  `images_json` JSON DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_products_seller` (`seller_user_id`),
  KEY `idx_products_category` (`category`),
  KEY `idx_products_featured` (`is_featured`),
  CONSTRAINT `fk_products_seller` FOREIGN KEY (`seller_user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `product_reviews`;
CREATE TABLE `product_reviews` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `product_id` BIGINT UNSIGNED NOT NULL,
  `reviewer_user_id` BIGINT UNSIGNED NOT NULL,
  `order_id` BIGINT UNSIGNED DEFAULT NULL,
  `rating` TINYINT UNSIGNED NOT NULL DEFAULT 5, -- 1 to 5 stars
  `review_text` TEXT DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_review_product` (`product_id`),
  CONSTRAINT `fk_review_product` FOREIGN KEY (`product_id`) REFERENCES `products` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_review_user` FOREIGN KEY (`reviewer_user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `orders`;
CREATE TABLE `orders` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `order_number` VARCHAR(64) NOT NULL UNIQUE,
  `buyer_user_id` BIGINT UNSIGNED NOT NULL,
  `seller_user_id` BIGINT UNSIGNED NOT NULL,
  `product_id` BIGINT UNSIGNED NOT NULL,
  `quantity` INT NOT NULL DEFAULT 1,
  `subtotal` DECIMAL(12, 2) NOT NULL,
  `delivery_fee` DECIMAL(12, 2) NOT NULL DEFAULT 0.00,
  `total_amount` DECIMAL(12, 2) NOT NULL,
  `currency` VARCHAR(10) NOT NULL DEFAULT 'KES',
  `delivery_address` TEXT NOT NULL,
  `delivery_phone` VARCHAR(30) NOT NULL,
  `delivery_notes` TEXT DEFAULT NULL,
  `payment_status` ENUM('PENDING', 'PAID', 'FAILED', 'REFUNDED') NOT NULL DEFAULT 'PENDING',
  `order_status` ENUM('PLACED', 'PROCESSING', 'DISPATCHED', 'DELIVERED', 'CANCELLED') NOT NULL DEFAULT 'PLACED',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_orders_buyer` (`buyer_user_id`),
  KEY `idx_orders_seller` (`seller_user_id`),
  CONSTRAINT `fk_orders_buyer` FOREIGN KEY (`buyer_user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_orders_seller` FOREIGN KEY (`seller_user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_orders_product` FOREIGN KEY (`product_id`) REFERENCES `products` (`id`) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- -------------------------------------------------------------
-- 7. MULTI-GATEWAY PAYMENTS & WALLET TRANSACTIONS
-- -------------------------------------------------------------
DROP TABLE IF EXISTS `payments`;
CREATE TABLE `payments` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `payment_for` ENUM('ORDER', 'SELLER_PACKAGE', 'VERIFICATION_BADGE', 'PRODUCT_BOOST') NOT NULL,
  `reference_id` BIGINT UNSIGNED NOT NULL,
  `provider` ENUM('MPESA', 'CARD', 'BINANCE') NOT NULL,
  `transaction_reference` VARCHAR(100) NOT NULL UNIQUE,
  `amount` DECIMAL(12, 2) NOT NULL,
  `currency` VARCHAR(10) NOT NULL DEFAULT 'KES',
  `status` ENUM('PENDING', 'SUCCESS', 'FAILED', 'CANCELLED') NOT NULL DEFAULT 'PENDING',
  `paid_at` DATETIME DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_payments_user` (`user_id`),
  KEY `idx_payments_ref` (`transaction_reference`),
  CONSTRAINT `fk_payments_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- -------------------------------------------------------------
-- 8. META ADS PLATFORM INTEGRATION
-- -------------------------------------------------------------
DROP TABLE IF EXISTS `meta_ads`;
CREATE TABLE `meta_ads` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `title` VARCHAR(191) NOT NULL,
  `headline` VARCHAR(255) NOT NULL,
  `description` TEXT NOT NULL,
  `media_url` TEXT NOT NULL,
  `target_url` TEXT NOT NULL,
  `placement` ENUM('FEED_INLINE', 'STORIES', 'MARKETPLACE_SIDEBAR') NOT NULL DEFAULT 'FEED_INLINE',
  `format` ENUM('BANNER', 'INTERSTITIAL', 'NATIVE_CARD') NOT NULL DEFAULT 'BANNER',
  `advertiser` VARCHAR(100) NOT NULL DEFAULT 'Meta Audience Network',
  `status` ENUM('ACTIVE', 'PAUSED', 'ENDED') NOT NULL DEFAULT 'ACTIVE',
  `impressions` BIGINT UNSIGNED NOT NULL DEFAULT 0,
  `clicks` BIGINT UNSIGNED NOT NULL DEFAULT 0,
  `total_earned` DECIMAL(12, 4) NOT NULL DEFAULT 0.0000,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- -------------------------------------------------------------
-- 9. MESSAGING, GROUPS & REALTIME CHATS
-- -------------------------------------------------------------
DROP TABLE IF EXISTS `conversations`;
CREATE TABLE `conversations` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `type` ENUM('DIRECT', 'GROUP') NOT NULL DEFAULT 'DIRECT',
  `title` VARCHAR(100) DEFAULT NULL,
  `avatar_url` TEXT DEFAULT NULL,
  `last_message_text` TEXT DEFAULT NULL,
  `last_message_at` DATETIME DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `conversation_participants`;
CREATE TABLE `conversation_participants` (
  `conversation_id` BIGINT UNSIGNED NOT NULL,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `role` ENUM('MEMBER', 'ADMIN') NOT NULL DEFAULT 'MEMBER',
  `joined_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`conversation_id`, `user_id`),
  CONSTRAINT `fk_cp_conv` FOREIGN KEY (`conversation_id`) REFERENCES `conversations` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_cp_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `messages`;
CREATE TABLE `messages` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `conversation_id` BIGINT UNSIGNED NOT NULL,
  `sender_id` BIGINT UNSIGNED NOT NULL,
  `message_type` ENUM('TEXT', 'IMAGE', 'VOICE_NOTE', 'VIDEO', 'DOCUMENT', 'CALL_LOG') NOT NULL DEFAULT 'TEXT',
  `message_text` TEXT DEFAULT NULL,
  `media_url` TEXT DEFAULT NULL,
  `audio_duration` INT DEFAULT NULL,
  `status` ENUM('SENT', 'DELIVERED', 'READ') NOT NULL DEFAULT 'SENT',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_messages_conv` (`conversation_id`),
  CONSTRAINT `fk_messages_conv` FOREIGN KEY (`conversation_id`) REFERENCES `conversations` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_messages_sender` FOREIGN KEY (`sender_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- -------------------------------------------------------------
-- 10. WEBRTC AUDIO & VIDEO CALL SESSIONS
-- -------------------------------------------------------------
DROP TABLE IF EXISTS `call_sessions`;
CREATE TABLE `call_sessions` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `caller_id` BIGINT UNSIGNED NOT NULL,
  `receiver_id` BIGINT UNSIGNED NOT NULL,
  `call_type` ENUM('AUDIO', 'VIDEO') NOT NULL DEFAULT 'AUDIO',
  `status` ENUM('INITIATED', 'RINGING', 'ACCEPTED', 'REJECTED', 'ENDED', 'MISSED') NOT NULL DEFAULT 'INITIATED',
  `room_id` VARCHAR(100) NOT NULL,
  `started_at` DATETIME DEFAULT NULL,
  `ended_at` DATETIME DEFAULT NULL,
  `duration_sec` INT UNSIGNED NOT NULL DEFAULT 0,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_calls_caller` (`caller_id`),
  KEY `idx_calls_receiver` (`receiver_id`),
  CONSTRAINT `fk_calls_caller` FOREIGN KEY (`caller_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_calls_receiver` FOREIGN KEY (`receiver_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- -------------------------------------------------------------
-- 11. NOTIFICATIONS
-- -------------------------------------------------------------
DROP TABLE IF EXISTS `notifications`;
CREATE TABLE `notifications` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `actor_user_id` BIGINT UNSIGNED DEFAULT NULL,
  `type` VARCHAR(50) NOT NULL, -- LIKE, COMMENT, FOLLOW, ORDER, VERIFIED, CALL
  `title` VARCHAR(255) NOT NULL,
  `message` TEXT NOT NULL,
  `entity_type` VARCHAR(50) DEFAULT NULL,
  `entity_id` BIGINT UNSIGNED DEFAULT NULL,
  `is_read` TINYINT(1) NOT NULL DEFAULT 0,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_notif_user` (`user_id`),
  CONSTRAINT `fk_notif_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- -------------------------------------------------------------
-- 12. IDENTITY VERIFICATION REQUESTS
-- -------------------------------------------------------------
DROP TABLE IF EXISTS `verification_requests`;
CREATE TABLE `verification_requests` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `requested_badge` ENUM('BLUE', 'GOLD') NOT NULL DEFAULT 'BLUE',
  `document_type` ENUM('NATIONAL_ID', 'PASSPORT', 'BUSINESS_PERMIT', 'OTHER') NOT NULL DEFAULT 'NATIONAL_ID',
  `document_url` TEXT NOT NULL,
  `business_name` VARCHAR(191) DEFAULT NULL,
  `status` ENUM('PENDING', 'APPROVED', 'REJECTED') NOT NULL DEFAULT 'PENDING',
  `rejection_reason` VARCHAR(255) DEFAULT NULL,
  `reviewed_by` BIGINT UNSIGNED DEFAULT NULL,
  `reviewed_at` DATETIME DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_verif_user` (`user_id`),
  KEY `idx_verif_status` (`status`),
  CONSTRAINT `fk_verif_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- -------------------------------------------------------------
-- 13. REPORTS & CONTENT MODERATION
-- -------------------------------------------------------------
DROP TABLE IF EXISTS `reports`;
CREATE TABLE `reports` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `reporter_user_id` BIGINT UNSIGNED NOT NULL,
  `reported_user_id` BIGINT UNSIGNED DEFAULT NULL,
  `entity_type` ENUM('POST', 'COMMENT', 'PRODUCT', 'USER', 'MESSAGE') NOT NULL,
  `entity_id` BIGINT UNSIGNED NOT NULL,
  `reason` VARCHAR(100) NOT NULL,
  `details` TEXT DEFAULT NULL,
  `status` ENUM('PENDING', 'UNDER_REVIEW', 'ACTION_TAKEN', 'DISMISSED') NOT NULL DEFAULT 'PENDING',
  `resolution_notes` TEXT DEFAULT NULL,
  `reviewed_by` BIGINT UNSIGNED DEFAULT NULL,
  `reviewed_at` DATETIME DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_reports_status` (`status`),
  CONSTRAINT `fk_reports_reporter` FOREIGN KEY (`reporter_user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- -------------------------------------------------------------
-- 14. ADMINISTRATIVE AUDIT LOGS
-- -------------------------------------------------------------
DROP TABLE IF EXISTS `audit_logs`;
CREATE TABLE `audit_logs` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `admin_id` BIGINT UNSIGNED NOT NULL,
  `action` VARCHAR(100) NOT NULL,
  `target` VARCHAR(255) NOT NULL,
  `details` TEXT DEFAULT NULL,
  `ip_address` VARCHAR(50) DEFAULT NULL,
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_audit_admin` (`admin_id`),
  KEY `idx_audit_created` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- -------------------------------------------------------------
-- 15. SYSTEM SETTINGS & USER PREFERENCES
-- -------------------------------------------------------------
DROP TABLE IF EXISTS `system_settings`;
CREATE TABLE `system_settings` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `setting_key` VARCHAR(100) NOT NULL UNIQUE,
  `setting_value` LONGTEXT DEFAULT NULL,
  `setting_type` ENUM('STRING', 'NUMBER', 'BOOLEAN', 'JSON') NOT NULL DEFAULT 'STRING',
  `category` VARCHAR(50) NOT NULL DEFAULT 'GENERAL', -- GENERAL, PAYMENTS, SECURITY, ADS, MEDIA
  `description` VARCHAR(255) DEFAULT NULL,
  `is_public` TINYINT(1) NOT NULL DEFAULT 0, -- If 1, safe to expose to client apps
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_settings_key` (`setting_key`),
  KEY `idx_settings_category` (`category`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

DROP TABLE IF EXISTS `user_settings`;
CREATE TABLE `user_settings` (
  `user_id` BIGINT UNSIGNED NOT NULL,
  `theme` ENUM('LIGHT', 'DARK', 'SYSTEM') NOT NULL DEFAULT 'SYSTEM',
  `language` VARCHAR(10) NOT NULL DEFAULT 'en',
  `notifications_email` TINYINT(1) NOT NULL DEFAULT 1,
  `notifications_push` TINYINT(1) NOT NULL DEFAULT 1,
  `notifications_sms` TINYINT(1) NOT NULL DEFAULT 0,
  `sound_effects_enabled` TINYINT(1) NOT NULL DEFAULT 1,
  `autoplay_videos` TINYINT(1) NOT NULL DEFAULT 1,
  `two_factor_auth_enabled` TINYINT(1) NOT NULL DEFAULT 0,
  `allow_tagging` ENUM('EVERYONE', 'FOLLOWING', 'NOBODY') NOT NULL DEFAULT 'EVERYONE',
  `currency_preference` VARCHAR(10) NOT NULL DEFAULT 'KES',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`user_id`),
  CONSTRAINT `fk_user_settings_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- =============================================================
-- INITIAL SEED DATA
-- =============================================================

-- Seed Users
INSERT INTO `users` (`id`, `username`, `name`, `email`, `phone`, `password_hash`, `account_type`, `status`, `avatar_url`, `is_email_verified`, `verification_status`, `posts_count`, `followers_count`, `following_count`) VALUES
(1, 'faith', 'Faith Achimbi', 'faithachimbi@gmail.com', '+254700000001', '$2a$10$wN3tF7Wn36r3T6kG9hY5E.3tL5Tj1234567890123456789012', 'ADMIN', 'ACTIVE', 'https://images.unsplash.com/photo-1534528741775-53994a69daeb?w=400', 1, 'GOLD', 12, 1420, 240),
(2, 'alex', 'Alex Mwangi', 'alex@connecta.app', '+254700000002', '$2a$10$wN3tF7Wn36r3T6kG9hY5E.3tL5Tj1234567890123456789012', 'BUSINESS', 'ACTIVE', 'https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=400', 1, 'BLUE', 8, 890, 110),
(3, 'sarah', 'Sarah Jenkins', 'sarah@connecta.app', '+254700000003', '$2a$10$wN3tF7Wn36r3T6kG9hY5E.3tL5Tj1234567890123456789012', 'PERSONAL', 'ACTIVE', 'https://images.unsplash.com/photo-1494790108377-be9c29b29330?w=400', 1, 'NONE', 5, 340, 420);

-- Seed Profiles
INSERT INTO `user_profiles` (`user_id`, `bio`, `education`, `work`, `location`, `website`) VALUES
(1, 'Founder & Tech Lead @ Connecta. Building the future of commerce & social networking.', 'University of Nairobi (CS)', 'Connecta HQ', 'Nairobi, Kenya', 'https://connecta.app'),
(2, 'Verified Merchant & Apple Reseller. Same-day deliveries within Nairobi.', 'KCA University', 'Apex Gadgets Nairobi', 'Westlands, Nairobi', 'https://apexgadgets.co.ke'),
(3, 'Creative photographer, travel enthusiast, coffee lover.', 'Kenyatta University', 'Freelance Creative', 'Mombasa, Kenya', 'https://sarahjenkins.photo');

-- Seed Privacy
INSERT INTO `user_privacy` (`user_id`) VALUES (1), (2), (3);

-- Seed Seller Packages
INSERT INTO `seller_packages` (`id`, `name`, `slug`, `price_kes`, `price_usd`, `duration_days`, `product_limit`, `boost_quota`, `verified_badge`, `analytics_access`, `commission_rate`, `features_json`) VALUES
(1, 'Starter Merchant', 'starter', 1500.00, 12.00, 30, 15, 1, 0, 1, 5.00, '["Up to 15 product listings", "1 free 7-day Product Boost", "Direct WhatsApp & In-App Chat leads", "Standard store analytics"]'),
(2, 'Growth Pro Merchant', 'growth-pro', 4500.00, 35.00, 30, 60, 5, 1, 1, 2.50, '["Up to 60 product listings", "5 free 7-day Product Boosts", "Official Blue Merchant Verified Badge", "Priority placement in category search", "Instant M-Pesa automated payouts"]'),
(3, 'Enterprise VIP', 'enterprise', 12000.00, 95.00, 90, 500, 20, 1, 1, 1.00, '["Unlimited product inventory", "20 free 7-day Product Boosts", "Exclusive Gold VIP Verification Badge", "Zero marketplace commission fee", "Dedicated account manager & 24/7 hotline"]');

-- Seed Product Categories
INSERT INTO `product_categories` (`id`, `name`, `slug`, `icon`, `description`, `sort_order`) VALUES
(1, 'Phones & Tablets', 'phones-tablets', 'smartphone', 'Smartphones, iPads, tablets and accessories', 1),
(2, 'Electronics & Audio', 'electronics-audio', 'headphones', 'Headphones, laptops, TVs and gaming equipment', 2),
(3, 'Fashion & Apparel', 'fashion-apparel', 'shirt', 'Men and women clothing, footwear and luxury bags', 3),
(4, 'Beauty & Personal Care', 'beauty-care', 'sparkles', 'Skincare, perfumes, makeup and wellness', 4),
(5, 'Home & Living', 'home-living', 'home', 'Furniture, kitchenware, decor and appliances', 5);

-- Seed Seller Profiles
INSERT INTO `seller_profiles` (`id`, `user_id`, `package_id`, `business_name`, `business_category`, `mpesa_phone_number`, `products_limit`, `boosts_remaining`, `rating_average`, `rating_count`) VALUES
(1, 2, 2, 'Apex Gadgets Nairobi', 'Phones & Electronics', '+254700000002', 60, 5, 4.95, 38);

-- Seed Products
INSERT INTO `products` (`id`, `seller_user_id`, `title`, `description`, `price`, `currency`, `category`, `stock_quantity`, `location`, `views_count`, `orders_count`, `is_active`, `is_featured`, `images_json`) VALUES
(1, 2, 'Apple iPhone 15 Pro Max 256GB Natural Titanium', 'Brand new sealed with 1 year AppleCare warranty. Free delivery in Nairobi CBD.', 175000.00, 'KES', 'Phones & Tablets', 8, 'Nairobi, Westlands', 342, 14, 1, 1, '["https://images.unsplash.com/photo-1695048133142-1a20484d2569?w=800"]'),
(2, 2, 'Sony WH-1000XM5 Wireless Noise Cancelling Headphones', 'Industry leading active noise cancellation with 30-hour battery life. Black edition.', 48500.00, 'KES', 'Electronics & Audio', 15, 'Mombasa, Nyali', 189, 7, 1, 1, '["https://images.unsplash.com/photo-1546435770-a3e426bf472b?w=800"]');

-- Seed Meta Ads
INSERT INTO `meta_ads` (`id`, `title`, `headline`, `description`, `media_url`, `target_url`, `placement`, `format`, `advertiser`, `impressions`, `clicks`, `total_earned`) VALUES
(1, 'Meta Quest 3 - Next-Gen Mixed Reality', 'Expand Your World with Mixed Reality', 'Transform your home into an interactive playground with thousands of immersive games and experiences.', 'https://images.unsplash.com/photo-1593508512255-86ab42a8e620?w=800', 'https://www.meta.com/quest/quest-3/', 'FEED_INLINE', 'BANNER', 'Meta Technologies', 48200, 1420, 284.5000),
(2, 'Shopify - Build Your Online Business Today', 'Turn your passion into profit with Shopify', 'Start your free trial and enjoy 3 months of Shopify for $1/month on selected plans.', 'https://images.unsplash.com/photo-1460925895917-afdab827c52f?w=800', 'https://www.shopify.com/', 'MARKETPLACE_SIDEBAR', 'NATIVE_CARD', 'Shopify Global', 29400, 890, 178.0000);

-- Seed System Settings
INSERT INTO `system_settings` (`setting_key`, `setting_value`, `setting_type`, `category`, `description`, `is_public`) VALUES
('site_name', 'Connecta Social & E-Commerce Network', 'STRING', 'GENERAL', 'Public platform name displayed in navigation and emails', 1),
('site_tagline', 'Next-Gen Social Commerce & Live Networking', 'STRING', 'GENERAL', 'Brand slogan', 1),
('maintenance_mode', 'false', 'BOOLEAN', 'SECURITY', 'When true, non-admin access is temporarily restricted', 1),
('allow_registration', 'true', 'BOOLEAN', 'SECURITY', 'Permit new user accounts', 1),
('default_currency', 'KES', 'STRING', 'PAYMENTS', 'Default marketplace and wallet billing currency', 1),
('currency_symbol', 'KSh', 'STRING', 'PAYMENTS', 'Display currency symbol', 1),
('platform_commission_percent', '2.5', 'NUMBER', 'PAYMENTS', 'Commission taken on marketplace completed transactions', 0),
('mpesa_environment', 'sandbox', 'STRING', 'PAYMENTS', 'M-Pesa API environment: sandbox or production', 0),
('meta_ads_enabled', 'true', 'BOOLEAN', 'ADS', 'Toggle Meta Audience Network advertisements', 1),
('meta_ads_cpm_rate_usd', '0.0050', 'NUMBER', 'ADS', 'Average CPM publisher revenue rate per impression', 0),
('max_upload_size_mb', '50', 'NUMBER', 'MEDIA', 'Maximum allowed media file size in megabytes', 1),
('verification_gold_fee_kes', '12000.00', 'NUMBER', 'PAYMENTS', 'Annual fee for Gold verification badge', 1),
('verification_blue_fee_kes', '4500.00', 'NUMBER', 'PAYMENTS', 'Annual fee for Blue merchant verification badge', 1);

-- Seed User Settings
INSERT INTO `user_settings` (`user_id`, `theme`, `language`, `notifications_email`, `notifications_push`, `sound_effects_enabled`, `autoplay_videos`, `two_factor_auth_enabled`, `currency_preference`) VALUES
(1, 'DARK', 'en', 1, 1, 1, 1, 1, 'KES'),
(2, 'LIGHT', 'en', 1, 1, 1, 1, 0, 'KES'),
(3, 'SYSTEM', 'en', 1, 0, 1, 0, 0, 'KES');

-- Seed Verification Requests
INSERT INTO `verification_requests` (`id`, `user_id`, `requested_badge`, `document_type`, `document_url`, `business_name`, `status`) VALUES
(1, 2, 'BLUE', 'NATIONAL_ID', 'https://connecta.app/docs/id_sample.jpg', 'Apex Gadgets Nairobi', 'APPROVED'),
(2, 3, 'GOLD', 'BUSINESS_PERMIT', 'https://connecta.app/docs/permit_sample.pdf', 'Sarah Jenkins Photography Ltd', 'PENDING');

-- Seed Audit Logs
INSERT INTO `audit_logs` (`admin_id`, `action`, `target`, `details`, `ip_address`) VALUES
(1, 'APPROVE_VERIFICATION', 'User #2 (Alex Mwangi - BLUE)', 'Approved verified merchant badge', '197.232.84.10'),
(1, 'ACTIVATE_PRODUCT_BOOST', 'Product #1 (Apple iPhone 15 Pro Max)', 'Featured on marketplace home', '197.232.84.10');

SET FOREIGN_KEY_CHECKS = 1;
