package domain

import (
	"errors"
	"time"
)

var (
	ErrInsufficientStock = errors.New("insufficient available stock")
	ErrInvalidQuantity   = errors.New("quantity must be positive")
	ErrNegativeStock     = errors.New("stock cannot be negative or less than reserved")
)

type StockItem struct {
	SKUID    string `json:"skuId"`
	OnHand   int    `json:"onHand"`
	Reserved int    `json:"reserved"`
	events   []DomainEvent
}

func (s *StockItem) Available() int {
	return s.OnHand - s.Reserved
}

func (s *StockItem) Reserve(orderID string, qty int, now time.Time) error {
	if qty <= 0 {
		return ErrInvalidQuantity
	}
	if s.Available() < qty {
		return ErrInsufficientStock
	}
	s.Reserved += qty
	s.events = append(s.events, StockReserved{
		EventBase: EventBase{At: now, Agg: "ecom_inventory", ID: s.SKUID},
		SKUID:     s.SKUID,
		OrderID:   orderID,
		Quantity:  qty,
	})
	return nil
}

func (s *StockItem) Release(orderID string, qty int, now time.Time) error {
	if qty <= 0 {
		return ErrInvalidQuantity
	}
	if qty > s.Reserved {
		qty = s.Reserved
	}
	s.Reserved -= qty
	s.events = append(s.events, StockReleased{
		EventBase: EventBase{At: now, Agg: "ecom_inventory", ID: s.SKUID},
		SKUID:     s.SKUID,
		OrderID:   orderID,
		Quantity:  qty,
	})
	return nil
}

// Commit finalizes reserved stock when an order is delivered/fulfilled.
func (s *StockItem) Commit(qty int) error {
	if qty <= 0 {
		return ErrInvalidQuantity
	}
	if qty > s.Reserved || qty > s.OnHand {
		return ErrNegativeStock
	}
	s.Reserved -= qty
	s.OnHand -= qty
	return nil
}

func (s *StockItem) Adjust(delta int, now time.Time) error {
	next := s.OnHand + delta
	if next < 0 || next < s.Reserved {
		return ErrNegativeStock
	}
	s.OnHand = next
	s.events = append(s.events, StockAdjusted{
		EventBase: EventBase{At: now, Agg: "ecom_inventory", ID: s.SKUID},
		SKUID:     s.SKUID,
		Delta:     delta,
		OnHand:    s.OnHand,
	})
	return nil
}

func (s *StockItem) PullEvents() []DomainEvent {
	out := s.events
	s.events = nil
	return out
}
