package application

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"
)

type PrintTranslation struct {
	Key            string `json:"key"`
	English        string `json:"english"`
	DefaultKannada string `json:"defaultKannada"`
	Kannada        string `json:"kannada"`
}

type PrintTranslationInput struct {
	Key     string `json:"key"`
	Kannada string `json:"kannada"`
}

var printTranslationCatalog = []PrintTranslation{
	{Key: "document.receipt", English: "RECEIPT", DefaultKannada: "ರಸೀದಿ"},
	{Key: "document.paymentVoucher", English: "PAYMENT VOUCHER", DefaultKannada: "ಪಾವತಿ ವೌಚರ್"},
	{Key: "document.recordTitle", English: "Payment and contribution record", DefaultKannada: "ಪಾವತಿ ಮತ್ತು ಕೊಡುಗೆ ದಾಖಲೆ"},
	{Key: "document.retain", English: "Please retain this document for your records", DefaultKannada: "ದಯವಿಟ್ಟು ಈ ದಾಖಲೆಯನ್ನು ನಿಮ್ಮ ದಾಖಲೆಗಾಗಿ ಸುರಕ್ಷಿತವಾಗಿರಿಸಿ"},
	{Key: "document.receiptStatement", English: "This receipt confirms the contribution recorded in the scheme ledger.", DefaultKannada: "ಈ ರಸೀದಿಯು ಯೋಜನೆಯ ಲೆಡ್ಜರ್‌ನಲ್ಲಿ ದಾಖಲಾದ ಕೊಡುಗೆಯನ್ನು ದೃಢೀಕರಿಸುತ್ತದೆ."},
	{Key: "document.paymentStatement", English: "This document records an immutable financial ledger entry.", DefaultKannada: "ಈ ದಾಖಲೆಯು ಬದಲಾಯಿಸಲಾಗದ ಹಣಕಾಸು ಲೆಡ್ಜರ್ ನಮೂದನ್ನು ದಾಖಲಿಸುತ್ತದೆ."},
	{Key: "description.schemeContribution", English: "Scheme contribution", DefaultKannada: "ಯೋಜನೆಯ ಕೊಡುಗೆ"},
	{Key: "description.receiptFrom", English: "Receipt from", DefaultKannada: "ಇವರಿಂದ ಸ್ವೀಕೃತಿ"},
	{Key: "description.paymentTo", English: "Payment to", DefaultKannada: "ಇವರಿಗೆ ಪಾವತಿ"},
	{Key: "field.receiptNumber", English: "Receipt No.", DefaultKannada: "ರಸೀದಿ ಸಂಖ್ಯೆ"},
	{Key: "field.voucherNumber", English: "Voucher No.", DefaultKannada: "ವೌಚರ್ ಸಂಖ್ಯೆ"},
	{Key: "field.datePaid", English: "Date paid", DefaultKannada: "ಪಾವತಿ ದಿನಾಂಕ"},
	{Key: "field.member", English: "Member", DefaultKannada: "ಸದಸ್ಯ"},
	{Key: "field.customer", English: "Customer", DefaultKannada: "ಗ್ರಾಹಕ"},
	{Key: "field.supplier", English: "Supplier", DefaultKannada: "ಪೂರೈಕೆದಾರ"},
	{Key: "field.contact", English: "Contact", DefaultKannada: "ಸಂಪರ್ಕ"},
	{Key: "field.memberNumber", English: "Member No.", DefaultKannada: "ಸದಸ್ಯ ಸಂಖ್ಯೆ"},
	{Key: "field.collectedBy", English: "Collected by", DefaultKannada: "ಸಂಗ್ರಹಿಸಿದವರು"},
	{Key: "field.scheme", English: "Scheme", DefaultKannada: "ಯೋಜನೆ"},
	{Key: "field.paymentFrequency", English: "Payment frequency", DefaultKannada: "ಪಾವತಿ ಆವರ್ತನೆ"},
	{Key: "field.schemePeriod", English: "Scheme period", DefaultKannada: "ಯೋಜನೆಯ ಅವಧಿ"},
	{Key: "field.serial", English: "Sr.", DefaultKannada: "ಕ್ರ.ಸಂ."},
	{Key: "field.description", English: "Description", DefaultKannada: "ವಿವರಣೆ"},
	{Key: "field.quantity", English: "Qty", DefaultKannada: "ಪ್ರಮಾಣ"},
	{Key: "field.unitPrice", English: "Unit Price", DefaultKannada: "ಘಟಕದ ಬೆಲೆ"},
	{Key: "field.amount", English: "Amount", DefaultKannada: "ಮೊತ್ತ"},
	{Key: "field.totalPaid", English: "Total paid", DefaultKannada: "ಒಟ್ಟು ಪಾವತಿಸಿದ ಮೊತ್ತ"},
	{Key: "field.totalReceived", English: "Total received", DefaultKannada: "ಒಟ್ಟು ಸ್ವೀಕರಿಸಿದ ಮೊತ್ತ"},
	{Key: "field.paymentMode", English: "Payment mode", DefaultKannada: "ಪಾವತಿ ವಿಧಾನ"},
	{Key: "field.reference", English: "Reference", DefaultKannada: "ಉಲ್ಲೇಖ"},
	{Key: "field.notes", English: "Notes", DefaultKannada: "ಟಿಪ್ಪಣಿಗಳು"},
	{Key: "field.phone", English: "Phone", DefaultKannada: "ದೂರವಾಣಿ"},
	{Key: "field.email", English: "Email", DefaultKannada: "ಇಮೇಲ್"},
	{Key: "field.gstin", English: "GSTIN", DefaultKannada: "GSTIN"},
	{Key: "field.pan", English: "PAN", DefaultKannada: "PAN"},
	{Key: "field.cin", English: "CIN", DefaultKannada: "CIN"},
	{Key: "field.authorizedSignatory", English: "Authorized Signatory", DefaultKannada: "ಅಧಿಕೃತ ಸಹಿದಾರ"},
	{Key: "field.developedBy", English: "Developed by", DefaultKannada: "ಅಭಿವೃದ್ಧಿಪಡಿಸಿದವರು"},
	{Key: "field.with", English: "With", DefaultKannada: "ಸಹಯೋಗ"},
	{Key: "field.customFooter", English: "", DefaultKannada: ""},
	{Key: "payment.cash", English: "Cash", DefaultKannada: "ನಗದು"},
	{Key: "payment.upi", English: "UPI", DefaultKannada: "UPI"},
	{Key: "payment.bankTransfer", English: "Bank transfer", DefaultKannada: "ಬ್ಯಾಂಕ್ ವರ್ಗಾವಣೆ"},
	{Key: "payment.card", English: "Card", DefaultKannada: "ಕಾರ್ಡ್"},
	{Key: "payment.cheque", English: "Cheque", DefaultKannada: "ಚೆಕ್"},
	{Key: "payment.other", English: "Other", DefaultKannada: "ಇತರೆ"},
	{Key: "frequency.daily", English: "Daily", DefaultKannada: "ದೈನಂದಿನ"},
	{Key: "frequency.weekly", English: "Weekly", DefaultKannada: "ವಾರಕ್ಕೊಮ್ಮೆ"},
	{Key: "frequency.biweekly", English: "Every two weeks", DefaultKannada: "ಎರಡು ವಾರಕ್ಕೊಮ್ಮೆ"},
	{Key: "frequency.monthly", English: "Monthly", DefaultKannada: "ಮಾಸಿಕ"},
	{Key: "frequency.quarterly", English: "Quarterly", DefaultKannada: "ತ್ರೈಮಾಸಿಕ"},
}

