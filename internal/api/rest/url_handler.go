package rest

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	monitordomain "github.com/handrolled/canary/internal/monitor/domain"
	"github.com/handrolled/canary/internal/url/domain"
	"github.com/handrolled/canary/internal/url/usecases/create_url"
	geturl "github.com/handrolled/canary/internal/url/usecases/get_url"
	"github.com/handrolled/canary/pkg/result"
)

type CreateURLUseCase interface {
	Execute(dto create_url.CreateURLDto) result.Result[create_url.CreateURLOutput]
}

type ListURLsUseCase interface {
	Execute() result.Result[[]domain.URLSummary]
}

type GetURLUseCase interface {
	Execute(id string) result.Result[domain.URLSummary]
}

type GetPingResultsUseCase interface {
	Execute(urlID string, limit int) result.Result[[]monitordomain.PingResult]
}

type URLHandlerDeps struct {
	CreateURL      CreateURLUseCase
	ListURLs       ListURLsUseCase
	GetURL         GetURLUseCase
	GetPingResults GetPingResultsUseCase
}

type URLHandler struct {
	deps URLHandlerDeps
}

func NewURLHandler(deps URLHandlerDeps) *URLHandler {
	return &URLHandler{deps: deps}
}

func (h *URLHandler) RegisterRoutes(r chi.Router) {
	r.Post("/urls", h.CreateURL)
	r.Get("/urls", h.ListURLs)
	r.Get("/urls/{id}", h.GetURL)
	r.Get("/urls/{id}/ping-results", h.GetPingResults)
}

// ── create ────────────────────────────────────────────────

type createURLRequest struct {
	Address                 string `json:"address"`
	Interval                int    `json:"interval"`
	ThresholdValue          int    `json:"threshold_value"`
	ResponseTimeThresholdMs int    `json:"response_time_threshold_ms"`
	PingTimeoutMs           int    `json:"ping_timeout_ms"`
}

type createURLResponse struct {
	ID             string `json:"id"`
	Address        string `json:"address"`
	Interval       int    `json:"interval"`
	ThresholdValue int    `json:"threshold_value"`
	Status         string `json:"status"`
}

func (h *URLHandler) CreateURL(w http.ResponseWriter, r *http.Request) {
	var req createURLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	res := h.deps.CreateURL.Execute(create_url.CreateURLDto{
		Address:                 req.Address,
		Interval:                req.Interval,
		ThresholdValue:          req.ThresholdValue,
		ResponseTimeThresholdMs: req.ResponseTimeThresholdMs,
		PingTimeoutMs:           req.PingTimeoutMs,
	})

	if res.Err != nil {
		h.handleCreateError(w, res.Err)
		return
	}

	writeJSON(w, http.StatusCreated, createURLResponse{
		ID:             res.Value.ID,
		Address:        res.Value.Address,
		Interval:       res.Value.Interval,
		ThresholdValue: res.Value.ThresholdValue,
		Status:         res.Value.Status,
	})
}

// ── list ─────────────────────────────────────────────────

func (h *URLHandler) ListURLs(w http.ResponseWriter, r *http.Request) {
	res := h.deps.ListURLs.Execute()
	if res.Err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, toURLSummaryResponses(res.Value))
}

// ── get ──────────────────────────────────────────────────

func (h *URLHandler) GetURL(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	res := h.deps.GetURL.Execute(id)
	if res.Err != nil {
		if errors.Is(res.Err, geturl.ErrNotFound) {
			writeError(w, http.StatusNotFound, "url not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, toURLSummaryResponse(res.Value))
}

// ── ping results ─────────────────────────────────────────

func (h *URLHandler) GetPingResults(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	res := h.deps.GetPingResults.Execute(id, limit)
	if res.Err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, toPingResultResponses(res.Value))
}

// ── response types ────────────────────────────────────────

type urlSummaryResponse struct {
	ID                      string  `json:"id"`
	Address                 string  `json:"address"`
	Status                  string  `json:"status"`
	Interval                int     `json:"interval"`
	ThresholdValue          int     `json:"threshold_value"`
	ResponseTimeThresholdMs int     `json:"response_time_threshold_ms"`
	LastPingedAt            *string `json:"last_pinged_at"`
	LatestResponseTimeMs    *int    `json:"latest_response_time_ms"`
	CreatedAt               string  `json:"created_at"`
}

type pingResultResponse struct {
	Reachable      bool   `json:"reachable"`
	StatusCode     int    `json:"status_code"`
	ResponseTimeMs int    `json:"response_time_ms"`
	TimedOut       bool   `json:"timed_out"`
	CheckedAt      string `json:"checked_at"`
}

func toURLSummaryResponse(s domain.URLSummary) urlSummaryResponse {
	resp := urlSummaryResponse{
		ID:                      s.ID,
		Address:                 s.Address,
		Status:                  string(s.Status),
		Interval:                s.Interval,
		ThresholdValue:          s.ThresholdValue,
		ResponseTimeThresholdMs: s.ResponseTimeThresholdMs,
		LatestResponseTimeMs:    s.LatestResponseTimeMs,
		CreatedAt:               s.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
	if s.LastPingedAt != nil {
		t := s.LastPingedAt.UTC().Format("2006-01-02T15:04:05Z")
		resp.LastPingedAt = &t
	}
	return resp
}

func toURLSummaryResponses(summaries []domain.URLSummary) []urlSummaryResponse {
	out := make([]urlSummaryResponse, len(summaries))
	for i, s := range summaries {
		out[i] = toURLSummaryResponse(s)
	}
	return out
}

func toPingResultResponses(results []monitordomain.PingResult) []pingResultResponse {
	out := make([]pingResultResponse, len(results))
	for i, r := range results {
		out[i] = pingResultResponse{
			Reachable:      r.Reachable,
			StatusCode:     r.StatusCode,
			ResponseTimeMs: r.ResponseTimeMs,
			TimedOut:       r.TimedOut,
			CheckedAt:      r.CheckedAt.UTC().Format("2006-01-02T15:04:05Z"),
		}
	}
	return out
}

// ── error handling ────────────────────────────────────────

func (h *URLHandler) handleCreateError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, create_url.ErrInvalidAddress),
		errors.Is(err, create_url.ErrIntervalTooLow),
		errors.Is(err, create_url.ErrInvalidThresholdValue):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, create_url.ErrDuplicateAddress):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

