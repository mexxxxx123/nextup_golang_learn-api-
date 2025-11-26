package main

import (
	"fmt"
	"go/advanced01/configs"
	"go/advanced01/internal/auth"
	"go/advanced01/internal/link"
	"go/advanced01/internal/user"
	"go/advanced01/middleware"
	"go/advanced01/pkg/db"
	"net/http"
)

//		ticker := time.NewTicker(200 * time.Millisecond)
//		for {
//			select {
//			case <-ticker.C:
//				fmt.Println("tick!")
//			case <-ctx.Done():
//				fmt.Println("Done")
//				return
//			}
//		}
//	}
//
//	func main() {
//		ctx, cancel := context.WithCancel(context.Background())
//		go tickOperation(ctx)
//		time.Sleep(2 * time.Second)
//		cancel()
//		time.Sleep(2 * time.Second)
//
// }
func main() {
	conf := configs.LoadConfig()
	db := db.NewDb(conf)
	router := http.NewServeMux()

	//REPOSITORIES
	linkRepo := link.NewLinkRepository(db)
	userRepo := user.NewUserRepository(db)

	// SERVICES
	authService := auth.NewAuthService(userRepo)

	// HANDLER
	auth.NewAuthHandler(router, auth.AuthHandlerDeps{
		Config:      conf,
		AuthService: authService,
	})
	link.NewLinkHandler(router, link.LinkHandlerDeps{
		LinkRepository: linkRepo,
		Conf:           conf,
	})

	// MIDDLEWARES
	stack := middleware.Chain(
		middleware.CORS,
		middleware.Logging,
	)
	server := http.Server{
		Addr:    ":8082",
		Handler: stack(router),
	}
	fmt.Println("леригоу ищу по порту 8082")
	err := server.ListenAndServe()
	if err != nil {
		fmt.Println(err)
	}
}
