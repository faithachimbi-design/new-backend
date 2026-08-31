package handler

import (
	"context"
	"net/http"
	"time"

	"connecta-backend/database"
	"connecta-backend/middleware"
	"connecta-backend/models"
	"connecta-backend/utils"

	"github.com/gin-gonic/gin"
)

// ============================================================
// PUBLIC SYSTEM SETTINGS
// ============================================================

// GetPublicSettings returns public client configs (site name, maintenance, currencies, etc.)
func GetPublicSettings(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	settingsMap := gin.H{
		"site_name":                   "Connecta Social & E-Commerce Network",
		"site_tagline":                "Next-Gen Social Commerce & Live Networking",
		"maintenance_mode":            false,
		"allow_registration":          true,
		"default_currency":            "KES",
		"currency_symbol":             "KSh",
		"meta_ads_enabled":            true,
		"max_upload_size_mb":          50,
		"verification_gold_fee_kes":   12000.00,
		"verification_blue_fee_kes":   4500.00,
	}

	// Fetch from DB if available
	rows, err := database.QueryContext(ctx, "SELECT setting_key, setting_value, setting_type FROM system_settings WHERE is_public = 1")
	if err == nil && rows != nil {
		defer rows.Close()
		for rows.Next() {
			var key, val, valType string
			if err := rows.Scan(&key, &val, &valType); err == nil {
				if valType == "BOOLEAN" {
					settingsMap[key] = val == "true" || val == "1"
				} else {
					settingsMap[key] = val
				}
			}
		}
	}

	utils.SuccessResponse(c, gin.H{
		"settings": settingsMap,
	})
}

// ============================================================
// USER SPECIFIC SETTINGS
// ============================================================

// GetUserSettings retrieves the logged in user's preferences
func GetUserSettings(c *gin.Context) {
	userID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	settings := models.UserSettings{
		UserID:               userID,
		Theme:                "SYSTEM",
		Language:             "en",
		NotificationsEmail:   true,
		NotificationsPush:    true,
		NotificationsSMS:     false,
		SoundEffectsEnabled:  true,
		AutoplayVideos:       true,
		TwoFactorAuthEnabled: false,
		AllowTagging:         "EVERYONE",
		CurrencyPreference:   "KES",
		UpdatedAt:            time.Now(),
	}

	row := database.QueryRowContext(ctx, `
		SELECT theme, language, notifications_email, notifications_push, notifications_sms,
		       sound_effects_enabled, autoplay_videos, two_factor_auth_enabled, allow_tagging, currency_preference, updated_at
		FROM user_settings WHERE user_id = ?`, userID)

	var theme, lang, tag, curr string
	var emailN, pushN, smsN, soundE, autoV, twoFA bool
	var updated time.Time
	if err := row.Scan(&theme, &lang, &emailN, &pushN, &smsN, &soundE, &autoV, &twoFA, &tag, &curr, &updated); err == nil {
		settings.Theme = theme
		settings.Language = lang
		settings.NotificationsEmail = emailN
		settings.NotificationsPush = pushN
		settings.NotificationsSMS = smsN
		settings.SoundEffectsEnabled = soundE
		settings.AutoplayVideos = autoV
		settings.TwoFactorAuthEnabled = twoFA
		settings.AllowTagging = tag
		settings.CurrencyPreference = curr
		settings.UpdatedAt = updated
	}

	utils.SuccessResponse(c, gin.H{
		"user_settings": settings,
	})
}

