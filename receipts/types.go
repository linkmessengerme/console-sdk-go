// Package receipts contains the merchant online-receipts API contract.
// Int64 values (minor currency units) use decimal strings on the wire and are
// plain int64 in Go. Responses never contain the recipient phone.
package receipts

import "time"

// Kind is the receipt kind.
type Kind string

const (
	KindUnspecified Kind = "RECEIPT_KIND_UNSPECIFIED"
	KindSale        Kind = "RECEIPT_KIND_SALE"
	KindRefund      Kind = "RECEIPT_KIND_REFUND"
	KindInvoice     Kind = "RECEIPT_KIND_INVOICE"
)

// PaymentMethod describes how the receipt was or will be paid.
type PaymentMethod string

const (
	PaymentUnspecified PaymentMethod = "PAYMENT_METHOD_UNSPECIFIED"
	PaymentCashCourier PaymentMethod = "PAYMENT_METHOD_CASH_COURIER"
	PaymentCardCourier PaymentMethod = "PAYMENT_METHOD_CARD_COURIER"
	PaymentCardOnline  PaymentMethod = "PAYMENT_METHOD_CARD_ONLINE"
	PaymentLinkBalance PaymentMethod = "PAYMENT_METHOD_LINK_BALANCE"
)

// Result codes as they appear on the wire (the "result" field of a refusal).
const (
	CreateResultOK                  = "CREATE_RECEIPT_RESULT_CODE_OK"
	CreateResultIdempotencyConflict = "CREATE_RECEIPT_RESULT_CODE_IDEMPOTENCY_CONFLICT"
	CreateResultRecipientNotFound   = "CREATE_RECEIPT_RESULT_CODE_RECIPIENT_NOT_FOUND"
	CreateResultRecipientLimit      = "CREATE_RECEIPT_RESULT_CODE_RECIPIENT_LIMIT"
	CreateResultMerchantNotEnabled  = "CREATE_RECEIPT_RESULT_CODE_MERCHANT_NOT_ENABLED"
	CreateResultPhoneSendNotAllowed = "CREATE_RECEIPT_RESULT_CODE_PHONE_SEND_NOT_ALLOWED"
	CreateResultMiniappNotInProject = "CREATE_RECEIPT_RESULT_CODE_MINIAPP_NOT_IN_PROJECT"
	CreateResultInvalidTotals       = "CREATE_RECEIPT_RESULT_CODE_INVALID_TOTALS"
	CreateResultRefNotFound         = "CREATE_RECEIPT_RESULT_CODE_REF_NOT_FOUND"
	CreateResultRefundExceedsTotal  = "CREATE_RECEIPT_RESULT_CODE_REFUND_EXCEEDS_TOTAL"
	CreateResultSenderNotReady      = "CREATE_RECEIPT_RESULT_CODE_SENDER_NOT_READY"
	MarkPaidResultOK                = "MARK_INVOICE_PAID_RESULT_CODE_OK"
	MarkPaidResultNotFound          = "MARK_INVOICE_PAID_RESULT_CODE_NOT_FOUND"
	MarkPaidResultNotInvoice        = "MARK_INVOICE_PAID_RESULT_CODE_NOT_INVOICE"
	MarkPaidResultInvoiceClosed     = "MARK_INVOICE_PAID_RESULT_CODE_INVOICE_CLOSED"
	CancelResultOK                  = "CANCEL_INVOICE_RESULT_CODE_OK"
	CancelResultNotFound            = "CANCEL_INVOICE_RESULT_CODE_NOT_FOUND"
	CancelResultNotInvoice          = "CANCEL_INVOICE_RESULT_CODE_NOT_INVOICE"
	CancelResultInvoiceClosed       = "CANCEL_INVOICE_RESULT_CODE_INVOICE_CLOSED"
)

// MiniappSubject addresses a recipient by Mini App id and the verified subject.
type MiniappSubject struct {
	AppID string `json:"app_id"`
	Sub   string `json:"sub"`
}

// Line is one receipt line. UnitPrice and Amount are minor units.
type Line struct {
	Name      string  `json:"name"`
	Pack      string  `json:"pack,omitempty"`
	Qty       float64 `json:"qty"`
	UnitPrice int64   `json:"unit_price,string"`
	Amount    int64   `json:"amount,string"`
}

