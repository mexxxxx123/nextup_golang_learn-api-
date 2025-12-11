package main

import (
	"fmt"
	"go/advanced01/configs"
	"go/advanced01/internal/auth"
	"go/advanced01/internal/link"
	"go/advanced01/internal/stat"
	"go/advanced01/internal/user"
	"go/advanced01/middleware"
	"go/advanced01/pkg/db"
	"go/advanced01/pkg/event"
	"net/http"
)

func App() http.Handler {
	conf := configs.LoadConfig()
	db := db.NewDb(conf)
	router := http.NewServeMux()
	eventbus := event.NewEventBus()

	//REPOSITORIES
	linkRepo := link.NewLinkRepository(db)
	userRepo := user.NewUserRepository(db)
	statRepo := stat.NewStatRepository(db)

	// SERVICES
	authService := auth.NewAuthService(userRepo)
	statService := stat.NewStatService(&stat.StatServiceDeps{
		Eventbus:       eventbus,
		StatRepository: statRepo,
	})

	// HANDLER
	auth.NewAuthHandler(router, auth.AuthHandlerDeps{
		Config:      conf,
		AuthService: authService,
	})
	link.NewLinkHandler(router, link.LinkHandlerDeps{
		LinkRepository: linkRepo,
		EventBus:       eventbus,
		Conf:           conf,
	})
	stat.NewStatHandler(router, stat.StatHandlerDeps{
		StatRepository: statRepo,
		Config:         conf,
	})
	go statService.AddClick()

	// MIDDLEWARES
	stack := middleware.Chain(
		middleware.CORS,
		middleware.Logging,
	)
	return stack(router)
}

func main() {
	app := App()
	server := http.Server{
		Addr:    ":8083",
		Handler: app,
	}
	fmt.Println("леригоу ищу по порту 8083")
	err := server.ListenAndServe()
	if err != nil {
		fmt.Println(err)
	}
}
