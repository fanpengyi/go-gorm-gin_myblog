package pojo

import (
	"gorm.io/gorm"
	"time"
)

type User struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Username string `gorm:"unique;not null" json:"username"`
	Password string `gorm:"not null" json:"password"`
	Email    string `gorm:"unique;not null" json:"email"`
	Posts    []Post
	Comments []Comment
}

type Post struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	Title     string `gorm:"not null" json:"title"`
	Content   string `gorm:"type:text;not null" json:"content"`
	UserID    uint   `gorm:"not null" json:"user_id"`
	User      User   `gorm:"foreignKey:UserID" json:"user"`
	Comments  []Comment
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Comment struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	Content   string `gorm:"type:text;not null" json:"content"`
	UserID    uint   `gorm:"not null" json:"user_id"`
	User      User   `gorm:"foreignKey:UserID" json:"user"`
	PostID    uint   `gorm:"not null" json:"post_id"`
	Post      Post   `gorm:"foreignKey:PostID" json:"post"`
	CreatedAt time.Time
}

type LogEntry struct {
	ID        uint      `gorm:"primaryKey"`
	Level     string    `gorm:"not null"`
	Message   string    `gorm:"type:text;not null"`
	Timestamp time.Time `gorm:"autoCreateTime"`
}

func Run(db *gorm.DB) {
	/*
		1 如果数据库中不存在 users 表，则创建该表
		2 更新表结构以匹配 User 结构体中的任何更改
		3 在进行这些模式更改时保留现有数据 加字段
	*/
	db.AutoMigrate(&User{})
	db.AutoMigrate(&Post{})
	db.AutoMigrate(&Comment{})
	db.AutoMigrate(&LogEntry{})
}
