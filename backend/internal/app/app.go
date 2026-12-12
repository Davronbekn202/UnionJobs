package app

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	Worker   = "worker"
	Employer = "employer"
)

// User: Title — ishchida kasbi, ish beruvchida korxona nomi.
type User struct {
	ID       uint   `json:"id" gorm:"primaryKey"`
	TgID     int64  `json:"-" gorm:"uniqueIndex"`
	Login    string `json:"login" gorm:"uniqueIndex:idx_users_login,where:login <> ''"`
	PassHash string `json:"-"`
	Role     string `json:"role"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	Title    string `json:"title"`
	Address  string `json:"address"`
	About    string `json:"about"`
	LoggedIn bool   `json:"logged_in"`
}

type Vacancy struct {
	ID          uint   `json:"id" gorm:"primaryKey"`
	EmployerID  uint   `json:"employer_id" gorm:"index"`
	Employer    User   `json:"employer"`
	Title       string `json:"title"`
	Salary      string `json:"salary"`
	Description string `json:"description"`
	Experience  string `json:"experience" gorm:"not null;default:''"`
}

type Application struct {
	ID        uint `gorm:"primaryKey"`
	VacancyID uint `gorm:"uniqueIndex:idx_application"`
	UserID    uint `gorm:"uniqueIndex:idx_application"`
}

type App struct {
	DB    *gorm.DB
	Token string
}

func (a *App) Migrate() error { return a.DB.AutoMigrate(&User{}, &Vacancy{}, &Application{}) }

func clean(s string) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) > 500 {
		r = r[:500]
	}
	return string(r)
}

func (u *User) valid() bool {
	u.Name, u.Phone, u.Title, u.Address, u.About = clean(u.Name), clean(u.Phone), clean(u.Title), clean(u.Address), clean(u.About)
	return (u.Role == Worker || u.Role == Employer) && u.Name != "" && u.Phone != "" && u.Title != "" && u.Address != ""
}

// tgID Telegram initData imzosini tekshiradi.
func (a *App) tgID(initData string) (int64, error) {
	bad := errors.New("unauthorized")
	q, err := url.ParseQuery(initData)
	if err != nil || a.Token == "" {
		return 0, bad
	}
	var parts []string
	for k := range q {
		if k != "hash" {
			parts = append(parts, k+"="+q.Get(k))
		}
	}
	sort.Strings(parts)
	key := hmac.New(sha256.New, []byte("WebAppData"))
	key.Write([]byte(a.Token))
	sig := hmac.New(sha256.New, key.Sum(nil))
	sig.Write([]byte(strings.Join(parts, "\n")))
	date, _ := strconv.ParseInt(q.Get("auth_date"), 10, 64)
	if !hmac.Equal([]byte(hex.EncodeToString(sig.Sum(nil))), []byte(q.Get("hash"))) || time.Now().Unix()-date > 86400 {
		return 0, bad
	}
	var u struct{ ID int64 }
	if json.Unmarshal([]byte(q.Get("user")), &u) != nil || u.ID == 0 {
		return 0, bad
	}
	return u.ID, nil
}

func (a *App) find(tg int64) (u User, ok bool) {
	return u, a.DB.Where("tg_id = ?", tg).Limit(1).Find(&u).RowsAffected == 1
}

func (a *App) Routes(r *gin.RouterGroup) {
	r.Use(func(c *gin.Context) {
		id, err := a.tgID(strings.TrimPrefix(c.GetHeader("Authorization"), "tma "))
		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "Ilovani Telegram bot ichidan oching"})
			return
		}
		c.Set("tg", id)
	})
	r.GET("/me", func(c *gin.Context) {
		u, ok := a.find(c.GetInt64("tg"))
		if !ok {
			c.JSON(200, nil)
			return
		}
		c.JSON(200, u)
	})
	a.authRoutes(r)
	// Profilni tahrirlash
	r.PUT("/me", func(c *gin.Context) {
		u, ok := a.find(c.GetInt64("tg"))
		var in User
		if !ok || c.ShouldBindJSON(&in) != nil {
			c.JSON(400, gin.H{"error": "Avval tizimga kiring"})
			return
		}
		u.Name, u.Phone, u.Title, u.Address, u.About = in.Name, in.Phone, in.Title, in.Address, in.About
		if !u.valid() {
			c.JSON(400, gin.H{"error": "Majburiy maydonlarni to'ldiring"})
			return
		}
		a.reply(c, a.DB.Save(&u).Error, u)
	})

	in := r.Group("", func(c *gin.Context) {
		u, ok := a.find(c.GetInt64("tg"))
		if !ok || !u.LoggedIn {
			c.AbortWithStatusJSON(403, gin.H{"error": "Avval tizimga kiring"})
			return
		}
		c.Set("user", u)
	})
	me := func(c *gin.Context) User { return c.MustGet("user").(User) }
	employer := func(c *gin.Context) {
		if me(c).Role != Employer {
			c.AbortWithStatusJSON(403, gin.H{"error": "Faqat ish beruvchilar uchun"})
		}
	}
	in.GET("/workers", employer, func(c *gin.Context) {
		list, more, err := a.workers(c.Query("q"), c.Query("region"), page(c), 10)
		a.reply(c, err, gin.H{"items": list, "has_more": more})
	})
	in.GET("/vacancies", func(c *gin.Context) {
		var owner uint
		if c.Query("mine") == "1" {
			owner = me(c).ID
		}
		list, more, err := a.vacancies(owner, c.Query("q"), c.Query("region"), page(c), 10)
		a.reply(c, err, gin.H{"items": list, "has_more": more})
	})
	in.POST("/vacancies/:id/apply", func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))
		if err := a.apply(me(c), uint(id)); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, true)
	})
	in.POST("/vacancies", employer, func(c *gin.Context) {
		var v Vacancy
		_ = c.ShouldBindJSON(&v)
		v = Vacancy{EmployerID: me(c).ID, Title: clean(v.Title), Salary: clean(v.Salary), Experience: clean(v.Experience), Description: clean(v.Description)}
		if v.Title == "" {
			c.JSON(400, gin.H{"error": "Lavozim nomini yozing"})
			return
		}
		a.reply(c, a.DB.Omit("Employer").Create(&v).Error, v)
	})
	in.DELETE("/vacancies/:id", employer, func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))
		a.reply(c, a.DB.Where("id = ? AND employer_id = ?", id, me(c).ID).Delete(&Vacancy{}).Error, true)
	})
}

func (a *App) reply(c *gin.Context, err error, v any) {
	if err != nil {
		c.JSON(500, gin.H{"error": "Server xatosi"})
		return
	}
	c.JSON(200, v)
}
