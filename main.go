package main

import (
	"fmt"
	"gifthunt/handlers"
	"gifthunt/models"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

func getRandomPort() int {
	rand.Seed(time.Now().UnixNano())
	for {
		port := rand.Intn(50000) + 10000
		if port != 8080 && port != 3000 && port != 5173 && port != 8000 && port != 4200 {
			return port
		}
	}
}

func main() {
	if err := models.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	api := r.Group("/api")
	{
		recipients := api.Group("/recipients")
		{
			recipients.GET("", handlers.ListRecipients)
			recipients.POST("", handlers.CreateRecipient)
			recipients.GET("/:id", handlers.GetRecipient)
			recipients.PUT("/:id", handlers.UpdateRecipient)
			recipients.DELETE("/:id", handlers.DeleteRecipient)
			recipients.GET("/:id/gifts", handlers.GetRecipientGifts)
			recipients.GET("/:id/timeline", handlers.GetRecipientTimeline)
		}

		groups := api.Group("/groups")
		{
			groups.GET("", handlers.ListGroups)
			groups.POST("", handlers.CreateGroup)
			groups.PUT("/:id", handlers.UpdateGroup)
			groups.DELETE("/:id", handlers.DeleteGroup)
		}

		inspirations := api.Group("/inspirations")
		{
			inspirations.GET("", handlers.ListInspirations)
			inspirations.POST("", handlers.CreateInspiration)
			inspirations.GET("/:id", handlers.GetInspiration)
			inspirations.PUT("/:id", handlers.UpdateInspiration)
			inspirations.DELETE("/:id", handlers.DeleteInspiration)
			inspirations.POST("/:id/convert", handlers.ConvertInspirationToGift)
			inspirations.POST("/scrape", handlers.ScrapeProductURL)
		}

		gifts := api.Group("/gifts")
		{
			gifts.GET("", handlers.ListGifts)
			gifts.POST("", handlers.CreateGift)
			gifts.GET("/:id", handlers.GetGift)
			gifts.PUT("/:id", handlers.UpdateGift)
			gifts.DELETE("/:id", handlers.DeleteGift)
			gifts.GET("/history", handlers.GetGiftHistory)
		}

		budgets := api.Group("/budgets")
		{
			budgets.GET("", handlers.ListBudgets)
			budgets.POST("", handlers.CreateBudget)
			budgets.PUT("/:id", handlers.UpdateBudget)
			budgets.DELETE("/:id", handlers.DeleteBudget)
			budgets.GET("/summary", handlers.GetBudgetSummary)
		}

		calendar := api.Group("/calendar")
		{
			calendar.GET("/events", handlers.GetCalendarEvents)
			calendar.GET("/reminders", handlers.GetUpcomingReminders)
			calendar.POST("/schedule", handlers.ScheduleGift)
			calendar.GET("/stats", handlers.GetCalendarStats)
		}

		received := api.Group("/received")
		{
			received.GET("", handlers.ListReceivedGifts)
			received.POST("", handlers.CreateReceivedGift)
			received.PUT("/:id", handlers.UpdateReceivedGift)
			received.DELETE("/:id", handlers.DeleteReceivedGift)
		}

		returns := api.Group("/returns")
		{
			returns.GET("", handlers.ListReturnTodos)
			returns.POST("/:id/complete", handlers.CompleteReturnTodo)
		}

		balance := api.Group("/balance")
		{
			balance.GET("", handlers.GetBalanceSheet)
		}

		search := api.Group("/search")
		{
			search.GET("/recommendations", handlers.GetRecommendations)
			search.GET("/inspirations", handlers.SearchInspirations)
			search.GET("/gifts", handlers.SearchGifts)
		}

		social := api.Group("/social")
		{
			shares := social.Group("/shares")
			{
				shares.GET("", handlers.ListSharedInspirations)
				shares.POST("", handlers.ShareInspiration)
			}

			collabs := social.Group("/collaborations")
			{
				collabs.GET("", handlers.ListCollaborations)
				collabs.POST("", handlers.CreateCollaboration)
				collabs.POST("/:id/contribute", handlers.AddContribution)
			}

			guides := social.Group("/guides")
			{
				guides.GET("", handlers.ListGuides)
				guides.POST("", handlers.CreateGuide)
				guides.GET("/:id", handlers.GetGuide)
			}

			feed := social.Group("/feed")
			{
				feed.GET("", handlers.GetSocialFeed)
				feed.POST("", handlers.PostToFeed)
			}
		}

		thanks := api.Group("/thanks")
		{
			thanks.GET("/templates", handlers.ListThankYouTemplates)
			thanks.POST("/generate", handlers.GenerateThankYouCard)
		}
	}

	port := getRandomPort()
	fmt.Printf("\n========================================\n")
	fmt.Printf("  🎁 GiftHunt 礼物管理工具启动成功！\n")
	fmt.Printf("  👉 访问地址: http://localhost:%d\n", port)
	fmt.Printf("  📁 数据库文件: data/gifthunt.db\n")
	fmt.Printf("========================================\n\n")

	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func init() {
	os.MkdirAll("data", 0755)
	os.MkdirAll("static", 0755)
	os.MkdirAll("templates", 0755)
}
