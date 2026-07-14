package openrtb

import (
	"encoding/json"
	"testing"
)

var testBidRequest = BidRequest{
	ID: "req-bench-1",
	Imp: []Imp{
		{
			ID:          "imp-1",
			BidFloor:    1.5,
			BidFloorCur: "USD",
			PMP: &PMP{
				PrivateAuction: 1,
				Deals: []Deal{
					{ID: "deal-1", BidFloor: 2.0, AT: 2, WSeat: []string{"seat-a", "seat-b"}},
					{ID: "deal-2", BidFloor: 3.0, AT: 3, WSeat: []string{"seat-c"}},
				},
			},
		},
		{
			ID:       "imp-2",
			BidFloor: 0.5,
		},
	},
	Device: &Device{Geo: &Geo{Country: "US"}, UA: "Mozilla/5.0"},
	Site:   &Site{ID: "site-1", Publisher: &Publisher{ID: "pub-1", Name: "Example"}},
	User:   &User{ID: "user-abc", BuyerUID: "buyer-xyz"},
}

var benchJSON []byte

func init() {
	var err error
	benchJSON, err = json.Marshal(testBidRequest)
	if err != nil {
		panic(err)
	}
}

func BenchmarkUnmarshal_StdJSON(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(benchJSON)))
	for b.Loop() {
		var req BidRequest
		json.Unmarshal(benchJSON, &req)
	}
}

func BenchmarkUnmarshal_GoJSON(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(benchJSON)))
	for b.Loop() {
		var req BidRequest
		Unmarshal(benchJSON, &req)
	}
}

func BenchmarkMarshal_StdJSON(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		json.Marshal(testBidRequest)
	}
}

func BenchmarkMarshal_GoJSON(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		Marshal(testBidRequest)
	}
}
