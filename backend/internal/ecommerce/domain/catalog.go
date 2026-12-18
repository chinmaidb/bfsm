package domain

import (
	"errors"
	"strings"
)

var (
	ErrInvalidCategoryName = errors.New("category name is required")
	ErrInvalidProductName  = errors.New("product name is required")
	ErrInvalidSKU          = errors.New("SKU code, title, and positive price are required")
)

type Category struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	Active      bool   `json:"active"`
}

func NewCategory(name, slug, description string, active bool) (Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Category{}, ErrInvalidCategoryName
	}
	slug = strings.TrimSpace(slug)
	if slug == "" {
		slug = slugify(name)
	}
	return Category{
		Name:        name,
		Slug:        slug,
		Description: strings.TrimSpace(description),
		Active:      active,
	}, nil
}

type Product struct {
	ID           string         `json:"id"`
	CategoryID   string         `json:"categoryId,omitempty"`
	CategoryName string         `json:"categoryName,omitempty"`
	Name         string         `json:"name"`
	Slug         string         `json:"slug"`
	Description  string         `json:"description"`
	HSNCode      string         `json:"hsnCode"`
	GSTRateBps   GSTRateBps     `json:"gstRateBps"`
	GSTInclusive bool           `json:"gstInclusive"`
	Active       bool           `json:"active"`
	SKUs         []SKU          `json:"skus,omitempty"`
	Images       []ProductImage `json:"images,omitempty"`
}

func NewProduct(categoryID, name, slug, description, hsnCode string, gstBps int, gstInclusive, active bool) (Product, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Product{}, ErrInvalidProductName
	}
	rate, err := NewGSTRateBps(gstBps)
	if err != nil {
		return Product{}, err
	}
	slug = strings.TrimSpace(slug)
	if slug == "" {
		slug = slugify(name)
	}
	return Product{
		CategoryID:   strings.TrimSpace(categoryID),
		Name:         name,
		Slug:         slug,
		Description:  strings.TrimSpace(description),
		HSNCode:      strings.TrimSpace(hsnCode),
		GSTRateBps:   rate,
		GSTInclusive: gstInclusive,
		Active:       active,
	}, nil
}

type SKU struct {
	ID         string `json:"id"`
	ProductID  string `json:"productId"`
	SKUCode    string `json:"skuCode"`
	Title      string `json:"title"`
	PriceMinor int64  `json:"priceMinor"`
	Currency   string `json:"currency"`
	Active     bool   `json:"active"`
	Available  int    `json:"available"`
}

func NewSKU(productID, skuCode, title string, priceMinor int64, currency string, active bool) (SKU, error) {
	skuCode = strings.ToUpper(strings.TrimSpace(skuCode))
	title = strings.TrimSpace(title)
	if skuCode == "" || title == "" || priceMinor <= 0 {
		return SKU{}, ErrInvalidSKU
	}
	cur := strings.ToUpper(strings.TrimSpace(currency))
	if cur == "" {
		cur = "INR"
	}
	return SKU{
		ProductID:  strings.TrimSpace(productID),
		SKUCode:    skuCode,
		Title:      title,
		PriceMinor: priceMinor,
		Currency:   cur,
		Active:     active,
	}, nil
}

type ProductImage struct {
	ID          string `json:"id"`
	ProductID   string `json:"productId"`
	ObjectKey   string `json:"objectKey"`
	FileName    string `json:"fileName"`
	ContentType string `json:"contentType"`
	SortOrder   int    `json:"sortOrder"`
	URL         string `json:"url,omitempty"`
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}
