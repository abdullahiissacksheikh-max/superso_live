// Package paymentdto — flexible SDK-facing request types.
//
// External SDK clients (Flutter, Android, iOS, React, Laravel, Go, Python, etc.)
// send payloads in different styles. This file provides one flexible type per
// operation that accepts every reasonable field alias and normalises it into the
// canonical internal DTO before it reaches the service layer.
//
// Accepted general aliases
//
//	phone field:      phone | account_no | accountNo | customer_phone | customerPhone
//	reference field:  reference_id | referenceId | invoice_id | invoiceId
//	transaction field: transaction_id | transactionId
//	amount:           JSON string "0.01" OR JSON number 0.01 — both accepted via FlexFloat64
//
// Normalization rule: first non-empty value wins.
package paymentdto

import (
	"fmt"
	"strconv"
)

// ── FlexFloat64 ───────────────────────────────────────────────────────────────

// FlexFloat64 accepts both a JSON number (0.01) and a JSON string ("0.01").
// Many SDK clients (Flutter, mobile apps, PHP backends) serialize numbers as
// strings. This type handles both without requiring the client to change.
type FlexFloat64 float64

// UnmarshalJSON implements json.Unmarshaler.
// Accepts: 0.01  (JSON number)  →  float64(0.01)
//
//	"0.01" (JSON string) →  float64(0.01)
//	null               →  float64(0)
func (f *FlexFloat64) UnmarshalJSON(data []byte) error {
	s := string(data)
	if s == "null" || s == "" {
		*f = 0
		return nil
	}
	// Strip surrounding quotes when the client sends a JSON string.
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fmt.Errorf("amount: cannot parse %s as a number", string(data))
	}
	*f = FlexFloat64(v)
	return nil
}

// Float64 returns the underlying float64 value.
func (f FlexFloat64) Float64() float64 { return float64(f) }

// ── helpers ───────────────────────────────────────────────────────────────────

