package auction

// settle enforces the settlement invariants: for a hard floor the clearing
// price is at least the floor, and it never exceeds the winner's own bid.
func settle(winnerBid, clearing, floorPrice int64, hard bool) int64 {
	if hard && clearing < floorPrice {
		clearing = floorPrice
	}
	if clearing > winnerBid {
		clearing = winnerBid
	}
	if clearing < 0 {
		clearing = 0
	}
	return clearing
}
