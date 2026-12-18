package pdf

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"os/exec"
	"strings"
	"time"

	legacyapp "schemeapp/backend/internal/application"
	"schemeapp/backend/internal/ecommerce/domain"
)

type InvoiceRenderer struct {
	Legacy *legacyapp.Service
}

type invoiceItemView struct {
	Index          int
	SKUCode        string
	ProductName    string
	SKUTitle       string
	HSNCode        string
	Quantity       int
	UnitPrice      string
	GSTRate        string
	Tax            string
	LineTotal      string
}

type invoiceView struct {
	Lang              string
	IsKannada         bool
	Title             string
	CompanyName       string
	FirmAddress       string
	FirmPhone         string
	FirmEmail         string
	FirmGSTIN         string
	FirmPAN           string
	FirmCIN           string
	OrderNumber       string
	PlacedAt          string
	Status            string
	PaymentStatus     string
	PaymentMethod     string
	PaymentReference  string
	ShippingName      string
	ShippingPhone     string
	ShippingAddress   string
	Subtotal          string
	CGST              string
	SGST              string
	Tax               string
	Total             string
	SchemeCredit      string
	HasSchemeCredit   bool
	Payable           string
	Items             []invoiceItemView
	AuthorizedSign    string
	OrderNumberLabel  string
	DateLabel         string
	CustomerLabel     string
	AddressLabel      string
	HSNLabel          string
	QtyLabel          string
	UnitPriceLabel    string
	GSTLabel          string
	TaxLabel          string
	AmountLabel       string
	SubtotalLabel     string
	TotalLabel        string
	SchemeCreditLabel string
	PayableLabel      string
	PaymentModeLabel  string
	ReferenceLabel    string
}

