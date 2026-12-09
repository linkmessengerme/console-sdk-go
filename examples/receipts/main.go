// Sends a receipt, reads it back and handles a typed refusal. Use Test credentials.
package main

import (
	"context"
	"errors"
	"log"
	"os"

	link "github.com/linkmessengerme/console-sdk-go"
	"github.com/linkmessengerme/console-sdk-go/receipts"
)

func required(name string) string {
	value := os.Getenv(name)
	if value == "" {
		log.Fatalf("set %s before running", name)
	}
	return value
}

func main() {
	client, err := link.NewClientFromFile(required("LINK_TEST_KEY_FILE"))
	if err != nil {
		log.Fatal(err)
	}
	if client.CredentialsInfo().Environment != "test" {
		log.Fatal("this example requires Test credentials")
	}
	ctx := context.Background()
	externalID := required("LINK_ORDER_ID")
	// Without WithIdempotencyKey the key is derived from ExternalID, so repeating the
	// same call after a timeout or lost response never creates a second receipt.
	ref, err := client.Receipts.Create(ctx, receipts.CreateRequest{
		ExternalID: externalID,
		Kind:       receipts.KindSale,
		// Or MiniappSubject: &receipts.MiniappSubject{AppID: ..., Sub: ...}.
		Phone: required("LINK_RECIPIENT_PHONE"),
		Lines: []receipts.Line{{Name: "Tea", Qty: 2, UnitPrice: 500, Amount: 1000}},
	}, receipts.WithIdempotencyKey("receipt-"+externalID))
	switch {
	case errors.Is(err, receipts.ErrRecipientNotFound):
		log.Fatal("the recipient is not a Link user")
	case errors.Is(err, receipts.ErrSenderNotReady):
		log.Fatal("retry later with the same idempotency key")
	case err != nil:
		log.Fatal(err)
	}
	log.Printf("receipt %s state=%s delivery=%s", ref.ID, ref.State, ref.DeliveryStatus)

	current, err := client.Receipts.GetByExternalID(ctx, externalID)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("total=%d %s delivery_error=%q", current.Total, current.Currency, current.DeliveryError)
}
