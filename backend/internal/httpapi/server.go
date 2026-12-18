package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"schemeapp/backend/internal/application"
	"schemeapp/backend/internal/config"
	"schemeapp/backend/internal/ecommerce"
	"schemeapp/backend/internal/logstore"
	"schemeapp/backend/internal/security"
)

type API struct {
	service     *application.Service
	tokens      *security.TokenIssuer
	logger      *slog.Logger
	logStore    *logstore.Store
	config      config.Config
	s3Client    *s3.Client
	s3Presigner *s3.PresignClient
}

func serviceError(err error) error {
	var input application.InputError
	if errors.As(err, &input) {
		return echo.NewHTTPError(http.StatusBadRequest, input.Error())
	}
	if errors.Is(err, sql.ErrNoRows) {
		return echo.NewHTTPError(http.StatusNotFound, "record not found")
	}
	return err
}

func New(cfg config.Config, logger *slog.Logger, service *application.Service, tokens *security.TokenIssuer, logs *logstore.Store) *echo.Echo {
	a := &API{service: service, tokens: tokens, logger: logger, config: cfg, logStore: logs}
	if cfg.S3Bucket != "" && cfg.S3Region != "" {
		awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(), awsconfig.WithRegion(cfg.S3Region))
		if err == nil {
			opts := []func(*s3.Options){}
			if cfg.S3Endpoint != "" {
				opts = append(opts, func(o *s3.Options) { o.BaseEndpoint = aws.String(cfg.S3Endpoint) })
			}
			if cfg.S3UsePathStyle {
				opts = append(opts, func(o *s3.Options) { o.UsePathStyle = true })
			}
			a.s3Client = s3.NewFromConfig(awsCfg, opts...)
			a.s3Presigner = s3.NewPresignClient(a.s3Client)
		} else {
			logger.Error("could not configure S3 client", "error", err)
		}
	}
	e := echo.New()
	e.Use(ErrorLoggingMiddleware(logger, cfg.Environment))
	e.Use(middleware.RecoverWithConfig(middleware.RecoverConfig{StackSize: 32 << 10, DisableStackAll: true}))
	e.Use(middleware.RequestIDWithConfig(middleware.RequestIDConfig{RequestIDHandler: func(c *echo.Context, requestID string) { c.Set("requestID", requestID) }}))
	e.Use(middleware.BodyLimit(1 << 20))
	origins := strings.Split(cfg.CORSAllowedOrigins, ",")
	for i := range origins {
		origins[i] = strings.TrimSpace(origins[i])
	}
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{AllowOrigins: origins, AllowCredentials: true, AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions}, AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization, echo.HeaderXRequestID}}))
	e.GET("/health/live", func(c *echo.Context) error { return c.JSON(http.StatusOK, map[string]string{"status": "ok"}) })
	e.GET("/health/ready", func(c *echo.Context) error {
		if err := service.DB.PingContext(c.Request().Context()); err != nil {
			logger.Error("database readiness check failed", "request_id", c.Get("requestID"), "error", err)
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "not_ready"})
		}
		return c.JSON(http.StatusOK, map[string]string{"status": "ready"})
	})
	e.GET("/api/v1", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"name": "benefit-scheme-api", "environment": cfg.Environment})
	})
	e.GET("/api/v1/catalog/schemes", a.publicSchemes)
	loginLimiter := middleware.NewRateLimiterMemoryStoreWithConfig(middleware.RateLimiterMemoryStoreConfig{Rate: 0.2, Burst: 5})
	e.POST("/api/v1/auth/login", a.login, middleware.RateLimiter(loginLimiter))
	e.POST("/api/v1/auth/register", a.register, middleware.RateLimiter(loginLimiter))
	e.GET("/api/v1/auth/me", a.currentAccess, a.authenticate("company", "promoter", "member"))
	e.GET("/api/v1/firm-profile", a.firmProfile, a.authenticate("company", "promoter", "member"))
	e.GET("/api/v1/print-translations", a.listPrintTranslations, a.authenticate("company", "promoter", "member"))

	admin := e.Group("/api/v1", a.authenticate("company"))
	admin.PUT("/firm-profile", a.updateFirmProfile, a.requirePermission("firm_settings.update"))
	admin.PUT("/print-translations", a.updatePrintTranslations, a.requirePermission("firm_settings.update"))
	for _, kind := range []string{"promoters", "members", "schemes"} {
		resource := kind
		admin.GET("/"+resource, a.list(resource), a.requirePermission(resource+".read"))
		admin.POST("/"+resource, a.create(resource), a.requirePermission(resource+".create"))
		admin.PUT("/"+resource+"/:id", a.update(resource), a.requirePermission(resource+".update"))
		admin.DELETE("/"+resource+"/:id", a.deactivate(resource), a.requirePermission(resource+".delete"))
	}
	admin.POST("/enrollments", a.createEnrollment, a.requirePermission("enrollments.create"))
	admin.GET("/enrollments", a.enrollments, a.requirePermission("enrollments.read"))
	admin.PATCH("/enrollments/:id/status", a.updateEnrollmentStatus, a.requirePermission("enrollments.update"))
	admin.POST("/draw-results", a.recordDraw, a.requirePermission("draws.create"))
	admin.POST("/promoter-incentives", a.createIncentive, a.requirePermission("incentives.create"))
	admin.PATCH("/promoter-incentives/:id/status", a.updateIncentiveStatus, a.requirePermission("incentives.update"))
	admin.GET("/reports/:kind", a.report, a.requireReportPermission())
	admin.GET("/audit", a.audit, a.requirePermission("audit.read"))
	if a.logStore != nil {
		admin.GET("/logs", a.listLogs, a.requirePermission("logs.read"))
		admin.DELETE("/logs", a.truncateLogs, a.requirePermission("logs.truncate"))
	}
	admin.GET("/parties", a.listParties, a.requirePermission("parties.read"))
	admin.POST("/parties", a.createParty, a.requirePermission("parties.create"))
	admin.PUT("/parties/:id", a.updateParty, a.requirePermission("parties.update"))
	admin.DELETE("/parties/:id", a.deactivateParty, a.requirePermission("parties.delete"))
	admin.GET("/cash-receipts", a.listCustomerReceipts, a.requirePermission("cash_receipts.read"))
	admin.POST("/cash-receipts", a.recordCustomerReceipt, a.requirePermission("cash_receipts.create"))
	admin.GET("/supplier-payments", a.listSupplierPayments, a.requirePermission("supplier_payments.read"))
	admin.POST("/supplier-payments", a.recordSupplierPayment, a.requirePermission("supplier_payments.create"))
	admin.GET("/financial-entries/:id/receipt", a.financialReceipt, a.requireAnyPermission("cash_receipts.read", "supplier_payments.read"))
	admin.GET("/financial-entries/:id/receipt/pdf", a.financialReceiptPDF, a.requireAnyPermission("cash_receipts.read", "supplier_payments.read"))
	admin.GET("/accounts", a.listAccounts, a.requirePermission("accounts.read"))
	admin.GET("/portal-accounts/:type", a.listPortalAccounts, a.requirePermission("accounts.read"))
	admin.POST("/accounts", a.createAccount, a.requirePermission("accounts.create"))
	admin.PUT("/accounts/:id", a.updateAccount, a.requirePermission("accounts.update"))
	admin.DELETE("/accounts/:id", a.deleteAccount, a.requirePermission("accounts.delete"))
	admin.GET("/roles", a.listRoles, a.requirePermission("roles.read"))
	admin.POST("/roles", a.createRole, a.requirePermission("roles.create"))
	admin.PUT("/roles/:id", a.updateRole, a.requirePermission("roles.update"))
	admin.DELETE("/roles/:id", a.deleteRole, a.requirePermission("roles.delete"))
	admin.GET("/permissions", a.permissions, a.requirePermission("roles.read"))

	staff := e.Group("/api/v1", a.authenticate("company", "promoter"))
	staff.POST("/payments", a.recordPayment, a.requirePermission("payments.create"))
	staff.GET("/payments/:id/receipt", a.receipt, a.requirePermission("payments.read"))
	staff.GET("/payments/:id/receipt/pdf", a.receiptPDF, a.requirePermission("payments.read"))
	staff.GET("/payments/mine", a.paymentsMine, a.requirePermission("payments.read"))
	staff.GET("/enrollments/mine", a.enrollmentsMine, a.requirePermission("enrollments.read"))
	staff.GET("/collections/due", a.dueCollections, a.requirePermission("collections.schedule.read"))
	staff.POST("/members/:memberId/kyc-uploads", a.beginKYCUpload, a.requireAnyPermission("members.create", "members.update"))
	staff.POST("/members/:memberId/kyc-uploads/:slug/parts/url", a.kycPartURL, a.requireAnyPermission("members.create", "members.update"))
	staff.POST("/members/:memberId/kyc-uploads/:slug/complete", a.completeKYCUpload, a.requireAnyPermission("members.create", "members.update"))
	staff.GET("/members/:memberId/kyc-documents", a.listKYCDocuments, a.requirePermission("members.read"))
	staff.GET("/members/:memberId/kyc-documents/:slug/download", a.downloadKYCDocument, a.requirePermission("members.read"))
	promoter := e.Group("/api/v1", a.authenticate("promoter"))
	promoter.GET("/members/mine", a.myMembers, a.requirePermission("members.read"))
	promoter.POST("/members/mine", a.createMyCustomer, a.requirePermission("members.create"))
	promoter.POST("/promoter/enrollments", a.createEnrollment, a.requirePermission("enrollments.create"))
	promoter.GET("/promoter/incentives/mine", a.myIncentives, a.requirePermission("incentives.read"))
	member := e.Group("/api/v1", a.authenticate("member"))
	member.GET("/member/me", a.myMember, a.requirePermission("dashboard.read"))
	member.GET("/member/payments", a.myPayments, a.requirePermission("payments.read"))
	member.GET("/member/payments/:id/receipt", a.receipt, a.requirePermission("payments.read"))
	member.GET("/member/payments/:id/receipt/pdf", a.receiptPDF, a.requirePermission("payments.read"))
	member.GET("/member/enrollments", a.enrollmentsMine, a.requirePermission("enrollments.read"))
	member.PUT("/member/enrollments/:id/frequency", a.setMyPaymentFrequency, a.requirePermission("enrollments.frequency.update"))

	// E-commerce Storefront & Admin routes
	cookieCipher, err := security.NewCookieCipherFromIssuer(tokens)
	if err != nil {
		logger.Error("cookie cipher initialization failed", "error", err)
	}
	ecom := ecommerce.NewModule(service.DB, logger, service, a.s3Client, a.s3Presigner, cfg.S3Bucket, cookieCipher)

	publicStore := e.Group("/api/v1/public/store")
	publicStore.GET("/categories", ecom.HTTP.StoreCategories)
	publicStore.GET("/products", ecom.HTTP.StoreProducts)
	publicStore.GET("/products/:id", ecom.HTTP.StoreProduct)
	publicStore.GET("/cart", ecom.HTTP.GuestGetCart)
	publicStore.PUT("/cart/items", ecom.HTTP.GuestSetCartItem)

	store := e.Group("/api/v1/store", a.authenticate("company", "promoter", "member"), a.requirePermission("ecommerce.store.use"))
	store.GET("/categories", ecom.HTTP.StoreCategories)
	store.GET("/products", ecom.HTTP.StoreProducts)
	store.GET("/products/:id", ecom.HTTP.StoreProduct)
	store.GET("/cart", ecom.HTTP.GetCart)
	store.PUT("/cart/items", ecom.HTTP.SetCartItem)
	store.POST("/cart/merge", ecom.HTTP.MergeGuestCart)
	store.DELETE("/cart", ecom.HTTP.ClearCart)
	store.GET("/scheme-credit", ecom.HTTP.SchemeCredit)
	store.POST("/orders", ecom.HTTP.PlaceOrder)
	store.GET("/orders", ecom.HTTP.MyOrders)
	store.GET("/orders/:id", ecom.HTTP.GetOrder)
	store.POST("/orders/:id/cancel", ecom.HTTP.CancelOrder)
	store.GET("/orders/:id/invoice/pdf", ecom.HTTP.OrderInvoicePDF)
	store.GET("/orders/:id/upi-qr", ecom.HTTP.OrderUPIQR)

	ecomAdmin := e.Group("/api/v1/ecommerce", a.authenticate("company"))
	ecomAdmin.GET("/categories", ecom.HTTP.AdminCategories, a.requireAnyPermission("ecommerce.catalog.read", "ecommerce.catalog.manage"))
	ecomAdmin.POST("/categories", ecom.HTTP.SaveCategory, a.requirePermission("ecommerce.catalog.manage"))
	ecomAdmin.PUT("/categories/:id", ecom.HTTP.SaveCategory, a.requirePermission("ecommerce.catalog.manage"))
	ecomAdmin.GET("/products", ecom.HTTP.AdminProducts, a.requireAnyPermission("ecommerce.catalog.read", "ecommerce.catalog.manage"))
	ecomAdmin.POST("/products", ecom.HTTP.SaveProduct, a.requirePermission("ecommerce.catalog.manage"))
	ecomAdmin.PUT("/products/:id", ecom.HTTP.SaveProduct, a.requirePermission("ecommerce.catalog.manage"))
	ecomAdmin.POST("/skus", ecom.HTTP.SaveSKU, a.requirePermission("ecommerce.catalog.manage"))
	ecomAdmin.PUT("/skus/:id", ecom.HTTP.SaveSKU, a.requirePermission("ecommerce.catalog.manage"))
	ecomAdmin.POST("/products/:id/images/upload-url", ecom.HTTP.BeginImageUpload, a.requirePermission("ecommerce.catalog.manage"))
	ecomAdmin.POST("/products/:id/images", ecom.HTTP.AttachImage, a.requirePermission("ecommerce.catalog.manage"))
	ecomAdmin.DELETE("/images/:imageId", ecom.HTTP.DeleteImage, a.requirePermission("ecommerce.catalog.manage"))
	ecomAdmin.GET("/inventory", ecom.HTTP.ListInventory, a.requireAnyPermission("ecommerce.catalog.read", "ecommerce.inventory.manage"))
	ecomAdmin.POST("/inventory/:skuId/adjust", ecom.HTTP.AdjustStock, a.requirePermission("ecommerce.inventory.manage"))
	ecomAdmin.GET("/orders", ecom.HTTP.AdminOrders, a.requireAnyPermission("ecommerce.orders.read", "ecommerce.orders.manage"))
	ecomAdmin.GET("/orders/:id/invoice/pdf", ecom.HTTP.OrderInvoicePDF, a.requireAnyPermission("ecommerce.orders.read", "ecommerce.orders.manage"))
	ecomAdmin.POST("/orders/:id/confirm-payment", ecom.HTTP.ConfirmPayment, a.requirePermission("ecommerce.orders.manage"))
	ecomAdmin.PATCH("/orders/:id/status", ecom.HTTP.UpdateOrderStatus, a.requirePermission("ecommerce.orders.manage"))
	ecomAdmin.GET("/upi-settings", ecom.HTTP.GetUPISettings, a.requireAnyPermission("ecommerce.orders.read", "ecommerce.orders.manage", "firm_settings.update"))
	ecomAdmin.PUT("/upi-settings", ecom.HTTP.SaveUPISettings, a.requirePermission("firm_settings.update"))
	ecomAdmin.GET("/import/sample", ecom.HTTP.DownloadImportSample, a.requireAnyPermission("ecommerce.catalog.read", "ecommerce.catalog.manage"))
	ecomAdmin.POST("/import", ecom.HTTP.ImportCatalog, a.requirePermission("ecommerce.catalog.manage"))

	e.HTTPErrorHandler = httpErrorHandler(logger)
	return e
}

