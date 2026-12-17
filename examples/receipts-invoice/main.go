// Command receipts-invoice issues an invoice, then marks it paid.
//
//	LINK_KEY_FILE=./<client_id>.json go run ./examples/receipts-invoice
//
// An invoice is a receipt the user pays later. Close it with MarkInvoicePaid
// once the money arrives, or with CancelInvoice.
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	link "github.com/linkmessengerme/console-sdk-go"
	"github.com/linkmessengerme/console-sdk-go/receipts"
)

func main() {
	var opts []link.Option
	if base := os.Getenv("LINK_API_BASE_URL"); base != "" {
		opts = append(opts, link.WithBaseURL(base))
	}

	// docs:start main
	client, err := link.NewClientFromFile(os.Getenv("LINK_KEY_FILE"), opts...)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	due := time.Now().Add(72 * time.Hour)
	invoice, err := client.Receipts.Create(ctx, receipts.CreateRequest{
		ExternalID: "invoice-1001",
		Kind:       receipts.KindInvoice,
		Phone:      "+15555550100",
		Currency:   "USD",
		Locale:     "en-US",
		Lines:      []receipts.Line{{Name: "Monthly plan", Qty: 1, UnitPrice: 1500, Amount: 1500}},
		DueAt:      &due,
	})
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("invoice %s state=%s", invoice.ID, invoice.State)

	// Later, when the payment arrives. Marking it paid again is safe.
	paid, err := client.Receipts.MarkInvoicePaid(ctx, receipts.MarkPaidRequest{
		ExternalID: "invoice-1001",
		Payment:    &receipts.PaymentInfo{Method: receipts.PaymentCardOnline, Label: "Visa 4242"},
	})
	if errors.Is(err, receipts.ErrInvoiceClosed) {
		log.Fatal("the invoice was cancelled")
	} else if err != nil {
		log.Fatal(err)
	}
	log.Printf("invoice %s state=%s", paid.ID, paid.State)

	// Or, to withdraw it instead:
	//   client.Receipts.CancelInvoice(ctx, receipts.CancelRequest{ExternalID: "invoice-1001", Reason: "Order changed"})
	// docs:end main
}
