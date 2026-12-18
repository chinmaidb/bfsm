package application

import (
	"context"
	"errors"

	"schemeapp/backend/internal/ecommerce/domain"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrForbidden    = errors.New("forbidden")
	ErrConflict     = errors.New("conflict")
	ErrInvalidInput = errors.New("invalid input")
)

type Actor struct {
	UserID      string
	AccountType string
	RequestID   string
}

type CartLine struct {
	SKUID          string            `json:"skuId"`
	ProductID      string            `json:"productId"`
	SKUCode        string            `json:"skuCode"`
	ProductName    string            `json:"productName"`
	SKUTitle       string            `json:"skuTitle"`
	HSNCode        string            `json:"hsnCode"`
	GSTRateBps     domain.GSTRateBps `json:"gstRateBps"`
	GSTInclusive   bool              `json:"gstInclusive"`
	UnitPriceMinor int64             `json:"unitPriceMinor"`
	Currency       string            `json:"currency"`
	Quantity       int               `json:"quantity"`
	Available      int               `json:"available"`
	ImageURL       string            `json:"imageUrl,omitempty"`
}

type Cart struct {
	ID            string     `json:"id"`
	UserID        string     `json:"userId"`
	Items         []CartLine `json:"items"`
	SubtotalMinor int64      `json:"subtotalMinor"`
	TaxMinor      int64      `json:"taxMinor"`
	TotalMinor    int64      `json:"totalMinor"`
	Currency      string     `json:"currency"`
}

type EligibleCredit struct {
	MemberID       string              `json:"memberId"`
	AvailableMinor int64               `json:"availableMinor"`
	Enrollments    []CreditEnrollment  `json:"enrollments"`
}

type CreditEnrollment struct {
	EnrollmentID   string `json:"enrollmentId"`
	SchemeName     string `json:"schemeName"`
	Status         string `json:"status"`
	PaidMinor      int64  `json:"paidMinor"`
	RedeemedMinor  int64  `json:"redeemedMinor"`
	AvailableMinor int64  `json:"availableMinor"`
}

type UPISettings struct {
	UPIVPA       string `json:"upiVpa"`
	UPIPayeeName string `json:"upiPayeeName"`
}

type PresignedUpload struct {
	UploadURL string `json:"uploadUrl"`
	ObjectKey string `json:"objectKey"`
	PublicURL string `json:"publicUrl"`
}

// TxContext carries an opaque DB transaction across repository calls within UnitOfWork.
type TxContext interface{}

type UnitOfWork interface {
	WithinTx(ctx context.Context, fn func(txCtx context.Context) error) error
}

type OutboxWriter interface {
	Append(ctx context.Context, events ...domain.DomainEvent) error
}

type CatalogRepository interface {
	ListCategories(ctx context.Context, activeOnly bool) ([]domain.Category, error)
	SaveCategory(ctx context.Context, cat domain.Category) (domain.Category, error)
	UpsertCategoryBySlug(ctx context.Context, cat domain.Category) (domain.Category, bool, error)
	ListProducts(ctx context.Context, activeOnly bool, categoryID, query string) ([]domain.Product, error)
	GetProduct(ctx context.Context, id string) (domain.Product, error)
	SaveProduct(ctx context.Context, prod domain.Product) (domain.Product, error)
	UpsertProductBySlug(ctx context.Context, prod domain.Product) (domain.Product, error)
	SaveSKU(ctx context.Context, sku domain.SKU) (domain.SKU, error)
	UpsertSKUByCode(ctx context.Context, sku domain.SKU) (domain.SKU, bool, error)
	AddProductImage(ctx context.Context, img domain.ProductImage) (domain.ProductImage, error)
	DeleteProductImage(ctx context.Context, imageID string) (string, error)
}

type InventoryRepository interface {
	ListStock(ctx context.Context) ([]InventoryView, error)
	GetForUpdate(ctx context.Context, skuID string) (*domain.StockItem, error)
	Save(ctx context.Context, item *domain.StockItem) error
}

type InventoryView struct {
	SKUID       string `json:"skuId"`
	SKUCode     string `json:"skuCode"`
	ProductName string `json:"productName"`
	SKUTitle    string `json:"skuTitle"`
	OnHand      int    `json:"onHand"`
	Reserved    int    `json:"reserved"`
	Available   int    `json:"available"`
}

type CartRepository interface {
	GetCart(ctx context.Context, userID string) (Cart, error)
	UpsertItem(ctx context.Context, userID, skuID string, qty int) error
	RemoveItem(ctx context.Context, userID, skuID string) error
	ClearCart(ctx context.Context, userID string) error
	GetGuestCart(ctx context.Context, guestCartID string) (Cart, error)
	UpsertGuestItem(ctx context.Context, guestCartID, skuID string, qty int) error
	RemoveGuestItem(ctx context.Context, guestCartID, skuID string) error
	MergeGuestCart(ctx context.Context, guestCartID, userID string) error
}

type OrderRepository interface {
	Create(ctx context.Context, order *domain.Order) error
	GetByID(ctx context.Context, id string) (*domain.Order, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*domain.Order, error)
	Update(ctx context.Context, order *domain.Order) error
	ListByUser(ctx context.Context, userID string) ([]domain.Order, error)
	ListAll(ctx context.Context, status string) ([]domain.Order, error)
}

type SchemeCreditRepository interface {
	GetEligibleCredit(ctx context.Context, userID string) (EligibleCredit, string, error)
	ReserveCredit(ctx context.Context, orderID, memberID string, allocations []CreditAllocation) error
	MarkApplied(ctx context.Context, orderID string) error
	VoidByOrder(ctx context.Context, orderID string) error
}

type CreditAllocation struct {
	EnrollmentID string
	AmountMinor  int64
}

type LedgerSyncPort interface {
	RecordOrderReceipt(ctx context.Context, orderID, orderNumber, partyID, memberID string, amountMinor int64, currency, method, reference string) error
}

type FirmUPIProvider interface {
	GetUPISettings(ctx context.Context) (UPISettings, error)
	SaveUPISettings(ctx context.Context, settings UPISettings, actorUserID string) error
}

type MediaStorage interface {
	PresignProductImageUpload(ctx context.Context, productID, fileName, contentType string) (PresignedUpload, error)
	PresignProductImageURL(ctx context.Context, objectKey string) (string, error)
	DeleteObject(ctx context.Context, objectKey string) error
}

type PaymentGateway interface {
	BuildPaymentInstruction(ctx context.Context, order *domain.Order, settings UPISettings) string
}

type InvoicePDFRenderer interface {
	RenderOrderInvoicePDF(ctx context.Context, order *domain.Order, lang string) ([]byte, string, error)
}
