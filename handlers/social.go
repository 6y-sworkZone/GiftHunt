package handlers

import (
	"fmt"
	"gifthunt/models"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang/freetype"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

func ListSharedInspirations(c *gin.Context) {
	var shares []models.SharedInspiration
	if err := models.DB.Preload("Inspiration").Preload("Inspiration.ForRecipient").
		Order("created_at desc").Find(&shares).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, shares)
}

func ShareInspiration(c *gin.Context) {
	var share models.SharedInspiration
	if err := c.ShouldBindJSON(&share); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := models.DB.Create(&share).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	models.DB.Preload("Inspiration").First(&share, share.ID)
	respondSuccess(c, share)
}

func ListCollaborations(c *gin.Context) {
	var collabs []models.Collaboration
	if err := models.DB.Preload("Contributions").Order("created_at desc").Find(&collabs).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, collabs)
}

func CreateCollaboration(c *gin.Context) {
	var collab models.Collaboration
	if err := c.ShouldBindJSON(&collab); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	collab.Status = "pending"
	if err := models.DB.Create(&collab).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(c, collab)
}

func AddContribution(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var collab models.Collaboration
	if err := models.DB.First(&collab, id).Error; err != nil {
		respondError(c, http.StatusNotFound, "Collaboration not found")
		return
	}

	var req struct {
		Contributor string  `json:"contributor" binding:"required"`
		Amount      float64 `json:"amount" binding:"required"`
		Notes       string  `json:"notes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	contribution := models.Contribution{
		CollaborationID: id,
		Contributor:     req.Contributor,
		Amount:          req.Amount,
		Date:            time.Now(),
		Notes:           req.Notes,
	}

	tx := models.DB.Begin()
	tx.Create(&contribution)

	collab.CurrentAmount += req.Amount
	if collab.CurrentAmount >= collab.TargetAmount {
		collab.Status = "funded"
	}
	tx.Save(&collab)

	tx.Commit()

	models.DB.Preload("Contributions").First(&collab, id)
	respondSuccess(c, collab)
}

func ListGuides(c *gin.Context) {
	var guides []models.Guide
	query := models.DB

	tag := c.Query("tag")
	if tag != "" {
		query = query.Where("tags LIKE ?", "%"+tag+"%")
	}

	search := c.Query("search")
	if search != "" {
		query = query.Where("title LIKE ? OR content LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Order("created_at desc").Find(&guides).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, guides)
}

func CreateGuide(c *gin.Context) {
	var guide models.Guide
	if err := c.ShouldBindJSON(&guide); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := models.DB.Create(&guide).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, guide)
}

func GetGuide(c *gin.Context) {
	id, err := getUintParam(c, "id")
	if err != nil {
		respondError(c, http.StatusBadRequest, "Invalid ID")
		return
	}

	var guide models.Guide
	if err := models.DB.First(&guide, id).Error; err != nil {
		respondError(c, http.StatusNotFound, "Guide not found")
		return
	}
	respondSuccess(c, guide)
}

func GetSocialFeed(c *gin.Context) {
	var feed []models.SocialFeed
	limit := getQueryInt(c, "limit", 50)

	if err := models.DB.Order("created_at desc").Limit(limit).Find(&feed).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, feed)
}

func PostToFeed(c *gin.Context) {
	var post models.SocialFeed
	if err := c.ShouldBindJSON(&post); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	post.IsAnonymous = true
	if err := models.DB.Create(&post).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, post)
}

func ListThankYouTemplates(c *gin.Context) {
	var templates []models.ThankYouTemplate
	if err := models.DB.Find(&templates).Error; err != nil {
		respondError(c, http.StatusInternalServerError, err.Error())
		return
	}
	respondSuccess(c, templates)
}

type ThankYouCardRequest struct {
	TemplateID uint   `json:"template_id"`
	Recipient  string `json:"recipient"`
	GiftName   string `json:"gift_name"`
	Style      string `json:"style"`
}

type ThankYouCardResponse struct {
	Content     string `json:"content"`
	ImageURL    string `json:"image_url"`
	TemplateID  uint   `json:"template_id"`
	GeneratedAt string `json:"generated_at"`
}

func GenerateThankYouCard(c *gin.Context) {
	var req ThankYouCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err.Error())
		return
	}

	var template models.ThankYouTemplate
	if req.TemplateID > 0 {
		if err := models.DB.First(&template, req.TemplateID).Error; err != nil {
			respondError(c, http.StatusNotFound, "Template not found")
			return
		}
	} else {
		if err := models.DB.Where("is_default = ?", true).First(&template).Error; err != nil {
			models.DB.First(&template)
		}
	}

	if req.Style != "" {
		models.DB.Where("style = ?", req.Style).First(&template)
	}

	content := template.Content
	content = replacePlaceholder(content, "name", req.Recipient)
	content = replacePlaceholder(content, "gift", req.GiftName)

	imageURL := ""
	if req.Recipient != "" && req.GiftName != "" {
		var err error
		imageURL, err = generateCardImage(req.Recipient, req.GiftName, template.Style)
		if err != nil {
			fmt.Printf("Failed to generate card image: %v\n", err)
		}
	}

	respondSuccess(c, ThankYouCardResponse{
		Content:     content,
		ImageURL:    imageURL,
		TemplateID:  template.ID,
		GeneratedAt: time.Now().Format(time.RFC3339),
	})
}

func replacePlaceholder(text, placeholder, value string) string {
	pattern := "{" + placeholder + "}"
	return replaceAll(text, pattern, value)
}

func replaceAll(s, old, new string) string {
	result := ""
	i := 0
	for i < len(s) {
		if i+len(old) <= len(s) && s[i:i+len(old)] == old {
			result += new
			i += len(old)
		} else {
			result += string(s[i])
			i++
		}
	}
	return result
}

func generateCardImage(recipient, giftName, style string) (string, error) {
	width := 800
	height := 600

	bgColors := map[string][3]uint8{
		"warm":   {255, 240, 220},
		"cute":   {255, 220, 240},
		"formal": {240, 240, 245},
		"funny":  {220, 240, 255},
	}

	bgColor := bgColors["warm"]
	if c, ok := bgColors[style]; ok {
		bgColor = c
	}

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.RGBA{R: bgColor[0], G: bgColor[1], B: bgColor[2], A: 255}}, image.Point{}, draw.Src)

	fontPath := os.Getenv("SYSTEMROOT") + "\\Fonts\\msyh.ttc"
	if _, err := os.Stat(fontPath); os.IsNotExist(err) {
		fontPath = "C:\\Windows\\Fonts\\msyh.ttc"
	}

	fontBytes, err := os.ReadFile(fontPath)
	if err != nil {
		return "", err
	}

	f, err := truetype.Parse(fontBytes)
	if err != nil {
		return "", err
	}

	c := freetype.NewContext()
	c.SetDPI(72)
	c.SetFont(f)
	c.SetFontSize(32)
	c.SetClip(img.Bounds())
	c.SetDst(img)
	c.SetSrc(image.Black)

	pt := freetype.Pt(60, 100)
	c.SetFontSize(48)
	c.DrawString("感谢卡", pt)

	c.SetFontSize(24)
	pt = freetype.Pt(60, 180)
	c.DrawString(fmt.Sprintf("亲爱的 %s：", recipient), pt)

	c.SetFontSize(20)
	pt = freetype.Pt(60, 230)
	c.DrawString(fmt.Sprintf("非常感谢你送给我的 %s！", giftName), pt)

	pt = freetype.Pt(60, 280)
	c.DrawString("每次看到它都会想起你的心意，", pt)

	pt = freetype.Pt(60, 330)
	c.DrawString("真的太用心了！", pt)

	c.SetFontSize(18)
	pt = freetype.Pt(60, 420)
	c.DrawString("祝你一切顺利！", pt)

	pt = freetype.Pt(60, 470)
	c.DrawString("—— 来自你的朋友", pt)

	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	filename := fmt.Sprintf("thankyou_%s.png", timestamp)
	filepath := filepath.Join("static", filename)

	if err := os.MkdirAll("static", 0755); err != nil {
		return "", err
	}

	f2, err := os.Create(filepath)
	if err != nil {
		return "", err
	}
	defer f2.Close()

	if err := png.Encode(f2, img); err != nil {
		return "", err
	}

	return "/static/" + filename, nil
}

func drawText(dst *image.RGBA, x, y int, text string, size float64) {
	fontPath := os.Getenv("SYSTEMROOT") + "\\Fonts\\msyh.ttc"
	fontBytes, err := os.ReadFile(fontPath)
	if err != nil {
		return
	}

	f, err := truetype.Parse(fontBytes)
	if err != nil {
		return
	}

	face := truetype.NewFace(f, &truetype.Options{
		Size: size,
	})

	d := &font.Drawer{
		Dst:  dst,
		Src:  image.Black,
		Face: face,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(text)
}
