package entities

import "time"

type Authorizer struct {
	CardNumber string
	Amount     float64
	Currency   string
	Merchant   string
	Timestamp  time.Time
}

const (
	Approved            string = "approved"
	Reject              string = "rejected"
	ApprovedWithWarning string = "approved_with_warning"
)
