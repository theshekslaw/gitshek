package providers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"gitshek/internal/engine/config"
)

// TODO: Replace with your GitHub OAuth App client ID
// Create one at: https://github.com/settings/developers
const githubClientID = "Ov23lii8RmlidL2ieqOf"

type deviceResp struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

type tokenResp struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
	Error       string `json:"error"`
	ErrorDesc   string `json:"error_description"`
}

func postJSON(url string, formBody string) ([]byte, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(formBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "gitshek/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Return a trimmed body to aid debugging (often HTML if headers missing)
		b := string(body)
		if len(b) > 300 {
			b = b[:300]
		}
		return nil, fmt.Errorf("unexpected status %d from %s: %s", resp.StatusCode, url, b)
	}
	return body, nil
}

func StartGitHubDeviceLogin() error {
	// Step 1: Start device flow
	body, err := postJSON(
		"https://github.com/login/device/code",
		fmt.Sprintf("client_id=%s&scope=repo,read:org,admin:public_key", githubClientID),
	)
	if err != nil {
		return err
	}

	var device deviceResp
	if err := json.Unmarshal(body, &device); err != nil {
		return err
	}

	fmt.Printf("\n👉 Visit %s\n🔑 Enter code: %s\n\n", device.VerificationURI, device.UserCode)
	fmt.Println("Waiting for authorization...")

	// Step 2: Poll for token
	interval := device.Interval
	if interval <= 0 {
		interval = 5
	}
	for {
		time.Sleep(time.Duration(interval) * time.Second)

		data, err := postJSON(
			"https://github.com/login/oauth/access_token",
			fmt.Sprintf(
				"client_id=%s&device_code=%s&grant_type=urn:ietf:params:oauth:grant-type:device_code",
				githubClientID, device.DeviceCode,
			),
		)
		if err != nil {
			return err
		}

		var token tokenResp
		if err := json.Unmarshal(data, &token); err != nil {
			return err
		}

		if token.Error == "authorization_pending" {
			continue
		}
		if token.Error != "" {
			// slow_down and other errors
			if token.Error == "slow_down" {
				interval += 5
				continue
			}
			return fmt.Errorf("failed to get token: %s %s", token.Error, token.ErrorDesc)
		}

		if token.AccessToken == "" {
			return fmt.Errorf("failed to get token: empty access token")
		}

		fmt.Println(" Login successful!")
		return config.SaveGitHubToken(token.AccessToken)
	}
}
