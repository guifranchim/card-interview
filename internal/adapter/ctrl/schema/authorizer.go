package schema

type AuthorizerInput struct {
	CardNumber string  `json:"card_number"`
	Amount     float64 `json:"amount"`
	Currency   string  `json:"currency"`
	Merchant   string  `json:"merchant"`
	Timestamp  string  `json:"timestamp"`
}

type AuthorizerResponse struct {
	Status      string `json:"status"`
	AuthorizeID string `json:"authorize_id"`
	Error       string `json:"errors"`
	Warning     string `json:"warning"`
}
