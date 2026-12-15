// Command login-verify-id-token verifies a Login with Link ID token on your backend.
//
//	LINK_CLIENT_ID=<login client id> LINK_ID_TOKEN=<id_token> LINK_NONCE=<nonce> \
//	  go run ./examples/login-verify-id-token
//
// No private key is needed: the token is checked against Link's published keys.
package main

import (
	"context"
	"log"
	"os"

	link "github.com/linkmessengerme/console-sdk-go"
)

func main() {
	idToken := os.Getenv("LINK_ID_TOKEN")
	// The nonce your backend issued for this sign-in and saved; consume it once.
	nonce := os.Getenv("LINK_NONCE")

	// docs:start main
	// Create one LoginClient at startup and reuse it: it caches Link's signing keys.
	login, err := link.NewLoginClient(link.LoginConfig{
		Issuer:    "https://api-sdk.linkmessenger.me",
		ClientIDs: []string{os.Getenv("LINK_CLIENT_ID")}, // your iOS, Android and web client IDs
	})
	if err != nil {
		log.Fatal(err)
	}

	claims, err := login.VerifyIDToken(context.Background(), idToken, nonce)
	if err != nil {
		log.Fatal(err) // reject the sign-in
	}
	// Subject is stable per project: use it as the user's Link ID in your database.
	log.Printf("sub=%s client_id=%s", claims.Subject, claims.ClientID)
	// docs:end main
}
