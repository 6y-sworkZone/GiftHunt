package models

import (
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

type Recipient struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Name         string         `gorm:"not null" json:"name"`
	Relationship string         `json:"relationship"`
	GroupID      *uint          `json:"group_id"`
	Group        *Group         `json:"group,omitempty"`
	Birthday     *time.Time    `json:"birthday"`
	Anniversary  *time.Time    `json:"anniversary"`
	Likes        string         `json:"likes"`
	Dislikes     string         `json:"dislikes"`
	Size         string         `json:"size"`
	Address      string         `json:"address"`
	Notes        string         `json:"notes"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`

	ImportantDates []ImportantDate `json:"important_dates,omitempty"`
	Gifts            []Gift        `json:"gifts,omitempty"`
	Budgets          []Budget      `json:"budgets,omitempty"`
}

type Group struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"not null;unique" json:"name"`
	Color     string         `json:"color"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`

	Recipients []Recipient `json:"recipients,omitempty"`
}

type ImportantDate struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	RecipientID  uint           `gorm:"not null" json:"recipient_id"`
	Recipient    *Recipient     `json:"recipient,omitempty"`
	DateType     string         `gorm:"not null" json:"date_type"`
	Title        string         `json:"title"`
	Date         time.Time      `gorm:"not null" json:"date"`
	ReminderDays int            `gorm:"default:7" json:"reminder_days"`
	IsYearly     bool           `gorm:"default:true" json:"is_yearly"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

type Inspiration struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	Title         string         `gorm:"not null" json:"title"`
	ImageURL      string         `json:"image_url"`
	ProductURL    string         `json:"product_url"`
	Price         float64        `json:"price"`
	Currency      string         `gorm:"default:'CNY'" json:"currency"`
	ForRecipientID *uint          `json:"for_recipient_id"`
	ForRecipient  *Recipient     `json:"for_recipient,omitempty"`
	Occasion      string         `json:"occasion"`
	Tags          string         `json:"tags"`
	Notes         string         `json:"notes"`
	IsConverted   bool           `gorm:"default:false" json:"is_converted"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

type Gift struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	Name          string         `gorm:"not null" json:"name"`
	RecipientID   uint           `gorm:"not null" json:"recipient_id"`
	Recipient     *Recipient     `json:"recipient,omitempty"`
	Occasion      string         `json:"occasion"`
	OccasionDate  *time.Time    `json:"occasion_date"`
	PurchaseDate  *time.Time    `json:"purchase_date"`
	Cost          float64        `json:"cost"`
	Currency      string         `gorm:"default:'CNY'" json:"currency"`
	Channel       string         `json:"channel"`
	IsDelivered   bool           `gorm:"default:false" json:"is_delivered"`
	DeliveryDate  *time.Time    `json:"delivery_date"`
	Feedback      string         `json:"feedback"`
	FeedbackDate  *time.Time    `json:"feedback_date"`
	InspirationID *uint          `json:"inspiration_id"`
	Notes         string         `json:"notes"`
	ScheduledDate *time.Time    `json:"scheduled_date"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

type Budget struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	RecipientID  *uint          `json:"recipient_id"`
	Recipient    *Recipient     `json:"recipient,omitempty"`
	Year         int            `gorm:"not null" json:"year"`
	Occasion     string         `json:"occasion"`
	Amount       float64        `gorm:"not null" json:"amount"`
	Currency     string         `gorm:"default:'CNY'" json:"currency"`
	Spent        float64        `gorm:"default:0" json:"spent"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

type ReceivedGift struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	FromName       string         `gorm:"not null" json:"from_name"`
	GiftName       string         `gorm:"not null" json:"gift_name"`
	Occasion       string         `json:"occasion"`
	Date           time.Time      `json:"date"`
	EstimatedValue float64        `json:"estimated_value"`
	Notes          string         `json:"notes"`
	ReturnByDate   *time.Time    `json:"return_by_date"`
	IsReturned    bool           `gorm:"default:false" json:"is_returned"`
	ReturnGiftID  *uint          `json:"return_gift_id"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

type ReturnTodo struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	ReceivedGiftID uint           `gorm:"not null" json:"received_gift_id"`
	ReceivedGift   *ReceivedGift  `json:"received_gift,omitempty"`
	DueDate        time.Time      `json:"due_date"`
	IsCompleted    bool           `gorm:"default:false" json:"is_completed"`
	CompletedDate  *time.Time    `json:"completed_date"`
	Notes          string         `json:"notes"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

type SharedInspiration struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	InspirationID  uint           `gorm:"not null" json:"inspiration_id"`
	Inspiration    *Inspiration  `json:"inspiration,omitempty"`
	SharedWith     string         `json:"shared_with"`
	Message        string         `json:"message"`
	CreatedAt      time.Time      `json:"created_at"`
}

type Collaboration struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	Title         string         `gorm:"not null" json:"title"`
	RecipientID   uint           `gorm:"not null" json:"recipient_id"`
	Organizer     string         `gorm:"not null" json:"organizer"`
	TargetAmount  float64        `gorm:"not null" json:"target_amount"`
	CurrentAmount float64        `gorm:"default:0" json:"current_amount"`
	Status        string         `gorm:"default:'pending'" json:"status"`
	DueDate       *time.Time    `json:"due_date"`
	Notes         string         `json:"notes"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`

	Contributions []Contribution `json:"contributions,omitempty"`
}

type Contribution struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	CollaborationID uint           `gorm:"not null" json:"collaboration_id"`
	Contributor     string         `gorm:"not null" json:"contributor"`
	Amount          float64        `gorm:"not null" json:"amount"`
	Date            time.Time      `json:"date"`
	Notes           string         `json:"notes"`
	CreatedAt       time.Time      `json:"created_at"`
}

type Guide struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Title     string         `gorm:"not null" json:"title"`
	Author    string         `json:"author"`
	Content   string         `gorm:"type:text" json:"content"`
	Tags      string         `json:"tags"`
	IsPublic  bool           `gorm:"default:true" json:"is_public"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type SocialFeed struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Content   string         `gorm:"type:text;not null" json:"content"`
	Author    string         `json:"author"`
	IsAnonymous bool         `gorm:"default:true" json:"is_anonymous"`
	Tags      string         `json:"tags"`
	CreatedAt time.Time      `json:"created_at"`
}