var invoiceTmpl = template.Must(template.New("invoice").Parse(`<!doctype html>
<html lang="{{.Lang}}">
<head>
<meta charset="utf-8" />
<title>{{.Title}} {{.OrderNumber}}</title>
<style>
@page { size: A4; margin: 14mm 16mm; }
* { box-sizing: border-box; }
body {
  margin: 0; color: #0f172a; background: #fff; font-size: 12px; line-height: 1.45;
  font-family: {{if .IsKannada}}"Noto Sans Kannada", sans-serif{{else}}Inter, "Liberation Sans", Arial, sans-serif{{end}};
}
.header { text-align: center; margin-bottom: 20px; }
.logo { width: 48px; height: 48px; margin: 0 auto 10px; border-radius: 12px; background: #020617; color: #a3e635; font-size: 18px; font-weight: 900; line-height: 48px; }
h1 { margin: 0; font-size: 20px; font-weight: 800; letter-spacing: 0.03em; }
h2 { margin: 8px 0 3px; font-size: 15px; font-weight: 700; }
.sub { margin: 2px 0; font-size: 11px; color: #475569; }
.meta { display: table; width: 100%; margin-bottom: 16px; border: 1px solid #cbd5e1; border-radius: 6px; padding: 10px; }
.meta-row { display: table-row; }
.meta-cell { display: table-cell; width: 50%; padding: 3px 8px; vertical-align: top; }
table.items { width: 100%; border-collapse: collapse; margin-top: 8px; }
table.items th, table.items td { border: 1px solid #64748b; padding: 6px 7px; }
table.items thead tr { background: #f1f5f9; }
.r { text-align: right; }
.c { text-align: center; }
.totals { margin-top: 14px; width: 280px; margin-left: auto; border-collapse: collapse; }
.totals td { padding: 4px 8px; border-bottom: 1px solid #e2e8f0; }
.totals tr.grand td { font-weight: 800; font-size: 13px; border-top: 2px solid #0f172a; border-bottom: 2px solid #0f172a; }
.sign { margin-top: 40px; text-align: right; }
.sign-box { display: inline-block; min-width: 200px; text-align: center; }
.sign-line { height: 36px; border-bottom: 1px solid #94a3b8; margin-bottom: 6px; }
</style>
</head>
<body>
<header class="header">
  <div class="logo">BS</div>
  <h1>{{.Title}}</h1>
  <h2>{{.CompanyName}}</h2>
  {{if .FirmAddress}}<p class="sub">{{.FirmAddress}}</p>{{end}}
  {{if .FirmPhone}}<p class="sub">{{.FirmPhone}}{{if .FirmEmail}} · {{.FirmEmail}}{{end}}</p>{{end}}
  {{if .FirmGSTIN}}<p class="sub">GSTIN: {{.FirmGSTIN}}</p>{{end}}
  {{if or .FirmPAN .FirmCIN}}<p class="sub">{{if .FirmPAN}}PAN: {{.FirmPAN}}{{end}}{{if and .FirmPAN .FirmCIN}} · {{end}}{{if .FirmCIN}}CIN: {{.FirmCIN}}{{end}}</p>{{end}}
</header>

<div class="meta">
  <div class="meta-row">
    <div class="meta-cell"><strong>{{.OrderNumberLabel}}:</strong> {{.OrderNumber}}</div>
    <div class="meta-cell"><strong>{{.DateLabel}}:</strong> {{.PlacedAt}}</div>
  </div>
  <div class="meta-row">
    <div class="meta-cell"><strong>{{.CustomerLabel}}:</strong> {{.ShippingName}} ({{.ShippingPhone}})</div>
    <div class="meta-cell"><strong>{{.PaymentModeLabel}}:</strong> {{.PaymentMethod}} ({{.PaymentStatus}})</div>
  </div>
  <div class="meta-row">
    <div class="meta-cell"><strong>{{.AddressLabel}}:</strong> {{.ShippingAddress}}</div>
    <div class="meta-cell">{{if .PaymentReference}}<strong>{{.ReferenceLabel}}:</strong> {{.PaymentReference}}{{end}}</div>
  </div>
</div>

<table class="items">
  <thead>
    <tr>
      <th style="width:32px;">#</th>
      <th>Item</th>
      <th style="width:68px;">{{.HSNLabel}}</th>
      <th class="c" style="width:42px;">{{.QtyLabel}}</th>
      <th class="r" style="width:86px;">{{.UnitPriceLabel}}</th>
      <th class="c" style="width:52px;">{{.GSTLabel}}</th>
      <th class="r" style="width:76px;">{{.TaxLabel}}</th>
      <th class="r" style="width:92px;">{{.AmountLabel}}</th>
    </tr>
  </thead>
  <tbody>
    {{range .Items}}
    <tr>
      <td>{{.Index}}</td>
      <td><strong>{{.ProductName}}</strong><br><span style="color:#475569;font-size:10.5px;">{{.SKUTitle}} ({{.SKUCode}})</span></td>
      <td>{{.HSNCode}}</td>
      <td class="c">{{.Quantity}}</td>
      <td class="r">{{.UnitPrice}}</td>
      <td class="c">{{.GSTRate}}</td>
      <td class="r">{{.Tax}}</td>
      <td class="r">{{.LineTotal}}</td>
    </tr>
    {{end}}
  </tbody>
</table>

<table class="totals">
  <tr><td>{{.SubtotalLabel}}</td><td class="r">{{.Subtotal}}</td></tr>
  <tr><td>CGST</td><td class="r">{{.CGST}}</td></tr>
  <tr><td>SGST</td><td class="r">{{.SGST}}</td></tr>
  <tr><td>{{.TaxLabel}}</td><td class="r">{{.Tax}}</td></tr>
  <tr><td><strong>{{.TotalLabel}}</strong></td><td class="r"><strong>{{.Total}}</strong></td></tr>
  {{if .HasSchemeCredit}}<tr><td>{{.SchemeCreditLabel}}</td><td class="r">-{{.SchemeCredit}}</td></tr>{{end}}
  <tr class="grand"><td>{{.PayableLabel}}</td><td class="r">{{.Payable}}</td></tr>
</table>

<div class="sign">
  <div class="sign-box">
    <div class="sign-line"></div>
    <p style="margin:0;font-weight:600;">{{.AuthorizedSign}}</p>
    <p style="margin:2px 0 0;color:#475569;">{{.CompanyName}}</p>
  </div>
</div>
</body>
</html>`))

