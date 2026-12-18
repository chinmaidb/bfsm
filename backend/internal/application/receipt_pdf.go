package application

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type receiptPayload struct {
	ID               string `json:"id"`
	ReceiptNumber    string `json:"receiptNumber"`
	EntryNumber      string `json:"entryNumber"`
	Direction        string `json:"direction"`
	PaidAt           string `json:"paidAt"`
	OccurredAt       string `json:"occurredAt"`
	AmountMinor      int64  `json:"amountMinor"`
	Currency         string `json:"currency"`
	PaymentMethod    string `json:"paymentMethod"`
	Reference        string `json:"reference"`
	Description      string `json:"description"`
	PartyName        string `json:"partyName"`
	PartyPhone       string `json:"partyPhone"`
	MemberNumber     string `json:"memberNumber"`
	MemberName       string `json:"memberName"`
	MemberPhone      string `json:"memberPhone"`
	PromoterName     string `json:"promoterName"`
	SchemeName       string `json:"schemeName"`
	StartMonth       string `json:"startMonth"`
	EndsOn           string `json:"endsOn"`
	PaymentFrequency string `json:"paymentFrequency"`
}

type receiptPDFView struct {
	Lang                string
	IsKannada           bool
	Financial           bool
	SupplierPayment     bool
	DocumentTitle       string
	CompanyName         string
	AddressLine1        string
	AddressLine2        string
	AddressLine3        string
	ContactMetaLine     string
	TaxMetaLine         string
	RecordNumberLabel   string
	RecordNumber        string
	DateLabel           string
	DateText            string
	PartyLabel          string
	PartyName           string
	ContactLabel        string
	Contact             string
	CouponMonthLabel    string
	CouponMonth         string
	SerialLabel         string
	DescriptionLabel    string
	QuantityLabel       string
	UnitPriceLabel      string
	AmountLabel         string
	Description         string
	Amount              string
	ZeroAmount          string
	SubtotalLabel       string
	GSTZeroLabel        string
	TotalLabel          string
	DisclaimerText      string
	PaymentModeLabel    string
	PaymentMode         string
	ReferenceLabel      string
	Reference           string
	NotesLabel          string
	Notes               string
	CustomFooter        string
	AuthorizedSignatory string
}