// PaymentInfo is how the receipt is or was paid.
type PaymentInfo struct {
	Method PaymentMethod `json:"method"`
	Label  string        `json:"label,omitempty"`
}

// CreateRequest creates a receipt. Set exactly one of Phone (E.164, only for
// merchants allowed to send by phone) or MiniappSubject for SALE and INVOICE;
// a REFUND goes to the recipient of the original receipt and ignores both.
// Amounts are minor units. Total is optional with Lines (it must equal
// sum(lines)+DeliveryFee-Discount) and required without them.
type CreateRequest struct {
	ExternalID     string          `json:"external_id,omitempty"`
	Kind           Kind            `json:"kind"`
	Phone          string          `json:"phone,omitempty"`
	MiniappSubject *MiniappSubject `json:"miniapp_subject,omitempty"`
	Number         string          `json:"number,omitempty"`
	// Currency is the ISO 4217 code in upper case, for example USD. Required.
	Currency string `json:"currency"`
	// Locale is the BCP 47 language tag of the receipt text, for example en-US. Required.
	Locale       string       `json:"locale"`
	Lines        []Line       `json:"lines,omitempty"`
	DeliveryFee  int64        `json:"delivery_fee,string,omitempty"`
	Discount     int64        `json:"discount,string,omitempty"`
	Payment      *PaymentInfo `json:"payment,omitempty"`
	Purpose      string       `json:"purpose,omitempty"`
	RefReceiptID string       `json:"ref_receipt_id,omitempty"`
	DueAt        *time.Time   `json:"due_at,omitempty"`
	Total        *int64       `json:"total,string,omitempty"`
}

// MarkPaidRequest marks an invoice paid. Set exactly one of ReceiptID or ExternalID.
// A nil PaidAt means now. The operation is idempotent by state.
type MarkPaidRequest struct {
	ReceiptID  string       `json:"receipt_id,omitempty"`
	ExternalID string       `json:"external_id,omitempty"`
	Payment    *PaymentInfo `json:"payment,omitempty"`
	PaidAt     *time.Time   `json:"paid_at,omitempty"`
}

// CancelRequest cancels an invoice. Set exactly one of ReceiptID or ExternalID.
// The operation is idempotent by state.
type CancelRequest struct {
	ReceiptID  string `json:"receipt_id,omitempty"`
	ExternalID string `json:"external_id,omitempty"`
	Reason     string `json:"reason,omitempty"`
}

// ReceiptRef is the short view returned by the write routes.
type ReceiptRef struct {
	ID     string `json:"id"`
	Number string `json:"number"`
	Kind   Kind   `json:"kind"`
	// State is paid | awaiting | cancelled | expired | declined | refunded.
	State    string `json:"state"`
	Revision uint32 `json:"revision"`
	// DeliveryStatus is pending | awaiting_consent | queued | sent | delivered | read | failed.
	DeliveryStatus string `json:"delivery_status"`
	// VerifyURL is empty for test receipts.
	VerifyURL string     `json:"verify_url"`
	IssuedAt  *time.Time `json:"issued_at,omitempty"`
}

// Receipt is the merchant's read view of a receipt.
type Receipt struct {
	ID             string `json:"id"`
	ExternalID     string `json:"external_id"`
	Number         string `json:"number"`
	Kind           Kind   `json:"kind"`
	State          string `json:"state"`
	Revision       uint32 `json:"revision"`
	DeliveryStatus string `json:"delivery_status"`
	// DeliveryError says why delivery failed (for example PRICE_NOT_SET,
	// VAS_REJECTED); empty otherwise.
	DeliveryError string     `json:"delivery_error"`
	VerifyURL     string     `json:"verify_url"`
	IssuedAt      *time.Time `json:"issued_at,omitempty"`
	Currency      string     `json:"currency"`
	Total         int64      `json:"total,string"`
	RefundedTotal int64      `json:"refunded_total,string"`
	DueAt         *time.Time `json:"due_at,omitempty"`
	PaidAt        *time.Time `json:"paid_at,omitempty"`
	Lines         []Line     `json:"lines"`
}
