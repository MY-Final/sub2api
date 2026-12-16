package domain

import (
	"bytes"
	"encoding/csv"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var ManualCreditCSVHeader = []string{
	"record_id",
	"user_id",
	"username",
	"email",
	"paid_amount",
	"bonus_amount",
	"total_amount",
	"reason",
	"reference",
	"remark",
	"operator_id",
	"operator_username",
	"created_at",
	"status",
	"reversed_at",
	"reversal_reason",
	"reversal_operator_id",
	"reversal_operator_username",
}

var financeCSVUTF8BOM = []byte{0xEF, 0xBB, 0xBF}

func GuardCSVFormula(value string) string {
	trimmed := strings.TrimLeftFunc(value, unicode.IsSpace)
	if trimmed == "" {
		return value
	}
	switch trimmed[0] {
	case '=', '+', '-', '@':
		return "'" + value
	default:
		return value
	}
}

func BuildManualCreditCSV(records []ManualCredit) ([]byte, error) {
	var buffer bytes.Buffer
	buffer.Write(financeCSVUTF8BOM)

	writer := csv.NewWriter(&buffer)
	writer.UseCRLF = true
	if err := writer.Write(ManualCreditCSVHeader); err != nil {
		return nil, err
	}
	for i := range records {
		record := &records[i]
		reversedAt := ""
		if record.ReversedAt != nil {
			reversedAt = record.ReversedAt.UTC().Format(time.RFC3339)
		}
		reversalOperatorID := ""
		if record.ReversalOperatorID != nil {
			reversalOperatorID = strconv.FormatInt(*record.ReversalOperatorID, 10)
		}
		if err := writer.Write([]string{
			strconv.FormatInt(record.ID, 10),
			strconv.FormatInt(record.UserID, 10),
			GuardCSVFormula(record.UserUsername),
			GuardCSVFormula(record.UserEmail),
			FormatFinanceAmount(record.PaidAmount),
			FormatFinanceAmount(record.BonusAmount),
			FormatFinanceAmount(record.TotalAmount()),
			GuardCSVFormula(record.Reason),
			GuardCSVFormula(record.Reference),
			GuardCSVFormula(record.Remark),
			strconv.FormatInt(record.OperatorID, 10),
			GuardCSVFormula(record.OperatorUsername),
			record.CreatedAt.UTC().Format(time.RFC3339),
			record.Status,
			reversedAt,
			GuardCSVFormula(record.ReversalReason),
			reversalOperatorID,
			GuardCSVFormula(record.ReversalOperatorUsername),
		}); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func ManualCreditExportFilename(now time.Time) string {
	return "manual-credits-" + now.UTC().Format("20060102-150405") + ".csv"
}
