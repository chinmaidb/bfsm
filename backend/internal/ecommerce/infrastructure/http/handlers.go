package http

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/skip2/go-qrcode"
	"schemeapp/backend/internal/ecommerce/application"
	"schemeapp/backend/internal/ecommerce/domain"
	"schemeapp/backend/internal/security"
)

const guestCartCookieName = "guest_cart_id"

type Handler struct {
	Service        *application.Service
	CookieCipher   *security.CookieCipher
	CanAdjustStock func(ctx context.Context, userID string) (bool, error)
}

func actorFromContext(c *echo.Context) application.Actor {
	claims, _ := c.Get("claims").(*security.AccessClaims)
	reqID, _ := c.Get("requestID").(string)
	var a application.Actor
	a.RequestID = reqID
	if claims != nil {
		a.UserID = claims.Subject
		a.AccountType = claims.Type()
	}
	return a
}

func mapErr(err error) error {
	switch {
	case errors.Is(err, application.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case errors.Is(err, application.ErrForbidden):
		return echo.NewHTTPError(http.StatusForbidden, err.Error())
	case errors.Is(err, application.ErrConflict):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, application.ErrInvalidInput):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	default:
		return err
	}
}

// --- Storefront ---

func (h Handler) StoreCategories(c *echo.Context) error {
	items, err := h.Service.ListCategories(c.Request().Context(), true)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, items)
}

func (h Handler) StoreProducts(c *echo.Context) error {
	items, err := h.Service.ListProducts(c.Request().Context(), true, c.QueryParam("categoryId"), c.QueryParam("q"))
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, items)
}

func (h Handler) StoreProduct(c *echo.Context) error {
	item, err := h.Service.GetProduct(c.Request().Context(), c.Param("id"))
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, item)
}

func (h Handler) GetCart(c *echo.Context) error {
	cart, err := h.Service.GetCart(c.Request().Context(), actorFromContext(c).UserID)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, cart)
}

func (h Handler) SetCartItem(c *echo.Context) error {
	var req struct {
		SKUID    string `json:"skuId"`
		Quantity int    `json:"quantity"`
	}
	if err := c.Bind(&req); err != nil || req.SKUID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid cart item")
	}
	cart, err := h.Service.SetCartItem(c.Request().Context(), actorFromContext(c).UserID, req.SKUID, req.Quantity)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, cart)
}

func newGuestUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	h := hex.EncodeToString(b)
	return fmt.Sprintf("%s-%s-%s-%s-%s", h[0:8], h[8:12], h[12:16], h[16:20], h[20:32])
}

func (h Handler) readGuestCartID(c *echo.Context) string {
	cookie, err := c.Cookie(guestCartCookieName)
	if err != nil || cookie == nil || cookie.Value == "" || h.CookieCipher == nil {
		return ""
	}
	id, err := h.CookieCipher.Decrypt(cookie.Value)
	if err != nil {
		return ""
	}
	return id
}

func (h Handler) writeGuestCartCookie(c *echo.Context, guestCartID string) error {
	if h.CookieCipher == nil {
		return nil
	}
	enc, err := h.CookieCipher.Encrypt(guestCartID)
	if err != nil {
		return err
	}
	c.SetCookie(&http.Cookie{
		Name:     guestCartCookieName,
		Value:    enc,
		Path:     "/",
		MaxAge:   30 * 24 * 3600,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func (h Handler) clearGuestCartCookie(c *echo.Context) {
	c.SetCookie(&http.Cookie{
		Name:     guestCartCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h Handler) GuestGetCart(c *echo.Context) error {
	guestID := h.readGuestCartID(c)
	cart, err := h.Service.GetGuestCart(c.Request().Context(), guestID)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, cart)
}

func (h Handler) GuestSetCartItem(c *echo.Context) error {
	var req struct {
		SKUID    string `json:"skuId"`
		Quantity int    `json:"quantity"`
	}
	if err := c.Bind(&req); err != nil || req.SKUID == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid cart item")
	}
	guestID := h.readGuestCartID(c)
	if guestID == "" {
		guestID = newGuestUUID()
		if err := h.writeGuestCartCookie(c, guestID); err != nil {
			return err
		}
	}
	cart, err := h.Service.SetGuestCartItem(c.Request().Context(), guestID, req.SKUID, req.Quantity)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, cart)
}

func (h Handler) MergeGuestCart(c *echo.Context) error {
	guestID := h.readGuestCartID(c)
	cart, err := h.Service.MergeGuestCart(c.Request().Context(), guestID, actorFromContext(c).UserID)
	if err != nil {
		return mapErr(err)
	}
	if guestID != "" {
		h.clearGuestCartCookie(c)
	}
	return c.JSON(http.StatusOK, cart)
}

func (h Handler) ClearCart(c *echo.Context) error {
	if err := h.Service.ClearCart(c.Request().Context(), actorFromContext(c).UserID); err != nil {
		return mapErr(err)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h Handler) SchemeCredit(c *echo.Context) error {
	credit, err := h.Service.GetEligibleSchemeCredit(c.Request().Context(), actorFromContext(c).UserID)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, credit)
}

func (h Handler) PlaceOrder(c *echo.Context) error {
	var req application.CheckoutInput
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid checkout payload")
	}
	order, err := h.Service.PlaceOrder(c.Request().Context(), actorFromContext(c), req)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusCreated, order)
}

