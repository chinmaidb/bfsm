package domain

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type OrderStatus string

const (
	OrderStatusPlaced    OrderStatus = "placed"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusPacked    OrderStatus = "packed"
	OrderStatusShipped   OrderStatus = "shipped"
	OrderStatusDelivered OrderStatus = "delivered"
	OrderStatusCancelled OrderStatus = "cancelled"
)

type PaymentMethod string

const (
	PaymentUPIQR        PaymentMethod = "upi_qr"
	PaymentCash         PaymentMethod = "cash"
	PaymentUPI          PaymentMethod = "upi"
	PaymentBankTransfer PaymentMethod = "bank_transfer"
	PaymentCard         PaymentMethod = "card"
	PaymentCheque       PaymentMethod = "cheque"
	PaymentSchemeCredit PaymentMethod = "scheme_credit"
)

type PaymentStatus string

const (
	PaymentPending  PaymentStatus = "pending"
	PaymentPaid     PaymentStatus = "paid"
	PaymentFailed   PaymentStatus = "failed"
	PaymentRefunded PaymentStatus = "refunded"
)

var (
	ErrEmptyOrder             = errors.New("order must contain at least one item")
	ErrInvalidShipping        = errors.New("shipping name, phone, and address are required")
	ErrInvalidPaymentMethod   = errors.New("invalid payment method")
	ErrInvalidStatusChange    = errors.New("invalid order status transition")
	ErrOrderAlreadyPaid       = errors.New("order is already paid")
	ErrOrderCannotBeCancelled = errors.New("shipped or delivered order cannot be cancelled")
	ErrExcessSchemeCredit     = errors.New("scheme credit exceeds order total")
)

type OrderItem struct {
	ID             string     `json:"id,omitempty"`
	SKUID          string     `json:"skuId"`
	SKUCode        string     `json:"skuCode"`
	ProductName    string     `json:"productName"`
	SKUTitle       string     `json:"skuTitle"`
	HSNCode        string     `json:"hsnCode"`
	Quantity       int        `json:"quantity"`
	UnitPriceMinor int64      `json:"unitPriceMinor"`
	GSTRateBps     GSTRateBps `json:"gstRateBps"`
	GSTInclusive   bool       `json:"gstInclusive"`
	TaxMinor       int64      `json:"taxMinor"`
	LineTotalMinor int64      `json:"lineTotalMinor"`
}

type Order struct {
	ID                string        `json:"id"`
	OrderNumber       string        `json:"orderNumber"`
	UserID            string        `json:"userId"`
	MemberID          string        `json:"memberId,omitempty"`
	PartyID           string        `json:"partyId,omitempty"`
	Status            OrderStatus   `json:"status"`
	SubtotalMinor     int64         `json:"subtotalMinor"`
	TaxMinor          int64         `json:"taxMinor"`
	TotalMinor        int64         `json:"totalMinor"`
	SchemeCreditMinor int64         `json:"schemeCreditMinor"`
	PayableMinor      int64         `json:"payableMinor"`
	Currency          string        `json:"currency"`
	PaymentMethod     PaymentMethod `json:"paymentMethod"`
	PaymentStatus     PaymentStatus `json:"paymentStatus"`
	PaymentReference  string        `json:"paymentReference,omitempty"`
	UPIURI            string        `json:"upiUri,omitempty"`
	ShippingName      string        `json:"shippingName"`
	ShippingPhone     string        `json:"shippingPhone"`
	ShippingAddress   string        `json:"shippingAddress"`
	Notes             string        `json:"notes,omitempty"`
	IdempotencyKey    string        `json:"idempotencyKey,omitempty"`
	PlacedAt          time.Time     `json:"placedAt"`
	PaidAt            *time.Time    `json:"paidAt,omitempty"`
	CancelledAt       *time.Time    `json:"cancelledAt,omitempty"`
	Items             []OrderItem   `json:"items"`
	events            []DomainEvent
}

