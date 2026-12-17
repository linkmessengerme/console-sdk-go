// Command receipts-create-sale sends a sale receipt to a Link user and reads it back.
//
//	LINK_KEY_FILE=./<client_id>.json go run ./examples/receipts-create-sale
//
// Receipts are in beta: they work once Link enables them for your project.
// Use a Test key file while you integrate.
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

	// docs:start main
	client, err := link.NewClientFromFile(os.Getenv("LINK_KEY_FILE"), opts...)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	// Amounts are integers in minor units (cents for USD). The idempotency key is derived
	// from ExternalID, so repeating this call after a timeout never issues a second receipt.
	ref, err := client.Receipts.Create(ctx, receipts.CreateRequest{
		ExternalID: "order-42",
		Kind:       receipts.KindSale,
		Phone:      "+15555550100", // or MiniappSubject for a user of your mini app
		Currency:   "USD",
		Locale:     "en-US",
		Lines: []receipts.Line{
			{Name: "Green tea", Pack: "100 g", Qty: 2, UnitPrice: 450, Amount: 900},
		},
		DeliveryFee: 300,
		Payment:     &receipts.PaymentInfo{Method: receipts.PaymentCardOnline, Label: "Visa 4242"},
	})
	switch {
	case errors.Is(err, receipts.ErrRecipientNotFound):
		log.Fatal("this phone number has no Link account")
	case errors.Is(err, receipts.ErrRecipientLimit), errors.Is(err, receipts.ErrSenderNotReady):
		log.Fatal("not sent; try again later with the same ExternalID")
	case err != nil:
		log.Fatal(err)
	}
	log.Printf("receipt %s number=%s delivery=%s", ref.ID, ref.Number, ref.DeliveryStatus)

	// Delivery is asynchronous; read the receipt later (or subscribe to receipt webhooks).
	current, err := client.Receipts.GetByExternalID(ctx, "order-42")
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("total=%d %s delivery=%s", current.Total, current.Currency, current.DeliveryStatus)
	// docs:end main
}
