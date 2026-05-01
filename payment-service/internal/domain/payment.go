package domain

type Payment struct {
	OrderID string
	Amount  int64
	Status  string
}
