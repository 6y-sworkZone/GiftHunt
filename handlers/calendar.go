package handlers

import (
	"fmt"
	"gifthunt/models"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type CalendarEvent struct {
	ID          uint       `json:"id"`
	Title       string     `json:"title"`
	Date        time.Time  `json:"date"`
	Type        string     `json:"type"`
	Color       string     `json:"color"`
	RecipientID uint       `json:"recipient_id,omitempty"`
	Name        string     `json:"name,omitempty"`
	GiftID      uint       `json:"gift_id,omitempty"`
	GiftName    string     `json:"gift_name,omitempty"`
	NeedsGift   bool       `json:"needs_gift"`
	Urgent      bool       `json:"urgent"`
	DaysUntil   int        `json:"days_until"`
}

func GetCalendarEvents(c *gin.Context) {
	startStr := c.Query("start")
	endStr := c.Query("end")

	var start, end time.Time
	var err error

	if startStr != "" {
		start, err = time.Parse("2006-01-02", startStr)
		if err != nil {
			start = time.Now().AddDate(0, -1, 0)
		}
	} else {
		start = time.Now().AddDate(0, -1, 0)
	}

	if endStr != "" {
		end, err = time.Parse("2006-01-02", endStr)
		if err != nil {
			end = time.Now().AddDate(0, 2, 0)
		}
	} else {
		end = time.Now().AddDate(0, 2, 0)
	}

	var events []CalendarEvent

	var importantDates []models.ImportantDate
	models.DB.Preload("Recipient").Find(&importantDates)

	now := time.Now()
	for _, d := range importantDates {
		eventDate := d.Date

		if d.IsYearly {
			eventDate = time.Date(now.Year(), d.Date.Month(), d.Date.Day(), 0, 0, 0, 0, time.Local)
			if eventDate.Before(start) {
				eventDate = time.Date(now.Year()+1, d.Date.Month(), d.Date.Day(), 0, 0, 0, 0, time.Local)
			}
		}

		if (eventDate.After(start) || eventDate.Equal(start)) && (eventDate.Before(end) || eventDate.Equal(end)) {
			color := "#3B82F6"
			switch d.DateType {
			case "birthday":
				color = "#3B82F6"
			case "anniversary":
				color = "#EC4899"
			case "holiday":
				color = "#EF4444"
			default:
				color = "#F97316"
			}

			daysUntil := int(time.Until(eventDate).Hours() / 24)
			urgent := daysUntil < 7 && daysUntil >= 0

			var scheduledGifts []models.Gift
			models.DB.Where("recipient_id = ? AND scheduled_date = ?", d.RecipientID, eventDate.Format("2006-01-02")).Find(&scheduledGifts)

			name := ""
			if d.Recipient != nil {
				name = d.Recipient.Name
			}

			events = append(events, CalendarEvent{
				ID:          d.ID,
				Title:       d.Title,
				Date:        eventDate,
				Type:        d.DateType,
				Color:       color,
				RecipientID: d.RecipientID,
				Name:        name,
				NeedsGift:   len(scheduledGifts) == 0,
				Urgent:      urgent && len(scheduledGifts) == 0,
				DaysUntil:   daysUntil,
			})
		}
	}

	var gifts []models.Gift
	models.DB.Preload("Recipient").Where("scheduled_date IS NOT NULL").Find(&gifts)

	for _, g := range gifts {
		if g.ScheduledDate == nil {
			continue
		}

		scheduledDate := *g.ScheduledDate
		if (scheduledDate.After(start) || scheduledDate.Equal(start)) && (scheduledDate.Before(end) || scheduledDate.Equal(end)) {
			name := ""
			if g.Recipient != nil {
				name = g.Recipient.Name
			}

			events = append(events, CalendarEvent{
				ID:          g.ID,
				Title:       fmt.Sprintf("🎁 %s → %s", g.Name, name),
				Date:        scheduledDate,
				Type:        "gift",
				Color:       "#10B981",
				RecipientID: g.RecipientID,
				Name:        name,
				GiftID:      g.ID,
				GiftName:    g.Name,
				NeedsGift:   false,
				DaysUntil:   int(time.Until(scheduledDate).Hours() / 24),
			})
		}
	}

	sort.Slice(events, func(i, j int) bool {
		return events[i].Date.Before(events[j].Date)
	})

	respondSuccess(c, events)
}

type Reminder struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Date        time.Time `json:"date"`
	Type        string    `json:"type"`
	RecipientID uint      `json:"recipient_id"`
	Name        string    `json:"name"`
	DaysLeft    int       `json:"days_left"`
	HasGift     bool      `json:"has_gift"`
	ReminderLevel string  `json:"reminder_level"`
}

