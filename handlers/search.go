package handlers

import (
	"gifthunt/models"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type Recommendation struct {
	InspirationID uint    `json:"inspiration_id"`
	Title         string  `json:"title"`
	ImageURL      string  `json:"image_url"`
	Price         float64 `json:"price"`
	MatchScore    float64 `json:"match_score"`
	MatchReason   string  `json:"match_reason"`
	ForRecipient  string  `json:"for_recipient"`
}

func GetRecommendations(c *gin.Context) {
	recipientID := getQueryInt(c, "recipient_id", 0)
	occasion := c.Query("occasion")
	minPrice := getQueryFloat(c, "min_price", 0)
	maxPrice := getQueryFloat(c, "max_price", 0)
	limit := getQueryInt(c, "limit", 20)

	var recipient *models.Recipient
	if recipientID > 0 {
		recipient = &models.Recipient{}
		if err := models.DB.First(recipient, uint(recipientID)).Error; err != nil {
			respondError(c, http.StatusNotFound, "Recipient not found")
			return
		}
	}

	var inspirations []models.Inspiration
	query := models.DB.Preload("ForRecipient").Where("is_converted = ?", false)

	if recipientID > 0 {
		query = query.Where("for_recipient_id = ? OR for_recipient_id IS NULL", uint(recipientID))
	}

	if minPrice > 0 {
		query = query.Where("price >= ?", minPrice)
	}
	if maxPrice > 0 {
		query = query.Where("price <= ?", maxPrice)
	}

	if occasion != "" {
		query = query.Where("occasion = ? OR occasion = ''", occasion)
	}

	query.Find(&inspirations)

	var recommendations []Recommendation

	for _, insp := range inspirations {
		score := 0.0
		reasons := []string{}

		if recipient != nil {
			if recipient.Likes != "" {
				likes := strings.Split(strings.ToLower(recipient.Likes), ",")
				for _, like := range likes {
					like = strings.TrimSpace(like)
					if like != "" && (strings.Contains(strings.ToLower(insp.Title), like) ||
						strings.Contains(strings.ToLower(insp.Tags), like) ||
						strings.Contains(strings.ToLower(insp.Notes), like)) {
						score += 30
						reasons = append(reasons, "匹配喜好: "+like)
						break
					}
				}
			}

			if recipient.Dislikes != "" {
				dislikes := strings.Split(strings.ToLower(recipient.Dislikes), ",")
				for _, dislike := range dislikes {
					dislike = strings.TrimSpace(dislike)
					if dislike != "" && (strings.Contains(strings.ToLower(insp.Title), dislike) ||
						strings.Contains(strings.ToLower(insp.Tags), dislike)) {
						score -= 50
						reasons = append(reasons, "可能不喜欢: "+dislike)
						break
					}
				}
			}

			if insp.ForRecipientID != nil && *insp.ForRecipientID == uint(recipientID) {
				score += 20
				reasons = append(reasons, "专为TA收藏")
			}
		}

		if occasion != "" && insp.Occasion == occasion {
			score += 25
			reasons = append(reasons, "适合场合: "+occasion)
		}

		if insp.ImageURL != "" {
			score += 5
		}

		if maxPrice > 0 && insp.Price > 0 && insp.Price <= maxPrice {
			priceRatio := insp.Price / maxPrice
			if priceRatio >= 0.5 && priceRatio <= 0.9 {
				score += 10
				reasons = append(reasons, "价格适中")
			}
		}

		if score > 0 {
			forName := ""
			if insp.ForRecipient != nil {
				forName = insp.ForRecipient.Name
			}
			recommendations = append(recommendations, Recommendation{
				InspirationID: insp.ID,
				Title:         insp.Title,
				ImageURL:      insp.ImageURL,
				Price:         insp.Price,
				MatchScore:    score,
				MatchReason:   strings.Join(reasons, "；"),
				ForRecipient:  forName,
			})
		}
	}

	sort.Slice(recommendations, func(i, j int) bool {
		return recommendations[i].MatchScore > recommendations[j].MatchScore
	})

	if len(recommendations) > limit {
		recommendations = recommendations[:limit]
	}

	if len(recommendations) == 0 {
		var allInsp []models.Inspiration
		models.DB.Where("is_converted = ?", false).Order("created_at desc").Limit(limit).Find(&allInsp)
		for _, insp := range allInsp {
			forName := ""
			if insp.ForRecipient != nil {
				forName = insp.ForRecipient.Name
			}
			recommendations = append(recommendations, Recommendation{
				InspirationID: insp.ID,
				Title:         insp.Title,
				ImageURL:      insp.ImageURL,
				Price:         insp.Price,
				MatchScore:    10,
				MatchReason:   "热门灵感",
				ForRecipient:  forName,
			})
		}
	}

	respondSuccess(c, recommendations)
}

func SearchInspirations(c *gin.Context) {
	keyword := c.Query("q")
	tags := c.Query("tags")
	recipientID := c.Query("recipient_id")
	occasion := c.Query("occasion")
	minPrice := getQueryFloat(c, "min_price", 0)
	maxPrice := getQueryFloat(c, "max_price", 0)

	var inspirations []models.Inspiration
	query := models.DB.Preload("ForRecipient")

	if keyword != "" {
		query = query.Where("title LIKE ? OR notes LIKE ? OR tags LIKE ?",
			"%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}

	if tags != "" {
		query = query.Where("tags LIKE ?", "%"+tags+"%")
	}

	if recipientID != "" {
		query = query.Where("for_recipient_id = ?", recipientID)
	}

	if occasion != "" {
		query = query.Where("occasion = ?", occasion)
	}

	if minPrice > 0 {
		query = query.Where("price >= ?", minPrice)
	}
	if maxPrice > 0 {
		query = query.Where("price <= ?", maxPrice)
	}

	if err := query.Order("created_at desc").Find(&inspirations).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(c, inspirations)
}

func SearchGifts(c *gin.Context) {
	keyword := c.Query("q")
	recipientID := c.Query("recipient_id")
	occasion := c.Query("occasion")
	feedback := c.Query("feedback")
	year := getQueryInt(c, "year", 0)

	var gifts []models.Gift
	query := models.DB.Preload("Recipient")

	if keyword != "" {
		query = query.Where("name LIKE ? OR notes LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	if recipientID != "" {
		query = query.Where("recipient_id = ?", recipientID)
	}

	if occasion != "" {
		query = query.Where("occasion = ?", occasion)
	}

	if feedback != "" {
		query = query.Where("feedback = ?", feedback)
	}

	if year > 0 {
		query = query.Where("strftime('%Y', purchase_date) = ?", strconv.Itoa(year))
	}

	if err := query.Order("purchase_date desc").Find(&gifts).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(c, gifts)
}
