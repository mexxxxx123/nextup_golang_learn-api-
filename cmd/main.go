package main

import (
	"fmt"
	"go/advanced01/configs"
	"go/advanced01/internal/auth"
	"go/advanced01/pkg/db"
	"net/http"
)

func main() {
	conf := configs.LoadConfig()
	_ = db.NewDb(conf)
	router := http.NewServeMux()
	auth.NewAuthHandler(router, auth.AuthHandlerDeps{
		Config: conf,
	})

	server := http.Server{
		Addr:    ":8082",
		Handler: router,
	}
	fmt.Println("леригоу ищу по порту 8082")
	err := server.ListenAndServe()
	if err != nil {
		fmt.Println(err)
	}
}
