// Command agent-token prints a 1-hour installation token for the agents'
// GitHub App (DLV-4). It uses only the standard library.
//
// Environment:
//
//	AGENT_APP_ID           numeric App ID
//	AGENT_INSTALLATION_ID  numeric installation ID (this repository only)
//	AGENT_APP_KEY          path to the App's private key (.pem), kept outside the repository
//
// Usage: export GH_TOKEN="$(go run ./tools/agent-token)"
package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	tok, err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "agent-token:", err)
		os.Exit(1)
	}
	fmt.Println(tok)
}

func run() (string, error) {
	appID, inst, keyPath := os.Getenv("AGENT_APP_ID"), os.Getenv("AGENT_INSTALLATION_ID"), os.Getenv("AGENT_APP_KEY")
	if appID == "" || inst == "" || keyPath == "" {
		return "", errors.New("set AGENT_APP_ID, AGENT_INSTALLATION_ID and AGENT_APP_KEY")
	}
	key, err := loadKey(keyPath)
	if err != nil {
		return "", err
	}
	jwt, err := appJWT(appID, key, time.Now())
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, "https://api.github.com/app/installations/"+inst+"/access_tokens", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+jwt)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("GitHub answered %s", resp.Status)
	}
	var body struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", err
	}
	return body.Token, nil
}

func loadKey(path string) (*rsa.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("private key is not PEM")
	}
	if k, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return k, nil
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	rk, ok := k.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("private key is not RSA")
	}
	return rk, nil
}

// appJWT builds the short-lived RS256 JWT GitHub requires to request an installation token.
func appJWT(appID string, key *rsa.PrivateKey, now time.Time) (string, error) {
	enc := base64.RawURLEncoding
	header := enc.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
	claims, err := json.Marshal(map[string]any{
		"iat": now.Add(-60 * time.Second).Unix(),
		"exp": now.Add(9 * time.Minute).Unix(),
		"iss": appID,
	})
	if err != nil {
		return "", err
	}
	signing := header + "." + enc.EncodeToString(claims)
	sum := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return signing + "." + enc.EncodeToString(sig), nil
}