func GetUpcomingReminders(c *gin.Context) {
	days := getQueryInt(c, "days", 30)
	now := time.Now()
	end := now.AddDate(0, 0, days)

	reminders := make([]Reminder, 0)

	var importantDates []models.ImportantDate
	models.DB.Preload("Recipient").Find(&importantDates)

	for _, d := range importantDates {
		eventDate := d.Date
		if d.IsYearly {
			eventDate = time.Date(now.Year(), d.Date.Month(), d.Date.Day(), 0, 0, 0, 0, time.Local)
			if eventDate.Before(now) {
				eventDate = time.Date(now.Year()+1, d.Date.Month(), d.Date.Day(), 0, 0, 0, 0, time.Local)
			}
		}

		if eventDate.Before(end) || eventDate.Equal(end) {
			daysLeft := int(time.Until(eventDate).Hours() / 24)

			if daysLeft < 0 || daysLeft > days {
				continue
			}

			level := "normal"
			if daysLeft <= 3 {
				level = "urgent"
			} else if daysLeft <= 7 {
				level = "soon"
			} else if daysLeft <= 14 {
				level = "upcoming"
			}

			var scheduledGifts []models.Gift
			models.DB.Where("recipient_id = ? AND scheduled_date = ?", d.RecipientID, eventDate.Format("2006-01-02")).Find(&scheduledGifts)

			name := ""
			if d.Recipient != nil {
				name = d.Recipient.Name
			}

			reminders = append(reminders, Reminder{
				ID:            d.ID,
				Title:         d.Title,
				Date:          eventDate,
				Type:          d.DateType,
				RecipientID:   d.RecipientID,
				Name:          name,
				DaysLeft:      daysLeft,
				HasGift:       len(scheduledGifts) > 0,
				ReminderLevel: level,
			})
		}
	}

	sort.Slice(reminders, func(i, j int) bool {
		return reminders[i].DaysLeft < reminders[j].DaysLeft
	})

	respondSuccess(c, reminders)
}

