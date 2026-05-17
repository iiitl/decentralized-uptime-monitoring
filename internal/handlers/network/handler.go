package network

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/datmedevil17/gopher-uptime/internal/utils"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/gin-gonic/gin"
)

const defaultRequestTimeout = 10 * time.Second

type latestBlockhash struct {
	Blockhash string
	Slot      uint64
}

type latestBlockhashFetcher interface {
	FetchLatestBlockhash(ctx context.Context) (*latestBlockhash, error)
}

type solanaBlockhashFetcher struct {
	client *rpc.Client
}

func (f solanaBlockhashFetcher) FetchLatestBlockhash(ctx context.Context) (*latestBlockhash, error) {
	res, err := f.client.GetLatestBlockhash(ctx, rpc.CommitmentFinalized)
	if err != nil {
		return nil, err
	}
	if res == nil || res.Value == nil {
		return nil, fmt.Errorf("empty latest blockhash response")
	}

	return &latestBlockhash{
		Blockhash: res.Value.Blockhash.String(),
		Slot:      res.Context.Slot,
	}, nil
}

type Handler struct {
	cluster string
	fetcher latestBlockhashFetcher
	timeout time.Duration
}

func NewHandler(rpcURL string) *Handler {
	return &Handler{
		cluster: "devnet",
		fetcher: solanaBlockhashFetcher{
			client: rpc.New(rpcURL),
		},
		timeout: defaultRequestTimeout,
	}
}

// GetLatestBlockhash - GET /api/v1/network/latest-blockhash
func (h *Handler) GetLatestBlockhash(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.timeout)
	defer cancel()

	latest, err := h.fetcher.FetchLatestBlockhash(ctx)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadGateway, "Failed to fetch latest blockhash")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"blockhash": latest.Blockhash,
		"slot":      latest.Slot,
		"cluster":   h.cluster,
	})
}