func ValidPaymentMethod(m PaymentMethod) bool {
	switch m {
	case PaymentUPIQR, PaymentCash, PaymentUPI, PaymentBankTransfer, PaymentCard, PaymentCheque, PaymentSchemeCredit:
		return true
	default:
		return false
	}
}

func NewOrder(
	id, orderNumber, userID, memberID, partyID string,
	items []OrderItem,
	schemeCreditMinor int64,
	method PaymentMethod,
	shippingName, shippingPhone, shippingAddress, notes, idempotencyKey string,
	now time.Time,
) (*Order, error) {
	if len(items) == 0 {
		return nil, ErrEmptyOrder
	}
	shippingName = strings.TrimSpace(shippingName)
	shippingPhone = strings.TrimSpace(shippingPhone)
	shippingAddress = strings.TrimSpace(shippingAddress)
	if shippingName == "" || shippingPhone == "" || shippingAddress == "" {
		return nil, ErrInvalidShipping
	}
	if !ValidPaymentMethod(method) {
		return nil, ErrInvalidPaymentMethod
	}
	if schemeCreditMinor < 0 {
		return nil, ErrInvalidAmount
	}

	var subtotal, tax, total int64
	computed := make([]OrderItem, len(items))
	for i, it := range items {
		if it.Quantity <= 0 || it.UnitPriceMinor <= 0 {
			return nil, ErrInvalidQuantity
		}
		lineSub, lineTax, lineTotal := ComputeLineTax(it.UnitPriceMinor, it.Quantity, it.GSTRateBps, it.GSTInclusive)
		it.TaxMinor = lineTax
		it.LineTotalMinor = lineTotal
		computed[i] = it
		subtotal += lineSub
		tax += lineTax
		total += lineTotal
	}

	if schemeCreditMinor > total {
		return nil, ErrExcessSchemeCredit
	}
	payable := total - schemeCreditMinor

	status := OrderStatusPlaced
	payStatus := PaymentPending
	var paidAt *time.Time
	if payable == 0 {
		method = PaymentSchemeCredit
		status = OrderStatusPaid
		payStatus = PaymentPaid
		t := now
		paidAt = &t
	}

	o := &Order{
		ID:                id,
		OrderNumber:       orderNumber,
		UserID:            userID,
		MemberID:          memberID,
		PartyID:           partyID,
		Status:            status,
		SubtotalMinor:     subtotal,
		TaxMinor:          tax,
		TotalMinor:        total,
		SchemeCreditMinor: schemeCreditMinor,
		PayableMinor:      payable,
		Currency:          "INR",
		PaymentMethod:     method,
		PaymentStatus:     payStatus,
		ShippingName:      shippingName,
		ShippingPhone:     shippingPhone,
		ShippingAddress:   shippingAddress,
		Notes:             strings.TrimSpace(notes),
		IdempotencyKey:    strings.TrimSpace(idempotencyKey),
		PlacedAt:          now,
		PaidAt:            paidAt,
		Items:             computed,
	}

	o.events = append(o.events, OrderPlaced{
		EventBase:         EventBase{At: now, Agg: "ecom_order", ID: o.ID},
		OrderID:           o.ID,
		OrderNumber:       o.OrderNumber,
		UserID:            o.UserID,
		MemberID:          o.MemberID,
		TotalMinor:        o.TotalMinor,
		SchemeCreditMinor: o.SchemeCreditMinor,
		PayableMinor:      o.PayableMinor,
		Currency:          o.Currency,
		PaymentMethod:     string(o.PaymentMethod),
	})
	if o.PaymentStatus == PaymentPaid {
		o.events = append(o.events, OrderPaid{
			EventBase:         EventBase{At: now, Agg: "ecom_order", ID: o.ID},
			OrderID:           o.ID,
			OrderNumber:       o.OrderNumber,
			UserID:            o.UserID,
			MemberID:          o.MemberID,
			PartyID:           o.PartyID,
			PayableMinor:      o.PayableMinor,
			SchemeCreditMinor: o.SchemeCreditMinor,
			Currency:          o.Currency,
			PaymentMethod:     string(o.PaymentMethod),
			PaymentReference:  "SCHEME-CREDIT",
		})
	}
	return o, nil
}

