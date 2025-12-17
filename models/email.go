package models

import "fmt"

// Email структура с ОБЯЗАТЕЛЬНЫМ полем BodyText
type Email struct {
	UID      int
	From     string
	To       string
	Subject  string
	Size     int64
	BodyText string // ← ЭТО ПОЛЕ ДОЛЖНО БЫТЬ!
}

func NewEmail(uid int, from, to, subject string, size int64) *Email {
	return &Email{
		UID:      uid,
		From:     from,
		To:       to,
		Subject:  subject,
		Size:     size,
		BodyText: "", // Инициализируем пустой строкой
	}
}

func (e *Email) String() string {
	if e.Subject == "" {
		return fmt.Sprintf("Письмо #%d\nОт: %s", e.UID, e.From)
	}
	return fmt.Sprintf("Письмо #%d: %s\nОт: %s", e.UID, e.Subject, e.From)
}
