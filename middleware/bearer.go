package middleware

import (
	"fmt"
	"net/http"
	"strings"
)

func GetBearer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		autorizationStr := r.Header.Get("Authorization")
		if autorizationStr == "" {
			fmt.Println("BEARERTOKEN_NOTFOUND")
			next.ServeHTTP(w, r)
			return
		}
		_, bearerToken, _ := strings.Cut(autorizationStr, "Bearer ")
		fmt.Println("Bearer: ", bearerToken)
		next.ServeHTTP(w, r)
	})
}
