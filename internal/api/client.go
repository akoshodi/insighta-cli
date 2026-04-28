package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/akoshodi/insighta-cli/internal/config"
)

type Client struct {
	baseURL string
	cfg     *config.Config
	http    *http.Client
}

type Profile struct {
	ID                   string  `json:"id"`
	Name                 string  `json:"name"`
	Gender               string  `json:"gender"`
	GenderProbability    float64 `json:"gender_probability"`
	Age                  int     `json:"age"`
	AgeGroup             string  `json:"age_group"`
	CountryID            string  `json:"country_id"`
	CountryName          string  `json:"country_name"`
	CountryProbability   float64 `json:"country_probability"`
	CreatedAt            string  `json:"created_at"`
}

type User struct {
	ID        string `json:"id"`
	GitHubID  string `json:"github_id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url"`
	Role      string `json:"role"`
	IsActive  bool   `json:"is_active"`
	CreatedAt string `json:"created_at"`
}

type APIResponse struct {
	Status  string          `json:"status"`
	Message string          `json:"message,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func NewClient(cfg *config.Config) *Client {
	return &Client{
		baseURL: cfg.APIBaseURL,
		cfg:     cfg,
		http:    &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *Client) WhoAmI() (*User, error) {
	token, err := c.getAccessToken()
	if err != nil {
		return nil, err
	}

	req, _ := http.NewRequest("GET", c.baseURL+"/api/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-API-Version", "1")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Status string `json:"status"`
		Data   User   `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&result)
	return &result.Data, nil
}

func (c *Client) ListProfiles(page, limit int) ([]Profile, error) {
	token, err := c.getAccessToken()
	if err != nil {
		return nil, err
	}

	q := url.Values{}
	q.Set("page", fmt.Sprintf("%d", page))
	q.Set("limit", fmt.Sprintf("%d", limit))

	req, _ := http.NewRequest("GET", c.baseURL+"/api/profiles?"+q.Encode(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-API-Version", "1")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Status string    `json:"status"`
		Data   []Profile `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&result)
	return result.Data, nil
}

func (c *Client) GetProfile(id string) (*Profile, error) {
	token, err := c.getAccessToken()
	if err != nil {
		return nil, err
	}

	req, _ := http.NewRequest("GET", c.baseURL+"/api/profiles/"+id, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-API-Version", "1")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Status string  `json:"status"`
		Data   Profile `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&result)
	return &result.Data, nil
}

func (c *Client) SearchProfiles(query string, page, limit int) ([]Profile, error) {
	token, err := c.getAccessToken()
	if err != nil {
		return nil, err
	}

	q := url.Values{}
	q.Set("q", query)
	q.Set("page", fmt.Sprintf("%d", page))
	q.Set("limit", fmt.Sprintf("%d", limit))

	req, _ := http.NewRequest("GET", c.baseURL+"/api/profiles/search?"+q.Encode(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-API-Version", "1")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Status string    `json:"status"`
		Data   []Profile `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&result)
	return result.Data, nil
}

func (c *Client) CreateProfile(profile *Profile) (*Profile, error) {
	token, err := c.getAccessToken()
	if err != nil {
		return nil, err
	}

	body, _ := json.Marshal(profile)
	req, _ := http.NewRequest("POST", c.baseURL+"/api/profiles", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-API-Version", "1")
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Status string  `json:"status"`
		Data   Profile `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&result)
	return &result.Data, nil
}

func (c *Client) DeleteProfile(id string) error {
	token, err := c.getAccessToken()
	if err != nil {
		return err
	}

	req, _ := http.NewRequest("DELETE", c.baseURL+"/api/profiles/"+id, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-API-Version", "1")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

func (c *Client) ExportCSV(filter string) (string, error) {
	token, err := c.getAccessToken()
	if err != nil {
		return "", err
	}

	q := url.Values{}
	q.Set("format", "csv")
	if filter != "" {
		q.Set("q", filter)
	}

	req, _ := http.NewRequest("GET", c.baseURL+"/api/profiles/export?"+q.Encode(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-API-Version", "1")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}

	body, _ := io.ReadAll(resp.Body)
	return string(body), nil
}

func (c *Client) Logout() error {
	creds, err := c.cfg.LoadCredentials()
	if err != nil {
		return err
	}

	body, _ := json.Marshal(map[string]string{"refresh_token": creds.RefreshToken})
	req, _ := http.NewRequest("POST", c.baseURL+"/auth/logout", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()

	return nil
}

func (c *Client) getAccessToken() (string, error) {
	creds, err := c.cfg.LoadCredentials()
	if err != nil {
		return "", fmt.Errorf("not logged in; run 'insighta login' first")
	}
	return creds.AccessToken, nil
}
