package application

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"schemeapp/backend/internal/ecommerce/domain"
)

type memUoW struct{}

func (memUoW) WithinTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type memOutbox struct{ events []domain.DomainEvent }

func (m *memOutbox) Append(_ context.Context, events ...domain.DomainEvent) error {
	m.events = append(m.events, events...)
	return nil
}

type memInv struct{ stock map[string]*domain.StockItem }

func (m *memInv) ListStock(context.Context) ([]InventoryView, error) { return nil, nil }
func (m *memInv) GetForUpdate(_ context.Context, skuID string) (*domain.StockItem, error) {
	s, ok := m.stock[skuID]
	if !ok {
		return nil, ErrNotFound
	}
	return s, nil
}
func (m *memInv) Save(_ context.Context, item *domain.StockItem) error {
	m.stock[item.SKUID] = item
	return nil
}

type memCart struct{ items []CartLine }

func (m *memCart) GetCart(context.Context, string) (Cart, error) {
	return Cart{ID: "c1", UserID: "u1", Items: m.items, Currency: "INR"}, nil
}
func (m *memCart) UpsertItem(context.Context, string, string, int) error { return nil }
func (m *memCart) RemoveItem(context.Context, string, string) error      { return nil }
func (m *memCart) ClearCart(context.Context, string) error               { m.items = nil; return nil }
func (m *memCart) GetGuestCart(context.Context, string) (Cart, error)    { return Cart{}, nil }
func (m *memCart) UpsertGuestItem(context.Context, string, string, int) error {
	return nil
}
func (m *memCart) RemoveGuestItem(context.Context, string, string) error { return nil }
func (m *memCart) MergeGuestCart(context.Context, string, string) error  { return nil }

type memOrders struct{ orders map[string]*domain.Order }

func (m *memOrders) Create(_ context.Context, o *domain.Order) error { m.orders[o.ID] = o; return nil }
func (m *memOrders) GetByID(_ context.Context, id string) (*domain.Order, error) {
	o, ok := m.orders[id]
	if !ok {
		return nil, ErrNotFound
	}
	return o, nil
}
func (m *memOrders) GetByIdempotencyKey(_ context.Context, key string) (*domain.Order, error) {
	for _, o := range m.orders {
		if o.IdempotencyKey == key {
			return o, nil
		}
	}
	return nil, ErrNotFound
}
func (m *memOrders) Update(_ context.Context, o *domain.Order) error { m.orders[o.ID] = o; return nil }
func (m *memOrders) ListByUser(context.Context, string) ([]domain.Order, error) {
	return nil, nil
}
func (m *memOrders) ListAll(context.Context, string) ([]domain.Order, error) { return nil, nil }

type memCredit struct {
	credit   EligibleCredit
	reserved []CreditAllocation
	voided   bool
}

func (m *memCredit) GetEligibleCredit(context.Context, string) (EligibleCredit, string, error) {
	return m.credit, "party-1", nil
}
func (m *memCredit) ReserveCredit(_ context.Context, _, _ string, allocs []CreditAllocation) error {
	m.reserved = allocs
	return nil
}
func (m *memCredit) MarkApplied(context.Context, string) error { return nil }
func (m *memCredit) VoidByOrder(context.Context, string) error { m.voided = true; return nil }

type memUPI struct{ settings UPISettings }

func (m memUPI) GetUPISettings(context.Context) (UPISettings, error) { return m.settings, nil }
func (m memUPI) SaveUPISettings(context.Context, UPISettings, string) error {
	return nil
}

type memLedger struct{ called bool; amount int64 }

func (m *memLedger) RecordOrderReceipt(_ context.Context, _, _, _, _ string, amountMinor int64, _, _, _ string) error {
	m.called = true
	m.amount = amountMinor
	return nil
}

