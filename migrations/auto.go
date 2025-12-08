package main

import (
	"go/advanced01/internal/link"
	"go/advanced01/internal/stat"
	"go/advanced01/internal/user"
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
	db.AutoMigrate(&link.Link{}, &user.User{}, &stat.Stat{})
}
