package main

import (
	"fmt"
	"go/advanced01/configs"
	"go/advanced01/internal/auth"
	"net/http"
)

func main() {
	conf := configs.LoadConfig()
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
