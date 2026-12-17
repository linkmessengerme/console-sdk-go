package receipts

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/linkmessengerme/console-sdk-go/internal/idempotency"
	"github.com/linkmessengerme/console-sdk-go/internal/transport"
)

// Scope is the OAuth scope the receipts API requires.
const Scope = "receipts"

const basePath = "/sdk/v1/receipts"

var (
	currencyRe = regexp.MustCompile(`^[A-Z]{3}$`)
	localeRe   = regexp.MustCompile(`^[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8})*$`)
)

// maxKeyLen is the gateway limit for the Idempotency-Key header.
const maxKeyLen = 128

var (
	ErrNilClient       = errors.New("link: receipts client is nil")
	ErrInvalidRequest  = errors.New("link: invalid receipts request")
	ErrInvalidResponse = errors.New("link: invalid receipts response")
	ErrInvalidIdemKey  = errors.New("link: invalid Idempotency-Key")

	// Create refusals.
	ErrIdempotencyConflict = errors.New("link: receipt idempotency conflict")
	ErrRecipientNotFound   = errors.New("link: receipt recipient not found")
	ErrRecipientLimit      = errors.New("link: receipt recipient limit reached")
	ErrMerchantNotEnabled  = errors.New("link: merchant is not enabled for receipts")
	ErrPhoneSendNotAllowed = errors.New("link: sending receipts by phone is not allowed")
	ErrMiniappNotInProject = errors.New("link: mini app is not in the project")
	ErrInvalidTotals       = errors.New("link: receipt totals do not add up")
	ErrRefNotFound         = errors.New("link: referenced receipt not found")
	ErrRefundExceedsTotal  = errors.New("link: refund exceeds the receipt total")
	ErrSenderNotReady      = errors.New("link: receipt sender is not ready, retry later with the same key")

	// Mark-paid and cancel refusals.
	ErrNotFound      = errors.New("link: receipt not found")
	ErrNotInvoice    = errors.New("link: receipt is not an invoice")
	ErrInvoiceClosed = errors.New("link: invoice is closed")
)

var sentinels = map[string]error{
	CreateResultIdempotencyConflict: ErrIdempotencyConflict,
	CreateResultRecipientNotFound:   ErrRecipientNotFound,
	CreateResultRecipientLimit:      ErrRecipientLimit,
	CreateResultMerchantNotEnabled:  ErrMerchantNotEnabled,
	CreateResultPhoneSendNotAllowed: ErrPhoneSendNotAllowed,
	CreateResultMiniappNotInProject: ErrMiniappNotInProject,
	CreateResultInvalidTotals:       ErrInvalidTotals,
	CreateResultRefNotFound:         ErrRefNotFound,
	CreateResultRefundExceedsTotal:  ErrRefundExceedsTotal,
	CreateResultSenderNotReady:      ErrSenderNotReady,
	MarkPaidResultNotFound:          ErrNotFound,
	MarkPaidResultNotInvoice:        ErrNotInvoice,
	MarkPaidResultInvoiceClosed:     ErrInvoiceClosed,
	CancelResultNotFound:            ErrNotFound,
	CancelResultNotInvoice:          ErrNotInvoice,
	CancelResultInvoiceClosed:       ErrInvoiceClosed,
}

// ResultError is a domain refusal. errors.Is matches the sentinel for Result
// (for example ErrRecipientNotFound); errors.As exposes the wire code, HTTP
// status and, when the service attached one, the receipt.
type ResultError struct {
	// Result is the full wire code, for example CREATE_RECEIPT_RESULT_CODE_RECIPIENT_NOT_FOUND.
	Result     string
	StatusCode int
	RequestID  string
	Receipt    *ReceiptRef
	sentinel   error
}

func (e *ResultError) Error() string {
	if e.sentinel != nil {
		return e.sentinel.Error() + " (" + e.Result + ")"
	}
	return "link: receipts refusal " + e.Result
}

// Unwrap lets errors.Is match the sentinel.
func (e *ResultError) Unwrap() error { return e.sentinel }

// Option customises one call.
type Option func(*options)

type options struct{ key string }

// WithIdempotencyKey sets the Idempotency-Key (1-128 characters of letters,
// digits, underscore, dash or colon). Create without it derives the key from
// CreateRequest.ExternalID (see ExternalIDKey) and refuses to send when there is
// neither; mark-paid and cancel derive "paid-<id>" / "cancel-<id>".
// To retry a create safely after an uncertain result, reuse the same key (or the
// same ExternalID) together with an identical request.
func WithIdempotencyKey(key string) Option {
	return func(o *options) { o.key = strings.TrimSpace(key) }
}

// ExternalIDKey is the Idempotency-Key Create derives from an external id when no
// key is given: "ext-" plus the first 40 lowercase hex characters of the SHA-256 of
// the UTF-8 external id. The same order therefore always maps to the same key.
func ExternalIDKey(externalID string) string {
	sum := sha256.Sum256([]byte(externalID))
	return "ext-" + hex.EncodeToString(sum[:])[:40]
}

// Service is the receipts client. Create it through link.Client.Receipts.
type Service struct{ transport *transport.Client }

// NewService wraps a transport authorised with the receipts scope.
func NewService(tr *transport.Client) *Service { return &Service{transport: tr} }

type refEnvelope struct {
	Result  string      `json:"result"`
	Receipt *ReceiptRef `json:"receipt"`
}

