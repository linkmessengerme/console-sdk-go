// Command token prints an access token for curl examples.
//
// It reads the key file downloaded from Link Console, signs a private_key_jwt
// client assertion (EdDSA) and exchanges it at the token endpoint. It uses only
// the Go standard library, so the flow is easy to follow and port.
//
//	LINK_KEY_FILE=./<client_id>.json LINK_SCOPE=otp go run ./examples/token
//
// Then, for example:
//
//	TOKEN=$(go run ./examples/token)
//	curl -H "Authorization: Bearer $TOKEN" ...
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type keyFile struct {
	ClientID   string `json:"client_id"`
	PrivateKey string `json:"private_key"`
	APIBaseURL string `json:"api_base_url"`
	TokenURL   string `json:"token_url"`
	Issuer     string `json:"issuer"`
}

func main() {
	raw, err := os.ReadFile(os.Getenv("LINK_KEY_FILE"))
	if err != nil {
		log.Fatal(err)
	}
	var key keyFile
	if err := json.Unmarshal(raw, &key); err != nil {
		log.Fatal(err)
	}
	scope := os.Getenv("LINK_SCOPE")
	if scope == "" {
		scope = "otp"
	}

	// docs:start main
	base := strings.TrimRight(key.APIBaseURL, "/")
	if v := os.Getenv("LINK_API_BASE_URL"); v != "" {
		base = strings.TrimRight(v, "/")
	}
	tokenURL, issuer := key.TokenURL, key.Issuer
	if tokenURL == "" {
		tokenURL = base + "/oauth/v1/token"
	}
	if issuer == "" {
		issuer = base
	}

	block, _ := pem.Decode([]byte(key.PrivateKey))
	if block == nil {
		log.Fatal("private_key is not PEM")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		log.Fatal(err)
	}
	priv, ok := parsed.(ed25519.PrivateKey)
	if !ok {
		log.Fatal("private_key is not Ed25519")
	}

	// The client assertion: a JWT signed with the client's private key, valid for 5 minutes.
	now := time.Now()
	jti := make([]byte, 16)
	if _, err := rand.Read(jti); err != nil {
		log.Fatal(err)
	}
	assertion := signJWT(priv, map[string]any{
		"iss": key.ClientID,
		"sub": key.ClientID,
		"aud": issuer,
		"iat": now.Unix(),
		"exp": now.Add(5 * time.Minute).Unix(),
		"jti": hex.EncodeToString(jti),
	})

	resp, err := http.PostForm(tokenURL, url.Values{
		"grant_type":            {"client_credentials"},
		"client_assertion_type": {"urn:ietf:params:oauth:client-assertion-type:jwt-bearer"},
		"client_assertion":      {assertion},
		"scope":                 {scope},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	var token struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
		Error       string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		log.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || token.AccessToken == "" {
		log.Fatalf("token request failed: %d %s", resp.StatusCode, token.Error)
	}
	fmt.Println(token.AccessToken)
	// docs:end main
}

func signJWT(priv ed25519.PrivateKey, claims map[string]any) string {
	enc := base64.RawURLEncoding
	header, _ := json.Marshal(map[string]string{"alg": "EdDSA", "typ": "JWT"})
	payload, err := json.Marshal(claims)
	if err != nil {
		log.Fatal(err)
	}
	signingInput := enc.EncodeToString(header) + "." + enc.EncodeToString(payload)
	return signingInput + "." + enc.EncodeToString(ed25519.Sign(priv, []byte(signingInput)))
}
