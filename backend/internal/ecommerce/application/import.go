package application

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
	"schemeapp/backend/internal/ecommerce/domain"
)

type ImportCatalogRow struct {
	RowNumber          int    `json:"rowNumber"`
	CategoryName       string `json:"categoryName"`
	ProductName        string `json:"productName"`
	ProductDescription string `json:"productDescription"`
	HSNCode            string `json:"hsnCode"`
	GSTRatePct         int    `json:"gstRatePct"`
	GSTInclusive       bool   `json:"gstInclusive"`
	SKUCode            string `json:"skuCode"`
	SKUTitle           string `json:"skuTitle"`
	PriceMinor         int64  `json:"priceMinor"`
	InitialStock       *int   `json:"initialStock,omitempty"`
	Active             bool   `json:"active"`
}

type ImportRowError struct {
	Row     int    `json:"row"`
	Message string `json:"message"`
}

type ImportValidationError struct {
	Errors []ImportRowError `json:"errors"`
}

func (e ImportValidationError) Error() string {
	if len(e.Errors) == 0 {
		return "import validation failed"
	}
	return fmt.Sprintf("row %d: %s", e.Errors[0].Row, e.Errors[0].Message)
}

type ImportResult struct {
	TotalRows         int `json:"totalRows"`
	CategoriesCreated int `json:"categoriesCreated"`
	ProductsUpserted  int `json:"productsUpserted"`
	SKUsUpserted      int `json:"skusUpserted"`
	StockAdjusted     int `json:"stockAdjusted"`
}

var importHeaders = []string{
	"category_name",
	"product_name",
	"product_description",
	"hsn_code",
	"gst_rate_pct",
	"gst_inclusive",
	"sku_code",
	"sku_title",
	"price_rupees",
	"initial_stock",
	"active",
}

func BuildSampleImportFile(format string) ([]byte, string, string, error) {
	sampleRows := [][]string{
		importHeaders,
		{"Gold & Silver", "24K Gold Coin", "999.9 purity hallmarked gold coin", "7118", "3", "true", "GOLD-1G", "1 Gram Coin", "7850.00", "25", "true"},
		{"Gold & Silver", "24K Gold Coin", "999.9 purity hallmarked gold coin", "7118", "3", "true", "GOLD-5G", "5 Gram Coin", "39000.00", "10", "true"},
		{"Home Appliances", "Mixer Grinder", "750W 3-jar stainless steel mixer", "8509", "18", "true", "MIX-750", "750W Standard", "3499.00", "15", "true"},
	}
	// Note: valid GST slabs in domain are 0, 5, 12, 18, 28 — use 5% in sample for Gold & Silver so sample file imports cleanly out of the box!
	sampleRows[1][4] = "5"
	sampleRows[2][4] = "5"

	switch strings.ToLower(strings.TrimSpace(format)) {
	case "csv":
		var buf bytes.Buffer
		w := csv.NewWriter(&buf)
		if err := w.WriteAll(sampleRows); err != nil {
			return nil, "", "", err
		}
		w.Flush()
		return buf.Bytes(), "ecommerce-import-sample.csv", "text/csv; charset=utf-8", w.Error()
	case "xlsx", "":
		f := excelize.NewFile()
		defer func() { _ = f.Close() }()
		sheet := f.GetSheetName(0)
		_ = f.SetSheetName(sheet, "Catalog")
		for rIdx, row := range sampleRows {
			for cIdx, val := range row {
				cell, _ := excelize.CoordinatesToCellName(cIdx+1, rIdx+1)
				_ = f.SetCellValue("Catalog", cell, val)
			}
		}
		var buf bytes.Buffer
		if err := f.Write(&buf); err != nil {
			return nil, "", "", err
		}
		return buf.Bytes(), "ecommerce-import-sample.xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", nil
	default:
		return nil, "", "", fmt.Errorf("%w: format must be xlsx or csv", ErrInvalidInput)
	}
}