// coalesceStr returns the first non-empty string from the provided values.
func coalesceStr(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// ── SDK Purchase ──────────────────────────────────────────────────────────────

// SDKPurchaseRequest is the public schema for POST /v1/payment/purchase.
//
// Accepted phone aliases   : phone | account_no | accountNo | customer_phone | customerPhone
// Accepted reference aliases: reference_id | referenceId | invoice_id | invoiceId
// Accepted amount formats  : "0.01" (JSON string) | 0.01 (JSON number)
type SDKPurchaseRequest struct {
	// Order (ARCH-07, T1): a protected database document that supplies the
	// trusted amount and currency; client amount/currency are then ignored.
	Order *OrderRef `json:"order,omitempty"`
	// Phone / wallet number aliases
	Phone              string `json:"phone"`
	AccountNo          string `json:"account_no"`
	AccountNoCamel     string `json:"accountNo"`
	CustomerPhone      string `json:"customer_phone"`
	CustomerPhoneCamel string `json:"customerPhone"`

	// Amount — FlexFloat64 accepts both "0.01" (string) and 0.01 (number).
	Amount FlexFloat64 `json:"amount"`

	Currency string `json:"currency"`

	// Reference / invoice ID aliases
	ReferenceID      string `json:"reference_id"`
	ReferenceIDCamel string `json:"referenceId"`
	InvoiceID        string `json:"invoice_id"`
	InvoiceIDCamel   string `json:"invoiceId"`

	Description string `json:"description"`
}

// Normalize resolves all aliases and converts types into a canonical PurchaseRequest.
// ReferenceID falls back to InvoiceID when absent so callers only need one field.
func (r *SDKPurchaseRequest) Normalize() PurchaseRequest {
	phone := coalesceStr(r.Phone, r.AccountNo, r.AccountNoCamel, r.CustomerPhone, r.CustomerPhoneCamel)
	refID := coalesceStr(r.ReferenceID, r.ReferenceIDCamel, r.InvoiceID, r.InvoiceIDCamel)
	invoiceID := coalesceStr(r.InvoiceID, r.InvoiceIDCamel, r.ReferenceID, r.ReferenceIDCamel)
	return PurchaseRequest{
		Phone:       phone,
		Amount:      r.Amount.Float64(),
		Currency:    r.Currency,
		ReferenceID: refID,
		InvoiceID:   invoiceID,
		Description: r.Description,
	}
}

// ── SDK Reversal ──────────────────────────────────────────────────────────────

// SDKReversalRequest is the public schema for POST /v1/payment/reversal.
//
// Accepted transaction aliases: transaction_id | transactionId
type SDKReversalRequest struct {
	TransactionID      string `json:"transaction_id"`
	TransactionIDCamel string `json:"transactionId"`
	Description        string `json:"description"`
}

// Normalize resolves aliases into a canonical ReversalRequest.
func (r *SDKReversalRequest) Normalize() ReversalRequest {
	return ReversalRequest{
		TransactionID: coalesceStr(r.TransactionID, r.TransactionIDCamel),
		Description:   r.Description,
	}
}

// ── SDK Preauthorize ──────────────────────────────────────────────────────────

// SDKPreauthorizeRequest is the public schema for POST /v1/payment/preauthorize.
//
// Accepted phone aliases   : phone | account_no | accountNo | customer_phone | customerPhone
// Accepted reference aliases: reference_id | referenceId
// Accepted amount formats  : "0.01" (JSON string) | 0.01 (JSON number)
type SDKPreauthorizeRequest struct {
	// Order (ARCH-07, T1): a protected database document that supplies the
	// trusted amount and currency; client amount/currency are then ignored.
	Order              *OrderRef   `json:"order,omitempty"`
	Phone              string      `json:"phone"`
	AccountNo          string      `json:"account_no"`
	AccountNoCamel     string      `json:"accountNo"`
	CustomerPhone      string      `json:"customer_phone"`
	CustomerPhoneCamel string      `json:"customerPhone"`
	Amount             FlexFloat64 `json:"amount"`
	Currency           string      `json:"currency"`
	ReferenceID        string      `json:"reference_id"`
	ReferenceIDCamel   string      `json:"referenceId"`
	Description        string      `json:"description"`
}

// Normalize resolves aliases into a canonical PreauthorizeRequest.
func (r *SDKPreauthorizeRequest) Normalize() PreauthorizeRequest {
	phone := coalesceStr(r.Phone, r.AccountNo, r.AccountNoCamel, r.CustomerPhone, r.CustomerPhoneCamel)
	return PreauthorizeRequest{
		Phone:       phone,
		Amount:      r.Amount.Float64(),
		Currency:    r.Currency,
		ReferenceID: coalesceStr(r.ReferenceID, r.ReferenceIDCamel),
		Description: r.Description,
	}
}

// ── SDK Commit ────────────────────────────────────────────────────────────────

// SDKCommitRequest is the public schema for POST /v1/payment/commit.
//
// Accepted transaction aliases: transaction_id | transactionId
type SDKCommitRequest struct {
	TransactionID      string `json:"transaction_id"`
	TransactionIDCamel string `json:"transactionId"`
	Description        string `json:"description"`
}

// Normalize resolves aliases into a canonical CommitRequest.
func (r *SDKCommitRequest) Normalize() CommitRequest {
	return CommitRequest{
		TransactionID: coalesceStr(r.TransactionID, r.TransactionIDCamel),
		Description:   r.Description,
	}
}

// ── SDK Cancel ────────────────────────────────────────────────────────────────

// SDKCancelRequest is the public schema for POST /v1/payment/cancel.
//
// Accepted transaction aliases: transaction_id | transactionId
type SDKCancelRequest struct {
	TransactionID      string `json:"transaction_id"`
	TransactionIDCamel string `json:"transactionId"`
	Description        string `json:"description"`
}

// Normalize resolves aliases into a canonical CancelRequest.
func (r *SDKCancelRequest) Normalize() CancelRequest {
	return CancelRequest{
		TransactionID: coalesceStr(r.TransactionID, r.TransactionIDCamel),
		Description:   r.Description,
	}
}

// ── SDK HPP Purchase ──────────────────────────────────────────────────────────

// SDKHPPPurchaseRequest is the public schema for POST /v1/payment/hpp/purchase.
//
// Accepted phone aliases   : phone | account_no | accountNo | customer_phone | customerPhone
// Accepted reference aliases: reference_id | referenceId | invoice_id | invoiceId
// Accepted amount formats  : "0.01" (JSON string) | 0.01 (JSON number)
type SDKHPPPurchaseRequest struct {
	// Order (ARCH-07, T1): a protected database document that supplies the
	// trusted amount and currency; client amount/currency are then ignored.
	Order              *OrderRef   `json:"order,omitempty"`
	Phone              string      `json:"phone"`
	AccountNo          string      `json:"account_no"`
	AccountNoCamel     string      `json:"accountNo"`
	CustomerPhone      string      `json:"customer_phone"`
	CustomerPhoneCamel string      `json:"customerPhone"`
	Amount             FlexFloat64 `json:"amount"`
	Currency           string      `json:"currency"`
	ReferenceID        string      `json:"reference_id"`
	ReferenceIDCamel   string      `json:"referenceId"`
	InvoiceID          string      `json:"invoice_id"`
	InvoiceIDCamel     string      `json:"invoiceId"`
	Description        string      `json:"description"`
	SuccessCallbackURL string      `json:"success_callback_url"`
	FailureCallbackURL string      `json:"failure_callback_url"`
}

// Normalize resolves aliases into a canonical HPPPurchaseRequest.
func (r *SDKHPPPurchaseRequest) Normalize() HPPPurchaseRequest {
	phone := coalesceStr(r.Phone, r.AccountNo, r.AccountNoCamel, r.CustomerPhone, r.CustomerPhoneCamel)
	refID := coalesceStr(r.ReferenceID, r.ReferenceIDCamel, r.InvoiceID, r.InvoiceIDCamel)
	return HPPPurchaseRequest{
		Phone:              phone,
		Amount:             r.Amount.Float64(),
		Currency:           r.Currency,
		ReferenceID:        refID,
		Description:        r.Description,
		SuccessCallbackURL: r.SuccessCallbackURL,
		FailureCallbackURL: r.FailureCallbackURL,
	}
}

// ── SDK Refund ────────────────────────────────────────────────────────────────

// SDKRefundRequest is the public schema for POST /v1/payment/refund.
//
// Accepted transaction aliases: transaction_id | transactionId
// Accepted reference aliases  : reference_id | referenceId
// Accepted amount formats     : "0.01" (JSON string) | 0.01 (JSON number)
type SDKRefundRequest struct {
	TransactionID      string      `json:"transaction_id"`
	TransactionIDCamel string      `json:"transactionId"`
	ReferenceID        string      `json:"reference_id"`
	ReferenceIDCamel   string      `json:"referenceId"`
	Amount             FlexFloat64 `json:"amount"`
	Description        string      `json:"description"`
}

// Normalize resolves aliases into a canonical RefundRequest.
func (r *SDKRefundRequest) Normalize() RefundRequest {
	return RefundRequest{
		TransactionID: coalesceStr(r.TransactionID, r.TransactionIDCamel),
		ReferenceID:   coalesceStr(r.ReferenceID, r.ReferenceIDCamel),
		Amount:        r.Amount.Float64(),
		Description:   r.Description,
	}
}

// OrderRef points to a database document holding a trusted amount.
type OrderRef struct {
	Collection string `json:"collection"`
	DocID      string `json:"doc_id"`
}
