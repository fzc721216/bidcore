// Command adx demonstrates a complete ADX (Ad Exchange) flow:
//
//  1. HTTP server receives an OpenRTB BidRequest
//  2. Fans out bid solicitations to multiple mock DSPs concurrently
//  3. Collects BidResponses within a timeout
//  4. Converts to bidcore types and runs the auction
//  5. Returns the winner as JSON
//
// Usage:
//
//	go run ./examples/adx
//	curl -X POST http://localhost:8080/auction -d @testdata/sample_request.json
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"

	"github.com/fzc721216/bidcore/pkg/auction"
	"github.com/fzc721216/bidcore/pkg/floor"
	"github.com/fzc721216/bidcore/pkg/openrtb"
	"github.com/fzc721216/bidcore/pkg/strategy"
	"github.com/fzc721216/bidcore/pkg/types"
)

func main() {
	engine := auction.New(
		auction.WithStrategy(strategy.SecondPrice{MinIncrement: 1000}),
		auction.WithFloorProvider(floor.Static{Price: 200_000, Type: types.FloorTypeHard}),
	)

	dsps := []mockDSP{
		{name: "dsp-alpha", minBid: 1.0, maxBid: 5.0, latency: 20 * time.Millisecond},
		{name: "dsp-beta", minBid: 0.5, maxBid: 4.0, latency: 30 * time.Millisecond},
		{name: "dsp-gamma", minBid: 1.5, maxBid: 6.0, latency: 50 * time.Millisecond},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /auction", func(w http.ResponseWriter, r *http.Request) {
		handleAuction(w, r, engine, dsps)
	})

	fmt.Println("ADX listening on :8080")
	fmt.Println("Test: curl -X POST http://localhost:8080/auction -H 'Content-Type: application/json' -d '{\"id\":\"req-1\",\"imp\":[{\"id\":\"imp-1\",\"bidfloor\":0.2,\"bidfloorcur\":\"USD\"}]}'")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func handleAuction(w http.ResponseWriter, r *http.Request, engine *auction.Engine, dsps []mockDSP) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "read body failed", http.StatusBadRequest)
		return
	}

	var breq openrtb.BidRequest
	if err := openrtb.Unmarshal(body, &breq); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}
	if len(breq.Imp) == 0 {
		http.Error(w, "no impressions", http.StatusBadRequest)
		return
	}

	// Fan out to DSPs with 100ms timeout.
	ctx, cancel := context.WithTimeout(r.Context(), 100*time.Millisecond)
	defer cancel()

	responses := fanOut(ctx, &breq, dsps)

	// Convert and run auction for the first impression.
	req := openrtb.ToAuctionRequest(&breq, responses, 0)
	result, err := engine.Run(req)
	if err != nil {
		http.Error(w, "auction error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Build response.
	resp := auctionResponse{
		RequestID: result.RequestID,
		Filled:    result.Filled,
		BidCount:  len(req.Bids),
	}
	if result.Filled {
		wn := openrtb.FromAuctionResult(result, "USD")
		wn.ImpID = breq.Imp[0].ID
		resp.Winner = wn
	}

	w.Header().Set("Content-Type", "application/json")
	openrtb.NewEncoder(w).Encode(resp)
}

type auctionResponse struct {
	RequestID string             `json:"request_id"`
	Filled    bool               `json:"filled"`
	BidCount  int                `json:"bid_count"`
	Winner    *openrtb.WinNotice `json:"winner,omitempty"`
}

// fanOut sends bid requests to all DSPs concurrently and collects responses
// within the context deadline.
func fanOut(ctx context.Context, breq *openrtb.BidRequest, dsps []mockDSP) []openrtb.BidResponse {
	var mu sync.Mutex
	var responses []openrtb.BidResponse
	var wg sync.WaitGroup

	for i := range dsps {
		wg.Add(1)
		go func(d *mockDSP) {
			defer wg.Done()
			resp, err := d.bid(ctx, breq)
			if err != nil {
				return
			}
			mu.Lock()
			responses = append(responses, resp)
			mu.Unlock()
		}(&dsps[i])
	}
	wg.Wait()
	return responses
}

// mockDSP simulates a DSP that returns a random bid after some latency.
type mockDSP struct {
	name    string
	minBid  float64
	maxBid  float64
	latency time.Duration
}

func (d *mockDSP) bid(ctx context.Context, breq *openrtb.BidRequest) (openrtb.BidResponse, error) {
	select {
	case <-ctx.Done():
		return openrtb.BidResponse{}, ctx.Err()
	case <-time.After(d.latency):
	}

	var bids []openrtb.Bid
	for _, imp := range breq.Imp {
		price := d.minBid + rand.Float64()*(d.maxBid-d.minBid)
		bids = append(bids, openrtb.Bid{
			ID:    fmt.Sprintf("%s-%s", d.name, imp.ID),
			ImpID: imp.ID,
			Price: price,
			AdM:   fmt.Sprintf("<ad from %s price=%.2f/>", d.name, price),
			CrID:  d.name + "-creative",
		})
	}
	return openrtb.BidResponse{
		ID:  breq.ID,
		Cur: "USD",
		SeatBid: []openrtb.SeatBid{
			{Seat: d.name, Bid: bids},
		},
	}, nil
}
