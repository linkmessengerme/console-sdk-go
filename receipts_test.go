package link

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/linkmessengerme/console-sdk-go/receipts"
)

type receiptsCall struct {
	path string
	key  string
	auth string
	body map[string]any
}

// receiptsClient answers every receipts request with status/body and records it.
func receiptsClient(t *testing.T, status int, body string, opts ...Option) (*Client, *[]receiptsCall) {
	t.Helper()
	var calls []receiptsCall
	c := paymentTestClient(t, func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/oauth/v1/token" {
			_ = r.ParseForm()
			if got := r.Form.Get("scope"); got != "receipts" {
				t.Errorf("token scope=%q, want receipts", got)
			}
			return paymentHTTPResponse(r, 200, `{"access_token":"rcpt","expires_in":900}`), nil
		}
		raw, _ := io.ReadAll(r.Body)
		call := receiptsCall{path: r.URL.Path, key: r.Header.Get("Idempotency-Key"), auth: r.Header.Get("Authorization")}
		_ = json.Unmarshal(raw, &call.body)
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("method=%s content-type=%q", r.Method, r.Header.Get("Content-Type"))
		}
		calls = append(calls, call)
		return paymentHTTPResponse(r, status, body), nil
	}, opts...)
	return c, &calls
}

const receiptRefJSON = `{"id":"0b6c1d36-9a4e-4d3c-8f55-0a5b1f7a2c10","number":"A-1","kind":"RECEIPT_KIND_SALE","state":"paid","revision":1,"delivery_status":"queued","verify_url":"https://verify.example/r/abc","issued_at":"2026-12-01T10:00:00Z"}`

func sampleCreate() receipts.CreateRequest {
	return receipts.CreateRequest{
		ExternalID: "order-1", Kind: receipts.KindSale, Phone: "+15555550100",
		Currency: "USD", Locale: "en-US",
		Lines:       []receipts.Line{{Name: "Tea", Qty: 2, UnitPrice: 500, Amount: 1000}},
		DeliveryFee: 100,
	}
}

func TestCreate_SendsIdempotencyKeyAndScope(t *testing.T) {
	c, calls := receiptsClient(t, 200, `{"result":"CREATE_RECEIPT_RESULT_CODE_OK","receipt":`+receiptRefJSON+`}`)
	ref, err := c.Receipts.Create(context.Background(), sampleCreate())
	if err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 1 {
		t.Fatalf("calls=%d", len(*calls))
	}
	call := (*calls)[0]
	if call.path != "/sdk/v1/receipts" || call.auth != "Bearer rcpt" {
		t.Fatalf("path=%q auth=%q", call.path, call.auth)
	}
	if call.key != receipts.ExternalIDKey("order-1") || !regexp.MustCompile(`^ext-[0-9a-f]{40}$`).MatchString(call.key) {
		t.Fatalf("derived key %q", call.key)
	}
	if call.body["kind"] != "RECEIPT_KIND_SALE" || call.body["phone"] != "+15555550100" || call.body["delivery_fee"] != "100" ||
		call.body["currency"] != "USD" || call.body["locale"] != "en-US" {
		t.Fatalf("body=%v", call.body)
	}
	line := call.body["lines"].([]any)[0].(map[string]any)
	if line["unit_price"] != "500" || line["amount"] != "1000" || line["qty"] != float64(2) {
		t.Fatalf("line=%v", line)
	}
	for _, absent := range []string{"discount", "total", "miniapp_subject", "due_at"} {
		if _, ok := call.body[absent]; ok {
			t.Errorf("%s must be omitted, body=%v", absent, call.body)
		}
	}
	if ref.ID != "0b6c1d36-9a4e-4d3c-8f55-0a5b1f7a2c10" || ref.Kind != receipts.KindSale || ref.DeliveryStatus != "queued" || ref.Revision != 1 ||
		ref.IssuedAt == nil || !ref.IssuedAt.Equal(time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("ref=%+v", ref)
	}
}

func TestCreate_PassesCallerIdempotencyKey(t *testing.T) {
	c, calls := receiptsClient(t, 200, `{"result":"CREATE_RECEIPT_RESULT_CODE_OK","receipt":`+receiptRefJSON+`}`)
	if _, err := c.Receipts.Create(context.Background(), sampleCreate(), receipts.WithIdempotencyKey("order-1:v1")); err != nil {
		t.Fatal(err)
	}
	if got := (*calls)[0].key; got != "order-1:v1" {
		t.Fatalf("key=%q", got)
	}
	if _, err := c.Receipts.Create(context.Background(), sampleCreate(), receipts.WithIdempotencyKey("bad key")); err == nil {
		t.Fatal("key with a space must be rejected before sending")
	}
	if len(*calls) != 1 {
		t.Fatalf("invalid key must not reach the network, calls=%d", len(*calls))
	}
}