func (h Handler) MyOrders(c *echo.Context) error {
	orders, err := h.Service.ListMyOrders(c.Request().Context(), actorFromContext(c).UserID)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, orders)
}

func (h Handler) GetOrder(c *echo.Context) error {
	actor := actorFromContext(c)
	isAdmin := actor.AccountType == "company"
	order, err := h.Service.GetOrder(c.Request().Context(), actor, c.Param("id"), isAdmin)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, order)
}

func (h Handler) CancelOrder(c *echo.Context) error {
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.Bind(&req)
	actor := actorFromContext(c)
	isAdmin := actor.AccountType == "company"
	order, err := h.Service.CancelOrder(c.Request().Context(), actor, c.Param("id"), req.Reason, isAdmin)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, order)
}

func (h Handler) OrderInvoicePDF(c *echo.Context) error {
	actor := actorFromContext(c)
	isAdmin := actor.AccountType == "company"
	pdf, filename, err := h.Service.RenderOrderInvoicePDF(c.Request().Context(), actor, c.Param("id"), c.QueryParam("lang"), isAdmin)
	if err != nil {
		return mapErr(err)
	}
	c.Response().Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, filename))
	c.Response().Header().Set("Cache-Control", "no-store")
	return c.Blob(http.StatusOK, "application/pdf", pdf)
}

func (h Handler) OrderUPIQR(c *echo.Context) error {
	actor := actorFromContext(c)
	isAdmin := actor.AccountType == "company"
	order, err := h.Service.GetOrder(c.Request().Context(), actor, c.Param("id"), isAdmin)
	if err != nil {
		return mapErr(err)
	}
	if order.UPIURI == "" {
		return echo.NewHTTPError(http.StatusNotFound, "UPI QR is not available for this order")
	}
	png, err := qrcode.Encode(order.UPIURI, qrcode.Medium, 256)
	if err != nil {
		return err
	}
	c.Response().Header().Set("Cache-Control", "no-store")
	return c.Blob(http.StatusOK, "image/png", png)
}

// --- Admin ---

func (h Handler) AdminCategories(c *echo.Context) error {
	items, err := h.Service.ListCategories(c.Request().Context(), false)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, items)
}

func (h Handler) SaveCategory(c *echo.Context) error {
	var req application.CategoryInput
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid category")
	}
	if id := c.Param("id"); id != "" {
		req.ID = id
	}
	out, err := h.Service.SaveCategory(c.Request().Context(), req)
	if err != nil {
		return mapErr(err)
	}
	status := http.StatusCreated
	if req.ID != "" {
		status = http.StatusOK
	}
	return c.JSON(status, out)
}

func (h Handler) AdminProducts(c *echo.Context) error {
	items, err := h.Service.ListProducts(c.Request().Context(), false, c.QueryParam("categoryId"), c.QueryParam("q"))
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, items)
}

func (h Handler) SaveProduct(c *echo.Context) error {
	var req application.ProductInput
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid product")
	}
	if id := c.Param("id"); id != "" {
		req.ID = id
	}
	out, err := h.Service.SaveProduct(c.Request().Context(), req)
	if err != nil {
		return mapErr(err)
	}
	status := http.StatusCreated
	if req.ID != "" {
		status = http.StatusOK
	}
	return c.JSON(status, out)
}

