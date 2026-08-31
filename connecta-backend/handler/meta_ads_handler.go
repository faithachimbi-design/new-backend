package handler

import (
	"strconv"
	"time"

	"connecta-backend/models"
	"connecta-backend/utils"

	"github.com/gin-gonic/gin"
)

var defaultAds = []*models.MetaAdCampaign{
	{
		ID:          1,
		Title:       "Meta Quest 3 - Next-Gen Mixed Reality",
		Headline:    "Expand Your World with Mixed Reality",
		Description: "Transform your home into an interactive playground with thousands of immersive games and experiences.",
		MediaURL:    "https://images.unsplash.com/photo-1593508512255-86ab42a8e620?w=800",
		TargetURL:   "https://www.meta.com/quest/quest-3/",
		Placement:   "FEED_INLINE",
		Format:      "BANNER",
		Advertiser:  "Meta Technologies",
		Status:      "ACTIVE",
		Impressions: 48200,
		Clicks:      1420,
		TotalEarned: 284.50,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	},
	{
		ID:          2,
		Title:       "Shopify - Build Your Online Business Today",
		Headline:    "Turn your passion into profit with Shopify",
		Description: "Start your free trial and enjoy 3 months of Shopify for $1/month on selected plans.",
		MediaURL:    "https://images.unsplash.com/photo-1460925895917-afdab827c52f?w=800",
		TargetURL:   "https://www.shopify.com/",
		Placement:   "MARKETPLACE_SIDEBAR",
		Format:      "NATIVE_CARD",
		Advertiser:  "Shopify Global",
		Status:      "ACTIVE",
		Impressions: 29400,
		Clicks:      890,
		TotalEarned: 178.00,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	},
}

// GetMetaAds returns active sponsored ad campaigns
func GetMetaAds(c *gin.Context) {
	placement := c.Query("placement")
	var result []*models.MetaAdCampaign

	for _, ad := range defaultAds {
		if ad.Status != "ACTIVE" {
			continue
		}
		if placement != "" && ad.Placement != placement {
			continue
		}
		result = append(result, ad)
	}

	utils.SuccessResponse(c, gin.H{
		"ads":   result,
		"count": len(result),
	})
}

// TrackAdImpression records an impression
func TrackAdImpression(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid ad ID")
		return
	}

	for _, ad := range defaultAds {
		if ad.ID == id {
			ad.Impressions++
			ad.TotalEarned += 0.003 // eCPM ~$3.00
			break
		}
	}

	utils.SuccessWithMessage(c, "Impression recorded", nil)
}

// TrackAdClick records a click
func TrackAdClick(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		utils.BadRequest(c, "Invalid ad ID")
		return
	}

	for _, ad := range defaultAds {
		if ad.ID == id {
			ad.Clicks++
			ad.TotalEarned += 0.25 // CPC ~$0.25
			break
		}
	}

	utils.SuccessWithMessage(c, "Click recorded", nil)
}

// GetMetaAdsStats returns accumulated monetization stats
func GetMetaAdsStats(c *gin.Context) {
	var totalImp uint64
	var totalClicks uint64
	var totalEarned float64

	for _, ad := range defaultAds {
		totalImp += ad.Impressions
		totalClicks += ad.Clicks
		totalEarned += ad.TotalEarned
	}

	ctr := 0.0
	if totalImp > 0 {
		ctr = (float64(totalClicks) / float64(totalImp)) * 100
	}

	utils.SuccessResponse(c, gin.H{
		"stats": gin.H{
			"total_impressions":  totalImp,
			"total_clicks":       totalClicks,
			"total_earnings_usd": totalEarned,
			"average_ctr":        ctr,
			"estimated_ecpm":     2.85,
			"network":            "Meta Audience Network",
		},
	})
}