func TestExternalIDKey_SharedVector(t *testing.T) {
	// Shared across all Console SDKs.
	if got := receipts.ExternalIDKey("order-42"); got != "ext-3bf8b157c4238eefe5ae4a66eca81c6b887d4dce" {
		t.Fatalf("key=%q", got)
	}
}

func TestCreate_WithoutKeyOrExternalIDIsRefusedLocally(t *testing.T) {
	c, calls := receiptsClient(t, 200, `{}`)
	req := sampleCreate()
	req.ExternalID = ""
	_, err := c.Receipts.Create(context.Background(), req)
	if !errors.Is(err, receipts.ErrInvalidRequest) {
		t.Fatalf("err=%v", err)
	}
	if msg := err.Error(); !strings.Contains(msg, "WithIdempotencyKey") || !strings.Contains(msg, "ExternalID") {
		t.Fatalf("message must name both options: %q", msg)
	}
	if len(*calls) != 0 {
		t.Fatalf("calls=%d", len(*calls))
	}
	// An explicit key alone is enough.
	c, calls = receiptsClient(t, 200, `{"result":"CREATE_RECEIPT_RESULT_CODE_OK","receipt":`+receiptRefJSON+`}`)
	if _, err := c.Receipts.Create(context.Background(), req, receipts.WithIdempotencyKey("k-1")); err != nil || (*calls)[0].key != "k-1" {
		t.Fatalf("err=%v calls=%+v", err, *calls)
	}
}

func TestMarkPaidAndCancel_DeterministicKeys(t *testing.T) {
	id := "0b6c1d36-9a4e-4d3c-8f55-0a5b1f7a2c10"
	c, calls := receiptsClient(t, 200, `{"result":"MARK_INVOICE_PAID_RESULT_CODE_OK","receipt":`+receiptRefJSON+`}`)
	if _, err := c.Receipts.MarkInvoicePaid(context.Background(), receipts.MarkPaidRequest{ReceiptID: id}); err != nil {
		t.Fatal(err)
	}
	if got := (*calls)[0].key; got != "paid-"+id {
		t.Fatalf("mark-paid key=%q", got)
	}
	c, calls = receiptsClient(t, 200, `{"result":"CANCEL_INVOICE_RESULT_CODE_OK","receipt":`+receiptRefJSON+`}`)
	if _, err := c.Receipts.CancelInvoice(context.Background(), receipts.CancelRequest{ReceiptID: id}); err != nil {
		t.Fatal(err)
	}
	if got := (*calls)[0].key; got != "cancel-"+id {
		t.Fatalf("cancel key=%q", got)
	}
	// An explicit key still wins.
	c, calls = receiptsClient(t, 200, `{"result":"CANCEL_INVOICE_RESULT_CODE_OK","receipt":`+receiptRefJSON+`}`)
	if _, err := c.Receipts.CancelInvoice(context.Background(), receipts.CancelRequest{ExternalID: "inv-9"}, receipts.WithIdempotencyKey("mine")); err != nil || (*calls)[0].key != "mine" {
		t.Fatalf("err=%v calls=%+v", err, *calls)
	}
}

func TestCreate_MapsRecipientNotFound(t *testing.T) {
	c, _ := receiptsClient(t, 404, `{"result":"CREATE_RECEIPT_RESULT_CODE_RECIPIENT_NOT_FOUND"}`)
	_, err := c.Receipts.Create(context.Background(), sampleCreate())
	if !errors.Is(err, receipts.ErrRecipientNotFound) {
		t.Fatalf("err=%v", err)
	}
	var re *receipts.ResultError
	if !errors.As(err, &re) || re.Result != "CREATE_RECEIPT_RESULT_CODE_RECIPIENT_NOT_FOUND" || re.StatusCode != 404 {
		t.Fatalf("result error=%+v", re)
	}
	if errors.Is(err, receipts.ErrIdempotencyConflict) {
		t.Fatal("must not match another sentinel")
	}
}