// UpdateUserSettings updates the logged in user's preferences
func UpdateUserSettings(c *gin.Context) {
	userID, ok := middleware.GetAuthUserID(c)
	if !ok {
		utils.Unauthorized(c, "Authentication required")
		return
	}

	var req struct {
		Theme                *string `json:"theme"`
		Language             *string `json:"language"`
		NotificationsEmail   *bool   `json:"notifications_email"`
		NotificationsPush    *bool   `json:"notifications_push"`
		NotificationsSMS     *bool   `json:"notifications_sms"`
		SoundEffectsEnabled  *bool   `json:"sound_effects_enabled"`
		AutoplayVideos       *bool   `json:"autoplay_videos"`
		TwoFactorAuthEnabled *bool   `json:"two_factor_auth_enabled"`
		AllowTagging         *string `json:"allow_tagging"`
		CurrencyPreference   *string `json:"currency_preference"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// Upsert query for MySQL
	theme := "SYSTEM"
	if req.Theme != nil {
		theme = *req.Theme
	}
	lang := "en"
	if req.Language != nil {
		lang = *req.Language
	}
	emailN := true
	if req.NotificationsEmail != nil {
		emailN = *req.NotificationsEmail
	}
	pushN := true
	if req.NotificationsPush != nil {
		pushN = *req.NotificationsPush
	}
	smsN := false
	if req.NotificationsSMS != nil {
		smsN = *req.NotificationsSMS
	}
	soundE := true
	if req.SoundEffectsEnabled != nil {
		soundE = *req.SoundEffectsEnabled
	}
	autoV := true
	if req.AutoplayVideos != nil {
		autoV = *req.AutoplayVideos
	}
	twoFA := false
	if req.TwoFactorAuthEnabled != nil {
		twoFA = *req.TwoFactorAuthEnabled
	}
	tag := "EVERYONE"
	if req.AllowTagging != nil {
		tag = *req.AllowTagging
	}
	curr := "KES"
	if req.CurrencyPreference != nil {
		curr = *req.CurrencyPreference
	}

	query := `
		INSERT INTO user_settings (user_id, theme, language, notifications_email, notifications_push, notifications_sms, sound_effects_enabled, autoplay_videos, two_factor_auth_enabled, allow_tagging, currency_preference)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			theme = VALUES(theme),
			language = VALUES(language),
			notifications_email = VALUES(notifications_email),
			notifications_push = VALUES(notifications_push),
			notifications_sms = VALUES(notifications_sms),
			sound_effects_enabled = VALUES(sound_effects_enabled),
			autoplay_videos = VALUES(autoplay_videos),
			two_factor_auth_enabled = VALUES(two_factor_auth_enabled),
			allow_tagging = VALUES(allow_tagging),
			currency_preference = VALUES(currency_preference),
			updated_at = CURRENT_TIMESTAMP
	`
	_, _ = database.ExecContext(ctx, query, userID, theme, lang, emailN, pushN, smsN, soundE, autoV, twoFA, tag, curr)

	utils.SuccessWithMessage(c, "User settings updated successfully", gin.H{
		"user_id": userID,
		"theme":   theme,
		"updated": true,
	})
}

// ============================================================
// ADMIN SYSTEM SETTINGS CONTROL
// ============================================================

// AdminGetAllSettings returns all system settings grouped by category
func AdminGetAllSettings(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	settings := []models.SystemSetting{
		{ID: 1, SettingKey: "site_name", SettingValue: "Connecta Social & E-Commerce Network", SettingType: "STRING", Category: "GENERAL", IsPublic: true},
		{ID: 2, SettingKey: "maintenance_mode", SettingValue: "false", SettingType: "BOOLEAN", Category: "SECURITY", IsPublic: true},
		{ID: 3, SettingKey: "platform_commission_percent", SettingValue: "2.5", SettingType: "NUMBER", Category: "PAYMENTS", IsPublic: false},
		{ID: 4, SettingKey: "mpesa_environment", SettingValue: "sandbox", SettingType: "STRING", Category: "PAYMENTS", IsPublic: false},
		{ID: 5, SettingKey: "meta_ads_enabled", SettingValue: "true", SettingType: "BOOLEAN", Category: "ADS", IsPublic: true},
	}

	rows, err := database.QueryContext(ctx, "SELECT id, setting_key, setting_value, setting_type, category, description, is_public, created_at, updated_at FROM system_settings ORDER BY category, id")
	if err == nil && rows != nil {
		var dbSettings []models.SystemSetting
		for rows.Next() {
			var s models.SystemSetting
			var desc *string
			if err := rows.Scan(&s.ID, &s.SettingKey, &s.SettingValue, &s.SettingType, &s.Category, &desc, &s.IsPublic, &s.CreatedAt, &s.UpdatedAt); err == nil {
				if desc != nil {
					s.Description = *desc
				}
				dbSettings = append(dbSettings, s)
			}
		}
		rows.Close()
		if len(dbSettings) > 0 {
			settings = dbSettings
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"settings": settings,
		"total":    len(settings),
	})
}

// AdminUpdateSetting updates a single system setting
func AdminUpdateSetting(c *gin.Context) {
	var req struct {
		Key   string `json:"setting_key" binding:"required"`
		Value string `json:"setting_value" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequest(c, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `UPDATE system_settings SET setting_value = ?, updated_at = CURRENT_TIMESTAMP WHERE setting_key = ?`
	_, _ = database.ExecContext(ctx, query, req.Value, req.Key)

	utils.SuccessWithMessage(c, "System setting updated successfully", gin.H{
		"setting_key":   req.Key,
		"setting_value": req.Value,
	})
}
