package greenapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

type Credentials struct {
	IDInstance       string `json:"idInstance"`
	APITokenInstance string `json:"apiTokenInstance"`
}

type SendMessageRequest struct {
	Credentials
	ChatID  string `json:"chatId"`
	Message string `json:"message"`
}

type SendFileByURLRequest struct {
	Credentials
	ChatID   string `json:"chatId"`
	URLFile  string `json:"urlFile"`
	FileName string `json:"fileName"`
}

func NewClient(baseURL string, httpClient *http.Client) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: httpClient,
	}
}

func (c *Client) GetSettings(ctx context.Context, creds Credentials) (json.RawMessage, error) {
	return c.doJSON(ctx, http.MethodGet, c.instanceURL(creds, "getSettings"), nil)
}

func (c *Client) GetStateInstance(ctx context.Context, creds Credentials) (json.RawMessage, error) {
	return c.doJSON(ctx, http.MethodGet, c.instanceURL(creds, "getStateInstance"), nil)
}

func (c *Client) SendMessage(ctx context.Context, payload SendMessageRequest) (json.RawMessage, error) {
	body := map[string]any{
		"chatId":  payload.ChatID,
		"message": payload.Message,
	}
	return c.doJSON(ctx, http.MethodPost, c.instanceURL(payload.Credentials, "sendMessage"), body)
}

func (c *Client) SendFileByURL(ctx context.Context, payload SendFileByURLRequest) (json.RawMessage, error) {
	body := map[string]any{
		"chatId":   payload.ChatID,
		"urlFile":  payload.URLFile,
		"fileName": payload.FileName,
	}
	return c.doJSON(ctx, http.MethodPost, c.instanceURL(payload.Credentials, "sendFileByUrl"), body)
}

func (c *Client) instanceURL(creds Credentials, method string) string {
	return fmt.Sprintf("%s/waInstance%s/%s/%s", c.baseURL, creds.IDInstance, method, creds.APITokenInstance)
}

func (c *Client) doJSON(ctx context.Context, method, endpoint string, payload any) (json.RawMessage, error) {
	var body io.Reader

	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("marshal request: %w", err)
		}
		body = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("vendor request failed: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, fmt.Errorf("read vendor response: %w", err)
	}

	// Тут лучше сразу нормализовать пустой или кривой ответ, так хендлеры проще.
	if len(bytes.TrimSpace(raw)) == 0 {
		raw = []byte(`{"message":"empty response body"}`)
	}

	if !json.Valid(raw) {
		raw, _ = json.Marshal(map[string]any{
			"message": "vendor returned non-JSON response",
			"raw":     string(raw),
		})
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &HTTPError{
			StatusCode: resp.StatusCode,
			Body:       raw,
		}
	}

	return raw, nil
}

type HTTPError struct {
	StatusCode int
	Body       json.RawMessage
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("vendor returned HTTP %d", e.StatusCode)
}

func NormalizeChatID(input string) string {
	value := strings.TrimSpace(input)
	if strings.Contains(value, "@") {
		return value
	}

	// Если прилетел просто номер, молча приводим его к chat id.
	digits := strings.Builder{}
	for _, r := range value {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}
	if digits.Len() == 0 {
		return ""
	}
	return digits.String() + "@c.us"
}

func DeriveFileName(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}