func ParseImportFile(filename string, r io.Reader) ([]ImportCatalogRow, error) {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filename)))
	var rawRows [][]string
	switch ext {
	case ".csv":
		cr := csv.NewReader(r)
		cr.TrimLeadingSpace = true
		rows, err := cr.ReadAll()
		if err != nil {
			return nil, fmt.Errorf("%w: invalid CSV: %v", ErrInvalidInput, err)
		}
		rawRows = rows
	case ".xlsx":
		f, err := excelize.OpenReader(r)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid XLSX: %v", ErrInvalidInput, err)
		}
		defer func() { _ = f.Close() }()
		sheets := f.GetSheetList()
		if len(sheets) == 0 {
			return nil, fmt.Errorf("%w: workbook has no sheets", ErrInvalidInput)
		}
		rows, err := f.GetRows(sheets[0])
		if err != nil {
			return nil, fmt.Errorf("%w: read sheet: %v", ErrInvalidInput, err)
		}
		rawRows = rows
	default:
		return nil, fmt.Errorf("%w: only .xlsx and .csv files are supported", ErrInvalidInput)
	}

	if len(rawRows) < 2 {
		return nil, fmt.Errorf("%w: file must contain a header row and at least one data row", ErrInvalidInput)
	}

	colIdx := make(map[string]int)
	for idx, h := range rawRows[0] {
		key := strings.ToLower(strings.TrimSpace(h))
		if key != "" {
			colIdx[key] = idx
		}
	}
	for _, required := range []string{"product_name", "sku_code", "sku_title", "price_rupees"} {
		if _, ok := colIdx[required]; !ok {
			return nil, fmt.Errorf("%w: missing required column %q", ErrInvalidInput, required)
		}
	}

	cell := func(row []string, name string) string {
		idx, ok := colIdx[name]
		if !ok || idx >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[idx])
	}

	var parsed []ImportCatalogRow
	var errs []ImportRowError
	for i := 1; i < len(rawRows); i++ {
		row := rawRows[i]
		if isEmptyRow(row) {
			continue
		}
		rowNum := i + 1
		prodName := cell(row, "product_name")
		skuCode := strings.ToUpper(cell(row, "sku_code"))
		skuTitle := cell(row, "sku_title")
		priceStr := cell(row, "price_rupees")
		if prodName == "" {
			errs = append(errs, ImportRowError{Row: rowNum, Message: "product_name is required"})
			continue
		}
		if skuCode == "" {
			errs = append(errs, ImportRowError{Row: rowNum, Message: "sku_code is required"})
			continue
		}
		if skuTitle == "" {
			errs = append(errs, ImportRowError{Row: rowNum, Message: "sku_title is required"})
			continue
		}
		priceRupees, err := strconv.ParseFloat(strings.ReplaceAll(priceStr, ",", ""), 64)
		if err != nil || priceRupees <= 0 {
			errs = append(errs, ImportRowError{Row: rowNum, Message: "price_rupees must be a positive number"})
			continue
		}
		priceMinor := int64(math.Round(priceRupees * 100))

		gstPct := 0
		if g := cell(row, "gst_rate_pct"); g != "" {
			v, err := strconv.Atoi(g)
			if err != nil {
				errs = append(errs, ImportRowError{Row: rowNum, Message: "gst_rate_pct must be 0, 5, 12, 18, or 28"})
				continue
			}
			gstPct = v
		}
		if _, err := domain.NewGSTRateBps(gstPct * 100); err != nil {
			errs = append(errs, ImportRowError{Row: rowNum, Message: "gst_rate_pct must be 0, 5, 12, 18, or 28"})
			continue
		}

		gstIncl := true
		if gi := strings.ToLower(cell(row, "gst_inclusive")); gi != "" {
			gstIncl = gi == "true" || gi == "1" || gi == "yes"
		}

		active := true
		if ac := strings.ToLower(cell(row, "active")); ac != "" {
			active = ac == "true" || ac == "1" || ac == "yes"
		}

		var initStock *int
		if st := cell(row, "initial_stock"); st != "" {
			v, err := strconv.Atoi(st)
			if err != nil || v < 0 {
				errs = append(errs, ImportRowError{Row: rowNum, Message: "initial_stock must be a non-negative integer"})
				continue
			}
			initStock = &v
		}

		parsed = append(parsed, ImportCatalogRow{
			RowNumber:          rowNum,
			CategoryName:       cell(row, "category_name"),
			ProductName:        prodName,
			ProductDescription: cell(row, "product_description"),
			HSNCode:            cell(row, "hsn_code"),
			GSTRatePct:         gstPct,
			GSTInclusive:       gstIncl,
			SKUCode:            skuCode,
			SKUTitle:           skuTitle,
			PriceMinor:         priceMinor,
			InitialStock:       initStock,
			Active:             active,
		})
	}
	if len(errs) > 0 {
		return nil, fmt.Errorf("%w: %w", ErrInvalidInput, ImportValidationError{Errors: errs})
	}
	if len(parsed) == 0 {
		return nil, fmt.Errorf("%w: no non-empty rows found", ErrInvalidInput)
	}
	return parsed, nil
}

