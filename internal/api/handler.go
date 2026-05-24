package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"ariiarty/search_top_wb/internal/toplist"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type TopReader interface {
	TopN(n int) []toplist.TopEntry
}

type StopLister interface {
	Add(word string)
	Remove(word string)
}

var (
	topRequestsTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "searchtop_top_requests_total",
		Help: "Total GET /api/v1/top",
	})
	stoplistOpsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "searchtop_stoplist_ops_total",
		Help: "Stoplist mutation operations",
	}, []string{"op"})
)

type Handler struct {
	mux *http.ServeMux
	top TopReader
	sl  StopLister
}

func NewHandler(top TopReader, sl StopLister) http.Handler {
	h := &Handler{
		mux: http.NewServeMux(),
		top: top,
		sl:  sl,
	}
	h.mux.HandleFunc("GET /api/v1/top", h.getTop)
	h.mux.HandleFunc("POST /api/v1/stoplist", h.addStopWord)
	h.mux.HandleFunc("DELETE /api/v1/stoplist/{word}", h.removeStopWord)
	h.mux.Handle("GET /metrics", promhttp.Handler())
	return h.mux
}

type topResponse struct {
	Queries []toplist.TopEntry `json:"queries"`
}

func (h *Handler) getTop(w http.ResponseWriter, r *http.Request) {
	// обновляем метрику
	topRequestsTotal.Inc()

	n := 10 // дефолтное значение, если не передается n в запросе
	if s := r.URL.Query().Get("n"); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 {
			n = v
		}
	}

	entries := h.top.TopN(n)
	// если пусто, возвращаем пустой resp для правильной сериализации
	if entries == nil {
		entries = []toplist.TopEntry{}
	}

	writeJSON(w, http.StatusOK, topResponse{Queries: entries})
}

type stopWordRequest struct {
	Query string `json:"query"`
}

func (h *Handler) addStopWord(w http.ResponseWriter, r *http.Request) {
	var req stopWordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Query == "" {
		writeError(w, http.StatusBadRequest, "query field required")
		return
	}

	h.sl.Add(req.Query)

	stoplistOpsTotal.WithLabelValues("add").Inc()

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) removeStopWord(w http.ResponseWriter, r *http.Request) {
	word := r.PathValue("word")
	if word == "" {
		writeError(w, http.StatusBadRequest, "word required")
		return
	}
	h.sl.Remove(word)

	stoplistOpsTotal.WithLabelValues("remove").Inc()

	w.WriteHeader(http.StatusNoContent)
}

// хелпер для записи в json
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
