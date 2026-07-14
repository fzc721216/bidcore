# bidcore

A high-performance, embeddable auction engine for programmatic advertising in Go.

bidcore is the pluggable clearing core any DSP, SSP, or ad exchange can embed:
it takes a set of bids and deals for one impression and returns a winner with a
settlement price — correctly handling floor enforcement, deal priorities, and
multiple auction strategies.

## Features

- **High performance** — 100-bid auction in ~26µs; pool-backed hot path with 20% fewer allocations
- **Concurrent-safe** — `Engine` is immutable after construction; `Run()` is lock-free
- **Pluggable** — bring your own auction strategy, floor provider, and observer
- **Full deal support** — Open / Private / Preferred / PG with configurable priority chain
- **OpenRTB 2.5 adapter** — bidirectional mapping with 5x faster JSON parsing (go-json)
- **Zero deps in core** — `pkg/auction` has no external dependencies; only `pkg/openrtb` pulls go-json

All prices are `int64` **micros** (1 USD = 1,000,000) to avoid floating-point precision issues.

## Install

```
go get github.com/fuzicheng/bidcore
```

## Quick start

```go
package main

import (
    "fmt"

    "github.com/fuzicheng/bidcore/pkg/auction"
    "github.com/fuzicheng/bidcore/pkg/floor"
    "github.com/fuzicheng/bidcore/pkg/strategy"
    "github.com/fuzicheng/bidcore/pkg/types"
)

func main() {
    engine := auction.New(
        auction.WithStrategy(strategy.SecondPrice{MinIncrement: 1000}),
        auction.WithFloorProvider(floor.Static{Price: 500_000, Type: types.FloorTypeHard}),
    )

    result, err := engine.Run(&types.AuctionRequest{
        ID: "auction-123",
        Bids: []types.Bid{
            {ID: "bid-1", BidderID: "dsp-a", Price: 2_500_000}, // $2.50
            {ID: "bid-2", BidderID: "dsp-b", Price: 3_000_000}, // $3.00
        },
        Floor: types.Floor{Price: 500_000, Type: types.FloorTypeHard},
    })
    if err != nil {
        panic(err)
    }

    fmt.Printf("Winner: %s, Pays: $%.3f\n",
        result.Winner.Bid.BidderID,
        float64(result.SettlementPrice)/1_000_000)
    // Output: Winner: dsp-b, Pays: $2.501
}
```

## Examples

```bash
# Basic auction with a Preferred Deal
go run ./examples/basic

# Full ADX simulation: HTTP server + fan-out to mock DSPs + auction + JSON response
go run ./examples/adx
# Then: curl -X POST http://localhost:8080/auction \
#   -H 'Content-Type: application/json' \
#   -d '{"id":"req-1","imp":[{"id":"imp-1","bidfloor":0.5,"bidfloorcur":"USD"}]}'
```

## Architecture

### Auction pipeline

Each `Run()` executes five sequential stages (no goroutines, fully deterministic):

```
Candidate Bids
  │
  ▼
┌─────────────────────────────────────────────────────┐
│ 1. ADMISSION                                        │
│    Price > 0? Currency match? Deal whitelist OK?    │
├─────────────────────────────────────────────────────┤
│ 2. GROUPING                                         │
│    Partition by DealID → open group + deal groups   │
├─────────────────────────────────────────────────────┤
│ 3. PER-GROUP AUCTION                                │
│    Sort desc → apply floor → run Strategy           │
├─────────────────────────────────────────────────────┤
│ 4. CROSS-GROUP SELECTION                            │
│    PG > Preferred > Private > Open (configurable)   │
├─────────────────────────────────────────────────────┤
│ 5. SETTLEMENT                                       │
│    Enforce: floor ≤ clearing ≤ winner's bid         │
└─────────────────────────────────────────────────────┘
  │
  ▼
AuctionResult (winner + clearing price + loss reasons)
```

### Package structure

```
pkg/
├── types/      Core data types: Bid, Deal, Floor, AuctionRequest, AuctionResult
├── strategy/   Pluggable auction algorithms (first-price, second-price, custom)
├── floor/      Floor price providers (static, dynamic callback)
├── deal/       Deal eligibility matching + priority chain
├── auction/    Engine: five-stage pipeline + functional options
├── hooks/      Observer interface for metrics/logging/tracing
└── openrtb/    OpenRTB 2.5 structs + bidirectional mapping + fast JSON

internal/
└── pool/       sync.Pool for hot-path allocation reuse

examples/
├── basic/      Minimal auction with a Preferred Deal
└── adx/        Full HTTP-based ADX simulation
```