func (h Handler) SaveSKU(c *echo.Context) error {
	var req application.SKUInput
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid SKU")
	}
	if id := c.Param("id"); id != "" {
		req.ID = id
	}
	out, err := h.Service.SaveSKU(c.Request().Context(), req)
	if err != nil {
		return mapErr(err)
	}
	status := http.StatusCreated
	if req.ID != "" {
		status = http.StatusOK
	}
	return c.JSON(status, out)
}

func (h Handler) BeginImageUpload(c *echo.Context) error {
	var req struct {
		FileName    string `json:"fileName"`
		ContentType string `json:"contentType"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid image upload request")
	}
	out, err := h.Service.BeginProductImageUpload(c.Request().Context(), c.Param("id"), req.FileName, req.ContentType)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, out)
}

func (h Handler) AttachImage(c *echo.Context) error {
	var req struct {
		ObjectKey   string `json:"objectKey"`
		FileName    string `json:"fileName"`
		ContentType string `json:"contentType"`
		SortOrder   int    `json:"sortOrder"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid image metadata")
	}
	out, err := h.Service.AttachProductImage(c.Request().Context(), c.Param("id"), req.ObjectKey, req.FileName, req.ContentType, req.SortOrder)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusCreated, out)
}

func (h Handler) DeleteImage(c *echo.Context) error {
	if err := h.Service.DeleteProductImage(c.Request().Context(), c.Param("imageId")); err != nil {
		return mapErr(err)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h Handler) ListInventory(c *echo.Context) error {
	items, err := h.Service.ListStock(c.Request().Context())
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, items)
}

func (h Handler) AdjustStock(c *echo.Context) error {
	var req struct {
		Delta int `json:"delta"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid stock delta")
	}
	out, err := h.Service.AdjustStock(c.Request().Context(), c.Param("skuId"), req.Delta)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, out)
}

func (h Handler) AdminOrders(c *echo.Context) error {
	items, err := h.Service.ListAllOrders(c.Request().Context(), c.QueryParam("status"))
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, items)
}

func (h Handler) ConfirmPayment(c *echo.Context) error {
	var req struct {
		Reference string `json:"reference"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid payment confirmation")
	}
	out, err := h.Service.ConfirmOrderPayment(c.Request().Context(), c.Param("id"), req.Reference)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, out)
}

func (h Handler) UpdateOrderStatus(c *echo.Context) error {
	var req struct {
		Status string `json:"status"`
	}
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid status")
	}
	out, err := h.Service.UpdateOrderStatus(c.Request().Context(), c.Param("id"), domain.OrderStatus(req.Status))
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, out)
}

func (h Handler) GetUPISettings(c *echo.Context) error {
	out, err := h.Service.GetUPISettings(c.Request().Context())
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, out)
}

func (h Handler) SaveUPISettings(c *echo.Context) error {
	var req application.UPISettings
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid UPI settings")
	}
	out, err := h.Service.SaveUPISettings(c.Request().Context(), actorFromContext(c), req)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, out)
}

func (h Handler) DownloadImportSample(c *echo.Context) error {
	format := c.QueryParam("format")
	if format == "" {
		format = "xlsx"
	}
	data, filename, contentType, err := application.BuildSampleImportFile(format)
	if err != nil {
		return mapErr(err)
	}
	c.Response().Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, filename))
	c.Response().Header().Set("Cache-Control", "no-store")
	return c.Blob(http.StatusOK, contentType, data)
}

func (h Handler) ImportCatalog(c *echo.Context) error {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "file is required")
	}
	f, err := fileHeader.Open()
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "could not open uploaded file")
	}
	defer f.Close()

	rows, err := application.ParseImportFile(fileHeader.Filename, f)
	if err != nil {
		var ve application.ImportValidationError
		if errors.As(err, &ve) {
			return c.JSON(http.StatusBadRequest, map[string]any{
				"message": ve.Error(),
				"errors":  ve.Errors,
			})
		}
		return mapErr(err)
	}

	hasStock := false
	for _, r := range rows {
		if r.InitialStock != nil {
			hasStock = true
			break
		}
	}
	if hasStock && h.CanAdjustStock != nil {
		allowed, err := h.CanAdjustStock(c.Request().Context(), actorFromContext(c).UserID)
		if err != nil {
			return err
		}
		if !allowed {
			return echo.NewHTTPError(http.StatusForbidden, "ecommerce.inventory.manage permission is required to import stock")
		}
	}

	res, err := h.Service.ImportCatalog(c.Request().Context(), rows)
	if err != nil {
		return mapErr(err)
	}
	return c.JSON(http.StatusOK, res)
}
