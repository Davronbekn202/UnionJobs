package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

const about = "UnionJobs — ish va xodim topish boti.\n\n👷 Ishchilar profil yaratib, vakansiyalarni ko'radi.\n🏢 Ish beruvchilar vakansiya ochib, ishchilarni topadi."

type form struct {
	kind, role string
	vals       []string
}

type bot struct {
	*App
	url, api string
	forms    map[int64]*form
	pages    map[int64]*pager
	client   *http.Client
}

type obj = map[string]any

type pager struct {
	kind string
	page int
}

func (a *App) newBot(url string) *bot {
	return &bot{App: a, url: url, api: "https://api.telegram.org/bot" + a.Token + "/", forms: map[int64]*form{}, pages: map[int64]*pager{}, client: &http.Client{Timeout: 40 * time.Second}}
}

func (b *bot) call(ctx context.Context, method string, body obj, out any) error {
	raw, _ := json.Marshal(body)
	req, _ := http.NewRequestWithContext(ctx, "POST", b.api+method, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	res, err := b.client.Do(req)
	if err != nil {
		return fmt.Errorf("%s: tarmoq xatosi", method) // token logga chiqmasin
	}
	defer res.Body.Close()
	var r struct {
		Ok          bool
		Description string
		Result      json.RawMessage
	}
	if err = json.NewDecoder(res.Body).Decode(&r); err != nil || !r.Ok {
		return fmt.Errorf("%s: %s", method, r.Description)
	}
	if out != nil {
		return json.Unmarshal(r.Result, out)
	}
	return nil
}

func (b *bot) send(id int64, text string, markup any) {
	m := obj{"chat_id": id, "text": text}
	if markup != nil {
		m["reply_markup"] = markup
	}
	if err := b.call(context.Background(), "sendMessage", m, nil); err != nil {
		log.Println(err)
	}
}

func keys(rows ...[]string) obj { return obj{"keyboard": rows, "resize_keyboard": true} }

func (b *bot) menu(u User, text string) {
	rows := [][]string{{"💼 Barcha vakansiyalar"}, {"👤 Profil", "🚪 Chiqish"}}
	if u.Role == Employer {
		rows = [][]string{{"👥 Barcha nomzodlar"}, {"➕ Vakansiya ochish", "📋 Vakansiyalarim"}, {"💼 Barcha vakansiyalar"}, {"👤 Profil", "🚪 Chiqish"}}
	}
	b.send(u.TgID, text, keys(rows...))
}

func (b *bot) show(u User, p *pager) {
	var more bool
	var count int
	var err error
	if p.kind == "workers" {
		var list []User
		list, more, err = b.workers("", "", p.page, 5)
		count = len(list)
		for _, w := range list {
			b.send(u.TgID, fmt.Sprintf("👤 %s\n💼 %s\n📍 %s\n🧰 %s\n📞 %s", w.Name, w.Title, w.Address, w.About, w.Phone), nil)
		}
	} else {
		var owner uint
		if p.kind == "mine" {
			owner = u.ID
		}
		var list []Vacancy
		list, more, err = b.vacancies(owner, "", "", p.page, 5)
		count = len(list)
		for _, v := range list {
			var kb any
			if u.Role == Worker {
				kb = obj{"inline_keyboard": [][]obj{{{"text": "📨 Ariza topshirish", "callback_data": fmt.Sprintf("apply:%d", v.ID)}}}}
			}
			e := v.Employer
			b.send(u.TgID, fmt.Sprintf("💼 %s\n💰 %s\n📍 %s\n🧰 Tajriba: %s\n🏢 %s\n📞 %s\n\n%s", v.Title, v.Salary, e.Address, v.Experience, e.Title, e.Phone, v.Description), kb)
		}
	}
	switch {
	case err != nil:
		log.Println(err)
		b.send(u.TgID, "Ro'yxatni yuklab bo'lmadi.", nil)
	case more:
		b.pages[u.TgID] = p
		b.send(u.TgID, "Davomini ko'rish uchun: /yana", nil)
	case count == 0:
		b.send(u.TgID, "Hozircha ro'yxat bo'sh.", nil)
	}
}

func (b *bot) welcome(id int64) {
	if strings.HasPrefix(b.url, "https://") {
		b.send(id, about, obj{"inline_keyboard": [][]obj{{{"text": "🌐 Ilovani ochish", "web_app": obj{"url": b.url}}}}})
	} else {
		b.send(id, about, nil)
	}
	if u, ok := b.find(id); ok {
		b.menu(u, "Assalomu alaykum, "+u.Name+"!")
	} else {
		b.send(id, "Hisobingizga kiring yoki ro'yxatdan o'ting:", keys([]string{"🔑 Kirish"}, []string{"👷 Ishchiman", "🏢 Ish beruvchiman"}))
	}
}

func questions(f *form) []string {
	extra := []string{}
	if f.kind == "register" {
		extra = []string{"Login o'ylab toping (kamida 3 belgi):", "Parol o'ylab toping (kamida 6 belgi):"}
	}
	switch {
	case f.kind == "login":
		return []string{"Loginingiz?", "Parolingiz?"}
	case f.kind == "vacancy":
		return []string{"Lavozim nomi?", "Maosh?", "Talablar va ish vaqti?", "Qancha tajriba kerak?"}
	case f.role == Employer:
		return append([]string{"Ism-familiyangiz?", "Telefon raqamingiz?", "Korxona nomi?", "Ish joyi manzili?", "Ish joyi haqida qisqacha:"}, extra...)
	}
	return append([]string{"Ism-familiyangiz?", "Telefon raqamingiz?", "Kasbingiz?", "Qaysi shahar/tumandasiz?", "Tajriba va ko'nikmalaringiz (ish beruvchilarga ko'rinadi):"}, extra...)
}

func (b *bot) ask(id int64, f *form) {
	var kb any = keys([]string{"❌ Bekor qilish"})
	if (f.kind == "register" || f.kind == "edit") && len(f.vals) == 1 {
		kb = obj{"resize_keyboard": true, "keyboard": [][]obj{{{"text": "📱 Raqamni yuborish", "request_contact": true}}, {{"text": "❌ Bekor qilish"}}}}
	}
	b.send(id, questions(f)[len(f.vals)], kb)
}

func (b *bot) answer(id int64, f *form, text string) {
	if text == "" {
		b.ask(id, f)
		return
	}
	if f.kind == "register" && len(f.vals) == 5 && (len(normLogin(text)) < 3 || b.loginTaken(text)) {
		b.send(id, "Bu login band yoki juda qisqa. Boshqasini yozing:", nil)
		return
	}
	if f.kind == "register" && len(f.vals) == 6 && (len(text) < 6 || len(text) > 72) {
		b.send(id, "Parol 6 dan 72 belgigacha bo'lsin:", nil)
		return
	}
	f.vals = append(f.vals, clean(text))
	if len(f.vals) < len(questions(f)) {
		b.ask(id, f)
		return
	}
	delete(b.forms, id)
	v := f.vals
	u, _ := b.find(id)
	var err error
	switch f.kind {
	case "login":
		if u, err = b.signIn(id, v[0], v[1]); err != nil {
			b.send(id, err.Error(), nil)
			b.welcome(id)
			return
		}
	case "vacancy":
		err = b.DB.Omit("Employer").Create(&Vacancy{EmployerID: u.ID, Title: v[0], Salary: v[1], Description: v[2], Experience: v[3]}).Error
	case "edit":
		u.Name, u.Phone, u.Title, u.Address, u.About = v[0], v[1], v[2], v[3], v[4]
		err = b.DB.Save(&u).Error
	case "register":
		u = User{TgID: id, Role: f.role, Name: v[0], Phone: v[1], Title: v[2], Address: v[3], About: v[4], Login: v[5]}
		if err = b.signUp(&u, v[6]); err != nil {
			b.send(id, err.Error(), nil)
			b.welcome(id)
			return
		}
	}
	if err != nil {
		log.Println(err)
		b.send(id, "Saqlanmadi. /start orqali qayta urinib ko'ring.", nil)
		return
	}
	b.menu(u, "✅ Saqlandi")
}

func (b *bot) handle(id int64, text string) {
	switch {
	case text == "/start" || text == "❌ Bekor qilish":
		delete(b.forms, id)
		b.welcome(id)
		return
	case b.forms[id] != nil:
		b.answer(id, b.forms[id], text)
		return
	}
	u, ok := b.find(id)
	if !ok {
		role := map[string]string{"👷 Ishchiman": Worker, "🏢 Ish beruvchiman": Employer}[text]
		switch {
		case text == "🔑 Kirish":
			b.forms[id] = &form{kind: "login"}
		case role != "":
			b.forms[id] = &form{kind: "register", role: role}
		default:
			b.welcome(id)
			return
		}
		b.ask(id, b.forms[id])
		return
	}
	switch {
	case text == "🚪 Chiqish":
		if err := release(b.DB, id); err != nil {
			log.Println(err)
			return
		}
		b.welcome(id)
	case text == "👤 Profil":
		b.menu(u, fmt.Sprintf("👤 %s\n📞 %s\n💼 %s\n📍 %s\n\n%s", u.Name, u.Phone, u.Title, u.Address, u.About))
		b.send(id, "Profilni o'zgartirish: /edit", nil)
	case text == "/edit":
		b.forms[id] = &form{kind: "edit", role: u.Role}
		b.ask(id, b.forms[id])
	case text == "➕ Vakansiya ochish" && u.Role == Employer:
		b.forms[id] = &form{kind: "vacancy"}
		b.ask(id, b.forms[id])
	case text == "👥 Barcha nomzodlar" && u.Role == Employer:
		b.show(u, &pager{"workers", 1})
	case text == "💼 Barcha vakansiyalar":
		b.show(u, &pager{"all", 1})
	case text == "📋 Vakansiyalarim" && u.Role == Employer:
		b.show(u, &pager{"mine", 1})
	case text == "/yana" && b.pages[id] != nil && (b.pages[id].kind != "workers" || u.Role == Employer):
		p := b.pages[id]
		p.page++
		delete(b.pages, id)
		b.show(u, p)
	default:
		b.menu(u, "Menyudan tanlang 👇")
	}
}

// RunBot long polling orqali ishlaydi.
func (a *App) RunBot(ctx context.Context, webURL string) {
	b := a.newBot(webURL)
	// Sozlamalar tartibli yuboriladi. Bot nomi/tavsifi BotFather'da o'rnatiladi,
	// shuning uchun har ishga tushganda ularni qayta yuborib, Telegram cheklovini (429) olmaymiz.
	type setupStep struct {
		method string
		body   obj
	}
	steps := []setupStep{}
	if strings.HasPrefix(webURL, "https://") {
		steps = append(steps, setupStep{"setChatMenuButton", obj{"menu_button": obj{"type": "web_app", "text": "UnionJobs", "web_app": obj{"url": webURL}}}})
	}
	steps = append(steps, setupStep{"setMyCommands", obj{"commands": []obj{{"command": "start", "description": "Boshlash"}}}})
	for _, st := range steps {
		if err := b.call(ctx, st.method, st.body, nil); err != nil {
			log.Println(err)
		}
	}
	offset := 0
	for ctx.Err() == nil {
		var ups []struct {
			ID       int `json:"update_id"`
			Callback *struct {
				ID, Data string
				From     struct{ ID int64 }
			} `json:"callback_query"`
			Message *struct {
				MessageID int `json:"message_id"`
				Text      string
				Chat      struct {
					ID   int64
					Type string
				}
				Contact *struct {
					Phone string `json:"phone_number"`
				}
			}
		}
		if err := b.call(ctx, "getUpdates", obj{"offset": offset, "timeout": 30}, &ups); err != nil {
			log.Println(err)
			time.Sleep(3 * time.Second)
			continue
		}
		for _, up := range ups {
			offset = up.ID + 1
			if q := up.Callback; q != nil {
				text := "Avval tizimga kiring"
				var vid uint
				if u, ok := b.find(q.From.ID); ok {
					if _, err := fmt.Sscanf(q.Data, "apply:%d", &vid); err == nil {
						text = "✅ Ariza yuborildi"
						if err := b.apply(u, vid); err != nil {
							text = err.Error()
						}
					}
				}
				_ = b.call(ctx, "answerCallbackQuery", obj{"callback_query_id": q.ID, "text": text, "show_alert": true}, nil)
			}
			if m := up.Message; m != nil && m.Chat.Type == "private" {
				if m.Contact != nil {
					m.Text = m.Contact.Phone
				}
				f := b.forms[m.Chat.ID]
				secret := f != nil && ((f.kind == "login" && len(f.vals) == 1) || (f.kind == "register" && len(f.vals) == 6))
				b.handle(m.Chat.ID, m.Text)
				if secret {
					_ = b.call(ctx, "deleteMessage", obj{"chat_id": m.Chat.ID, "message_id": m.MessageID}, nil)
				}
			}
		}
	}
}
