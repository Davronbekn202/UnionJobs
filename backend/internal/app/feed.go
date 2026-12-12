package app

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
)

func page(c *gin.Context) int {
	n, _ := strconv.Atoi(c.Query("page"))
	return min(max(n, 1), 10000)
}

// Umumiy ro'yxat: owner = 0 bo'lsa hamma e'lonlar.
func (a *App) vacancies(owner uint, q, region string, page, size int) ([]Vacancy, bool, error) {
	db := a.DB.Preload("Employer").Order("vacancies.id desc")
	if owner != 0 {
		db = db.Where("employer_id = ?", owner)
	}
	if q != "" {
		db = db.Where("vacancies.title ILIKE ?", "%"+q+"%")
	}
	if region != "" {
		db = db.Where("employer_id IN (?)", a.DB.Model(&User{}).Select("id").Where("address ILIKE ?", "%"+region+"%"))
	}
	list := []Vacancy{}
	err := db.Offset((page - 1) * size).Limit(size + 1).Find(&list).Error
	more := len(list) > size
	if more {
		list = list[:size]
	}
	for i := range list {
		list[i].Employer.Login = ""
	}
	return list, more, err
}

// Barcha ishchilar, tizimdan chiqqanlari ham.
func (a *App) workers(q, region string, page, size int) ([]User, bool, error) {
	db := a.DB.Where("role = ?", Worker).Order("id desc")
	if q != "" {
		db = db.Where("title ILIKE ? OR name ILIKE ?", "%"+q+"%", "%"+q+"%")
	}
	if region != "" {
		db = db.Where("address ILIKE ?", "%"+region+"%")
	}
	list := []User{}
	err := db.Offset((page - 1) * size).Limit(size + 1).Find(&list).Error
	more := len(list) > size
	if more {
		list = list[:size]
	}
	for i := range list {
		list[i].Login = ""
	}
	return list, more, err
}

// apply arizani saqlaydi va ish beruvchiga Telegram xabar yuboradi.
func (a *App) apply(u User, id uint) error {
	var v Vacancy
	if u.Role != Worker {
		return errors.New("Ariza faqat ishchilar uchun")
	}
	if a.DB.Preload("Employer").Limit(1).Find(&v, id).RowsAffected != 1 {
		return errors.New("Vakansiya topilmadi")
	}
	res := a.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&Application{VacancyID: id, UserID: u.ID})
	if res.Error != nil {
		return errors.New("Ariza yuborilmadi")
	}
	if res.RowsAffected == 0 {
		return errors.New("Siz allaqachon ariza topshirgansiz")
	}
	if v.Employer.TgID > 0 {
		b := a.newBot("")
		go b.send(v.Employer.TgID, fmt.Sprintf("📨 Yangi ariza: %s\n\n👤 %s\n💼 %s\n📍 %s\n📞 %s\n%s", v.Title, u.Name, u.Title, u.Address, u.Phone, u.About), nil)
	}
	return nil
}