var receiptHTMLTemplate = template.Must(template.New("receipt").Parse(`<!doctype html>
<html lang="{{.Lang}}">
<head>
<meta charset="utf-8" />
<title>{{.DocumentTitle}} {{.RecordNumber}}</title>
<style>
@page {
  size: A4;
  margin: 14mm 16mm;
}
* {
  box-sizing: border-box;
}
body {
  margin: 0;
  color: #111827;
  background: #ffffff;
  font-family: {{if .IsKannada}}"Noto Sans Kannada", "Nirmala UI", Tunga, sans-serif{{else}}Inter, "Liberation Sans", "DejaVu Sans", Arial, sans-serif{{end}};
  font-size: 12px;
  line-height: 1.45;
}
.receipt {
  width: 100%;
}
.header {
  text-align: center;
  margin-bottom: 20px;
}
.logo-wrap {
  margin: 0 auto 10px;
  text-align: center;
}
h1 {
  margin: 0 0 10px;
  font-size: 18px;
  font-weight: 800;
  letter-spacing: 0.04em;
}
.firm-line {
  margin: 2px 0;
  font-size: 12px;
  color: #1f2937;
}
.meta-grid {
  display: table;
  width: 100%;
  margin-bottom: 14px;
  border-collapse: separate;
  border-spacing: 0 4px;
}
.meta-row {
  display: table-row;
}
.meta-cell {
  display: table-cell;
  width: 55%;
  vertical-align: top;
}
.meta-cell-right {
  display: table-cell;
  width: 45%;
  padding-left: 16px;
  vertical-align: top;
}
.items {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}
.items th,
.items td {
  border: 1px solid #4b5563;
  padding: 7px 8px;
}
.items th {
  font-weight: 700;
  text-align: left;
  background: #ffffff;
}
.text-center {
  text-align: center !important;
}
.text-right {
  text-align: right !important;
}
.total-row td {
  font-weight: 700;
}
.disclaimer {
  margin-top: 8px;
  font-size: 10.5px;
  font-style: italic;
  color: #1f2937;
}
.notes {
  margin-top: 16px;
  font-style: italic;
  font-size: 12px;
}
.notes p {
  margin: 2px 0;
}
.custom-footer {
  margin-top: 14px;
  font-style: italic;
}
.signatory-wrap {
  margin-top: 24px;
  text-align: left;
}
.signatory-title {
  margin: 0;
  font-style: italic;
  font-size: 12px;
}
.signatory-company {
  margin: 2px 0 0;
  font-size: 12px;
  color: #1f2937;
}
</style>
</head>
<body>
<article class="receipt">
  <header class="header">
    <div class="logo-wrap">
      <svg width="64" height="64" viewBox="0 0 64 64" fill="none" xmlns="http://www.w3.org/2000/svg">
        <path d="M29 10L9 32L29 54" stroke="#22272e" stroke-width="4.5" stroke-linecap="square" stroke-linejoin="miter"/>
        <path d="M35 10L55 32L35 54" stroke="#22272e" stroke-width="4.5" stroke-linecap="square" stroke-linejoin="miter"/>
        <rect x="22" y="21" width="4.5" height="22" fill="#84cc16"/>
        <rect x="29.75" y="13" width="4.5" height="38" fill="#84cc16"/>
        <rect x="37.5" y="21" width="4.5" height="22" fill="#84cc16"/>
      </svg>
    </div>
    <h1>{{.DocumentTitle}}</h1>
    <p class="firm-line">{{.CompanyName}}</p>
    {{if .AddressLine1}}<p class="firm-line">{{.AddressLine1}}</p>{{end}}
    {{if .AddressLine2}}<p class="firm-line">{{.AddressLine2}}</p>{{end}}
    {{if .AddressLine3}}<p class="firm-line">{{.AddressLine3}}</p>{{end}}
    {{if .ContactMetaLine}}<p class="firm-line">{{.ContactMetaLine}}</p>{{end}}
    {{if .TaxMetaLine}}<p class="firm-line">{{.TaxMetaLine}}</p>{{end}}
  </header>

  <div class="meta-grid">
    <div class="meta-row">
      <div class="meta-cell">{{.RecordNumberLabel}} {{.RecordNumber}}</div>
      <div class="meta-cell-right">{{.DateLabel}}: {{.DateText}}</div>
    </div>
    <div class="meta-row">
      <div class="meta-cell">{{.PartyLabel}}: {{.PartyName}}</div>
      <div class="meta-cell-right">{{.ContactLabel}}: {{.Contact}}</div>
    </div>
    {{if not .Financial}}
    <div class="meta-row">
      <div class="meta-cell">{{.CouponMonthLabel}}: {{.CouponMonth}}</div>
      <div class="meta-cell-right"></div>
    </div>
    {{end}}
  </div>

  <table class="items">
    <thead>
      <tr>
        <th style="width:42px;">{{.SerialLabel}}</th>
        <th>{{.DescriptionLabel}}</th>
        <th class="text-center" style="width:52px;">{{.QuantityLabel}}</th>
        <th class="text-right" style="width:118px;">{{.UnitPriceLabel}}</th>
        <th class="text-right" style="width:118px;">{{.AmountLabel}}</th>
      </tr>
    </thead>
    <tbody>
      <tr>
        <td>1</td>
        <td>{{.Description}}</td>
        <td class="text-center">1</td>
        <td class="text-right">{{.Amount}}</td>
        <td class="text-right">{{.Amount}}</td>
      </tr>
      <tr>
        <td colspan="4">{{.SubtotalLabel}}</td>
        <td class="text-right">{{.Amount}}</td>
      </tr>
      <tr>
        <td colspan="4">{{.GSTZeroLabel}}</td>
        <td class="text-right">{{.ZeroAmount}}</td>
      </tr>
      <tr class="total-row">
        <td colspan="4">{{.TotalLabel}}</td>
        <td class="text-right">{{.Amount}}</td>
      </tr>
    </tbody>
  </table>

  <p class="disclaimer">{{.DisclaimerText}}</p>

  <div class="notes">
    <p>{{.PaymentModeLabel}}: {{.PaymentMode}}</p>
    {{if .Reference}}<p>{{.ReferenceLabel}}: {{.Reference}}</p>{{end}}
    {{if and .Financial .Notes}}<p>{{.NotesLabel}}: {{.Notes}}</p>{{end}}
  </div>

  {{if .CustomFooter}}<p class="custom-footer">{{.CustomFooter}}</p>{{end}}

  <div class="signatory-wrap">
    <p class="signatory-title">{{.AuthorizedSignatory}}</p>
    <p class="signatory-company">{{.CompanyName}}</p>
  </div>
</article>
</body>
</html>`))

