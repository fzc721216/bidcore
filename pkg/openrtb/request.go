package openrtb

// BidRequest is the subset of an OpenRTB 2.5 bid request relevant to auction.
type BidRequest struct {
	ID  string `json:"id"`
	Imp []Imp  `json:"imp"`
	App *App   `json:"app,omitempty"`
	Site *Site `json:"site,omitempty"`
	Device *Device `json:"device,omitempty"`
	User *User `json:"user,omitempty"`
	Ext map[string]any `json:"ext,omitempty"`
}

// Imp describes a single impression (ad placement) to auction.
type Imp struct {
	ID          string  `json:"id"`
	BidFloor    float64 `json:"bidfloor,omitempty"`
	BidFloorCur string  `json:"bidfloorcur,omitempty"`
	PMP         *PMP    `json:"pmp,omitempty"`
	Ext         map[string]any `json:"ext,omitempty"`
}

// PMP contains private marketplace (deal) information.
type PMP struct {
	PrivateAuction int    `json:"private_auction,omitempty"` // 0=all can bid, 1=restricted
	Deals          []Deal `json:"deals,omitempty"`
}

// Deal describes a specific deal within a PMP.
type Deal struct {
	ID          string   `json:"id"`
	BidFloor    float64  `json:"bidfloor,omitempty"`
	BidFloorCur string   `json:"bidfloorcur,omitempty"`
	AT          int      `json:"at,omitempty"`   // 1=first-price, 2=second-price, 3=fixed
	WSeat       []string `json:"wseat,omitempty"` // whitelist of buyer seats
	Ext         map[string]any `json:"ext,omitempty"`
}

// App describes a mobile app context.
type App struct {
	ID        string `json:"id,omitempty"`
	Publisher *Publisher `json:"publisher,omitempty"`
}

// Site describes a website context.
type Site struct {
	ID        string `json:"id,omitempty"`
	Publisher *Publisher `json:"publisher,omitempty"`
}

// Publisher describes the publisher.
type Publisher struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// Device describes the user's device.
type Device struct {
	Geo *Geo   `json:"geo,omitempty"`
	UA  string `json:"ua,omitempty"`
}

// Geo describes geographic location.
type Geo struct {
	Country string `json:"country,omitempty"`
}

// User describes the human user of the device.
type User struct {
	ID     string `json:"id,omitempty"`
	BuyerUID string `json:"buyeruid,omitempty"`
}
