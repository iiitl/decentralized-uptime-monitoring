package network

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

type fakeBlockhashFetcher struct {
	latest *latestBlockhash
	err    error
}

func (f fakeBlockhashFetcher) FetchLatestBlockhash(context.Context) (*latestBlockhash, error) {
	return f.latest, f.err
}

func TestGetLatestBlockhash(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := &Handler{
		cluster: "devnet",
		fetcher: fakeBlockhashFetcher{
			latest: &latestBlockhash{
				Blockhash: "5K7mVwYp8pJc4f2q6XGkz9nQ1b3sD8rT6uH2mL4aP9xC",
				Slot:      12345678,
			},
		},
		timeout: defaultRequestTimeout,
	}
	router.GET("/api/v1/network/latest-blockhash", handler.GetLatestBlockhash)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/network/latest-blockhash", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	expected := `{"blockhash":"5K7mVwYp8pJc4f2q6XGkz9nQ1b3sD8rT6uH2mL4aP9xC","cluster":"devnet","slot":12345678}`
	if rec.Body.String() != expected {
		t.Fatalf("unexpected response body: %s", rec.Body.String())
	}
}

func TestGetLatestBlockhashRPCError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := &Handler{
		cluster: "devnet",
		fetcher: fakeBlockhashFetcher{
			err: errors.New("rpc unavailable"),
		},
		timeout: defaultRequestTimeout,
	}
	router.GET("/api/v1/network/latest-blockhash", handler.GetLatestBlockhash)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/network/latest-blockhash", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected status 502, got %d", rec.Code)
	}
}