func TestPlaceOrderWithSchemeCreditAndUPIQR(t *testing.T) {
	outbox := &memOutbox{}
	inv := &memInv{stock: map[string]*domain.StockItem{
		"sku-1": {SKUID: "sku-1", OnHand: 10, Reserved: 0},
	}}
	cart := &memCart{items: []CartLine{{
		SKUID:          "sku-1",
		SKUCode:        "SLV-10",
		ProductName:    "Silver Coin",
		SKUTitle:       "10g",
		UnitPriceMinor: 100000,
		GSTRateBps:     1800,
		GSTInclusive:   true,
		Quantity:       1,
		Currency:       "INR",
	}}}
	orders := &memOrders{orders: map[string]*domain.Order{}}
	credit := &memCredit{credit: EligibleCredit{
		MemberID:       "mem-1",
		AvailableMinor: 25000,
		Enrollments:    []CreditEnrollment{{EnrollmentID: "enr-1", AvailableMinor: 25000}},
	}}

	svc := &Service{
		UoW:          memUoW{},
		Outbox:       outbox,
		Inventory:    inv,
		Cart:         cart,
		Orders:       orders,
		SchemeCredit: credit,
		UPI:          memUPI{settings: UPISettings{UPIVPA: "bigdeal@icici", UPIPayeeName: "Big Deal"}},
		Gateway:      UPIQRGateway{},
		Now:          func() time.Time { return time.Date(2026, 12, 18, 8, 0, 0, 0, time.UTC) },
	}

	ord, err := svc.PlaceOrder(context.Background(), Actor{UserID: "u1"}, CheckoutInput{
		IdempotencyKey:  "key-1",
		PaymentMethod:   "upi_qr",
		UseSchemeCredit: true,
		ShippingName:    "Asha",
		ShippingPhone:   "9876543210",
		ShippingAddress: "Holehonnur",
	})
	if err != nil {
		t.Fatalf("PlaceOrder: %v", err)
	}
	if ord.SchemeCreditMinor != 25000 || ord.PayableMinor != 75000 {
		t.Fatalf("unexpected credit/payable: %d / %d", ord.SchemeCreditMinor, ord.PayableMinor)
	}
	if !strings.Contains(ord.UPIURI, "am=750.00") {
		t.Fatalf("expected UPI URI with 750.00, got %q", ord.UPIURI)
	}
	if inv.stock["sku-1"].Reserved != 1 {
		t.Fatalf("expected 1 reserved, got %d", inv.stock["sku-1"].Reserved)
	}

	// Test OrderPaid event handler -> ledger sync
	paidOrd, err := svc.ConfirmOrderPayment(context.Background(), ord.ID, "UTR777")
	if err != nil {
		t.Fatalf("ConfirmOrderPayment: %v", err)
	}
	ledger := &memLedger{}
	handler := OrderPaidLedgerHandler{Ledger: ledger}
	payload, _ := json.Marshal(domain.OrderPaid{
		OrderID:          paidOrd.ID,
		OrderNumber:      paidOrd.OrderNumber,
		PayableMinor:     paidOrd.PayableMinor,
		Currency:         paidOrd.Currency,
		PaymentMethod:    string(paidOrd.PaymentMethod),
		PaymentReference: paidOrd.PaymentReference,
	})
	if err := handler.Handle(context.Background(), payload); err != nil {
		t.Fatalf("OrderPaidLedgerHandler: %v", err)
	}
	if !ledger.called || ledger.amount != 75000 {
		t.Fatalf("expected ledger sync for 75000, got called=%v amount=%d", ledger.called, ledger.amount)
	}

	// Test OrderCancelledReleaseHandler -> releases stock and voids credit
	cancelPayload, _ := json.Marshal(domain.OrderCancelled{OrderID: ord.ID, OrderNumber: ord.OrderNumber})
	cancelHandler := OrderCancelledReleaseHandler{
		UoW: memUoW{}, Orders: orders, Inventory: inv, SchemeCredit: credit, Outbox: outbox,
	}
	if err := cancelHandler.Handle(context.Background(), cancelPayload); err != nil {
		t.Fatalf("OrderCancelledReleaseHandler: %v", err)
	}
	if inv.stock["sku-1"].Reserved != 0 || !credit.voided {
		t.Fatalf("expected stock released and credit voided, got reserved=%d voided=%v", inv.stock["sku-1"].Reserved, credit.voided)
	}
}
