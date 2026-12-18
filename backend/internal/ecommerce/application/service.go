package application

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"schemeapp/backend/internal/ecommerce/domain"
)

type Service struct {
	UoW         UnitOfWork
	Outbox      OutboxWriter
	Catalog     CatalogRepository
	Inventory   InventoryRepository
	Cart        CartRepository
	Orders      OrderRepository
	SchemeCredit SchemeCreditRepository
	UPI         FirmUPIProvider
	Gateway     PaymentGateway
	Media       MediaStorage
	InvoicePDF  InvoicePDFRenderer
	Now         func() time.Time
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

// UPIQRGateway implements PaymentGateway by generating a NPCI UPI URI with exact order amount.
type UPIQRGateway struct{}

func (UPIQRGateway) BuildPaymentInstruction(_ context.Context, order *domain.Order, settings UPISettings) string {
	if order.PaymentMethod != domain.PaymentUPIQR || order.PayableMinor <= 0 {
		return ""
	}
	return domain.BuildUPIURI(settings.UPIVPA, settings.UPIPayeeName, order.OrderNumber, order.PayableMinor)
}

func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	h := hex.EncodeToString(b)
	return fmt.Sprintf("%s-%s-%s-%s-%s", h[0:8], h[8:12], h[12:16], h[16:20], h[20:32])
}

func newOrderNumber(now time.Time) string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return fmt.Sprintf("ORD-%s-%s", now.Format("2006"), strings.ToUpper(hex.EncodeToString(b)))
}

// --- Catalog & Media ---

func (s *Service) ListCategories(ctx context.Context, activeOnly bool) ([]domain.Category, error) {
	return s.Catalog.ListCategories(ctx, activeOnly)
}

type CategoryInput struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Active      *bool  `json:"active"`
}