type ThankYouTemplate struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	Name      string `gorm:"not null" json:"name"`
	Content   string `gorm:"type:text;not null" json:"content"`
	Style     string `json:"style"`
	IsDefault bool   `gorm:"default:false" json:"is_default"`
}

func InitDB() error {
	var err error
	DB, err = gorm.Open(sqlite.Open("data/gifthunt.db"), &gorm.Config{})
	if err != nil {
		return err
	}

	err = DB.AutoMigrate(
		&Recipient{},
		&Group{},
		&ImportantDate{},
		&Inspiration{},
		&Gift{},
		&Budget{},
		&ReceivedGift{},
		&ReturnTodo{},
		&SharedInspiration{},
		&Collaboration{},
		&Contribution{},
		&Guide{},
		&SocialFeed{},
		&ThankYouTemplate{},
	)
	if err != nil {
		return err
	}

	return seedData()
}

func seedData() error {
	var count int64
	DB.Model(&ThankYouTemplate{}).Count(&count)
	if count == 0 {
		templates := []ThankYouTemplate{
			{Name: "温馨简约", Content: "亲爱的{name}：\n\n非常感谢你送给我的{gift}！\n每次看到它都会想起你的心意，真的太用心了！\n\n祝你一切顺利！\n\n—— 来自你的朋友", Style: "warm", IsDefault: true},
			{Name: "活泼可爱", Content: "Hi {name}！\n\n哇！收到{gift}真的超级开心！🎉\n你怎么知道我刚好想要这个！太懂我了！\n\n爱你哦！❤️\n", Style: "cute"},
			{Name: "正式典雅", Content: "{name} 您好：\n\n承蒙惠赠{gift}，甚为感激。\n您的心意我已珍藏于心，衷心感谢您的关怀与厚意。\n\n顺颂时祺\n", Style: "formal"},
			{Name: "幽默风趣", Content: "{name} 大佬：\n\n收到{gift}，我决定：\n1. 每天用它\n2. 每次用的时候想你\n3. 想你的时候给你发消息\n\n感谢感谢！你最棒！\n", Style: "funny"},
		}
		for _, t := range templates {
			DB.Create(&t)
		}
	}

	DB.Model(&Group{}).Count(&count)
	if count == 0 {
		groups := []Group{
			{Name: "家人", Color: "#FF6B6B"},
			{Name: "朋友", Color: "#4ECDC4"},
			{Name: "同事", Color: "#45B7D1"},
			{Name: "伴侣", Color: "#FF69B4"},
			{Name: "球友", Color: "#96CEB4"},
		}
		for _, g := range groups {
			DB.Create(&g)
		}
	}

	DB.Model(&Guide{}).Count(&count)
	if count == 0 {
		guides := []Guide{
			{
				Title:  "给程序员送什么",
				Author: "GiftHunt",
				Content: "# 给程序员送什么礼物？\n\n程序员的心思其实不难猜，以下是一些实用又贴心的礼物推荐：\n\n## 1. 机械键盘\n\n程序员每天敲代码，一把好键盘是刚需。\n\n- **推荐品牌**: Cherry、HHKB、Leopold\n- **预算**: 500-1500元\n- **选购要点**: 轴体选择（红轴/茶轴/青轴）、键帽材质\n\n## 2. 人体工学椅\n\n久坐伤身，一把好椅子能保护腰椎颈椎。\n\n- **推荐品牌**: 赫曼米勒、西昊、保友\n- **预算**: 1000-5000元\n\n## 3. 降噪耳机\n\n专注工作必备，隔绝外界干扰。\n\n- **推荐**: Sony WH-1000XM系列、Bose QC系列\n- **预算**: 1500-3000元\n\n## 4. 数码配件\n\n- 超大显示器\n- 立式笔记本支架\n- 快充充电头\n- 定制键帽\n\n## 5. 创意礼物\n\n- 代码主题T恤\n- 极客风格摆件\n- 程序员幽默书籍\n\n记住：对程序员来说，**实用性 > 仪式感**！",
				Tags: "程序员,数码,技术",
			},
			{
				Title:  "母亲节礼物指南",
				Author: "GiftHunt",
				Content: "# 母亲节礼物指南\n\n母亲节送什么？这里有一份暖心礼物清单：\n\n## 1. 护肤品/美妆\n\n妈妈们也爱美！\n\n- 大牌口红\n- 护肤套装\n- 美容仪\n\n## 2. 健康养生\n\n关心妈妈的健康：\n\n- 按摩仪（颈椎/腰部/足部）\n- 保健品礼盒\n- 体检套餐\n\n## 3. 服饰箱包\n\n- 丝巾\n- 品质包包\n- 舒适的鞋子\n\n## 4. 家居生活\n\n- 高品质厨房电器\n- 香薰蜡烛\n- 高品质床品\n\n## 5. 情感礼物\n\n- 亲手做的一顿饭\n- 全家福照片打印装裱\n- 一封手写信\n\n**最重要的是陪伴**，别忘了说一句\"妈妈我爱你\"！",
				Tags: "母亲节,妈妈,长辈",
			},
		}
		for _, g := range guides {
			DB.Create(&g)
		}
	}

	return nil
}
