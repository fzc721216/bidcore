package pool

import "testing"

func BenchmarkBidSlicePool(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		s := GetBids()
		PutBids(s)
	}
}

func BenchmarkLossSlicePool(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		s := GetLosses()
		PutLosses(s)
	}
}
