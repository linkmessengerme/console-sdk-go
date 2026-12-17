// Command receipts-refund refunds part of an issued receipt.
//
//	LINK_KEY_FILE=./<client_id>.json LINK_RECEIPT_ID=<receipt id> go run ./examples/receipts-refund
//
// The refund goes to the recipient of the original receipt.
package main

import (
	"context"
	"errors"
	"log"
	"os"

	link "github.com/linkmessengerme/console-sdk-go"
	"github.com/linkmessengerme/console-sdk-go/receipts"
)

func main() {
	var opts []link.Option
	if base := os.Getenv("LINK_API_BASE_URL"); base != "" {
		opts = append(opts, link.WithBaseURL(base))
	}
	saleID := os.Getenv("LINK_RECEIPT_ID")

	// docs:start main
	client, err := link.NewClientFromFile(os.Getenv("LINK_KEY_FILE"), opts...)
	if err != nil {
		log.Fatal(err)
	}

	// No phone or mini app user here: a refund always goes to the original recipient.
	ref, err := client.Receipts.Create(context.Background(), receipts.CreateRequest{
		ExternalID:   "order-42-refund-1",
		Kind:         receipts.KindRefund,
		RefReceiptID: saleID,
		Currency:     "USD",
		Locale:       "en-US",
		Lines:        []receipts.Line{{Name: "Green tea", Pack: "100 g", Qty: 1, UnitPrice: 450, Amount: 450}},
		Purpose:      "Item out of stock",
	})
	switch {
	case errors.Is(err, receipts.ErrRefundExceedsTotal):
		log.Fatal("the refunds would exceed the original total")
	case errors.Is(err, receipts.ErrRefNotFound):
		log.Fatal("no such receipt to refund")
	case err != nil:
		// An HTTP 409 without a result code means the receipt has reached its
		// refund limit and cannot be changed any more.
		log.Fatal(err)
	}
	log.Printf("refund %s number=%s", ref.ID, ref.Number)
	// docs:end main
}
