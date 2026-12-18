package domain

import (
	"strings"
	"testing"
	"time"
)

func TestComputeLineTax(t *testing.T) {
	// Inclusive 18% GST on 118.00 (11800 minor) -> 100.00 subtotal + 18.00 tax
	sub, tax, total := ComputeLineTax(11800, 1, 1800, true)
	if sub != 10000 || tax != 1800 || total != 11800 {
		t.Fatalf("inclusive 18%% got (%d, %d, %d)", sub, tax, total)
	}

	// Exclusive 12% GST on 100.00 x 2 -> 200.00 subtotal + 24.00 tax = 224.00
	sub, tax, total = ComputeLineTax(10000, 2, 1200, false)
	if sub != 20000 || tax != 2400 || total != 22400 {
		t.Fatalf("exclusive 12%% got (%d, %d, %d)", sub, tax, total)
	}

	cgst, sgst := SplitCGSTSGST(1801)
	if cgst != 900 || sgst != 901 || cgst+sgst != 1801 {
		t.Fatalf("SplitCGSTSGST(1801) = (%d, %d)", cgst, sgst)
	}
}

func TestStockItemLifecycle(t *testing.T) {
	now := time.Now()
	s := &StockItem{SKUID: "sku-1", OnHand: 5, Reserved: 0}
	if err := s.Reserve("ord-1", 3, now); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	if s.Available() != 2 {
		t.Fatalf("expected available 2, got %d", s.Available())
	}
	if err := s.Reserve("ord-2", 3, now); err != ErrInsufficientStock {
		t.Fatalf("expected ErrInsufficientStock, got %v", err)
	}
	if err := s.Commit(3); err != nil {
		t.Fatalf("commit: %v", err)
	}
	if s.OnHand != 2 || s.Reserved != 0 {
		t.Fatalf("unexpected stock after commit: %+v", s)
	}
	if len(s.PullEvents()) == 0 {
		t.Fatalf("expected domain events from stock mutations")
	}
}

func TestOrderLifecycleAndUPIURI(t *testing.T) {
	now := time.Now()
	items := []OrderItem{{
		SKUID:          "sku-1",
		SKUCode:        "GOLD-10G",
		ProductName:    "Gold Coin",
		SKUTitle:       "10g",
		Quantity:       1,
		UnitPriceMinor: 118000,
		GSTRateBps:     1800,
		GSTInclusive:   true,
	}}
	ord, err := NewOrder("ord-1", "ORD-2026-01001", "user-1", "mem-1", "", items, 18000, PaymentUPIQR, "Asha", "9876543210", "MG Road", "", "idem-1", now)
	if err != nil {
		t.Fatalf("NewOrder: %v", err)
	}
	if ord.TotalMinor != 118000 || ord.PayableMinor != 100000 {
		t.Fatalf("unexpected totals: total=%d payable=%d", ord.TotalMinor, ord.PayableMinor)
	}
	uri := BuildUPIURI("bigdeal@icici", "Big Deal Ventures", ord.OrderNumber, ord.PayableMinor)
	if !strings.HasPrefix(uri, "upi://pay?") || !strings.Contains(uri, "am=1000.00") || !strings.Contains(uri, "pa=bigdeal%40icici") {
		t.Fatalf("unexpected UPI URI: %s", uri)
	}
	if err := ord.MarkPaid("UTR123456", now); err != nil {
		t.Fatalf("MarkPaid: %v", err)
	}
	if ord.Status != OrderStatusPaid || ord.PaymentStatus != PaymentPaid {
		t.Fatalf("expected paid status, got %s/%s", ord.Status, ord.PaymentStatus)
	}
	if err := ord.Transition(OrderStatusPacked, now); err != nil {
		t.Fatalf("Transition packed: %v", err)
	}
	if err := ord.Transition(OrderStatusShipped, now); err != nil {
		t.Fatalf("Transition shipped: %v", err)
	}
	if err := ord.Cancel("too late", now); err != ErrOrderCannotBeCancelled {
		t.Fatalf("expected ErrOrderCannotBeCancelled, got %v", err)
	}
}