// BuildUPIURI generates a NPCI-compliant UPI payment URI with exact order amount.
func BuildUPIURI(vpa, payeeName, orderNumber string, amountMinor int64) string {
	vpa = strings.TrimSpace(vpa)
	if vpa == "" || amountMinor <= 0 {
		return ""
	}
	payeeName = strings.TrimSpace(payeeName)
	if payeeName == "" {
		payeeName = "Merchant"
	}
	am := fmt.Sprintf("%d.%02d", amountMinor/100, amountMinor%100)
	q := url.Values{}
	q.Set("pa", vpa)
	q.Set("pn", payeeName)
	q.Set("am", am)
	q.Set("cu", "INR")
	q.Set("tn", "Order "+orderNumber)
	q.Set("tr", orderNumber)
	return "upi://pay?" + q.Encode()
}

func (o *Order) MarkPaid(reference string, now time.Time) error {
	if o.Status == OrderStatusCancelled {
		return ErrInvalidStatusChange
	}
	if o.PaymentStatus == PaymentPaid {
		return ErrOrderAlreadyPaid
	}
	o.PaymentStatus = PaymentPaid
	o.PaymentReference = strings.TrimSpace(reference)
	o.PaidAt = &now
	if o.Status == OrderStatusPlaced {
		o.Status = OrderStatusPaid
	}
	o.events = append(o.events, OrderPaid{
		EventBase:         EventBase{At: now, Agg: "ecom_order", ID: o.ID},
		OrderID:           o.ID,
		OrderNumber:       o.OrderNumber,
		UserID:            o.UserID,
		MemberID:          o.MemberID,
		PartyID:           o.PartyID,
		PayableMinor:      o.PayableMinor,
		SchemeCreditMinor: o.SchemeCreditMinor,
		Currency:          o.Currency,
		PaymentMethod:     string(o.PaymentMethod),
		PaymentReference:  o.PaymentReference,
	})
	return nil
}

func (o *Order) Transition(next OrderStatus, now time.Time) error {
	if o.Status == next {
		return nil
	}
	valid := false
	switch o.Status {
	case OrderStatusPlaced:
		valid = next == OrderStatusPaid || next == OrderStatusCancelled
	case OrderStatusPaid:
		valid = next == OrderStatusPacked || next == OrderStatusCancelled
	case OrderStatusPacked:
		valid = next == OrderStatusShipped || next == OrderStatusCancelled
	case OrderStatusShipped:
		valid = next == OrderStatusDelivered
	}
	if !valid {
		return ErrInvalidStatusChange
	}
	prev := o.Status
	o.Status = next
	if next == OrderStatusCancelled {
		o.CancelledAt = &now
		o.events = append(o.events, OrderCancelled{
			EventBase:   EventBase{At: now, Agg: "ecom_order", ID: o.ID},
			OrderID:     o.ID,
			OrderNumber: o.OrderNumber,
		})
	} else {
		o.events = append(o.events, OrderStatusChanged{
			EventBase:   EventBase{At: now, Agg: "ecom_order", ID: o.ID},
			OrderID:     o.ID,
			OrderNumber: o.OrderNumber,
			FromStatus:  string(prev),
			ToStatus:    string(next),
		})
	}
	return nil
}

func (o *Order) Cancel(reason string, now time.Time) error {
	if o.Status == OrderStatusShipped || o.Status == OrderStatusDelivered || o.Status == OrderStatusCancelled {
		return ErrOrderCannotBeCancelled
	}
	o.Status = OrderStatusCancelled
	o.CancelledAt = &now
	o.events = append(o.events, OrderCancelled{
		EventBase:   EventBase{At: now, Agg: "ecom_order", ID: o.ID},
		OrderID:     o.ID,
		OrderNumber: o.OrderNumber,
		Reason:      strings.TrimSpace(reason),
	})
	return nil
}

func (o *Order) PullEvents() []DomainEvent {
	out := o.events
	o.events = nil
	return out
}
