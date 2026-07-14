// Package openrtb provides OpenRTB 2.5 data types and bidirectional mapping
// between OpenRTB BidRequest/BidResponse and bidcore's auction types.
//
// The types here cover the subset relevant to auction resolution (Imp, Bid,
// Deal, PMP). Full protocol parsing (transport, validation, seat logic) is
// out of scope and belongs in a higher-level adapter.
package openrtb