func PrintTranslationDefaults() []PrintTranslation {
	items := make([]PrintTranslation, len(printTranslationCatalog))
	copy(items, printTranslationCatalog)
	for i := range items {
		items[i].Kannada = items[i].DefaultKannada
	}
	return items
}

func (s *Service) ListPrintTranslations(ctx context.Context) ([]PrintTranslation, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT message_key,kannada_text FROM print_translation_overrides`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	overrides := make(map[string]string)
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		overrides[key] = value
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	items := PrintTranslationDefaults()
	for i := range items {
		if value, ok := overrides[items[i].Key]; ok {
			items[i].Kannada = value
		}
	}
	return items, nil
}

func (s *Service) SavePrintTranslations(ctx context.Context, actor Actor, inputs []PrintTranslationInput) ([]PrintTranslation, error) {
	if len(inputs) == 0 || len(inputs) > len(printTranslationCatalog) {
		return nil, invalid("include between one and the supported number of print translations")
	}
	defaults := make(map[string]PrintTranslation, len(printTranslationCatalog))
	for _, item := range printTranslationCatalog {
		defaults[item.Key] = item
	}
	seen := make(map[string]struct{}, len(inputs))
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	for _, input := range inputs {
		key := strings.TrimSpace(input.Key)
		definition, ok := defaults[key]
		if !ok {
			return nil, invalid("unknown print translation key")
		}
		if _, duplicate := seen[key]; duplicate {
			return nil, invalid("duplicate print translation key")
		}
		seen[key] = struct{}{}
		value := strings.TrimSpace(input.Kannada)
		if !utf8.ValidString(value) || utf8.RuneCountInString(value) > 500 {
			return nil, invalid("Kannada translation must be valid UTF-8 and no longer than 500 characters")
		}
		var beforeValue string
		err = tx.QueryRowContext(ctx, `SELECT kannada_text FROM print_translation_overrides WHERE message_key=$1 FOR UPDATE`, key).Scan(&beforeValue)
		if errors.Is(err, sql.ErrNoRows) {
			beforeValue = definition.DefaultKannada
		} else if err != nil {
			return nil, err
		}
		afterValue := value
		if afterValue == "" {
			afterValue = definition.DefaultKannada
		}
		if beforeValue == afterValue {
			continue
		}
		if afterValue == definition.DefaultKannada {
			if _, err = tx.ExecContext(ctx, `DELETE FROM print_translation_overrides WHERE message_key=$1`, key); err != nil {
				return nil, err
			}
		} else {
			if _, err = tx.ExecContext(ctx, `INSERT INTO print_translation_overrides(message_key,kannada_text,updated_by) VALUES($1,$2,NULLIF($3,'')::uuid) ON CONFLICT(message_key) DO UPDATE SET kannada_text=EXCLUDED.kannada_text,updated_by=EXCLUDED.updated_by,updated_at=now()`, key, value, actor.UserID); err != nil {
				return nil, err
			}
		}
		before, marshalErr := json.Marshal(map[string]string{"key": key, "english": definition.English, "kannada": beforeValue})
		if marshalErr != nil {
			return nil, marshalErr
		}
		after, marshalErr := json.Marshal(map[string]string{"key": key, "english": definition.English, "kannada": afterValue})
		if marshalErr != nil {
			return nil, marshalErr
		}
		if err = writeAudit(ctx, tx, actor, "print_translation_updated", "print_translations", key, before, after); err != nil {
			return nil, err
		}
		if err = writeEvent(ctx, tx, "print.translation_updated.v1", "print_translations", key, after); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return s.ListPrintTranslations(ctx)
}
