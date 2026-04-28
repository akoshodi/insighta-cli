package auth

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"time"

	"github.com/akoshodi/insighta-cli/internal/api"
	"github.com/akoshodi/insighta-cli/internal/config"
)

func Login(cfg *config.Config, _ *api.Client) error {
	// Generate PKCE codes
	verifier := randomString(48)
	challenge := pkceChallenge(verifier)
	state := randomString(24)

	// Get authorization URL from backend
	q := url.Values{}
	q.Set("mode", "cli")
	q.Set("state", state)
	q.Set("code_challenge", challenge)
	q.Set("code_verifier", verifier)
	q.Set("redirect_uri", "http://localhost:8888/callback")

	reqURL := cfg.APIBaseURL + "/auth/github?" + q.Encode()

	req, _ := http.NewRequest("GET", reqURL, nil)
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var authResp struct {
		Status string `json:"status"`
		Data   struct {
			AuthorizeURL string `json:"authorize_url"`
			State        string `json:"state"`
			CodeVerifier string `json:"code_verifier"`
		} `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&authResp)

	// Start callback server
	callbackChan := make(chan string)
	go startCallbackServer(callbackChan)
	time.Sleep(500 * time.Millisecond)

	// Open browser
	openBrowser(authResp.Data.AuthorizeURL)

	// Wait for callback
	authCode := <-callbackChan

	// Exchange code for tokens
	exchangeBody, _ := json.Marshal(map[string]string{
		"code":           authCode,
		"state":          authResp.Data.State,
		"code_verifier":  authResp.Data.CodeVerifier,
	})

	exchangeReq, _ := http.NewRequest("POST", cfg.APIBaseURL+"/auth/github/exchange", bytes.NewReader(exchangeBody))
	exchangeReq.Header.Set("Content-Type", "application/json")

	exchangeResp, err := (&http.Client{}).Do(exchangeReq)
	if err != nil {
		return err
	}
	defer exchangeResp.Body.Close()

	var tokenResp struct {
		Status       string `json:"status"`
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		User         struct {
			Username string `json:"username"`
			Email    string `json:"email"`
		} `json:"user"`
	}
	json.NewDecoder(exchangeResp.Body).Decode(&tokenResp)

	// Save credentials
	creds := &config.Credentials{
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		Username:     tokenResp.User.Username,
		Email:        tokenResp.User.Email,
	}

	if err := cfg.SaveCredentials(creds); err != nil {
		return err
	}

	fmt.Printf("Logged in as @%s\n", tokenResp.User.Username)
	return nil
}

func startCallbackServer(callbackChan chan string) {
	listener, _ := net.Listen("tcp", ":8888")
	defer listener.Close()

	http.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		callbackChan <- code

		w.Header().Set("Content-Type", "text/plain")
		io.WriteString(w, "Authorization successful. You can close this window.\n")
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	server := &http.Server{Addr: ":8888"}
	go func() {
		<-ctx.Done()
		server.Shutdown(context.Background())
	}()

	server.Serve(listener)
}

func openBrowser(url string) {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	}

	if cmd != nil {
		cmd.Run()
	}
}

func randomString(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func pkceChallenge(verifier string) string {
	h := sha256.New()
	h.Write([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}
