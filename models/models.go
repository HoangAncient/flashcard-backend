package models

import "gorm.io/gorm"

type StudySet struct {
	gorm.Model
	ID         uint        `gorm:"primaryKey" json:"id"` // Phải có json:"id" viết thường
	Title      string      `json:"title"`
	Flashcards []Flashcard `json:"flashcards" gorm:"foreignKey:SetID;constraint:OnDelete:CASCADE;"`
}

type Flashcard struct {
	gorm.Model
	SetID uint   `json:"set_id"`
	Word  string `json:"word"`
	IPA   string `json:"ipa"`
	// Lưu cấu trúc phức tạp dưới dạng JSON string
	Data string `json:"data"`
}
