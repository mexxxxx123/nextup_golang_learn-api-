package stat

import (
	"go/advanced01/configs"
	"go/advanced01/middleware"
	"go/advanced01/pkg/res"
	"net/http"
	"time"
)

const (
	SortByDay   = "day"
	SortByMonth = "month"
)

type StatHandlerDeps struct {
	StatRepository *StatRepository
	Config         *configs.Config
}

type StatHandler struct {
	StatRepository *StatRepository
}

func NewStatHandler(router *http.ServeMux, deps StatHandlerDeps) {
	handler := &StatHandler{
		StatRepository: deps.StatRepository,
	}
	router.Handle("GET /stat", middleware.IsAuthed(handler.GetStat(), deps.Config))
}

func (handler *StatHandler) GetStat() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fromDate, err := time.Parse("2006-01-02", r.URL.Query().Get("from"))
		toDate, err := time.Parse("2006-01-02", r.URL.Query().Get("to"))
		if err != nil {
			http.Error(w, "Wrong from/to date", http.StatusBadRequest)
		}
		by := r.URL.Query().Get("by")

		if by != SortByMonth && by != SortByDay {
			http.Error(w, "Wrong by (only 'month' or 'day')", http.StatusBadRequest)
		}

		stats := handler.StatRepository.GetStats(by, fromDate, toDate)
		res.Json(stats, w, http.StatusOK)
	}
}
