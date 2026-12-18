package application

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestBuildAndParseSampleImportFiles(t *testing.T) {
	for _, format := range []string{"csv", "xlsx"} {
		data, filename, _, err := BuildSampleImportFile(format)
		if err != nil {
			t.Fatalf("BuildSampleImportFile(%s): %v", format, err)
		}
		rows, err := ParseImportFile(filename, bytes.NewReader(data))
		if err != nil {
			t.Fatalf("ParseImportFile(%s): %v", format, err)
		}
		if len(rows) != 3 {
			t.Fatalf("expected 3 sample rows for %s, got %d", format, len(rows))
		}
		if rows[0].SKUCode != "GOLD-1G" || rows[0].PriceMinor != 785000 || *rows[0].InitialStock != 25 {
			t.Fatalf("unexpected parsed row 0 for %s: %+v", format, rows[0])
		}
	}
}

func TestParseImportFileValidationErrors(t *testing.T) {
	badCSV := strings.Join([]string{
		"category_name,product_name,product_description,hsn_code,gst_rate_pct,gst_inclusive,sku_code,sku_title,price_rupees,initial_stock,active",
		"Cat,Prod,Desc,7118,7,true,SKU1,Title,100.00,5,true",
	}, "\n")
	_, err := ParseImportFile("bad.csv", strings.NewReader(badCSV))
	if err == nil {
		t.Fatalf("expected validation error for invalid GST 7%%")
	}
	var ve ImportValidationError
	if !errors.As(err, &ve) || len(ve.Errors) != 1 || ve.Errors[0].Row != 2 {
		t.Fatalf("expected ImportValidationError on row 2, got %v", err)
	}
}
