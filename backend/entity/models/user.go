package models

type Auth struct {
	ID       uint   `gorm:"primary_key"`
	Username string `gorm:"unique;not null"`
	Password []byte `gorm:"size:60"`
}

type Profile struct {
	ID       uint   `gorm:"primary_key"`
	Username string `gorm:"unique;not null"`
	Avatar   string
}
