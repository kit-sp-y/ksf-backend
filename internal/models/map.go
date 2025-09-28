package models


type Map struct {
	Id    string `gorm:"primaryKey;type:uuid;default:uuid_generate_v4()" json:"id"`
	Title string `json:"title"`
	Image string `json:"image"`
}