func (r InvoiceRenderer) RenderOrderInvoicePDF(ctx context.Context, order *domain.Order, lang string) ([]byte, string, error) {
	isKN := strings.EqualFold(strings.TrimSpace(lang), "kn")
	langCode := "en"
	if isKN {
		langCode = "kn"
	}

	var firm legacyapp.FirmProfileInput
	if r.Legacy != nil {
		if raw, err := r.Legacy.FirmProfile(ctx); err == nil && len(raw) > 0 {
			_ = json.Unmarshal(raw, &firm)
		}
	}
	company := strings.TrimSpace(firm.CompanyName)
	if company == "" {
		company = "BIG DEAL VENTURES PRIVATE LIMITED"
	}
	var addr []string
	for _, p := range []string{firm.Address, firm.City, firm.District, firm.State, firm.PinCode} {
		if strings.TrimSpace(p) != "" {
			addr = append(addr, strings.TrimSpace(p))
		}
	}

	loc, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		loc = time.FixedZone("IST", 5*3600+30*60)
	}

	items := make([]invoiceItemView, len(order.Items))
	for i, it := range order.Items {
		up, _ := domain.NewMoney(it.UnitPriceMinor, order.Currency)
		tx, _ := domain.NewMoney(it.TaxMinor, order.Currency)
		lt, _ := domain.NewMoney(it.LineTotalMinor, order.Currency)
		hsn := it.HSNCode
		if hsn == "" {
			hsn = "—"
		}
		items[i] = invoiceItemView{
			Index:       i + 1,
			SKUCode:     it.SKUCode,
			ProductName: it.ProductName,
			SKUTitle:    it.SKUTitle,
			HSNCode:     hsn,
			Quantity:    it.Quantity,
			UnitPrice:   up.Format(),
			GSTRate:     fmt.Sprintf("%d%%", int(it.GSTRateBps)/100),
			Tax:         tx.Format(),
			LineTotal:   lt.Format(),
		}
	}

	cgstMinor, sgstMinor := domain.SplitCGSTSGST(order.TaxMinor)
	subM, _ := domain.NewMoney(order.SubtotalMinor, order.Currency)
	cgstM, _ := domain.NewMoney(cgstMinor, order.Currency)
	sgstM, _ := domain.NewMoney(sgstMinor, order.Currency)
	taxM, _ := domain.NewMoney(order.TaxMinor, order.Currency)
	totM, _ := domain.NewMoney(order.TotalMinor, order.Currency)
	scM, _ := domain.NewMoney(order.SchemeCreditMinor, order.Currency)
	payM, _ := domain.NewMoney(order.PayableMinor, order.Currency)

	view := invoiceView{
		Lang:              langCode,
		IsKannada:         isKN,
		Title:             pickLabel(isKN, "TAX INVOICE", "ತೆರಿಗೆ ಇನ್‌ವಾಯ್ಸ್"),
		CompanyName:       company,
		FirmAddress:       strings.Join(addr, ", "),
		FirmPhone:         firm.Phone,
		FirmEmail:         firm.Email,
		FirmGSTIN:         firm.GSTIN,
		FirmPAN:           firm.PAN,
		FirmCIN:           firm.CIN,
		OrderNumber:       order.OrderNumber,
		PlacedAt:          order.PlacedAt.In(loc).Format("02 Jan 2006, 3:04 pm"),
		Status:            string(order.Status),
		PaymentStatus:     string(order.PaymentStatus),
		PaymentMethod:     strings.ToUpper(strings.ReplaceAll(string(order.PaymentMethod), "_", " ")),
		PaymentReference:  order.PaymentReference,
		ShippingName:      order.ShippingName,
		ShippingPhone:     order.ShippingPhone,
		ShippingAddress:   order.ShippingAddress,
		Subtotal:          subM.Format(),
		CGST:              cgstM.Format(),
		SGST:              sgstM.Format(),
		Tax:               taxM.Format(),
		Total:             totM.Format(),
		SchemeCredit:      scM.Format(),
		HasSchemeCredit:   order.SchemeCreditMinor > 0,
		Payable:           payM.Format(),
		Items:             items,
		AuthorizedSign:    pickLabel(isKN, "Authorized Signatory", "ಅಧಿಕೃತ ಸಹಿದಾರ"),
		OrderNumberLabel:  pickLabel(isKN, "Invoice / Order No.", "ಆರ್ಡರ್ ಸಂಖ್ಯೆ"),
		DateLabel:         pickLabel(isKN, "Date", "ದಿನಾಂಕ"),
		CustomerLabel:     pickLabel(isKN, "Billed To", "ಗ್ರಾಹಕರು"),
		AddressLabel:      pickLabel(isKN, "Address", "ವಿಳಾಸ"),
		HSNLabel:          "HSN",
		QtyLabel:          pickLabel(isKN, "Qty", "ಪ್ರಮಾಣ"),
		UnitPriceLabel:    pickLabel(isKN, "Rate", "ದರ"),
		GSTLabel:          "GST",
		TaxLabel:          pickLabel(isKN, "Tax", "ತೆರಿಗೆ"),
		AmountLabel:       pickLabel(isKN, "Amount", "ಮೊತ್ತ"),
		SubtotalLabel:     pickLabel(isKN, "Taxable Value", "ತೆರಿಗೆಗೆ ಒಳಪಡುವ ಮೊತ್ತ"),
		TotalLabel:        pickLabel(isKN, "Invoice Total", "ಒಟ್ಟು ಮೊತ್ತ"),
		SchemeCreditLabel: pickLabel(isKN, "Scheme Credit", "ಯೋಜನೆ ಕ್ರೆಡಿಟ್"),
		PayableLabel:      pickLabel(isKN, "Net Payable", "ಪಾವತಿಸಬೇಕಾದ ಮೊತ್ತ"),
		PaymentModeLabel:  pickLabel(isKN, "Payment Mode", "ಪಾವತಿ ವಿಧಾನ"),
		ReferenceLabel:    pickLabel(isKN, "Reference", "ಉಲ್ಲೇಖ"),
	}

	var htmlBuf bytes.Buffer
	if err := invoiceTmpl.Execute(&htmlBuf, view); err != nil {
		return nil, "", err
	}

	pdfCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(pdfCtx, "weasyprint", "-", "-")
	cmd.Stdin = &htmlBuf
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, "", fmt.Errorf("invoice pdf failed: %s", strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), fmt.Sprintf("invoice-%s.pdf", order.OrderNumber), nil
}

func pickLabel(isKN bool, en, kn string) string {
	if isKN {
		return kn
	}
	return en
}