func TestCreate_MapsEveryRefusal(t *testing.T) {
	for _, tc := range []struct {
		code   string
		status int
		want   error
	}{
		{"IDEMPOTENCY_CONFLICT", 409, receipts.ErrIdempotencyConflict},
		{"RECIPIENT_NOT_FOUND", 404, receipts.ErrRecipientNotFound},
		{"RECIPIENT_LIMIT", 429, receipts.ErrRecipientLimit},
		{"MERCHANT_NOT_ENABLED", 403, receipts.ErrMerchantNotEnabled},
		{"PHONE_SEND_NOT_ALLOWED", 403, receipts.ErrPhoneSendNotAllowed},
		{"MINIAPP_NOT_IN_PROJECT", 403, receipts.ErrMiniappNotInProject},
		{"INVALID_TOTALS", 422, receipts.ErrInvalidTotals},
		{"REF_NOT_FOUND", 422, receipts.ErrRefNotFound},
		{"REFUND_EXCEEDS_TOTAL", 422, receipts.ErrRefundExceedsTotal},
		{"SENDER_NOT_READY", 503, receipts.ErrSenderNotReady},
	} {
		t.Run(tc.code, func(t *testing.T) {
			c, _ := receiptsClient(t, tc.status, `{"result":"CREATE_RECEIPT_RESULT_CODE_`+tc.code+`"}`)
			_, err := c.Receipts.Create(context.Background(), sampleCreate())
			if !errors.Is(err, tc.want) {
				t.Fatalf("err=%v", err)
			}
		})
	}
}

func TestMarkInvoicePaid_InvoiceClosedIsTypedError(t *testing.T) {
	c, calls := receiptsClient(t, 409, `{"result":"MARK_INVOICE_PAID_RESULT_CODE_INVOICE_CLOSED","receipt":`+receiptRefJSON+`}`)
	_, err := c.Receipts.MarkInvoicePaid(context.Background(), receipts.MarkPaidRequest{ExternalID: "inv-1", Payment: &receipts.PaymentInfo{Method: receipts.PaymentCardOnline, Label: "Visa 6411"}})
	if !errors.Is(err, receipts.ErrInvoiceClosed) {
		t.Fatalf("err=%v", err)
	}
	var re *receipts.ResultError
	if !errors.As(err, &re) || re.Receipt == nil || re.Receipt.ID == "" {
		t.Fatalf("refusal must keep the receipt ref: %+v", re)
	}
	call := (*calls)[0]
	if call.path != "/sdk/v1/receipts/invoices/mark-paid" || call.key == "" || call.body["external_id"] != "inv-1" {
		t.Fatalf("call=%+v", call)
	}
	if p := call.body["payment"].(map[string]any); p["method"] != "PAYMENT_METHOD_CARD_ONLINE" || p["label"] != "Visa 6411" {
		t.Fatalf("payment=%v", p)
	}
}

func TestCancelInvoice_MapsNotInvoiceAndNotFound(t *testing.T) {
	c, calls := receiptsClient(t, 422, `{"result":"CANCEL_INVOICE_RESULT_CODE_NOT_INVOICE"}`)
	_, err := c.Receipts.CancelInvoice(context.Background(), receipts.CancelRequest{ReceiptID: "0b6c1d36-9a4e-4d3c-8f55-0a5b1f7a2c10", Reason: "duplicate"})
	if !errors.Is(err, receipts.ErrNotInvoice) {
		t.Fatalf("err=%v", err)
	}
	call := (*calls)[0]
	if call.path != "/sdk/v1/receipts/invoices/cancel" || call.key == "" || call.body["reason"] != "duplicate" {
		t.Fatalf("call=%+v", call)
	}
	c, _ = receiptsClient(t, 404, `{"result":"CANCEL_INVOICE_RESULT_CODE_NOT_FOUND"}`)
	if _, err = c.Receipts.CancelInvoice(context.Background(), receipts.CancelRequest{ExternalID: "x"}); !errors.Is(err, receipts.ErrNotFound) {
		t.Fatalf("err=%v", err)
	}
}

func TestMarkInvoicePaid_RequiresExactlyOneRef(t *testing.T) {
	c, calls := receiptsClient(t, 200, `{}`)
	for _, req := range []receipts.MarkPaidRequest{{}, {ReceiptID: "a", ExternalID: "b"}} {
		if _, err := c.Receipts.MarkInvoicePaid(context.Background(), req); !errors.Is(err, receipts.ErrInvalidRequest) {
			t.Fatalf("err=%v", err)
		}
	}
	if len(*calls) != 0 {
		t.Fatalf("calls=%d", len(*calls))
	}
}

