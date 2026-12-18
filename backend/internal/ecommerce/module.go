package ecommerce

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	legacyapp "schemeapp/backend/internal/application"
	"schemeapp/backend/internal/ecommerce/application"
	"schemeapp/backend/internal/ecommerce/infrastructure/events"
	ecomhttp "schemeapp/backend/internal/ecommerce/infrastructure/http"
	"schemeapp/backend/internal/ecommerce/infrastructure/pdf"
	"schemeapp/backend/internal/ecommerce/infrastructure/postgres"
	"schemeapp/backend/internal/ecommerce/infrastructure/s3media"
	"schemeapp/backend/internal/security"
)

type Module struct {
	Service *application.Service
	HTTP    ecomhttp.Handler
	Relay   *events.OutboxRelay
}

func NewModule(db *sql.DB, logger *slog.Logger, legacy *legacyapp.Service, s3Client *s3.Client, presigner *s3.PresignClient, bucket string, cookieCipher *security.CookieCipher) *Module {
	media := s3media.Adapter{Client: s3Client, Presigner: presigner, Bucket: bucket}
	uow := postgres.UnitOfWork{DB: db}
	outbox := postgres.OutboxWriter{DB: db}
	invRepo := postgres.InventoryRepo{DB: db}
	orderRepo := postgres.OrderRepo{DB: db}
	creditRepo := postgres.SchemeCreditRepo{DB: db}

	svc := &application.Service{
		UoW:          uow,
		Outbox:       outbox,
		Catalog:      postgres.CatalogRepo{DB: db},
		Inventory:    invRepo,
		Cart:         postgres.CartRepo{DB: db, Media: media},
		Orders:       orderRepo,
		SchemeCredit: creditRepo,
		UPI:          postgres.FirmUPIRepo{DB: db},
		Gateway:      application.UPIQRGateway{},
		Media:        media,
		InvoicePDF:   pdf.InvoiceRenderer{Legacy: legacy},
	}

	relay := &events.OutboxRelay{
		DB:       db,
		Logger:   logger,
		Interval: 2 * time.Second,
		Handlers: []application.EventHandler{
			application.OrderPaidLedgerHandler{Ledger: postgres.LedgerSyncRepo{DB: db}},
			application.OrderCancelledReleaseHandler{
				UoW:          uow,
				Orders:       orderRepo,
				Inventory:    invRepo,
				SchemeCredit: creditRepo,
				Outbox:       outbox,
			},
		},
	}

	var canAdjustStock func(context.Context, string) (bool, error)
	if legacy != nil {
		canAdjustStock = func(ctx context.Context, userID string) (bool, error) {
			return legacy.Can(ctx, userID, "ecommerce.inventory.manage")
		}
	}

	return &Module{
		Service: svc,
		HTTP: ecomhttp.Handler{
			Service:        svc,
			CookieCipher:   cookieCipher,
			CanAdjustStock: canAdjustStock,
		},
		Relay: relay,
	}
}
