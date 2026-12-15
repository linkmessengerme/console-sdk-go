// Command otp-send sends a one-time code through Link.
//
//	LINK_KEY_FILE=./<client_id>.json go run ./examples/otp-send
//
// Your backend generates the code, stores it and checks what the user enters;
// Link only delivers it.
package main

import (
	"context"
	"log"
	"os"

	link "github.com/linkmessengerme/console-sdk-go"
	"github.com/linkmessengerme/console-sdk-go/otp"
)

func main() {
	var opts []link.Option
	if base := os.Getenv("LINK_API_BASE_URL"); base != "" {
		opts = append(opts, link.WithBaseURL(base))
	}

	// docs:start main
	// The key file from Link Console carries the client ID, the private key and the API URL.
	client, err := link.NewClientFromFile(os.Getenv("LINK_KEY_FILE"), opts...)
	if err != nil {
		log.Fatal(err)
	}

	resp, err := client.OTP.Send(context.Background(), &otp.SendRequest{
		Phone:  "+15555550100",
		Code:   "123456",
		Locale: otp.LocaleEnglish,
	},
		// Reuse the same key when you retry the same message, so it is sent once.
		link.WithIdempotencyKey("signup-42-attempt-1"),
	)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("request_id=%s status=%s", resp.RequestID, resp.Status)
	// docs:end main
}
