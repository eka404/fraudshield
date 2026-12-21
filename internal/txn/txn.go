package txn

type Transaction struct {
	ID          int64   `json:"transaction_id"`
	DT          int64   `json:"transaction_dt"`
	Amount      float64 `json:"amount"`
	ProductCD   string  `json:"product_cd"`
	Card1       string  `json:"card1"`
	Card2       string  `json:"card2"`
	Card4       string  `json:"card_network"`
	Card6       string  `json:"card_type"`
	Addr1       string  `json:"addr1"`
	EmailDomain string  `json:"email_domain"`

	IsFraud bool `json:"is_fraud"`
}

func (t Transaction) CardKey() string {
	return t.Card1 + "_" + t.Card2 + "_" + t.Addr1
}