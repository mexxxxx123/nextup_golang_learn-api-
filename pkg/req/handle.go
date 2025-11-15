package req

import (
	"go/advanced01/pkg/res"
	"net/http"
)

func HandleBody[T any](w *http.ResponseWriter, r *http.Request) (*T, error) {
	body, err := Decode[T](r.Body)
	if err != nil {
		res.Json(err.Error(), *w, 402)
		return nil, err
	}
	err = IsValid[T](body)
	if err != nil {
		res.Json(err.Error(), *w, 402)
		return nil, err
	}
	return &body, nil
}