// Create issues a receipt. A nil error means the receipt was created or the same
// request was already stored under the same key. Refusals are *ResultError.
func (s *Service) Create(ctx context.Context, req CreateRequest, opts ...Option) (*ReceiptRef, error) {
	if req.Kind == "" || req.Kind == KindUnspecified || (req.Phone != "" && req.MiniappSubject != nil) {
		return nil, ErrInvalidRequest
	}
	if !currencyRe.MatchString(req.Currency) {
		return nil, fmt.Errorf("%w: currency is required: an ISO 4217 code in upper case, such as USD", ErrInvalidRequest)
	}
	if len(req.Locale) > 35 || !localeRe.MatchString(req.Locale) {
		return nil, fmt.Errorf("%w: locale is required: a BCP 47 language tag, such as en-US", ErrInvalidRequest)
	}
	derived := ""
	if req.ExternalID != "" {
		derived = ExternalIDKey(req.ExternalID)
	}
	return s.write(ctx, basePath, req, CreateResultOK, opts, derived)
}

// MarkInvoicePaid marks an invoice paid. It is idempotent by state: marking a
// paid invoice again answers OK. A key is always sent: the given one, else
// "paid-<ReceiptID>" (or "paid-" + ExternalIDKey(ExternalID) for an external id).
func (s *Service) MarkInvoicePaid(ctx context.Context, req MarkPaidRequest, opts ...Option) (*ReceiptRef, error) {
	if (req.ReceiptID == "") == (req.ExternalID == "") {
		return nil, ErrInvalidRequest
	}
	return s.write(ctx, basePath+"/invoices/mark-paid", req, MarkPaidResultOK, opts, "paid-"+refSuffix(req.ReceiptID, req.ExternalID))
}

// CancelInvoice cancels an invoice. It is idempotent by state.
func (s *Service) CancelInvoice(ctx context.Context, req CancelRequest, opts ...Option) (*ReceiptRef, error) {
	if (req.ReceiptID == "") == (req.ExternalID == "") {
		return nil, ErrInvalidRequest
	}
	return s.write(ctx, basePath+"/invoices/cancel", req, CancelResultOK, opts, "cancel-"+refSuffix(req.ReceiptID, req.ExternalID))
}

// Get reads a receipt by id. An unknown id (or another merchant's) is an HTTP 404 *link.APIError.
func (s *Service) Get(ctx context.Context, id string) (*Receipt, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrInvalidRequest
	}
	return s.read(ctx, basePath+"/get", map[string]string{"receipt_id": id})
}

// GetByExternalID reads a receipt by the merchant's external id.
func (s *Service) GetByExternalID(ctx context.Context, externalID string) (*Receipt, error) {
	if strings.TrimSpace(externalID) == "" {
		return nil, ErrInvalidRequest
	}
	return s.read(ctx, basePath+"/by-external-id", map[string]string{"external_id": externalID})
}

func (s *Service) read(ctx context.Context, path string, body any) (*Receipt, error) {
	if s == nil || s.transport == nil {
		return nil, ErrNilClient
	}
	var out struct {
		Receipt *Receipt `json:"receipt"`
	}
	if err := s.transport.DoJSON(ctx, http.MethodPost, path, body, &out, transport.RequestOptions{RetrySafe: true}); err != nil {
		return nil, err
	}
	if out.Receipt == nil || out.Receipt.ID == "" {
		return nil, ErrInvalidResponse
	}
	return out.Receipt, nil
}

func refSuffix(receiptID, externalID string) string {
	if receiptID != "" {
		return receiptID
	}
	return ExternalIDKey(externalID)
}

// write sends one idempotent call. defaultKey is used when the caller gave no key;
// empty means there is nothing to derive it from and the call is refused locally.
func (s *Service) write(ctx context.Context, path string, body any, okResult string, opts []Option, defaultKey string) (*ReceiptRef, error) {
	if s == nil || s.transport == nil {
		return nil, ErrNilClient
	}
	var o options
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	if o.key == "" {
		o.key = defaultKey
	}
	if o.key == "" {
		return nil, fmt.Errorf("%w: pass receipts.WithIdempotencyKey(...) or set ExternalID so the key can be derived from it", ErrInvalidRequest)
	}
	if len(o.key) > maxKeyLen || idempotency.Validate(o.key) != nil {
		return nil, ErrInvalidIdemKey
	}
	var out refEnvelope
	err := s.transport.DoJSON(ctx, http.MethodPost, path, body, &out, transport.RequestOptions{IdempotencyKey: o.key})
	if err != nil {
		return nil, refusal(err)
	}
	if out.Result != okResult || out.Receipt == nil || out.Receipt.ID == "" {
		return nil, ErrInvalidResponse
	}
	return out.Receipt, nil
}

// refusal converts a non-2xx answer carrying a "result" code into *ResultError.
func refusal(err error) error {
	var apiErr *transport.APIError
	if !errors.As(err, &apiErr) || len(apiErr.Body) == 0 {
		return err
	}
	var env refEnvelope
	if jsonErr := unmarshal(apiErr.Body, &env); jsonErr != nil || env.Result == "" {
		return err
	}
	return &ResultError{Result: env.Result, StatusCode: apiErr.StatusCode, RequestID: apiErr.RequestID, Receipt: env.Receipt, sentinel: sentinels[env.Result]}
}

func unmarshal(data []byte, v any) error { return json.Unmarshal(data, v) }