func (a *API) actor(c *echo.Context) application.Actor {
	claims, _ := c.Get("claims").(*security.AccessClaims)
	requestID, _ := c.Get("requestID").(string)
	actor := application.Actor{RequestID: requestID}
	if claims != nil {
		actor.UserID = claims.Subject
		actor.AccountType = claims.Type()
	}
	return actor
}

func (a *API) authenticate(roles ...string) echo.MiddlewareFunc {
	allowed := map[string]bool{}
	for _, r := range roles {
		allowed[r] = true
	}
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			claims, err := a.requestClaims(c)
			if err != nil {
				return err
			}
			if !allowed[claims.Type()] {
				return echo.NewHTTPError(http.StatusForbidden, "insufficient permissions")
			}
			return next(c)
		}
	}
}

func (a *API) requestClaims(c *echo.Context) (*security.AccessClaims, error) {
	if claims, ok := c.Get("claims").(*security.AccessClaims); ok && claims != nil {
		return claims, nil
	}
	h := strings.TrimSpace(c.Request().Header.Get(echo.HeaderAuthorization))
	if !strings.HasPrefix(h, "Bearer ") {
		return nil, echo.NewHTTPError(http.StatusUnauthorized, "authentication required")
	}
	claims, err := a.tokens.Verify(strings.TrimSpace(strings.TrimPrefix(h, "Bearer ")))
	if err != nil {
		return nil, echo.NewHTTPError(http.StatusUnauthorized, "invalid or expired access token")
	}
	c.Set("claims", claims)
	return claims, nil
}

