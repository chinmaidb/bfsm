package application

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestFormatCurrencyMinor(t *testing.T) {
	cases := []struct {
		minor    int64
		currency string
		want     string
	}{
		{0, "INR", "Rs.0.00"},
		{500, "INR", "Rs.5.00"},
		{150000, "INR", "Rs.1,500.00"},
		{123456789, "INR", "Rs.12,34,567.89"},
		{-25050, "INR", "-Rs.250.50"},
		{1000, "USD", "USD 10.00"},
	}
	for _, tc := range cases {
		if got := formatCurrencyMinor(tc.minor, tc.currency); got != tc.want {
			t.Errorf("formatCurrencyMinor(%d, %q) = %q, want %q", tc.minor, tc.currency, got, tc.want)
		}
	}
}

func TestBuildReceiptHTMLAndPDF(t *testing.T) {
	entry := receiptPayload{
		ID:               "pay-123",
		ReceiptNumber:    "RCP-2026-0001",
		PaidAt:           "2026-12-18T02:23:41Z",
		AmountMinor:      250000,
		Currency:         "INR",
		PaymentMethod:    "upi",
		Reference:        "UPI-998877",
		MemberNumber:     "MEM-01",
		MemberName:       "Asha Rao",
		MemberPhone:      "9876543210",
		PromoterName:     "Kiran",
		SchemeName:       "Gold Plan",
		StartMonth:       "2026-01-01",
		EndsOn:           "2026-12-31",
		PaymentFrequency: "monthly",
	}
	firm := FirmProfileInput{
		CompanyName: "BIG DEAL VENTURES PRIVATE LIMITED",
		Address:     "12 MG Road",
		City:        "Bengaluru",
		State:       "Karnataka",
		PinCode:     "560001",
		Phone:       "080-1234567",
		GSTIN:       "29AAAAA0000A1Z5",
	}

	htmlEN, filenameEN, err := buildReceiptHTML(entry, firm, PrintTranslationDefaults(), false, "en")
	if err != nil {
		t.Fatalf("buildReceiptHTML(en) error: %v", err)
	}
	if filenameEN != "invoice-RCP-2026-0001.pdf" {
		t.Errorf("unexpected filename: %q", filenameEN)
	}
	if !strings.Contains(string(htmlEN), "INVOICE") || !strings.Contains(string(htmlEN), "Rs.2,500.00") {
		t.Errorf("english HTML missing expected content")
	}

	htmlKN, filenameKN, err := buildReceiptHTML(entry, firm, PrintTranslationDefaults(), false, "kn")
	if err != nil {
		t.Fatalf("buildReceiptHTML(kn) error: %v", err)
	}
	if filenameKN != "invoice-RCP-2026-0001.pdf" {
		t.Errorf("unexpected kannada filename: %q", filenameKN)
	}
	if !strings.Contains(string(htmlKN), "ರಸೀದಿ") {
		t.Errorf("kannada HTML missing translated title")
	}

	pdfBytes, err := htmlToPDF(context.Background(), htmlKN)
	if err != nil {
		t.Fatalf("htmlToPDF(kn) error: %v", err)
	}
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		t.Errorf("expected PDF header, got %q", pdfBytes[:min(len(pdfBytes), 16)])
	}

	voucher := receiptPayload{
		ID:            "fin-1",
		EntryNumber:   "VCH-100",
		Direction:     "payment",
		OccurredAt:    "2026-12-18T02:23:41Z",
		AmountMinor:   500000,
		Currency:      "INR",
		PaymentMethod: "bank_transfer",
		PartyName:     "Apex Suppliers",
		PartyPhone:    "9900112233",
		Description:   "Office supplies",
	}
	htmlVoucher, filenameVoucher, err := buildReceiptHTML(voucher, firm, PrintTranslationDefaults(), true, "en")
	if err != nil {
		t.Fatalf("buildReceiptHTML(voucher) error: %v", err)
	}
	if filenameVoucher != "voucher-VCH-100.pdf" {
		t.Errorf("unexpected voucher filename: %q", filenameVoucher)
	}
	if !strings.Contains(string(htmlVoucher), "PAYMENT VOUCHER") || !strings.Contains(string(htmlVoucher), "Office supplies") {
		t.Errorf("voucher HTML missing expected content")
	}
}
