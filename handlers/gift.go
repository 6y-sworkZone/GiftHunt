package handlers

import (
	"fmt"
	"gifthunt/models"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type HistoryItem struct {
	Year     int           `json:"year"`
	Total    float64       `json:"total"`
	Count    int           `json:"count"`
	ByPerson []PersonStats `json:"by_person"`
}

type PersonStats struct {
	RecipientID   uint    `json:"recipient_id"`
	RecipientName string  `json:"recipient_name"`
	Total         float64 `json:"total"`
	Count         int     `json:"count"`
}

func ListGifts(c *gin.Context) {
	var gifts []models.Gift
	query := models.DB.Preload("Recipient")

	recipientID := c.Query("recipient_id")
	if recipientID != "" {
		query = query.Where("recipient_id = ?", recipientID)
	}

	occasion := c.Query("occasion")
	if occasion != "" {
		query = query.Where("occasion = ?", occasion)
	}

	feedback := c.Query("feedback")
	if feedback != "" {
		query = query.Where("feedback = ?", feedback)
	}

	delivered := c.Query("delivered")
	if delivered != "" {
		query = query.Where("is_delivered = ?", delivered == "true")
	}

	year := getQueryInt(c, "year", 0)
	if year > 0 {
		query = query.Where("strftime('%Y', purchase_date) = ?", strconv.Itoa(year))
	}

	search := c.Query("search")
	if search != "" {
		query = query.Where("name LIKE ? OR notes LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Order("purchase_date desc, created_at desc").Find(&gifts).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, gifts)
}

func CreateGift(c *gin.Context) {
	var gift models.Gift
	if err := c.ShouldBindJSON(&gift); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	tx := models.DB.Begin()

	if err := tx.Create(&gift).Error; err != nil {
		tx.Rollback()
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	if gift.PurchaseDate != nil {
		year := gift.PurchaseDate.Year()
		var budgets []models.Budget
		tx.Where("recipient_id = ? AND year = ?", gift.RecipientID, year).Find(&budgets)
		for i := range budgets {
			if budgets[i].Occasion == "" || budgets[i].Occasion == gift.Occasion {
				budgets[i].Spent += gift.Cost
				tx.Save(&budgets[i])
			}
		}
	}

	tx.Commit()

	models.DB.Preload("Recipient").First(&gift, gift.ID)
	respondSuccess(c, gift)
}

func GetGift(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var gift models.Gift
	if err := models.DB.Preload("Recipient").First(&gift, id).Error; err != nil {
		respondError(c, http.StatusNotFound, "Gift not found")
		return
	}
	respondSuccess(c, gift)
}

func UpdateGift(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var oldGift models.Gift
	if err := models.DB.First(&oldGift, id).Error; err != nil {
		respondError(c, http.StatusNotFound, "Gift not found")
		return
	}

	var gift models.Gift
	if err := c.ShouldBindJSON(&gift); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	gift.ID = id

	tx := models.DB.Begin()

	if oldGift.Cost != gift.Cost && gift.PurchaseDate != nil {
		diff := gift.Cost - oldGift.Cost
		year := gift.PurchaseDate.Year()
		var budgets []models.Budget
		tx.Where("recipient_id = ? AND year = ?", gift.RecipientID, year).Find(&budgets)
		for i := range budgets {
			if budgets[i].Occasion == "" || budgets[i].Occasion == gift.Occasion {
				budgets[i].Spent += diff
				tx.Save(&budgets[i])
			}
		}
	}

	if err := tx.Save(&gift).Error; err != nil {
		tx.Rollback()
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	tx.Commit()

	models.DB.Preload("Recipient").First(&gift, id)
	respondSuccess(c, gift)
}

func DeleteGift(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var gift models.Gift
	if err := models.DB.First(&gift, id).Error; err != nil {
		respondError(c, http.StatusNotFound, "Gift not found")
		return
	}

	tx := models.DB.Begin()

	if gift.PurchaseDate != nil {
		year := gift.PurchaseDate.Year()
		var budgets []models.Budget
		tx.Where("recipient_id = ? AND year = ?", gift.RecipientID, year).Find(&budgets)
		for i := range budgets {
			if budgets[i].Occasion == "" || budgets[i].Occasion == gift.Occasion {
				budgets[i].Spent -= gift.Cost
				if budgets[i].Spent < 0 {
					budgets[i].Spent = 0
				}
				tx.Save(&budgets[i])
			}
		}
	}

	if err := tx.Delete(&gift).Error; err != nil {
		tx.Rollback()
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	tx.Commit()
	respondSuccess(c, nil)
}

func GetGiftHistory(c *gin.Context) {
	var gifts []models.Gift
	models.DB.Preload("Recipient").Find(&gifts)

	yearMap := make(map[int]*HistoryItem)
	personYearMap := make(map[string]*PersonStats)

	for _, g := range gifts {
		year := time.Now().Year()
		if g.PurchaseDate != nil {
			year = g.PurchaseDate.Year()
		}

		if _, ok := yearMap[year]; !ok {
			yearMap[year] = &HistoryItem{Year: year}
		}
		yearMap[year].Total += g.Cost
		yearMap[year].Count++

		key := strconv.Itoa(year) + "_" + strconv.Itoa(int(g.RecipientID))
		if _, ok := personYearMap[key]; !ok {
			name := ""
			if g.Recipient != nil {
				name = g.Recipient.Name
			}
			personYearMap[key] = &PersonStats{
				RecipientID:   g.RecipientID,
				RecipientName: name,
			}
		}
		personYearMap[key].Total += g.Cost
		personYearMap[key].Count++
	}

	var result []HistoryItem
	for year, item := range yearMap {
		for key, ps := range personYearMap {
			if strings.HasPrefix(key, strconv.Itoa(year)+"_") {
				item.ByPerson = append(item.ByPerson, *ps)
			}
		}
		sort.Slice(item.ByPerson, func(i, j int) bool {
			return item.ByPerson[i].Total > item.ByPerson[j].Total
		})
		result = append(result, *item)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Year > result[j].Year
	})

	respondSuccess(c, result)
}

func ListBudgets(c *gin.Context) {
	var budgets []models.Budget
	query := models.DB.Preload("Recipient")

	year := getQueryInt(c, "year", 0)
	if year > 0 {
		query = query.Where("year = ?", year)
	}

	recipientID := c.Query("recipient_id")
	if recipientID != "" {
		query = query.Where("recipient_id = ?", recipientID)
	}

	if err := query.Find(&budgets).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, budgets)
}

func CreateBudget(c *gin.Context) {
	var budget models.Budget
	if err := c.ShouldBindJSON(&budget); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if budget.Year == 0 {
		budget.Year = time.Now().Year()
	}

	if err := models.DB.Create(&budget).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	models.DB.Preload("Recipient").First(&budget, budget.ID)
	respondSuccess(c, budget)
}

func UpdateBudget(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var budget models.Budget
	if err := models.DB.First(&budget, id).Error; err != nil {
		respondError(c, http.StatusNotFound, "Budget not found")
		return
	}

	if err := c.ShouldBindJSON(&budget); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	budget.ID = id

	if err := models.DB.Save(&budget).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	models.DB.Preload("Recipient").First(&budget, id)
	respondSuccess(c, budget)
}

func DeleteBudget(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	if err := models.DB.Delete(&models.Budget{}, id).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, nil)
}

type BudgetSummary struct {
	Year      int            `json:"year"`
	TotalBudget float64      `json:"total_budget"`
	TotalSpent  float64      `json:"total_spent"`
	Remaining   float64      `json:"remaining"`
	Percentage  float64      `json:"percentage"`
	OverBudget  bool         `json:"over_budget"`
	Warnings    []BudgetAlert `json:"warnings"`
	ByRecipient []RecipientBudget `json:"by_recipient"`
}

type BudgetAlert struct {
	Type        string `json:"type"`
	Message     string `json:"message"`
	RecipientID uint   `json:"recipient_id,omitempty"`
	Name        string `json:"name,omitempty"`
}

type RecipientBudget struct {
	RecipientID   uint    `json:"recipient_id"`
	RecipientName string  `json:"recipient_name"`
	Budget        float64 `json:"budget"`
	Spent         float64 `json:"spent"`
	Remaining     float64 `json:"remaining"`
	Percentage    float64 `json:"percentage"`
	OverBudget    bool    `json:"over_budget"`
}

func GetBudgetSummary(c *gin.Context) {
	year := getQueryInt(c, "year", time.Now().Year())

	var budgets []models.Budget
	models.DB.Preload("Recipient").Where("year = ?", year).Find(&budgets)

	summary := BudgetSummary{
		Year: year,
	}

	recipientMap := make(map[uint]*RecipientBudget)

	for _, b := range budgets {
		summary.TotalBudget += b.Amount
		summary.TotalSpent += b.Spent

		if b.RecipientID != nil {
			rid := *b.RecipientID
			if _, ok := recipientMap[rid]; !ok {
				name := ""
				if b.Recipient != nil {
					name = b.Recipient.Name
				}
				recipientMap[rid] = &RecipientBudget{
					RecipientID:   rid,
					RecipientName: name,
				}
			}
			recipientMap[rid].Budget += b.Amount
			recipientMap[rid].Spent += b.Spent
		}
	}

	summary.Remaining = summary.TotalBudget - summary.TotalSpent
	if summary.TotalBudget > 0 {
		summary.Percentage = (summary.TotalSpent / summary.TotalBudget) * 100
	}
	summary.OverBudget = summary.TotalSpent > summary.TotalBudget

	if summary.OverBudget {
		summary.Warnings = append(summary.Warnings, BudgetAlert{
			Type:    "danger",
			Message: fmt.Sprintf("年度预算已超支！总预算 %.2f 元，已花费 %.2f 元，超支 %.2f 元",
				summary.TotalBudget, summary.TotalSpent, -summary.Remaining),
		})
	} else if summary.Percentage >= 80 {
		summary.Warnings = append(summary.Warnings, BudgetAlert{
			Type:    "warning",
			Message: fmt.Sprintf("年度预算已使用 %.1f%%，剩余 %.2f 元", summary.Percentage, summary.Remaining),
		})
	}

	for _, rb := range recipientMap {
		rb.Remaining = rb.Budget - rb.Spent
		if rb.Budget > 0 {
			rb.Percentage = (rb.Spent / rb.Budget) * 100
		}
		rb.OverBudget = rb.Spent > rb.Budget

		if rb.OverBudget {
			summary.Warnings = append(summary.Warnings, BudgetAlert{
				Type:        "danger",
				Message:     fmt.Sprintf("%s 已超支 %.2f 元", rb.RecipientName, -rb.Remaining),
				RecipientID: rb.RecipientID,
				Name:        rb.RecipientName,
			})
		} else if rb.Percentage >= 80 {
			summary.Warnings = append(summary.Warnings, BudgetAlert{
				Type:        "warning",
				Message:     fmt.Sprintf("%s 预算已使用 %.1f%%", rb.RecipientName, rb.Percentage),
				RecipientID: rb.RecipientID,
				Name:        rb.RecipientName,
			})
		}

		summary.ByRecipient = append(summary.ByRecipient, *rb)
	}

	sort.Slice(summary.ByRecipient, func(i, j int) bool {
		return summary.ByRecipient[i].Percentage > summary.ByRecipient[j].Percentage
	})

	respondSuccess(c, summary)
}
