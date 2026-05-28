package handlers

import (
	"fmt"
	"gifthunt/models"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gocolly/colly/v2"
)

func ListInspirations(c *gin.Context) {
	var inspirations []models.Inspiration
	query := models.DB.Preload("ForRecipient")

	recipientID := c.Query("recipient_id")
	if recipientID != "" {
		query = query.Where("for_recipient_id = ?", recipientID)
	}

	occasion := c.Query("occasion")
	if occasion != "" {
		query = query.Where("occasion = ?", occasion)
	}

	minPrice := getQueryFloat(c, "min_price", 0)
	maxPrice := getQueryFloat(c, "max_price", 0)
	if minPrice > 0 {
		query = query.Where("price >= ?", minPrice)
	}
	if maxPrice > 0 {
		query = query.Where("price <= ?", maxPrice)
	}

	tags := c.Query("tags")
	if tags != "" {
		query = query.Where("tags LIKE ?", "%"+tags+"%")
	}

	converted := c.Query("converted")
	if converted == "false" {
		query = query.Where("is_converted = ?", false)
	}

	search := c.Query("search")
	if search != "" {
		query = query.Where("title LIKE ? OR notes LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Order("created_at desc").Find(&inspirations).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, inspirations)
}

func CreateInspiration(c *gin.Context) {
	var inspiration models.Inspiration
	if err := c.ShouldBindJSON(&inspiration); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := models.DB.Create(&inspiration).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	models.DB.Preload("ForRecipient").First(&inspiration, inspiration.ID)
	respondSuccess(c, inspiration)
}

func GetInspiration(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var inspiration models.Inspiration
	if err := models.DB.Preload("ForRecipient").First(&inspiration, id).Error; err != nil {
		respondError(c, http.StatusNotFound, "Inspiration not found")
		return
	}
	respondSuccess(c, inspiration)
}

func UpdateInspiration(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var inspiration models.Inspiration
	if err := models.DB.First(&inspiration, id).Error; err != nil {
		respondError(c, http.StatusNotFound, "Inspiration not found")
		return
	}

	if err := c.ShouldBindJSON(&inspiration); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	inspiration.ID = id

	if err := models.DB.Save(&inspiration).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	models.DB.Preload("ForRecipient").First(&inspiration, id)
	respondSuccess(c, inspiration)
}

func DeleteInspiration(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	if err := models.DB.Delete(&models.Inspiration{}, id).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, nil)
}

func ConvertInspirationToGift(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var inspiration models.Inspiration
	if err := models.DB.First(&inspiration, id).Error; err != nil {
		respondError(c, http.StatusNotFound, "Inspiration not found")
		return
	}

	var req struct {
		RecipientID  uint       `json:"recipient_id" binding:"required"`
		Occasion     string     `json:"occasion"`
		OccasionDate *time.Time `json:"occasion_date"`
		PurchaseDate *time.Time `json:"purchase_date"`
		Channel      string     `json:"channel"`
		Notes        string     `json:"notes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	now := time.Now()
	gift := models.Gift{
		Name:          inspiration.Title,
		RecipientID:   req.RecipientID,
		Occasion:      req.Occasion,
		OccasionDate:  req.OccasionDate,
		PurchaseDate:  req.PurchaseDate,
		Cost:          inspiration.Price,
		Currency:      inspiration.Currency,
		Channel:       req.Channel,
		InspirationID: &inspiration.ID,
		Notes:         req.Notes,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	tx := models.DB.Begin()

	if err := tx.Create(&gift).Error; err != nil {
		tx.Rollback()
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	inspiration.IsConverted = true
	if err := tx.Save(&inspiration).Error; err != nil {
		tx.Rollback()
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	var budgets []models.Budget
	year := now.Year()
	tx.Where("recipient_id = ? AND year = ?", req.RecipientID, year).Find(&budgets)
	for i := range budgets {
		if budgets[i].Occasion == "" || budgets[i].Occasion == req.Occasion {
			budgets[i].Spent += gift.Cost
			tx.Save(&budgets[i])
		}
	}

	tx.Commit()

	models.DB.Preload("Recipient").First(&gift, gift.ID)
	respondSuccess(c, gift)
}

type ScrapeResult struct {
	Title    string  `json:"title"`
	Price    float64 `json:"price"`
	ImageURL string  `json:"image_url"`
	Currency string  `json:"currency"`
	Success  bool    `json:"success"`
}

func ScrapeProductURL(c *gin.Context) {
	var req struct {
		URL string `json:"url" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	result := ScrapeResult{
		Success:  false,
		Currency: "CNY",
	}

	collector := colly.NewCollector(
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"),
	)

	collector.OnHTML("title", func(e *colly.HTMLElement) {
		if result.Title == "" {
			result.Title = strings.TrimSpace(e.Text)
		}
	})

	collector.OnHTML("meta[property='og:title']", func(e *colly.HTMLElement) {
		content := e.Attr("content")
		if content != "" {
			result.Title = strings.TrimSpace(content)
		}
	})

	collector.OnHTML("meta[property='og:image']", func(e *colly.HTMLElement) {
		content := e.Attr("content")
		if content != "" {
			result.ImageURL = content
		}
	})

	collector.OnHTML("meta[property='product:price:amount']", func(e *colly.HTMLElement) {
		content := e.Attr("content")
		if content != "" {
			fmt.Sscanf(content, "%f", &result.Price)
		}
	})

	collector.OnHTML("meta[property='product:price:currency']", func(e *colly.HTMLElement) {
		content := e.Attr("content")
		if content != "" {
			result.Currency = content
		}
	})

	collector.OnHTML(".price", func(e *colly.HTMLElement) {
		if result.Price == 0 {
			text := strings.TrimSpace(e.Text)
			text = strings.ReplaceAll(text, "¥", "")
			text = strings.ReplaceAll(text, "￥", "")
			text = strings.ReplaceAll(text, ",", "")
			fmt.Sscanf(text, "%f", &result.Price)
		}
	})

	collector.Visit(req.URL)

	if result.Title == "" {
		result.Title = "商品链接 - " + req.URL
	}

	result.Success = true
	result.Title = truncateString(result.Title, 100)

	respondSuccess(c, result)
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
