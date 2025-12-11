package main

import (
	"bytes"
	"encoding/json"
	"go/advanced01/internal/auth"
	"go/advanced01/internal/user"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func initDb() *gorm.DB {
	err := godotenv.Load(".env")
	if err != nil {
		panic(err)
	}
	db, err := gorm.Open(postgres.Open(os.Getenv("DSN")), &gorm.Config{})
	return db

}

func initData(db *gorm.DB) {
	db.Create(&user.User{
		Name:     "Илья",
		Password: "$2a$10$8jlTg4UrNyhHdWnqC8MeZ.vhihPU4eyQ8onepOmGn2LheiKlchOY.",
		Email:    "drug@gmail.com",
	})
}

func removeData(db *gorm.DB)  {
	db.Unscoped().Where("email = ?" , "drug@gmail.com").Delete(&user.User{})
}

func TestLoginSuccess(t *testing.T) {
	db := initDb()
	initData(db)

	ts := httptest.NewServer(App())
	defer ts.Close()

	data, _ := json.Marshal(&auth.LoginRequest{
		Email:    "drug@gmail.com",
		Password: "123",
	})
	res, err := http.Post(ts.URL+"/auth/login", "application/json", bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 {
		t.Fatalf("Expected %d found %d ", 200, res.StatusCode)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	var resData auth.LoginResponse
	err = json.Unmarshal(body, &resData)
	if err != nil {
		t.Fatal(err)
	}
	if resData.Token == "" {
		t.Fatalf("Token empty")
	}
	removeData(db)
}

func TestLoginError(t *testing.T) {
	db := initDb()
	initData(db)
	
	ts := httptest.NewServer(App())
	defer ts.Close()

	data, _ := json.Marshal(&auth.LoginRequest{
		Email:    "drug@gmail.com",
		Password: "12",
	})
	res, _ := http.Post(ts.URL+"/auth/login", "application/json", bytes.NewReader(data))
	if res.StatusCode != 401 {
		t.Fatalf("Expected %d found %d ", 401, res.StatusCode)
	}
	removeData(db)
}