func (s *Service) RenderReceiptPDF(ctx context.Context, rawEntry json.RawMessage, financial bool, lang string) ([]byte, string, error) {
	var entry receiptPayload
	if err := json.Unmarshal(rawEntry, &entry); err != nil {
		return nil, "", err
	}

	var firm FirmProfileInput
	if rawFirm, err := s.FirmProfile(ctx); err == nil && len(rawFirm) > 0 {
		_ = json.Unmarshal(rawFirm, &firm)
	}

	translations, err := s.ListPrintTranslations(ctx)
	if err != nil {
		translations = PrintTranslationDefaults()
	}

	htmlBytes, filename, err := buildReceiptHTML(entry, firm, translations, financial, lang)
	if err != nil {
		return nil, "", err
	}

	pdfBytes, err := htmlToPDF(ctx, htmlBytes)
	if err != nil {
		return nil, "", err
	}
	return pdfBytes, filename, nil
}

func buildReceiptHTML(entry receiptPayload, firm FirmProfileInput, translations []PrintTranslation, financial bool, lang string) ([]byte, string, error) {
	isKannada := strings.EqualFold(strings.TrimSpace(lang), "kn")
	langCode := "en"
	if isKannada {
		langCode = "kn"
	}

	labelMap := make(map[string]PrintTranslation, len(translations))
	for _, item := range translations {
		labelMap[item.Key] = item
	}
	t := func(key string) string {
		item, ok := labelMap[key]
		if !ok {
			return key
		}
		if isKannada && strings.TrimSpace(item.Kannada) != "" {
			return item.Kannada
		}
		return item.English
	}

	supplierPayment := financial && entry.Direction == "payment"
	docTitle := "INVOICE"
	if isKannada {
		docTitle = t("document.receipt")
	}
	if supplierPayment {
		docTitle = t("document.paymentVoucher")
	}

	partyLabel := "Customer Name"
	if isKannada {
		partyLabel = t("field.member")
	}
	partyName := entry.MemberName
	contact := entry.MemberPhone
	recordNumber := entry.ReceiptNumber
	recordedAt := entry.PaidAt
	recordNumberLabel := "Invoice No"
	if isKannada {
		recordNumberLabel = t("field.receiptNumber")
	}
	if financial {
		if supplierPayment {
			partyLabel = t("field.supplier")
			recordNumberLabel = t("field.voucherNumber")
		} else if isKannada {
			partyLabel = t("field.customer")
		}
		partyName = entry.PartyName
		contact = entry.PartyPhone
		recordNumber = entry.EntryNumber
	}

	companyName := strings.TrimSpace(firm.CompanyName)
	if companyName == "" {
		companyName = "BIG DEAL VENTURES PRIVATE LIMITED"
	}

	addressLine1 := strings.TrimSpace(firm.Address)
	var cityPinParts []string
	if c := strings.TrimSpace(firm.City); c != "" {
		cityPinParts = append(cityPinParts, c)
	}
	if p := strings.TrimSpace(firm.PinCode); p != "" {
		cityPinParts = append(cityPinParts, p)
	}
	addressLine2 := strings.Join(cityPinParts, " - ")

	var distStateParts []string
	if d := strings.TrimSpace(firm.District); d != "" {
		distStateParts = append(distStateParts, d)
	}
	if st := strings.TrimSpace(firm.State); st != "" {
		distStateParts = append(distStateParts, st)
	}
	addressLine3 := strings.Join(distStateParts, ", ")

	var contactMeta []string
	if em := strings.TrimSpace(firm.Email); em != "" {
		contactMeta = append(contactMeta, fmt.Sprintf("%s: %s", t("field.email"), em))
	}
	if gs := strings.TrimSpace(firm.GSTIN); gs != "" {
		contactMeta = append(contactMeta, fmt.Sprintf("GST: %s", gs))
	}
	if ph := strings.TrimSpace(firm.Phone); ph != "" {
		contactMeta = append(contactMeta, fmt.Sprintf("%s: %s", t("field.phone"), ph))
	}

	var taxMeta []string
	if pan := strings.TrimSpace(firm.PAN); pan != "" {
		taxMeta = append(taxMeta, fmt.Sprintf("%s: %s", t("field.pan"), pan))
	}
	if cin := strings.TrimSpace(firm.CIN); cin != "" {
		taxMeta = append(taxMeta, fmt.Sprintf("%s: %s", t("field.cin"), cin))
	}

	couponMonth := formatCouponMonth(recordedAt)
	description := strings.TrimSpace(entry.Description)
	if financial {
		if description == "" {
			dirKey := "description.receiptFrom"
			if supplierPayment {
				dirKey = "description.paymentTo"
			}
			description = fmt.Sprintf("%s %s", t(dirKey), safePDFText(partyName))
		}
	} else {
		if couponMonth != "—" && strings.TrimSpace(entry.SchemeName) != "" {
			description = fmt.Sprintf("%s Coupon under %s", couponMonth, strings.TrimSpace(entry.SchemeName))
		} else {
			description = t("description.schemeContribution")
			if strings.TrimSpace(entry.SchemeName) != "" {
				description += " — " + strings.TrimSpace(entry.SchemeName)
			}
		}
	}

	methodMap := map[string]string{
		"cash":          "payment.cash",
		"upi":           "payment.upi",
		"bank_transfer": "payment.bankTransfer",
		"card":          "payment.card",
		"cheque":        "payment.cheque",
	}
	paymentMode := safePDFText(entry.PaymentMethod)
	if key, ok := methodMap[strings.ToLower(strings.TrimSpace(entry.PaymentMethod))]; ok {
		paymentMode = t(key)
	}

	refLabel := "UTR"
	if isKannada {
		refLabel = t("field.reference")
	} else if !strings.EqualFold(strings.TrimSpace(entry.PaymentMethod), "upi") {
		refLabel = t("field.reference")
	}

	disclaimer := "*Coupons sold under loyalty programs are not liable for GST at point of sale. Applicable GST is levied when used against taxable goods/services."
	if financial || isKannada {
		if supplierPayment {
			disclaimer = t("document.paymentStatement")
		} else {
			disclaimer = t("document.receiptStatement")
		}
	}

	customFooter := ""
	if isKannada {
		customFooter = strings.TrimSpace(t("field.customFooter"))
	}

	currency := strings.TrimSpace(entry.Currency)
	if currency == "" {
		currency = "INR"
	}

	view := receiptPDFView{
		Lang:                langCode,
		IsKannada:           isKannada,
		Financial:           financial,
		SupplierPayment:     supplierPayment,
		DocumentTitle:       docTitle,
		CompanyName:         companyName,
		AddressLine1:        addressLine1,
		AddressLine2:        addressLine2,
		AddressLine3:        addressLine3,
		ContactMetaLine:     strings.Join(contactMeta, " | "),
		TaxMetaLine:         strings.Join(taxMeta, " | "),
		RecordNumberLabel:   recordNumberLabel,
		RecordNumber:        safePDFText(recordNumber),
		DateLabel:           pickENOrKN(isKannada, "Date", t("field.datePaid")),
		DateText:            formatISTDateDMY(recordedAt),
		PartyLabel:          partyLabel,
		PartyName:           safePDFText(partyName),
		ContactLabel:        t("field.contact"),
		Contact:             safePDFText(contact),
		CouponMonthLabel:    pickENOrKN(isKannada, "Coupon Purchase Month", "ಕೂಪನ್ ಖರೀದಿ ತಿಂಗಳು"),
		CouponMonth:         couponMonth,
		SerialLabel:         t("field.serial"),
		DescriptionLabel:    t("field.description"),
		QuantityLabel:       t("field.quantity"),
		UnitPriceLabel:      t("field.unitPrice"),
		AmountLabel:         t("field.amount"),
		Description:         description,
		Amount:              formatRsCurrencyMinor(entry.AmountMinor, currency),
		ZeroAmount:          formatRsCurrencyMinor(0, currency),
		SubtotalLabel:       pickENOrKN(isKannada, "Subtotal", "ಉಪಮೊತ್ತ"),
		GSTZeroLabel:        "GST (0%)",
		TotalLabel:          pickENOrKN(isKannada, "Total", t("field.totalReceived")),
		DisclaimerText:      disclaimer,
		PaymentModeLabel:    t("field.paymentMode"),
		PaymentMode:         paymentMode,
		ReferenceLabel:      refLabel,
		Reference:           strings.TrimSpace(entry.Reference),
		NotesLabel:          t("field.notes"),
		Notes:               strings.TrimSpace(entry.Description),
		CustomFooter:        customFooter,
		AuthorizedSignatory: t("field.authorizedSignatory"),
	}

	var buf bytes.Buffer
	if err := receiptHTMLTemplate.Execute(&buf, view); err != nil {
		return nil, "", err
	}

	prefix := "invoice"
	if supplierPayment {
		prefix = "voucher"
	}
	num := sanitizeFilenamePart(recordNumber)
	if num == "" {
		num = sanitizeFilenamePart(entry.ID)
	}
	if num == "" {
		num = "document"
	}
	filename := fmt.Sprintf("%s-%s.pdf", prefix, num)

	return buf.Bytes(), filename, nil
}

