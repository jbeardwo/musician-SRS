package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBadJSONRejected(t *testing.T) {
	cfg := &apiConfig{}

	tests := []struct {
		name      string
		handler   http.HandlerFunc
		wantError string
	}{
		{name: "newDeck", handler: cfg.newDeckHandler, wantError: "Invalid JSON brody"},
		{name: "updateDeck", handler: cfg.updateDeckHandler, wantError: "Invalid JSON body"},
		{name: "newCard", handler: cfg.newCardHandler, wantError: "Invalid JSON body"},
		{name: "updateCard", handler: cfg.updateCardHandler, wantError: "Invalid JSON body"},
		{name: "newUser", handler: cfg.newUserHandler, wantError: "Invalid JSON body"},
		{name: "evaluate", handler: cfg.evaluateHandler, wantError: "Invalid JSON body"},
		{name: "login", handler: cfg.loginHandler, wantError: "Error decoding body"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("not json"))
			rec := httptest.NewRecorder()

			tt.handler(rec, req)

			checkErrorResponse(t, rec, http.StatusBadRequest, tt.wantError)
		})
	}
}

func TestEvaluateRatingRejected(t *testing.T) {
	cfg := &apiConfig{}

	tests := []struct {
		name string
		body string
	}{
		{name: "rating missing", body: `{}`},
		{name: "rating too small", body: `{"rating": -1}`},
		{name: "rating too big", body: `{"rating": 4}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()

			cfg.evaluateHandler(rec, req)

			checkErrorResponse(t, rec, http.StatusBadRequest, "Invalid rating")
		})
	}
}

func TestQueryIDRejected(t *testing.T) {
	cfg := &apiConfig{}

	tests := []struct {
		name      string
		handler   http.HandlerFunc
		param     string
		value     string
		wantError string
	}{
		{name: "next card missing deckid", handler: cfg.nextCardHandler, param: "deck_id", value: "", wantError: "Invalid deck ID"},
		{name: "next card non uuid deckid", handler: cfg.nextCardHandler, param: "deck_id", value: "not-a-uuid", wantError: "Invalid deck ID"},
		{name: "next card 0 uuid deckid", handler: cfg.nextCardHandler, param: "deck_id", value: "00000000-0000-0000-0000-000000000000", wantError: "Invalid deck ID"},
		{name: "get cards missing deckid", handler: cfg.getCardsHandler, param: "deck_id", value: "", wantError: "Invalid deck ID"},
		{name: "get cards non uuid deckid", handler: cfg.getCardsHandler, param: "deck_id", value: "not-a-uuid", wantError: "Invalid deck ID"},
		{name: "get cards 0 uuid deckid", handler: cfg.getCardsHandler, param: "deck_id", value: "00000000-0000-0000-0000-000000000000", wantError: "Invalid deck ID"},
		{name: "get decks missing userid", handler: cfg.getDecksHandler, param: "user_id", value: "", wantError: "Invalid user ID"},
		{name: "get decks non uuid userid", handler: cfg.getDecksHandler, param: "user_id", value: "not-a-uuid", wantError: "Invalid user ID"},
		{name: "get decks 0 uuid userid", handler: cfg.getDecksHandler, param: "user_id", value: "00000000-0000-0000-0000-000000000000", wantError: "Invalid user ID"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/?"+tt.param+"="+tt.value, nil)
			rec := httptest.NewRecorder()

			tt.handler(rec, req)

			checkErrorResponse(t, rec, http.StatusBadRequest, tt.wantError)
		})
	}
}

func TestPathIDRejected(t *testing.T) {
	cfg := &apiConfig{}

	tests := []struct {
		name      string
		handler   http.HandlerFunc
		pathKey   string
		wantError string
	}{
		{name: "getDeck non uuid", handler: cfg.getDeckHandler, pathKey: "deckID", wantError: "Invalid deck ID"},
		{name: "deleteDeck non uuid", handler: cfg.deleteDeckHandler, pathKey: "deckID", wantError: "Invalid deck ID"},
		{name: "getCard non uuid", handler: cfg.getCardHandler, pathKey: "cardID", wantError: "Invalid card ID"},
		{name: "deleteCard non uuid", handler: cfg.deleteCardHandler, pathKey: "cardID", wantError: "Invalid card ID"},
		{name: "deleteUser non uuid", handler: cfg.deleteUserHandler, pathKey: "userID", wantError: "Invalid user ID"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.SetPathValue(tt.pathKey, "not-a-uuid")
			rec := httptest.NewRecorder()

			tt.handler(rec, req)

			checkErrorResponse(t, rec, http.StatusBadRequest, tt.wantError)
		})
	}
}

func checkErrorResponse(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantError string) {
	t.Helper()

	if rec.Code != wantStatus {
		t.Errorf("status = %d, want %d", rec.Code, wantStatus)
	}
	var resp struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response body is not JSON: %q", rec.Body.String())
	}
	if resp.Error != wantError {
		t.Errorf("error = %q, want %q", resp.Error, wantError)
	}
}