func (s *Service) SaveCategory(ctx context.Context, in CategoryInput) (domain.Category, error) {
	active := true
	if in.Active != nil {
		active = *in.Active
	}
	cat, err := domain.NewCategory(in.Name, in.Slug, in.Description, active)
	if err != nil {
		return domain.Category{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}
	cat.ID = strings.TrimSpace(in.ID)
	return s.Catalog.SaveCategory(ctx, cat)
}

func (s *Service) ListProducts(ctx context.Context, activeOnly bool, categoryID, query string) ([]domain.Product, error) {
	products, err := s.Catalog.ListProducts(ctx, activeOnly, categoryID, query)
	if err != nil {
		return nil, err
	}
	if s.Media != nil {
		for i := range products {
			for j := range products[i].Images {
				if u, err := s.Media.PresignProductImageURL(ctx, products[i].Images[j].ObjectKey); err == nil {
					products[i].Images[j].URL = u
				}
			}
		}
	}
	return products, nil
}

func (s *Service) GetProduct(ctx context.Context, id string) (domain.Product, error) {
	p, err := s.Catalog.GetProduct(ctx, id)
	if err != nil {
		return domain.Product{}, err
	}
	if s.Media != nil {
		for i := range p.Images {
			if u, err := s.Media.PresignProductImageURL(ctx, p.Images[i].ObjectKey); err == nil {
				p.Images[i].URL = u
			}
		}
	}
	return p, nil
}

type ProductInput struct {
	ID           string `json:"id"`
	CategoryID   string `json:"categoryId"`
	Name         string `json:"name"`
	Slug         string `json:"slug"`
	Description  string `json:"description"`
	HSNCode      string `json:"hsnCode"`
	GSTRateBps   int    `json:"gstRateBps"`
	GSTInclusive *bool  `json:"gstInclusive"`
	Active       *bool  `json:"active"`
}

func (s *Service) SaveProduct(ctx context.Context, in ProductInput) (domain.Product, error) {
	inclusive := true
	if in.GSTInclusive != nil {
		inclusive = *in.GSTInclusive
	}
	active := true
	if in.Active != nil {
		active = *in.Active
	}
	prod, err := domain.NewProduct(in.CategoryID, in.Name, in.Slug, in.Description, in.HSNCode, in.GSTRateBps, inclusive, active)
	if err != nil {
		return domain.Product{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}
	prod.ID = strings.TrimSpace(in.ID)
	return s.Catalog.SaveProduct(ctx, prod)
}

type SKUInput struct {
	ID         string `json:"id"`
	ProductID  string `json:"productId"`
	SKUCode    string `json:"skuCode"`
	Title      string `json:"title"`
	PriceMinor int64  `json:"priceMinor"`
	Currency   string `json:"currency"`
	Active     *bool  `json:"active"`
}

func (s *Service) SaveSKU(ctx context.Context, in SKUInput) (domain.SKU, error) {
	active := true
	if in.Active != nil {
		active = *in.Active
	}
	sku, err := domain.NewSKU(in.ProductID, in.SKUCode, in.Title, in.PriceMinor, in.Currency, active)
	if err != nil {
		return domain.SKU{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}
	sku.ID = strings.TrimSpace(in.ID)
	return s.Catalog.SaveSKU(ctx, sku)
}

func (s *Service) BeginProductImageUpload(ctx context.Context, productID, fileName, contentType string) (PresignedUpload, error) {
	if s.Media == nil {
		return PresignedUpload{}, fmt.Errorf("%w: media storage not configured", ErrInvalidInput)
	}
	if _, err := s.Catalog.GetProduct(ctx, productID); err != nil {
		return PresignedUpload{}, err
	}
	return s.Media.PresignProductImageUpload(ctx, productID, fileName, contentType)
}

func (s *Service) AttachProductImage(ctx context.Context, productID, objectKey, fileName, contentType string, sortOrder int) (domain.ProductImage, error) {
	if strings.TrimSpace(objectKey) == "" {
		return domain.ProductImage{}, fmt.Errorf("%w: objectKey is required", ErrInvalidInput)
	}
	img, err := s.Catalog.AddProductImage(ctx, domain.ProductImage{
		ProductID:   productID,
		ObjectKey:   strings.TrimSpace(objectKey),
		FileName:    strings.TrimSpace(fileName),
		ContentType: strings.TrimSpace(contentType),
		SortOrder:   sortOrder,
	})
	if err != nil {
		return domain.ProductImage{}, err
	}
	if s.Media != nil {
		if u, err := s.Media.PresignProductImageURL(ctx, img.ObjectKey); err == nil {
			img.URL = u
		}
	}
	return img, nil
}

func (s *Service) DeleteProductImage(ctx context.Context, imageID string) error {
	key, err := s.Catalog.DeleteProductImage(ctx, imageID)
	if err != nil {
		return err
	}
	if s.Media != nil && key != "" {
		_ = s.Media.DeleteObject(ctx, key)
	}
	return nil
}

// --- Inventory ---

func (s *Service) ListStock(ctx context.Context) ([]InventoryView, error) {
	return s.Inventory.ListStock(ctx)
}

func (s *Service) AdjustStock(ctx context.Context, skuID string, delta int) (domain.StockItem, error) {
	var out domain.StockItem
	err := s.UoW.WithinTx(ctx, func(txCtx context.Context) error {
		item, err := s.Inventory.GetForUpdate(txCtx, skuID)
		if err != nil {
			return err
		}
		if err := item.Adjust(delta, s.now()); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidInput, err)
		}
		if err := s.Inventory.Save(txCtx, item); err != nil {
			return err
		}
		if err := s.Outbox.Append(txCtx, item.PullEvents()...); err != nil {
			return err
		}
		out = *item
		return nil
	})
	return out, err
}

// --- Cart ---

func (s *Service) GetCart(ctx context.Context, userID string) (Cart, error) {
	cart, err := s.Cart.GetCart(ctx, userID)
	if err != nil {
		return Cart{}, err
	}
	recomputeCartTotals(&cart)
	return cart, nil
}

func (s *Service) SetCartItem(ctx context.Context, userID, skuID string, qty int) (Cart, error) {
	if qty <= 0 {
		if err := s.Cart.RemoveItem(ctx, userID, skuID); err != nil {
			return Cart{}, err
		}
	} else {
		if err := s.Cart.UpsertItem(ctx, userID, skuID, qty); err != nil {
			return Cart{}, err
		}
	}
	return s.GetCart(ctx, userID)
}

func (s *Service) ClearCart(ctx context.Context, userID string) error {
	return s.Cart.ClearCart(ctx, userID)
}

func (s *Service) GetGuestCart(ctx context.Context, guestCartID string) (Cart, error) {
	if strings.TrimSpace(guestCartID) == "" {
		return Cart{Items: make([]CartLine, 0), Currency: "INR"}, nil
	}
	cart, err := s.Cart.GetGuestCart(ctx, guestCartID)
	if err != nil {
		return Cart{}, err
	}
	recomputeCartTotals(&cart)
	return cart, nil
}

func (s *Service) SetGuestCartItem(ctx context.Context, guestCartID, skuID string, qty int) (Cart, error) {
	if qty <= 0 {
		if err := s.Cart.RemoveGuestItem(ctx, guestCartID, skuID); err != nil {
			return Cart{}, err
		}
	} else {
		if err := s.Cart.UpsertGuestItem(ctx, guestCartID, skuID, qty); err != nil {
			return Cart{}, err
		}
	}
	return s.GetGuestCart(ctx, guestCartID)
}

func (s *Service) MergeGuestCart(ctx context.Context, guestCartID, userID string) (Cart, error) {
	if strings.TrimSpace(guestCartID) != "" {
		if err := s.Cart.MergeGuestCart(ctx, guestCartID, userID); err != nil {
			return Cart{}, err
		}
	}
	return s.GetCart(ctx, userID)
}

func recomputeCartTotals(cart *Cart) {
	var sub, tax, total int64
	for _, it := range cart.Items {
		s, tx, tot := domain.ComputeLineTax(it.UnitPriceMinor, it.Quantity, it.GSTRateBps, it.GSTInclusive)
		sub += s
		tax += tx
		total += tot
	}
	cart.SubtotalMinor = sub
	cart.TaxMinor = tax
	cart.TotalMinor = total
	if cart.Currency == "" {
		cart.Currency = "INR"
	}
}

// --- Scheme Credit & UPI Settings ---

func (s *Service) GetEligibleSchemeCredit(ctx context.Context, userID string) (EligibleCredit, error) {
	credit, _, err := s.SchemeCredit.GetEligibleCredit(ctx, userID)
	return credit, err
}

func (s *Service) GetUPISettings(ctx context.Context) (UPISettings, error) {
	return s.UPI.GetUPISettings(ctx)
}

func (s *Service) SaveUPISettings(ctx context.Context, actor Actor, settings UPISettings) (UPISettings, error) {
	settings.UPIVPA = strings.TrimSpace(settings.UPIVPA)
	settings.UPIPayeeName = strings.TrimSpace(settings.UPIPayeeName)
	if settings.UPIVPA != "" && !strings.Contains(settings.UPIVPA, "@") {
		return UPISettings{}, fmt.Errorf("%w: UPI VPA must contain '@'", ErrInvalidInput)
	}
	if err := s.UPI.SaveUPISettings(ctx, settings, actor.UserID); err != nil {
		return UPISettings{}, err
	}
	return settings, nil
}

// --- Checkout & Orders ---

type CheckoutInput struct {
	IdempotencyKey   string `json:"idempotencyKey"`
	PaymentMethod    string `json:"paymentMethod"`
	UseSchemeCredit  bool   `json:"useSchemeCredit"`
	SchemeCreditMinor int64 `json:"schemeCreditMinor"`
	ShippingName     string `json:"shippingName"`
	ShippingPhone    string `json:"shippingPhone"`
	ShippingAddress  string `json:"shippingAddress"`
	Notes            string `json:"notes"`
}

func (s *Service) PlaceOrder(ctx context.Context, actor Actor, in CheckoutInput) (*domain.Order, error) {
	if key := strings.TrimSpace(in.IdempotencyKey); key != "" {
		if existing, err := s.Orders.GetByIdempotencyKey(ctx, key); err == nil && existing != nil {
			return existing, nil
		}
	}

	var created *domain.Order
	err := s.UoW.WithinTx(ctx, func(txCtx context.Context) error {
		cart, err := s.Cart.GetCart(txCtx, actor.UserID)
		if err != nil {
			return err
		}
		if len(cart.Items) == 0 {
			return fmt.Errorf("%w: cart is empty", ErrInvalidInput)
		}

		now := s.now()
		orderID := newUUID()
		orderNum := newOrderNumber(now)

		orderItems := make([]domain.OrderItem, 0, len(cart.Items))
		for _, line := range cart.Items {
			stock, err := s.Inventory.GetForUpdate(txCtx, line.SKUID)
			if err != nil {
				return err
			}
			if err := stock.Reserve(orderID, line.Quantity, now); err != nil {
				return fmt.Errorf("%w: %s (%v)", ErrConflict, line.ProductName, err)
			}
			if err := s.Inventory.Save(txCtx, stock); err != nil {
				return err
			}
			if err := s.Outbox.Append(txCtx, stock.PullEvents()...); err != nil {
				return err
			}
			orderItems = append(orderItems, domain.OrderItem{
				SKUID:          line.SKUID,
				SKUCode:        line.SKUCode,
				ProductName:    line.ProductName,
				SKUTitle:       line.SKUTitle,
				HSNCode:        line.HSNCode,
				Quantity:       line.Quantity,
				UnitPriceMinor: line.UnitPriceMinor,
				GSTRateBps:     line.GSTRateBps,
				GSTInclusive:   line.GSTInclusive,
			})
		}

		// Compute gross total to cap scheme credit allocation.
		var grossTotal int64
		for _, it := range orderItems {
			_, _, lineTot := domain.ComputeLineTax(it.UnitPriceMinor, it.Quantity, it.GSTRateBps, it.GSTInclusive)
			grossTotal += lineTot
		}

		var creditApplied int64
		var allocations []CreditAllocation
		var memberID, partyID string
		credit, pID, err := s.SchemeCredit.GetEligibleCredit(txCtx, actor.UserID)
		if err == nil {
			memberID = credit.MemberID
			partyID = pID
		}

		if in.UseSchemeCredit && credit.AvailableMinor > 0 {
			want := in.SchemeCreditMinor
			if want <= 0 || want > grossTotal {
				want = grossTotal
			}
			if want > credit.AvailableMinor {
				want = credit.AvailableMinor
			}
			remaining := want
			for _, enr := range credit.Enrollments {
				if remaining <= 0 {
					break
				}
				if enr.AvailableMinor <= 0 {
					continue
				}
				take := enr.AvailableMinor
				if take > remaining {
					take = remaining
				}
				allocations = append(allocations, CreditAllocation{
					EnrollmentID: enr.EnrollmentID,
					AmountMinor:  take,
				})
				creditApplied += take
				remaining -= take
			}
		}

		method := domain.PaymentMethod(strings.ToLower(strings.TrimSpace(in.PaymentMethod)))
		if method == "" {
			method = domain.PaymentUPIQR
		}

		order, err := domain.NewOrder(
			orderID, orderNum, actor.UserID, memberID, partyID,
			orderItems, creditApplied, method,
			in.ShippingName, in.ShippingPhone, in.ShippingAddress, in.Notes, in.IdempotencyKey,
			now,
		)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidInput, err)
		}

		if order.PayableMinor > 0 && order.PaymentMethod == domain.PaymentUPIQR && s.Gateway != nil {
			settings, _ := s.UPI.GetUPISettings(txCtx)
			order.UPIURI = s.Gateway.BuildPaymentInstruction(txCtx, order, settings)
		}

		if err := s.Orders.Create(txCtx, order); err != nil {
			return err
		}
		if len(allocations) > 0 && memberID != "" {
			if err := s.SchemeCredit.ReserveCredit(txCtx, order.ID, memberID, allocations); err != nil {
				return err
			}
			if order.PaymentStatus == domain.PaymentPaid {
				if err := s.SchemeCredit.MarkApplied(txCtx, order.ID); err != nil {
					return err
				}
			}
		}
		if err := s.Cart.ClearCart(txCtx, actor.UserID); err != nil {
			return err
		}
		if err := s.Outbox.Append(txCtx, order.PullEvents()...); err != nil {
			return err
		}
		created = order
		return nil
	})
	return created, err
}