func pickENOrKN(isKN bool, en, kn string) string {
	if isKN {
		return kn
	}
	return en
}

func htmlToPDF(ctx context.Context, html []byte) ([]byte, error) {
	pdfCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	cmd := exec.CommandContext(pdfCtx, "weasyprint", "-", "-")
	cmd.Stdin = bytes.NewReader(html)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			errMsg = err.Error()
		}
		return nil, fmt.Errorf("pdf generation failed: %s", errMsg)
	}
	return stdout.Bytes(), nil
}

func safePDFText(v string) string {
	trimmed := strings.TrimSpace(v)
	if trimmed == "" {
		return "—"
	}
	return trimmed
}

func sanitizeFilenamePart(v string) string {
	base := filepath.Base(strings.TrimSpace(v))
	var b strings.Builder
	for _, r := range base {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

var istLocation = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		return time.FixedZone("IST", 5*3600+30*60)
	}
	return loc
}()

func parseReceiptTime(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02 15:04:05",
		"2006-01-02",
	} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.In(istLocation), true
		}
	}
	return time.Time{}, false
}

func formatISTDateDMY(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return "—"
	}
	t, ok := parseReceiptTime(raw)
	if !ok {
		return raw
	}
	return t.Format("02-01-2006")
}

func formatCouponMonth(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return "—"
	}
	t, ok := parseReceiptTime(raw)
	if !ok {
		return "—"
	}
	return t.Format("January - 06")
}

func formatRsCurrencyMinor(minor int64, currency string) string {
	sign := ""
	if minor < 0 {
		sign = "-"
		minor = -minor
	}
	whole := minor / 100
	frac := minor % 100

	wholeStr := formatIndianInt(whole)
	symbol := "Rs."
	if !strings.EqualFold(currency, "INR") {
		symbol = strings.ToUpper(currency) + " "
	}
	return fmt.Sprintf("%s%s%s.%02d", sign, symbol, wholeStr, frac)
}

func formatCurrencyMinor(minor int64, currency string) string {
	return formatRsCurrencyMinor(minor, currency)
}

func formatIndianInt(n int64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	last3 := s[len(s)-3:]
	rest := s[:len(s)-3]
	var groups []string
	for len(rest) > 2 {
		groups = append([]string{rest[len(rest)-2:]}, groups...)
		rest = rest[:len(rest)-2]
	}
	if rest != "" {
		groups = append([]string{rest}, groups...)
	}
	return strings.Join(groups, ",") + "," + last3
}