func isEmptyRow(row []string) bool {
	for _, c := range row {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

func (s *Service) ImportCatalog(ctx context.Context, rows []ImportCatalogRow) (ImportResult, error) {
	var res ImportResult
	res.TotalRows = len(rows)

	err := s.UoW.WithinTx(ctx, func(txCtx context.Context) error {
		catCache := make(map[string]domain.Category)
		prodCache := make(map[string]domain.Product)
		now := s.now()

		for _, row := range rows {
			var catID string
			if row.CategoryName != "" {
				cat, err := domain.NewCategory(row.CategoryName, "", "", true)
				if err != nil {
					return fmt.Errorf("%w: row %d: %v", ErrInvalidInput, row.RowNumber, err)
				}
				if cached, ok := catCache[cat.Slug]; ok {
					catID = cached.ID
				} else {
					savedCat, created, err := s.Catalog.UpsertCategoryBySlug(txCtx, cat)
					if err != nil {
						return err
					}
					if created {
						res.CategoriesCreated++
					}
					catCache[savedCat.Slug] = savedCat
					catID = savedCat.ID
				}
			}

			prod, err := domain.NewProduct(catID, row.ProductName, "", row.ProductDescription, row.HSNCode, row.GSTRatePct*100, row.GSTInclusive, row.Active)
			if err != nil {
				return fmt.Errorf("%w: row %d: %v", ErrInvalidInput, row.RowNumber, err)
			}
			var prodID string
			if cached, ok := prodCache[prod.Slug]; ok {
				prodID = cached.ID
			} else {
				savedProd, err := s.Catalog.UpsertProductBySlug(txCtx, prod)
				if err != nil {
					return err
				}
				res.ProductsUpserted++
				prodCache[savedProd.Slug] = savedProd
				prodID = savedProd.ID
			}

			sku, err := domain.NewSKU(prodID, row.SKUCode, row.SKUTitle, row.PriceMinor, "INR", row.Active)
			if err != nil {
				return fmt.Errorf("%w: row %d: %v", ErrInvalidInput, row.RowNumber, err)
			}
			savedSKU, _, err := s.Catalog.UpsertSKUByCode(txCtx, sku)
			if err != nil {
				return err
			}
			res.SKUsUpserted++

			if row.InitialStock != nil {
				stock, err := s.Inventory.GetForUpdate(txCtx, savedSKU.ID)
				if errors.Is(err, ErrNotFound) {
					stock = &domain.StockItem{SKUID: savedSKU.ID}
				} else if err != nil {
					return err
				}
				delta := *row.InitialStock - stock.OnHand
				if delta != 0 {
					if err := stock.Adjust(delta, now); err != nil {
						return fmt.Errorf("%w: row %d (%s): %v", ErrInvalidInput, row.RowNumber, row.SKUCode, err)
					}
					if err := s.Inventory.Save(txCtx, stock); err != nil {
						return err
					}
					if err := s.Outbox.Append(txCtx, stock.PullEvents()...); err != nil {
						return err
					}
					res.StockAdjusted++
				}
			}
		}
		return nil
	})
	return res, err
}