func (a *API) requirePermission(permission string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			claims, err := a.requestClaims(c)
			if err != nil {
				return err
			}
			allowed, err := a.service.Can(c.Request().Context(), claims.Subject, permission)
			if errors.Is(err, sql.ErrNoRows) {
				return echo.NewHTTPError(http.StatusUnauthorized, "account is inactive")
			}
			if err != nil {
				return err
			}
			if !allowed {
				return echo.NewHTTPError(http.StatusForbidden, "insufficient permissions")
			}
			return next(c)
		}
	}
}

func (a *API) requireAnyPermission(permissions ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			claims, err := a.requestClaims(c)
			if err != nil {
				return err
			}
			var permissionErr error
			for _, permission := range permissions {
				allowed, err := a.service.Can(c.Request().Context(), claims.Subject, permission)
				if errors.Is(err, sql.ErrNoRows) {
					return echo.NewHTTPError(http.StatusUnauthorized, "account is inactive")
				}
				if err != nil {
					permissionErr = err
					continue
				}
				if allowed {
					return next(c)
				}
			}
			if permissionErr != nil {
				return permissionErr
			}
			return echo.NewHTTPError(http.StatusForbidden, "insufficient permissions")
		}
	}
}

func (a *API) requireReportPermission() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if c.Param("kind") == "cashbook" {
				claims, err := a.requestClaims(c)
				if err != nil {
					return err
				}
				for _, permission := range []string{"cash_receipts.read", "supplier_payments.read"} {
					allowed, checkErr := a.service.Can(c.Request().Context(), claims.Subject, permission)
					if errors.Is(checkErr, sql.ErrNoRows) {
						return echo.NewHTTPError(http.StatusUnauthorized, "account is inactive")
					}
					if checkErr != nil {
						return checkErr
					}
					if !allowed {
						return echo.NewHTTPError(http.StatusForbidden, "insufficient permissions")
					}
				}
				return next(c)
			}
			permissions := []string{"reports.read"}
			switch c.Param("kind") {
			case "payments", "daybook":
				permissions = append(permissions, "payments.read")
			case "dues":
				permissions = append(permissions, "enrollments.read")
			case "incentives":
				permissions = append(permissions, "incentives.read")
			case "draw-results":
				permissions = append(permissions, "draws.read")
			case "customer-receipts":
				permissions = append(permissions, "cash_receipts.read")
			case "supplier-payments":
				permissions = append(permissions, "supplier_payments.read")
			case "party-ledger":
				permissions = append(permissions, "parties.read")
			}
			return a.requireAnyPermission(permissions...)(next)(c)
		}
	}
}