func TestGet_ParsesLinesStringMoneyAndDeliveryError(t *testing.T) {
	c, calls := receiptsClient(t, 200, `{"receipt":{"id":"0b6c1d36-9a4e-4d3c-8f55-0a5b1f7a2c10","external_id":"order-1","number":"A-1","kind":"RECEIPT_KIND_INVOICE","state":"awaiting","revision":3,"delivery_status":"failed","delivery_error":"PRICE_NOT_SET","verify_url":"","issued_at":"2026-12-01T10:00:00Z","currency":"USD","total":"9007199254740993","refunded_total":"250","due_at":"2026-12-31T00:00:00Z","lines":[{"name":"Tea","pack":"100 g","qty":2.5,"unit_price":"500","amount":"1250"}]}}`)
	got, err := c.Receipts.Get(context.Background(), "0b6c1d36-9a4e-4d3c-8f55-0a5b1f7a2c10")
	if err != nil {
		t.Fatal(err)
	}
	call := (*calls)[0]
	if call.path != "/sdk/v1/receipts/get" || call.key != "" || call.body["receipt_id"] != "0b6c1d36-9a4e-4d3c-8f55-0a5b1f7a2c10" {
		t.Fatalf("call=%+v", call)
	}
	if got.Total != 9007199254740993 || got.RefundedTotal != 250 || got.DeliveryStatus != "failed" || got.DeliveryError != "PRICE_NOT_SET" ||
		got.Kind != receipts.KindInvoice || got.DueAt == nil || got.PaidAt != nil || got.Currency != "USD" {
		t.Fatalf("receipt=%+v", got)
	}
	if len(got.Lines) != 1 || got.Lines[0].Qty != 2.5 || got.Lines[0].UnitPrice != 500 || got.Lines[0].Amount != 1250 || got.Lines[0].Pack != "100 g" {
		t.Fatalf("lines=%+v", got.Lines)
	}
}

func TestGetByExternalID_UsesPathAndNoKey(t *testing.T) {
	c, calls := receiptsClient(t, 200, `{"receipt":{"id":"0b6c1d36-9a4e-4d3c-8f55-0a5b1f7a2c10","external_id":"order-1","kind":"RECEIPT_KIND_SALE","total":"10"}}`)
	got, err := c.Receipts.GetByExternalID(context.Background(), "order-1")
	if err != nil || got.ExternalID != "order-1" {
		t.Fatalf("got=%+v err=%v", got, err)
	}
	call := (*calls)[0]
	if call.path != "/sdk/v1/receipts/by-external-id" || call.key != "" || call.body["external_id"] != "order-1" {
		t.Fatalf("call=%+v", call)
	}
}

func TestCreate_RequiresCurrencyAndLocale(t *testing.T) {
	for name, mutate := range map[string]func(*receipts.CreateRequest){
		"no currency":        func(r *receipts.CreateRequest) { r.Currency = "" },
		"lowercase currency": func(r *receipts.CreateRequest) { r.Currency = "usd" },
		"no locale":          func(r *receipts.CreateRequest) { r.Locale = "" },
		"malformed locale":   func(r *receipts.CreateRequest) { r.Locale = "en_US" },
	} {
		t.Run(name, func(t *testing.T) {
			c, calls := receiptsClient(t, 200, `{}`)
			req := sampleCreate()
			mutate(&req)
			if _, err := c.Receipts.Create(context.Background(), req); !errors.Is(err, receipts.ErrInvalidRequest) {
				t.Fatalf("err=%v", err)
			}
			if len(*calls) != 0 {
				t.Fatalf("an invalid request must not reach the network, calls=%d", len(*calls))
			}
		})
	}
}

func TestCreate_RefusalIsNotRetried(t *testing.T) {
	retry := WithRetryConfig(RetryConfig{MaxRetries: 2, InitialBackoff: time.Millisecond, MaxBackoff: time.Millisecond})
	c, calls := receiptsClient(t, 429, `{"result":"CREATE_RECEIPT_RESULT_CODE_RECIPIENT_LIMIT"}`, retry)
	if _, err := c.Receipts.Create(context.Background(), sampleCreate()); !errors.Is(err, receipts.ErrRecipientLimit) {
		t.Fatalf("err=%v", err)
	}
	if len(*calls) != 1 {
		t.Fatalf("a business refusal is final, calls=%d", len(*calls))
	}
	// A gateway error without a result code is retried with the same key.
	c, calls = receiptsClient(t, 503, `{"code":"ERROR_CODE_UNAVAILABLE","detail":"receipts dependency unavailable; retry the same request"}`, retry)
	if _, err := c.Receipts.Create(context.Background(), sampleCreate()); err == nil {
		t.Fatal("want an error")
	}
	if len(*calls) != 3 || (*calls)[0].key != (*calls)[2].key {
		t.Fatalf("calls=%+v", *calls)
	}
}
