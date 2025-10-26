package main

import (
	"go/socialMedia/internal/comment"
	"go/socialMedia/internal/follow"
	"go/socialMedia/internal/like"
	"go/socialMedia/internal/post"
	"go/socialMedia/internal/user"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		panic(err)
	}
	db, err := gorm.Open(postgres.Open(os.Getenv("DSN")), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	db.AutoMigrate(
		&user.User{},
		&follow.Follow{},
		&post.Post{},
		&like.Like{},
		&comment.Comment{},
	)
}