func (a *API) currentAccess(c *echo.Context) error {
	claims, err := a.requestClaims(c)
	if err != nil {
		return err
	}
	access, err := a.service.UserAccess(c.Request().Context(), claims.Subject)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return echo.NewHTTPError(http.StatusUnauthorized, "account is inactive")
		}
		return err
	}
	return c.JSON(http.StatusOK, access)
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (a *API) login(c *echo.Context) error {
	var req loginRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request")
	}
	id, hash, accountType, err := a.service.Login(c.Request().Context(), req.Username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return echo.NewHTTPError(http.StatusUnauthorized, "invalid username or password")
		}
		return err
	}
	ok, err := security.VerifyPassword(hash, req.Password)
	if err != nil {
		return err
	}
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid username or password")
	}
	return a.issueLoginResponse(c, id, req.Username, accountType)
}

func (a *API) register(c *echo.Context) error {
	var req struct {
		Name     string `json:"name"`
		Phone    string `json:"phone"`
		Email    string `json:"email"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid registration request")
	}
	if len(req.Password) < 8 {
		return echo.NewHTTPError(http.StatusBadRequest, "password must be at least 8 characters")
	}
	hash, err := security.HashPassword(req.Password)
	if err != nil {
		return err
	}
	id, err := a.service.RegisterCustomer(c.Request().Context(), req.Name, req.Phone, req.Email, req.Username, hash)
	if err != nil {
		return serviceError(err)
	}
	return a.issueLoginResponse(c, id, req.Username, "member")
}

func (a *API) issueLoginResponse(c *echo.Context, id, username, accountType string) error {
	access, err := a.service.UserAccess(c.Request().Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return echo.NewHTTPError(http.StatusUnauthorized, "invalid username or password")
		}
		return err
	}
	minutes := 15
	if _, err := fmt.Sscan(a.config.JWTLifetimeMinutes, &minutes); err != nil || minutes < 1 || minutes > 1440 {
		minutes = 15
	}
	token, err := a.tokens.Issue(id, accountType)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, application.Login{UserID: id, Username: username, AccountType: accountType, Permissions: access.Permissions, IsSuperAdmin: access.IsSuperAdmin, Token: token, ExpiresAt: time.Now().Add(time.Duration(minutes) * time.Minute)})
}

func (a *API) list(kind string) echo.HandlerFunc {
	return func(c *echo.Context) error {
		limit, offset := 100, 0
		var err error
		if raw := c.QueryParam("limit"); raw != "" {
			limit, err = strconv.Atoi(raw)
			if err != nil || limit < 1 || limit > 200 {
				return echo.NewHTTPError(http.StatusBadRequest, "limit must be between 1 and 200")
			}
		}
		if raw := c.QueryParam("offset"); raw != "" {
			offset, err = strconv.Atoi(raw)
			if err != nil || offset < 0 {
				return echo.NewHTTPError(http.StatusBadRequest, "offset must be zero or greater")
			}
		}
		items, err := a.service.List(c.Request().Context(), kind, limit, offset)
		if err != nil {
			return err
		}
		return c.JSON(http.StatusOK, items)
	}
}
func readJSON(c *echo.Context) (json.RawMessage, error) {
	var raw json.RawMessage
	if err := c.Bind(&raw); err != nil {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "invalid JSON body")
	}
	if !json.Valid(raw) {
		return nil, echo.NewHTTPError(http.StatusBadRequest, "invalid JSON body")
	}
	return raw, nil
}
func (a *API) firmProfile(c *echo.Context) error {
	out, err := a.service.FirmProfile(c.Request().Context())
	if err != nil {
		return serviceError(err)
	}
	return c.JSONBlob(http.StatusOK, out)
}
func (a *API) listPortalAccounts(c *echo.Context) error {
	items, err := a.service.ListPortalAccounts(c.Request().Context(), c.Param("type"))
	if err != nil {
		return serviceError(err)
	}
	return c.JSON(http.StatusOK, items)
}
func (a *API) updateFirmProfile(c *echo.Context) error {
	raw, err := readJSON(c)
	if err != nil {
		return err
	}
	out, err := a.service.SaveFirmProfile(c.Request().Context(), a.actor(c), raw)
	if err != nil {
		return serviceError(err)
	}
	return c.JSONBlob(http.StatusOK, out)
}
func (a *API) create(kind string) echo.HandlerFunc {
	return func(c *echo.Context) error {
		raw, err := readJSON(c)
		if err != nil {
			return err
		}
		out, err := a.service.SaveMaster(c.Request().Context(), a.actor(c), kind, "", raw)
		if err != nil {
			return serviceError(err)
		}
		return c.JSONBlob(http.StatusCreated, out)
	}
}
func (a *API) update(kind string) echo.HandlerFunc {
	return func(c *echo.Context) error {
		raw, err := readJSON(c)
		if err != nil {
			return err
		}
		out, err := a.service.SaveMaster(c.Request().Context(), a.actor(c), kind, c.Param("id"), raw)
		if err != nil {
			return serviceError(err)
		}
		return c.JSONBlob(http.StatusOK, out)
	}
}
func (a *API) deactivate(kind string) echo.HandlerFunc {
	return func(c *echo.Context) error {
		if err := a.service.DeactivateMaster(c.Request().Context(), a.actor(c), kind, c.Param("id")); err != nil {
			return serviceError(err)
		}
		return c.NoContent(http.StatusNoContent)
	}
}

func (a *API) recordPayment(c *echo.Context) error {
	var req application.PaymentInput
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid payment")
	}
	out, err := a.service.RecordPayment(c.Request().Context(), a.actor(c), req)
	if err != nil {
		return serviceError(err)
	}
	return c.JSONBlob(http.StatusCreated, out)
}
func (a *API) recordDraw(c *echo.Context) error {
	var req application.DrawInput
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid draw result")
	}
	out, err := a.service.RecordDraw(c.Request().Context(), a.actor(c), req)
	if err != nil {
		return serviceError(err)
	}
	return c.JSONBlob(http.StatusCreated, out)
}

func (a *API) report(c *echo.Context) error {
	from, to := c.QueryParam("from"), c.QueryParam("to")
	if from == "" || to == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "from and to dates are required (YYYY-MM-DD)")
	}
	start, err := time.Parse("2006-01-02", from)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "from must use YYYY-MM-DD")
	}
	end, err := time.Parse("2006-01-02", to)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "to must use YYYY-MM-DD")
	}
	if end.Before(start) || end.Sub(start) > 3*365*24*time.Hour {
		return echo.NewHTTPError(http.StatusBadRequest, "date range must be forward and no longer than three years")
	}
	kind := c.Param("kind")
	if kind == "cashbook" || kind == "customer-receipts" || kind == "supplier-payments" || kind == "party-ledger" {
		items, err := a.service.FinancialReport(c.Request().Context(), kind, from, to, c.QueryParam("partyId"))
		if err != nil {
			return serviceError(err)
		}
		return c.JSON(http.StatusOK, items)
	}
	items, err := a.service.Report(c.Request().Context(), kind, from, to)
	if err != nil {
		return serviceError(err)
	}
	return c.JSON(http.StatusOK, items)
}

func (a *API) receipt(c *echo.Context) error {
	out, err := a.service.Receipt(c.Request().Context(), a.actor(c), c.Param("id"))
	if err != nil {
		return serviceError(err)
	}
	return c.JSONBlob(http.StatusOK, out)
}

func (a *API) receiptPDF(c *echo.Context) error {
	out, err := a.service.Receipt(c.Request().Context(), a.actor(c), c.Param("id"))
	if err != nil {
		return serviceError(err)
	}
	return a.sendReceiptPDF(c, out, false)
}
func (a *API) createEnrollment(c *echo.Context) error {
	var req struct {
		MemberID   string `json:"memberId"`
		SchemeID   string `json:"schemeId"`
		StartMonth string `json:"startMonth"`
		EndsOn     string `json:"endsOn"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid enrollment")
	}
	out, err := a.service.CreateEnrollment(c.Request().Context(), a.actor(c), req.MemberID, req.SchemeID, req.StartMonth, req.EndsOn)
	if err != nil {
		return serviceError(err)
	}
	return c.JSONBlob(http.StatusCreated, out)
}
func (a *API) createMyCustomer(c *echo.Context) error {
	var req struct {
		Name     string `json:"name"`
		Phone    string `json:"phone"`
		Email    string `json:"email"`
		Address  string `json:"address"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid customer")
	}
	out, err := a.service.CreateMyCustomer(c.Request().Context(), a.actor(c), req.Name, req.Phone, req.Email, req.Address, req.Username, req.Password)
	if err != nil {
		return serviceError(err)
	}
	return c.JSONBlob(http.StatusCreated, out)
}
func (a *API) setMyPaymentFrequency(c *echo.Context) error {
	var req struct {
		Frequency string `json:"frequency"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid payment frequency")
	}
	out, err := a.service.SetMyPaymentFrequency(c.Request().Context(), a.actor(c), c.Param("id"), req.Frequency)
	if err != nil {
		return serviceError(err)
	}
	return c.JSONBlob(http.StatusOK, out)
}
func (a *API) updateEnrollmentStatus(c *echo.Context) error {
	var req struct {
		Status string `json:"status"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid status")
	}
	out, err := a.service.UpdateEnrollmentStatus(c.Request().Context(), a.actor(c), c.Param("id"), req.Status)
	if err != nil {
		return serviceError(err)
	}
	return c.JSONBlob(http.StatusOK, out)
}
func (a *API) createIncentive(c *echo.Context) error {
	var req struct {
		PromoterID      string `json:"promoterId"`
		Period          string `json:"period"`
		AmountMinor     int64  `json:"amountMinor"`
		CommissionMinor int64  `json:"commissionMinor"`
		Currency        string `json:"currency"`
		Description     string `json:"description"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid incentive")
	}
	out, err := a.service.CreateIncentive(c.Request().Context(), a.actor(c), req.PromoterID, req.Period, req.AmountMinor, req.CommissionMinor, req.Currency, req.Description)
	if err != nil {
		return serviceError(err)
	}
	return c.JSONBlob(http.StatusCreated, out)
}
func (a *API) updateIncentiveStatus(c *echo.Context) error {
	var req struct {
		Status string `json:"status"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid status")
	}
	out, err := a.service.UpdateIncentiveStatus(c.Request().Context(), a.actor(c), c.Param("id"), req.Status)
	if err != nil {
		return serviceError(err)
	}
	return c.JSONBlob(http.StatusOK, out)
}
func (a *API) audit(c *echo.Context) error {
	limit := 100
	if value := c.QueryParam("limit"); value != "" {
		if _, err := fmt.Sscan(value, &limit); err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "limit must be numeric")
		}
	}
	items, err := a.service.Audit(c.Request().Context(), limit)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, items)
}
func (a *API) myMembers(c *echo.Context) error {
	items, err := a.service.MyMembers(c.Request().Context(), a.actor(c).UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, items)
}
func (a *API) myMember(c *echo.Context) error {
	item, err := a.service.MyMember(c.Request().Context(), a.actor(c).UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "member profile not found")
		}
		return err
	}
	return c.JSONBlob(http.StatusOK, item)
}
func (a *API) myPayments(c *echo.Context) error {
	items, err := a.service.MyPayments(c.Request().Context(), a.actor(c).UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, items)
}
func (a *API) paymentsMine(c *echo.Context) error {
	actor := a.actor(c)
	items, err := a.service.PaymentsFor(c.Request().Context(), actor.AccountType, actor.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, items)
}
func (a *API) enrollments(c *echo.Context) error {
	items, err := a.service.EnrollmentsFor(c.Request().Context(), "company", a.actor(c).UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, items)
}
func (a *API) enrollmentsMine(c *echo.Context) error {
	actor := a.actor(c)
	items, err := a.service.EnrollmentsFor(c.Request().Context(), actor.AccountType, actor.UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, items)
}
func (a *API) dueCollections(c *echo.Context) error {
	page, pageSize := 1, 10
	var err error
	if value := c.QueryParam("page"); value != "" {
		page, err = strconv.Atoi(value)
		if err != nil || page < 1 {
			return echo.NewHTTPError(http.StatusBadRequest, "page must be a positive integer")
		}
	}
	if value := c.QueryParam("pageSize"); value != "" {
		pageSize, err = strconv.Atoi(value)
		if err != nil || pageSize < 1 {
			return echo.NewHTTPError(http.StatusBadRequest, "pageSize must be a positive integer")
		}
	}
	actor := a.actor(c)
	result, err := a.service.DueCollectionsFor(c.Request().Context(), actor.AccountType, actor.UserID, page, pageSize)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}
func (a *API) publicSchemes(c *echo.Context) error {
	items, err := a.service.PublicSchemes(c.Request().Context())
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, items)
}
func (a *API) myIncentives(c *echo.Context) error {
	items, err := a.service.MyIncentives(c.Request().Context(), a.actor(c).UserID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, items)
}

func (a *API) listParties(c *echo.Context) error {
	items, err := a.service.ListParties(c.Request().Context(), c.QueryParam("type"))
	if err != nil {
		return serviceError(err)
	}
	return c.JSON(http.StatusOK, items)
}
func (a *API) createParty(c *echo.Context) error {
	raw, err := readJSON(c)
	if err != nil {
		return err
	}
	out, err := a.service.SaveParty(c.Request().Context(), a.actor(c), "", raw)
	if err != nil {
		return serviceError(err)
	}
	return c.JSONBlob(http.StatusCreated, out)
}
func (a *API) updateParty(c *echo.Context) error {
	raw, err := readJSON(c)
	if err != nil {
		return err
	}
	out, err := a.service.SaveParty(c.Request().Context(), a.actor(c), c.Param("id"), raw)
	if err != nil {
		return serviceError(err)
	}
	return c.JSONBlob(http.StatusOK, out)
}
func (a *API) deactivateParty(c *echo.Context) error {
	if err := a.service.DeactivateParty(c.Request().Context(), a.actor(c), c.Param("id")); err != nil {
		return serviceError(err)
	}
	return c.NoContent(http.StatusNoContent)
}
func (a *API) listCustomerReceipts(c *echo.Context) error {
	items, err := a.service.ListFinancialEntries(c.Request().Context(), "receipt")
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, items)
}
func (a *API) listSupplierPayments(c *echo.Context) error {
	items, err := a.service.ListFinancialEntries(c.Request().Context(), "payment")
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, items)
}
func (a *API) recordCustomerReceipt(c *echo.Context) error {
	var input application.FinancialEntryInput
	if err := c.Bind(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid customer receipt")
	}
	out, err := a.service.RecordFinancialEntry(c.Request().Context(), a.actor(c), "receipt", input)
	if err != nil {
		return serviceError(err)
	}
	return c.JSONBlob(http.StatusCreated, out)
}
func (a *API) recordSupplierPayment(c *echo.Context) error {
	var input application.FinancialEntryInput
	if err := c.Bind(&input); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid supplier payment")
	}
	out, err := a.service.RecordFinancialEntry(c.Request().Context(), a.actor(c), "payment", input)
	if err != nil {
		return serviceError(err)
	}
	return c.JSONBlob(http.StatusCreated, out)
}
func (a *API) financialReceipt(c *echo.Context) error {
	out, err := a.authorizeFinancialReceipt(c)
	if err != nil {
		return err
	}
	return c.JSONBlob(http.StatusOK, out)
}

func (a *API) financialReceiptPDF(c *echo.Context) error {
	out, err := a.authorizeFinancialReceipt(c)
	if err != nil {
		return err
	}
	return a.sendReceiptPDF(c, out, true)
}

func (a *API) authorizeFinancialReceipt(c *echo.Context) (json.RawMessage, error) {
	out, err := a.service.FinancialReceipt(c.Request().Context(), c.Param("id"))
	if err != nil {
		return nil, serviceError(err)
	}
	var entry struct {
		Direction string `json:"direction"`
	}
	if err := json.Unmarshal(out, &entry); err != nil {
		return nil, err
	}
	permission := "cash_receipts.read"
	if entry.Direction == "payment" {
		permission = "supplier_payments.read"
	}
	actor := a.actor(c)
	allowed, err := a.service.Can(c.Request().Context(), actor.UserID, permission)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, echo.NewHTTPError(http.StatusUnauthorized, "account is inactive")
	}
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, echo.NewHTTPError(http.StatusForbidden, "insufficient permissions")
	}
	return out, nil
}

func (a *API) sendReceiptPDF(c *echo.Context, rawEntry json.RawMessage, financial bool) error {
	pdf, filename, err := a.service.RenderReceiptPDF(c.Request().Context(), rawEntry, financial, c.QueryParam("lang"))
	if err != nil {
		return serviceError(err)
	}
	c.Response().Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, filename))
	c.Response().Header().Set("Cache-Control", "no-store")
	return c.Blob(http.StatusOK, "application/pdf", pdf)
}
