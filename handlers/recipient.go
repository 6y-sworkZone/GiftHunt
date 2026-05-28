package handlers

import (
	"gifthunt/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func respondSuccess(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    data,
	})
}

func respondError(c *gin.Context, code int, message string) {
	c.JSON(code, Response{
		Code:    code,
		Message: message,
	})
}

func getUintParam(c *gin.Context, name string) (uint, error) {
	idStr := c.Param(name)
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

func getQueryInt(c *gin.Context, name string, defaultValue int) int {
	val := c.Query(name)
	if val == "" {
		return defaultValue
	}
	i, err := strconv.Atoi(val)
	if err != nil {
		return defaultValue
	}
	return i
}

func getQueryFloat(c *gin.Context, name string, defaultValue float64) float64 {
	val := c.Query(name)
	if val == "" {
		return defaultValue
	}
	f, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return defaultValue
	}
	return f
}

func getQueryBool(c *gin.Context, name string, defaultValue bool) bool {
	val := c.Query(name)
	if val == "" {
		return defaultValue
	}
	b, err := strconv.ParseBool(val)
	if err != nil {
		return defaultValue
	}
	return b
}

func ListRecipients(c *gin.Context) {
	var recipients []models.Recipient
	query := models.DB.Preload("Group").Preload("ImportantDates")

	groupID := c.Query("group_id")
	if groupID != "" {
		query = query.Where("group_id = ?", groupID)
	}

	search := c.Query("search")
	if search != "" {
		query = query.Where("name LIKE ? OR relationship LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Find(&recipients).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, recipients)
}

func CreateRecipient(c *gin.Context) {
	var recipient models.Recipient
	if err := c.ShouldBindJSON(&recipient); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := models.DB.Create(&recipient).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	models.DB.Preload("Group").Preload("ImportantDates").First(&recipient, recipient.ID)
	respondSuccess(c, recipient)
}

func GetRecipient(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var recipient models.Recipient
	if err := models.DB.Preload("Group").Preload("ImportantDates").Preload("Gifts").Preload("Budgets").First(&recipient, id).Error; err != nil {
		respondError(c, http.StatusNotFound, "Recipient not found")
		return
	}
	respondSuccess(c, recipient)
}

func UpdateRecipient(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var recipient models.Recipient
	if err := models.DB.First(&recipient, id).Error; err != nil {
		respondError(c, http.StatusNotFound, "Recipient not found")
		return
	}

	if err := c.ShouldBindJSON(&recipient); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	recipient.ID = id

	if err := models.DB.Save(&recipient).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	models.DB.Preload("Group").Preload("ImportantDates").First(&recipient, id)
	respondSuccess(c, recipient)
}

func DeleteRecipient(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	if err := models.DB.Delete(&models.Recipient{}, id).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, nil)
}

func GetRecipientGifts(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var gifts []models.Gift
	if err := models.DB.Where("recipient_id = ?", id).Order("created_at desc").Find(&gifts).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, gifts)
}

func GetRecipientTimeline(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	type TimelineItem struct {
		Date        string      `json:"date"`
		Type        string      `json:"type"`
		Title       string      `json:"title"`
		Description string      `json:"description"`
		Data        interface{} `json:"data,omitempty"`
	}

	var timeline []TimelineItem

	var gifts []models.Gift
	models.DB.Where("recipient_id = ?", id).Order("purchase_date desc").Find(&gifts)
	for _, g := range gifts {
		date := ""
		if g.PurchaseDate != nil {
			date = g.PurchaseDate.Format("2006-01-02")
		}
		timeline = append(timeline, TimelineItem{
			Date:        date,
			Type:        "gift",
			Title:       g.Name,
			Description: g.Occasion,
			Data:        g,
		})
	}

	var dates []models.ImportantDate
	models.DB.Where("recipient_id = ?", id).Find(&dates)
	for _, d := range dates {
		timeline = append(timeline, TimelineItem{
			Date:        d.Date.Format("2006-01-02"),
			Type:        "date",
			Title:       d.Title,
			Description: d.DateType,
			Data:        d,
		})
	}

	respondSuccess(c, timeline)
}

func ListGroups(c *gin.Context) {
	var groups []models.Group
	if err := models.DB.Preload("Recipients").Find(&groups).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, groups)
}

func CreateGroup(c *gin.Context) {
	var group models.Group
	if err := c.ShouldBindJSON(&group); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := models.DB.Create(&group).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, group)
}

func UpdateGroup(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var group models.Group
	if err := models.DB.First(&group, id).Error; err != nil {
		respondError(c, http.StatusNotFound, "Group not found")
		return
	}

	if err := c.ShouldBindJSON(&group); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	group.ID = id

	if err := models.DB.Save(&group).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, group)
}

func DeleteGroup(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	models.DB.Model(&models.Recipient{}).Where("group_id = ?", id).Update("group_id", nil)

	if err := models.DB.Delete(&models.Group{}, id).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, nil)
}
