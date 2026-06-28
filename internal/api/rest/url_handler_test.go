package rest_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/handrolled/canary/internal/api/rest"
	"github.com/handrolled/canary/internal/url/usecases/create_url"
	"github.com/handrolled/canary/pkg/result"
)

type stubCreateURL struct {
	out result.Result[create_url.CreateURLOutput]
}

func (s *stubCreateURL) Execute(dto create_url.CreateURLDto) result.Result[create_url.CreateURLOutput] {
	return s.out
}

func postURL(handler *rest.URLHandler, body any) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/urls", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.CreateURL(w, req)
	return w
}

func TestCreateURL_Returns201OnSuccess(t *testing.T) {
	stub := &stubCreateURL{out: result.Result[create_url.CreateURLOutput]{
		Value: create_url.CreateURLOutput{
			ID:             "abc-123",
			Address:        "https://example.com",
			Interval:       30,
			ThresholdValue: 3,
			Status:         "PENDING",
		},
	}}

	w := postURL(rest.NewURLHandler(rest.URLHandlerDeps{CreateURL: stub}), map[string]any{
		"address":         "https://example.com",
		"interval":        30,
		"threshold_value": 3,
	})

	if w.Code != http.StatusCreated {
		t.Errorf("got %d, want 201", w.Code)
	}

	var resp map[string]any
	json.NewDecoder(w.Body).Decode(&resp)

	if resp["id"] != "abc-123" {
		t.Errorf("got id %v, want abc-123", resp["id"])
	}
	if resp["status"] != "PENDING" {
		t.Errorf("got status %v, want PENDING", resp["status"])
	}
}

func TestCreateURL_Returns400OnInvalidJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/urls", bytes.NewBufferString("not json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	rest.NewURLHandler(rest.URLHandlerDeps{CreateURL: &stubCreateURL{}}).CreateURL(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("got %d, want 400", w.Code)
	}
}

func TestCreateURL_Returns422OnValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{"invalid address", create_url.ErrInvalidAddress},
		{"interval too low", create_url.ErrIntervalTooLow},
		{"invalid threshold", create_url.ErrInvalidThresholdValue},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stub := &stubCreateURL{out: result.Result[create_url.CreateURLOutput]{Err: tc.err}}
			w := postURL(rest.NewURLHandler(rest.URLHandlerDeps{CreateURL: stub}), map[string]any{"address": "https://example.com"})

			if w.Code != http.StatusUnprocessableEntity {
				t.Errorf("got %d, want 422", w.Code)
			}
		})
	}
}

func TestCreateURL_Returns409OnDuplicate(t *testing.T) {
	stub := &stubCreateURL{out: result.Result[create_url.CreateURLOutput]{Err: create_url.ErrDuplicateAddress}}
	w := postURL(rest.NewURLHandler(rest.URLHandlerDeps{CreateURL: stub}), map[string]any{"address": "https://example.com"})

	if w.Code != http.StatusConflict {
		t.Errorf("got %d, want 409", w.Code)
	}
}

func TestCreateURL_Returns500OnPersistenceFailure(t *testing.T) {
	stub := &stubCreateURL{out: result.Result[create_url.CreateURLOutput]{Err: create_url.ErrPersistenceFailed}}
	w := postURL(rest.NewURLHandler(rest.URLHandlerDeps{CreateURL: stub}), map[string]any{"address": "https://example.com"})

	if w.Code != http.StatusInternalServerError {
		t.Errorf("got %d, want 500", w.Code)
	}
}