func (s *Service) ConfirmOrderPayment(ctx context.Context, orderID, reference string) (*domain.Order, error) {
	var updated *domain.Order
	err := s.UoW.WithinTx(ctx, func(txCtx context.Context) error {
		order, err := s.Orders.GetByID(txCtx, orderID)
		if err != nil {
			return err
		}
		if err := order.MarkPaid(reference, s.now()); err != nil {
			return fmt.Errorf("%w: %v", ErrConflict, err)
		}
		if err := s.Orders.Update(txCtx, order); err != nil {
			return err
		}
		if order.SchemeCreditMinor > 0 {
			if err := s.SchemeCredit.MarkApplied(txCtx, order.ID); err != nil {
				return err
			}
		}
		if err := s.Outbox.Append(txCtx, order.PullEvents()...); err != nil {
			return err
		}
		updated = order
		return nil
	})
	return updated, err
}

func (s *Service) UpdateOrderStatus(ctx context.Context, orderID string, nextStatus domain.OrderStatus) (*domain.Order, error) {
	var updated *domain.Order
	err := s.UoW.WithinTx(ctx, func(txCtx context.Context) error {
		order, err := s.Orders.GetByID(txCtx, orderID)
		if err != nil {
			return err
		}
		now := s.now()
		if err := order.Transition(nextStatus, now); err != nil {
			return fmt.Errorf("%w: %v", ErrConflict, err)
		}
		if nextStatus == domain.OrderStatusDelivered {
			for _, it := range order.Items {
				stock, err := s.Inventory.GetForUpdate(txCtx, it.SKUID)
				if err != nil {
					return err
				}
				if err := stock.Commit(it.Quantity); err != nil {
					return err
				}
				if err := s.Inventory.Save(txCtx, stock); err != nil {
					return err
				}
			}
		}
		if err := s.Orders.Update(txCtx, order); err != nil {
			return err
		}
		if err := s.Outbox.Append(txCtx, order.PullEvents()...); err != nil {
			return err
		}
		updated = order
		return nil
	})
	return updated, err
}