## Deal types

| Type | Mechanism | Settlement | Priority |
|------|-----------|------------|----------|
| Open Auction | All buyers compete | Auction clearing price | 4 (lowest) |
| Private Auction | Invited buyers only, with floor | Auction clearing price | 3 |
| Preferred Deal | Fixed price, buyer has first-look | Deal's FixedPrice | 2 |
| Programmatic Guaranteed | Fixed price + guaranteed volume | Deal's FixedPrice | 1 (highest) |

Priority is configurable via `WithPriorityChain()`. Default: contracts beat competition.

## Floor price

Three enforcement modes:

| Mode | Behavior |
|------|----------|
| **Hard** | Bids below floor are rejected before auction |
| **Soft** | Bids below floor still compete (special settlement logic) |
| **Dynamic** | Computed per-request by a `floor.Provider` (e.g., ML model) |

The effective floor for a group = `max(request floor, provider floor, deal floor)`.

In second-price auctions, the floor enters the clearing formula:

```
clearing = min(max(second_bid + increment, floor), winner_bid)
```

## Settlement formula

For **second-price** (default):
- 2+ bidders: winner pays `max(second_highest + increment, floor)`
- 1 bidder: winner pays `floor`
- Always capped at the winner's own bid

For **first-price**: winner pays their bid (raised to floor if below).

For **Preferred / PG deals**: winner pays the pre-negotiated `FixedPrice`, regardless of floor.

## OpenRTB integration

The `pkg/openrtb` package provides:

- **Struct definitions** for BidRequest, BidResponse, Imp, PMP, Deal, etc. (with JSON tags)
- **`ToAuctionRequest()`** — converts OpenRTB BidRequest + BidResponses → bidcore AuctionRequest
- **`FromAuctionResult()`** — converts bidcore result → WinNotice for DSP notification
- **Fast JSON** via [go-json](https://github.com/goccy/go-json): `Unmarshal`/`Marshal` (~5x faster than encoding/json)

```go
// ADX receives OpenRTB request, fans out to DSPs, collects responses:
req := openrtb.ToAuctionRequest(bidRequest, dspResponses, 0)
result, _ := engine.Run(req)
winner := openrtb.FromAuctionResult(result, "USD")
```

## Extending

| Extension point | Interface | Option |
|----------------|-----------|--------|
| Auction algorithm | `strategy.Strategy` | `WithStrategy`, `WithStrategyForDealType` |
| Floor calculation | `floor.Provider` | `WithFloorProvider` |
| Observability | `hooks.Observer` | `WithObserver` |
| Admission filter | `auction.AdmitFunc` | `WithAdmissionFilter` |
| Deal priority | `[]types.DealType` | `WithPriorityChain` |
| Private vs Open | `bool` | `WithPrivateBeatsOpen` |

## Performance

Benchmarks on Intel Core Ultra 5 225H:

```
BenchmarkEngine_10Bids     3,851 ns/op    13,764 B/op    31 allocs/op
BenchmarkEngine_100Bids   28,371 ns/op   114,980 B/op   127 allocs/op
```

JSON parsing (OpenRTB BidRequest):

```
BenchmarkUnmarshal_StdJSON   4,445 ns/op   1,280 B/op   39 allocs/op
BenchmarkUnmarshal_GoJSON      937 ns/op   1,347 B/op   19 allocs/op  (4.7x faster)
```

## Test

```bash
go test ./...
go test ./pkg/auction -bench=. -benchmem
go test ./pkg/openrtb -bench=. -benchmem
```

## Roadmap

- [ ] HTTP/gRPC standalone server (`cmd/bidcore`)
- [ ] Golden testdata fixtures with JSON-based scenario replay
- [ ] Soft-floor settlement logic
- [ ] Header Bidding hybrid strategy
- [ ] OpenRTB 3.0 support
- [ ] Prometheus metrics observer implementation

## License

MIT — see [LICENSE](LICENSE).