func ScheduleGift(c *gin.Context) {
	var req struct {
		GiftID        uint      `json:"gift_id"`
		InspirationID uint     `json:"inspiration_id"`
		RecipientID   uint      `json:"recipient_id"`
		ScheduledDate time.Time `json:"scheduled_date"`
		Occasion      string    `json:"occasion"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if req.GiftID > 0 {
		var gift models.Gift
		if err := models.DB.First(&gift, req.GiftID).Error; err != nil {
			respondError(c, http.StatusNotFound, "Gift not found")
			return
		}
		gift.ScheduledDate = &req.ScheduledDate
		gift.Occasion = req.Occasion
		models.DB.Save(&gift)
		respondSuccess(c, gift)
	} else if req.InspirationID > 0 {
		var inspiration models.Inspiration
		if err := models.DB.First(&inspiration, req.InspirationID).Error; err != nil {
			respondError(c, http.StatusNotFound, "Inspiration not found")
			return
		}

		gift := models.Gift{
			Name:          inspiration.Title,
			RecipientID:   req.RecipientID,
			Occasion:      req.Occasion,
			OccasionDate:  &req.ScheduledDate,
			Cost:          inspiration.Price,
			Currency:      inspiration.Currency,
			InspirationID: &inspiration.ID,
			ScheduledDate: &req.ScheduledDate,
		}

		tx := models.DB.Begin()
		tx.Create(&gift)
		inspiration.IsConverted = true
		tx.Save(&inspiration)
		tx.Commit()

		respondSuccess(c, gift)
	} else {
		respondError(c, http.StatusBadRequest, "Either gift_id or inspiration_id is required")
	}
}

type CalendarStats struct {
	Period          string  `json:"period"`
	GiftCount       int     `json:"gift_count"`
	TotalSpent      float64 `json:"total_spent"`
	RecipientCount  int     `json:"recipient_count"`
	UpcomingCount   int     `json:"upcoming_count"`
	UnpreparedCount int     `json:"unprepared_count"`
}

func GetCalendarStats(c *gin.Context) {
	period := c.DefaultQuery("period", "month")

	now := time.Now()
	var start, end time.Time

	switch period {
	case "month":
		start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
		end = start.AddDate(0, 1, 0)
	case "quarter":
		quarter := (now.Month()-1)/3 + 1
		start = time.Date(now.Year(), time.Month((quarter-1)*3+1), 1, 0, 0, 0, 0, time.Local)
		end = start.AddDate(0, 3, 0)
	case "year":
		start = time.Date(now.Year(), 1, 1, 0, 0, 0, 0, time.Local)
		end = start.AddDate(1, 0, 0)
	default:
		start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
		end = start.AddDate(0, 1, 0)
	}

	stats := CalendarStats{
		Period: period,
	}

	var gifts []models.Gift
	models.DB.Where("purchase_date >= ? AND purchase_date < ?", start, end).Find(&gifts)

	stats.GiftCount = len(gifts)
	recipientMap := make(map[uint]bool)
	for _, g := range gifts {
		stats.TotalSpent += g.Cost
		recipientMap[g.RecipientID] = true
	}
	stats.RecipientCount = len(recipientMap)

	var dates []models.ImportantDate
	models.DB.Find(&dates)

	for _, d := range dates {
		eventDate := d.Date
		if d.IsYearly {
			eventDate = time.Date(now.Year(), d.Date.Month(), d.Date.Day(), 0, 0, 0, 0, time.Local)
		}
		if (eventDate.After(now) || eventDate.Equal(now)) && eventDate.Before(end) {
			stats.UpcomingCount++

			var scheduledGifts []models.Gift
			models.DB.Where("recipient_id = ? AND scheduled_date = ?", d.RecipientID, eventDate.Format("2006-01-02")).Find(&scheduledGifts)
			if len(scheduledGifts) == 0 {
				stats.UnpreparedCount++
			}
		}
	}

	respondSuccess(c, stats)
}

func ListReceivedGifts(c *gin.Context) {
	var gifts []models.ReceivedGift
	query := models.DB

	from := c.Query("from")
	if from != "" {
		query = query.Where("from_name LIKE ?", "%"+from+"%")
	}

	year := getQueryInt(c, "year", 0)
	if year > 0 {
		query = query.Where("strftime('%Y', date) = ?", strconv.Itoa(year))
	}

	isReturned := c.Query("is_returned")
	if isReturned != "" {
		query = query.Where("is_returned = ?", isReturned == "true")
	}

	if err := query.Order("date desc").Find(&gifts).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	type ReceivedGiftWithTodo struct {
		models.ReceivedGift
		ReturnTodoID *uint `json:"return_todo_id"`
	}

	var result []ReceivedGiftWithTodo
	for _, g := range gifts {
		var todo models.ReturnTodo
		models.DB.Where("received_gift_id = ?", g.ID).First(&todo)
		item := ReceivedGiftWithTodo{ReceivedGift: g}
		if todo.ID > 0 {
			item.ReturnTodoID = &todo.ID
		}
		result = append(result, item)
	}

	respondSuccess(c, result)
}

func CreateReceivedGift(c *gin.Context) {
	var gift models.ReceivedGift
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

	if gift.ReturnByDate == nil {
		dueDate := gift.Date.AddDate(0, 3, 0)
		gift.ReturnByDate = &dueDate
	}

	returnTodo := models.ReturnTodo{
		ReceivedGiftID: gift.ID,
		DueDate:        *gift.ReturnByDate,
	}
	tx.Create(&returnTodo)

	tx.Commit()
	respondSuccess(c, gift)
}

func UpdateReceivedGift(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var gift models.ReceivedGift
	if err := models.DB.First(&gift, id).Error; err != nil {
		respondError(c, http.StatusNotFound, "Received gift not found")
		return
	}

	if err := c.ShouldBindJSON(&gift); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}
	gift.ID = id

	if err := models.DB.Save(&gift).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, gift)
}

func DeleteReceivedGift(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	tx := models.DB.Begin()
	tx.Where("received_gift_id = ?", id).Delete(&models.ReturnTodo{})
	if err := tx.Delete(&models.ReceivedGift{}, id).Error; err != nil {
		tx.Rollback()
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	tx.Commit()
	respondSuccess(c, nil)
}

func ListReturnTodos(c *gin.Context) {
	var todos []models.ReturnTodo
	query := models.DB.Preload("ReceivedGift")

	completed := c.Query("completed")
	if completed != "" {
		query = query.Where("is_completed = ?", completed == "true")
	}

	overdue := c.Query("overdue")
	if overdue == "true" {
		query = query.Where("due_date < ? AND is_completed = ?", time.Now(), false)
	}

	if err := query.Order("due_date asc").Find(&todos).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, todos)
}

func CompleteReturnTodo(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var todo models.ReturnTodo
	if err := models.DB.First(&todo, id).Error; err != nil {
		respondError(c, http.StatusNotFound, "Return todo not found")
		return
	}

	var req struct {
		GiftID uint   `json:"gift_id"`
		Notes  string `json:"notes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	now := time.Now()
	todo.IsCompleted = true
	todo.CompletedDate = &now
	todo.Notes = req.Notes

	tx := models.DB.Begin()
	tx.Save(&todo)

	if req.GiftID > 0 {
		tx.Model(&models.ReceivedGift{}).Where("id = ?", todo.ReceivedGiftID).Updates(map[string]interface{}{
			"is_returned":    true,
			"return_gift_id": req.GiftID,
		})
	}

	tx.Commit()
	respondSuccess(c, todo)
}

type BalanceSheet struct {
	Year               int            `json:"year"`
	TotalGiven         float64        `json:"total_given"`
	TotalReceived      float64        `json:"total_received"`
	Balance            float64        `json:"balance"`
	BalanceStatus      string         `json:"balance_status"`
	GivenCount         int            `json:"given_count"`
	ReceivedCount      int            `json:"received_count"`
	ByPerson           []PersonBalance `json:"by_person"`
	Warnings           []string       `json:"warnings"`
}

type PersonBalance struct {
	Name           string  `json:"name"`
	Given          float64 `json:"given"`
	Received       float64 `json:"received"`
	Balance        float64 `json:"balance"`
	GivenCount     int     `json:"given_count"`
	ReceivedCount  int     `json:"received_count"`
	Relationship   string  `json:"relationship"`
}

func GetBalanceSheet(c *gin.Context) {
	year := getQueryInt(c, "year", time.Now().Year())

	sheet := BalanceSheet{
		Year: year,
	}

	var gifts []models.Gift
	models.DB.Preload("Recipient").Where("strftime('%Y', purchase_date) = ?", strconv.Itoa(year)).Find(&gifts)

	personMap := make(map[string]*PersonBalance)

	for _, g := range gifts {
		sheet.TotalGiven += g.Cost
		sheet.GivenCount++

		name := "未知"
		rel := ""
		if g.Recipient != nil {
			name = g.Recipient.Name
			rel = g.Recipient.Relationship
		}

		if _, ok := personMap[name]; !ok {
			personMap[name] = &PersonBalance{
				Name:         name,
				Relationship: rel,
			}
		}
		personMap[name].Given += g.Cost
		personMap[name].GivenCount++
	}

	var received []models.ReceivedGift
	models.DB.Where("strftime('%Y', date) = ?", strconv.Itoa(year)).Find(&received)

	for _, r := range received {
		sheet.TotalReceived += r.EstimatedValue
		sheet.ReceivedCount++

		if _, ok := personMap[r.FromName]; !ok {
			personMap[r.FromName] = &PersonBalance{
				Name: r.FromName,
			}
		}
		personMap[r.FromName].Received += r.EstimatedValue
		personMap[r.FromName].ReceivedCount++
	}

	sheet.Balance = sheet.TotalGiven - sheet.TotalReceived

	ratio := 0.0
	if sheet.TotalReceived > 0 {
		ratio = sheet.TotalGiven / sheet.TotalReceived
	}

	switch {
	case ratio < 0.5:
		sheet.BalanceStatus = "收多送少"
		sheet.Warnings = append(sheet.Warnings,
			fmt.Sprintf("今年收到 %.2f 元，送出 %.2f 元，送出仅为收到的 %.0f%%，可能需要注意人情往来",
				sheet.TotalReceived, sheet.TotalGiven, ratio*100))
	case ratio > 2.0:
		sheet.BalanceStatus = "送多收少"
		sheet.Warnings = append(sheet.Warnings,
			fmt.Sprintf("今年送出 %.2f 元，收到 %.2f 元，送出是收到的 %.1f 倍，注意不要超支讨好",
				sheet.TotalGiven, sheet.TotalReceived, ratio))
	default:
		sheet.BalanceStatus = "基本平衡"
	}

	for _, pb := range personMap {
		pb.Balance = pb.Given - pb.Received
		sheet.ByPerson = append(sheet.ByPerson, *pb)
	}

	sort.Slice(sheet.ByPerson, func(i, j int) bool {
		return sheet.ByPerson[i].Given > sheet.ByPerson[j].Given
	})

	respondSuccess(c, sheet)
}