func (s *Service) CancelOrder(ctx context.Context, actor Actor, orderID, reason string, isAdmin bool) (*domain.Order, error) {
	var updated *domain.Order
	err := s.UoW.WithinTx(ctx, func(txCtx context.Context) error {
		order, err := s.Orders.GetByID(txCtx, orderID)
		if err != nil {
			return err
		}
		if !isAdmin && order.UserID != actor.UserID {
			return ErrForbidden
		}
		if err := order.Cancel(reason, s.now()); err != nil {
			return fmt.Errorf("%w: %v", ErrConflict, err)
		}
		if err := s.Orders.Update(txCtx, order); err != nil {
			return err
		}
		if err := s.Outbox.Append(txCtx, order.PullEvents()...); err != nil {
			return err
		}
		updated = order
		return nil
	})
	return updated, err
}

func (s *Service) GetOrder(ctx context.Context, actor Actor, orderID string, isAdmin bool) (*domain.Order, error) {
	order, err := s.Orders.GetByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if !isAdmin && order.UserID != actor.UserID {
		return nil, ErrForbidden
	}
	return order, nil
}

func (s *Service) ListMyOrders(ctx context.Context, userID string) ([]domain.Order, error) {
	return s.Orders.ListByUser(ctx, userID)
}

func (s *Service) ListAllOrders(ctx context.Context, status string) ([]domain.Order, error) {
	return s.Orders.ListAll(ctx, status)
}

func (s *Service) RenderOrderInvoicePDF(ctx context.Context, actor Actor, orderID, lang string, isAdmin bool) ([]byte, string, error) {
	if s.InvoicePDF == nil {
		return nil, "", errors.New("invoice PDF renderer not configured")
	}
	order, err := s.GetOrder(ctx, actor, orderID, isAdmin)
	if err != nil {
		return nil, "", err
	}
	return s.InvoicePDF.RenderOrderInvoicePDF(ctx, order, lang)
}
