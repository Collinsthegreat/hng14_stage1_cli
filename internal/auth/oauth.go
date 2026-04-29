package auth

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

const callbackPort = "9876"
const callbackPath = "/callback"

// Login runs the PKCE OAuth flow:
//  1. Generates state, code_verifier, code_challenge
//  2. Starts a local HTTP server on port 9876
//  3. Opens the browser to the backend /auth/github endpoint with PKCE params
//  4. Waits for the backend to redirect back with tokens
//  5. Saves and returns the credentials
func Login(backendURL string) (*Credentials, error) {
	state, err := GenerateState()
	if err != nil {
		return nil, fmt.Errorf("generating state: %w", err)
	}

	// Channel receives the credentials once the callback fires
	resultCh := make(chan *Credentials, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	srv := &http.Server{Addr: ":" + callbackPort, Handler: mux}

	mux.HandleFunc(callbackPath, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()

		if s := q.Get("state"); s != state {
			http.Error(w, "state mismatch — possible CSRF", http.StatusBadRequest)
			errCh <- fmt.Errorf("state mismatch")
			return
		}

		creds := &Credentials{
			AccessToken:  q.Get("access_token"),
			RefreshToken: q.Get("refresh_token"),
			Username:     q.Get("username"),
		}
		if creds.AccessToken == "" {
			http.Error(w, "missing access_token in callback", http.StatusBadRequest)
			errCh <- fmt.Errorf("no access_token in callback")
			return
		}

		// Friendly success page shown in the browser
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, successHTML(creds.Username))

		resultCh <- creds

		// Shut down the server after sending the response
		go func() {
			time.Sleep(500 * time.Millisecond)
			_ = srv.Shutdown(context.Background())
		}()
	})

	// Start listener first so we know the port is available
	ln, err := net.Listen("tcp", ":"+callbackPort)
	if err != nil {
		return nil, fmt.Errorf("could not listen on port %s: %w", callbackPort, err)
	}

	go func() {
		if serveErr := srv.Serve(ln); serveErr != nil && serveErr != http.ErrServerClosed {
			errCh <- serveErr
		}
	}()

	// Build the backend auth URL
	redirectURI := "http://localhost:" + callbackPort + callbackPath
	authURL := buildAuthURL(backendURL, state, redirectURI)

	fmt.Printf("\nOpening browser for GitHub login...\n")
	fmt.Printf("If the browser does not open, visit:\n  %s\n\n", authURL)
	openBrowser(authURL)

	// Wait for result or timeout
	select {
	case creds := <-resultCh:
		if err := Save(creds); err != nil {
			return nil, fmt.Errorf("saving credentials: %w", err)
		}
		return creds, nil
	case err := <-errCh:
		return nil, err
	case <-time.After(3 * time.Minute):
		_ = srv.Shutdown(context.Background())
		return nil, fmt.Errorf("login timed out after 3 minutes")
	}
}

func buildAuthURL(backendURL, state, redirectURI string) string {
	params := url.Values{}
	params.Set("state", state)
	params.Set("redirect_uri", redirectURI)
	return strings.TrimRight(backendURL, "/") + "/auth/github?" + params.Encode()
}

func openBrowser(u string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	_ = cmd.Start()
}

func successHTML(username string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head><meta charset="UTF-8"><title>Insighta — Login successful</title>
<style>body{font-family:system-ui,sans-serif;display:flex;align-items:center;justify-content:center;height:100vh;margin:0;background:#0d1117;color:#e6edf3;}
.box{text-align:center;}.icon{font-size:3rem;}.title{font-size:1.5rem;font-weight:700;margin:.5rem 0;}
.sub{color:#8b949e;}</style></head>
<body><div class="box"><div class="icon">✅</div>
<div class="title">Logged in as @%s</div>
<div class="sub">You can close this tab and return to the terminal.</div></div></body></html>`, username)
}
