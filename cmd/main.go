package main

import (
	"fmt"
	"go/advanced01/configs"
	"go/advanced01/internal/auth"
	"go/advanced01/internal/link"
	"go/advanced01/middleware"
	"go/advanced01/pkg/db"
	"net/http"
)

func main() {
	conf := configs.LoadConfig()
	db := db.NewDb(conf)
	router := http.NewServeMux()
	//REPOSITORIES
	linkRepo := link.NewLinkRepository(db)

	// HANDLER
	auth.NewAuthHandler(router, auth.AuthHandlerDeps{
		Config: conf,
	})
	link.NewLinkHandler(router, link.LinkHandlerDeps{
		LinkRepository: linkRepo,
	})

	// MIDDLEWARES
	stack := middleware.Chain(
		middleware.GetBearer,
		middleware.CORS,
		middleware.Logging,
	)
	server := http.Server{
		Addr:    ":8083",
		Handler: stack(router),
	}
	fmt.Println("леригоу ищу по порту 8083")
	err := server.ListenAndServe()
	if err != nil {
		fmt.Println(err)
	}
}
