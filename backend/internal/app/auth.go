package app

import (
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Tizimdan chiqqan hisobda tg_id = -id bo'ladi, ya'ni hech qaysi Telegramga bog'lanmagan.
func release(db *gorm.DB, tg int64) error {
	return db.Model(&User{}).Where("tg_id = ?", tg).
		Updates(map[string]any{"tg_id": gorm.Expr("-id"), "logged_in": false}).Error
}

func normLogin(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func (a *App) loginTaken(login string) bool {
	var n int64
	a.DB.Model(&User{}).Where("login = ?", normLogin(login)).Count(&n)
	return n > 0
}

func (a *App) signUp(u *User, password string) error {
	u.Login = normLogin(u.Login)
	if !u.valid() || len(u.Login) < 3 || len(password) < 6 || len(password) > 72 {
		return errors.New("Maydonlarni to'ldiring: login kamida 3, parol kamida 6 belgi")
	}
	if a.loginTaken(u.Login) {
		return errors.New("Bu login band")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("Server xatosi")
	}
	u.ID, u.PassHash, u.LoggedIn = 0, string(hash), true
	err = a.DB.Transaction(func(tx *gorm.DB) error {
		if err := release(tx, u.TgID); err != nil {
			return err
		}
		return tx.Create(u).Error
	})
	if err != nil {
		return errors.New("Saqlanmadi, qayta urinib ko'ring")
	}
	return nil
}

// Parolni ketma-ket taxmin qilishdan himoya: 5 xatodan keyin 5 daqiqa kutiladi.
var (
	mu    sync.Mutex
	fails = map[int64]int{}
	until = map[int64]time.Time{}
)

func (a *App) signIn(tg int64, login, password string) (u User, err error) {
	mu.Lock()
	defer mu.Unlock()
	if time.Now().Before(until[tg]) {
		return u, errors.New("Juda ko'p urinish. 5 daqiqadan keyin qayta urining")
	}
	found := a.DB.Where("login = ?", normLogin(login)).Limit(1).Find(&u).RowsAffected == 1
	if !found || bcrypt.CompareHashAndPassword([]byte(u.PassHash), []byte(password)) != nil {
		if fails[tg]++; fails[tg] >= 5 {
			fails[tg], until[tg] = 0, time.Now().Add(5*time.Minute)
		}
		return User{}, errors.New("Login yoki parol noto'g'ri")
	}
	delete(fails, tg)
	err = a.DB.Transaction(func(tx *gorm.DB) error {
		if err := release(tx, tg); err != nil {
			return err
		}
		return tx.Model(&u).Updates(map[string]any{"tg_id": tg, "logged_in": true}).Error
	})
	u.TgID, u.LoggedIn = tg, true
	return u, err
}

func (a *App) authRoutes(r *gin.RouterGroup) {
	type input struct {
		User
		Password string `json:"password"`
	}
	r.POST("/register", func(c *gin.Context) {
		var in input
		_ = c.ShouldBindJSON(&in)
		in.User.TgID = c.GetInt64("tg")
		if err := a.signUp(&in.User, in.Password); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, in.User)
	})
	r.POST("/login", func(c *gin.Context) {
		var in input
		_ = c.ShouldBindJSON(&in)
		u, err := a.signIn(c.GetInt64("tg"), in.Login, in.Password)
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, u)
	})
	r.POST("/logout", func(c *gin.Context) {
		a.reply(c, release(a.DB, c.GetInt64("tg")), true)
	})
}
