package application

import (
	"context"
	"encoding/json"
	"time"

	"schemeapp/backend/internal/ecommerce/domain"
)

// EventHandler processes a single outbox event payload idempotently.
type EventHandler interface {
	HandlerName() string
	EventType() string
	Handle(ctx context.Context, payload []byte) error
}

// OrderPaidLedgerHandler syncs paid cash/UPI/card/bank_transfer order amounts to financial_entries.
type OrderPaidLedgerHandler struct {
	Ledger LedgerSyncPort
}

func (h OrderPaidLedgerHandler) HandlerName() string { return "ecommerce.order_paid_ledger_sync" }
func (h OrderPaidLedgerHandler) EventType() string   { return (domain.OrderPaid{}).EventType() }

func (h OrderPaidLedgerHandler) Handle(ctx context.Context, payload []byte) error {
	var ev domain.OrderPaid
	if err := json.Unmarshal(payload, &ev); err != nil {
		return err
	}
	if ev.PayableMinor <= 0 || ev.PaymentMethod == string(domain.PaymentSchemeCredit) {
		return nil
	}
	return h.Ledger.RecordOrderReceipt(
		ctx,
		ev.OrderID,
		ev.OrderNumber,
		ev.PartyID,
		ev.MemberID,
		ev.PayableMinor,
		ev.Currency,
		ev.PaymentMethod,
		ev.PaymentReference,
	)
}

// OrderCancelledReleaseHandler releases reserved inventory and voids scheme credit on cancellation.
type OrderCancelledReleaseHandler struct {
	UoW          UnitOfWork
	Orders       OrderRepository
	Inventory    InventoryRepository
	SchemeCredit SchemeCreditRepository
	Outbox       OutboxWriter
}

func (h OrderCancelledReleaseHandler) HandlerName() string {
	return "ecommerce.order_cancelled_release"
}
func (h OrderCancelledReleaseHandler) EventType() string {
	return (domain.OrderCancelled{}).EventType()
}

func (h OrderCancelledReleaseHandler) Handle(ctx context.Context, payload []byte) error {
	var ev domain.OrderCancelled
	if err := json.Unmarshal(payload, &ev); err != nil {
		return err
	}
	return h.UoW.WithinTx(ctx, func(txCtx context.Context) error {
		order, err := h.Orders.GetByID(txCtx, ev.OrderID)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		for _, it := range order.Items {
			stock, err := h.Inventory.GetForUpdate(txCtx, it.SKUID)
			if err != nil {
				return err
			}
			if err := stock.Release(order.ID, it.Quantity, now); err != nil {
				return err
			}
			if err := h.Inventory.Save(txCtx, stock); err != nil {
				return err
			}
			if err := h.Outbox.Append(txCtx, stock.PullEvents()...); err != nil {
				return err
			}
		}
		if order.SchemeCreditMinor > 0 {
			if err := h.SchemeCredit.VoidByOrder(txCtx, order.ID); err != nil {
				return err
			}
		}
		return nil
	})
}
