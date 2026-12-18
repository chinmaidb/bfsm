package domain

import "time"

// DomainEvent is a business fact emitted by an aggregate inside a transaction.
type DomainEvent interface {
	EventType() string
	AggregateType() string
	AggregateID() string
	OccurredAt() time.Time
}

type EventBase struct {
	At  time.Time `json:"occurredAt"`
	Agg string    `json:"-"`
	ID  string    `json:"-"`
}

func (b EventBase) OccurredAt() time.Time { return b.At }
func (b EventBase) AggregateType() string { return b.Agg }
func (b EventBase) AggregateID() string   { return b.ID }

type OrderPlaced struct {
	EventBase
	OrderID           string `json:"orderId"`
	OrderNumber       string `json:"orderNumber"`
	UserID            string `json:"userId"`
	MemberID          string `json:"memberId,omitempty"`
	TotalMinor        int64  `json:"totalMinor"`
	SchemeCreditMinor int64  `json:"schemeCreditMinor"`
	PayableMinor      int64  `json:"payableMinor"`
	Currency          string `json:"currency"`
	PaymentMethod     string `json:"paymentMethod"`
}

func (OrderPlaced) EventType() string { return "ecommerce.order_placed.v1" }

type OrderPaid struct {
	EventBase
	OrderID           string `json:"orderId"`
	OrderNumber       string `json:"orderNumber"`
	UserID            string `json:"userId"`
	MemberID          string `json:"memberId,omitempty"`
	PartyID           string `json:"partyId,omitempty"`
	PayableMinor      int64  `json:"payableMinor"`
	SchemeCreditMinor int64  `json:"schemeCreditMinor"`
	Currency          string `json:"currency"`
	PaymentMethod     string `json:"paymentMethod"`
	PaymentReference  string `json:"paymentReference"`
}

func (OrderPaid) EventType() string { return "ecommerce.order_paid.v1" }

type OrderCancelled struct {
	EventBase
	OrderID     string `json:"orderId"`
	OrderNumber string `json:"orderNumber"`
	Reason      string `json:"reason,omitempty"`
}

func (OrderCancelled) EventType() string { return "ecommerce.order_cancelled.v1" }

type OrderStatusChanged struct {
	EventBase
	OrderID     string `json:"orderId"`
	OrderNumber string `json:"orderNumber"`
	FromStatus  string `json:"fromStatus"`
	ToStatus    string `json:"toStatus"`
}

func (OrderStatusChanged) EventType() string { return "ecommerce.order_status_changed.v1" }

type StockReserved struct {
	EventBase
	SKUID    string `json:"skuId"`
	OrderID  string `json:"orderId"`
	Quantity int    `json:"quantity"`
}

func (StockReserved) EventType() string { return "ecommerce.stock_reserved.v1" }

type StockReleased struct {
	EventBase
	SKUID    string `json:"skuId"`
	OrderID  string `json:"orderId"`
	Quantity int    `json:"quantity"`
}

func (StockReleased) EventType() string { return "ecommerce.stock_released.v1" }

type StockAdjusted struct {
	EventBase
	SKUID  string `json:"skuId"`
	Delta  int    `json:"delta"`
	OnHand int    `json:"onHand"`
}

func (StockAdjusted) EventType() string { return "ecommerce.stock_adjusted.v1" }
