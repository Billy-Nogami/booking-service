package conference

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	baseURL string
	client  *http.Client
}

type createLinkResponse struct {
	URL string `json:"url"`
}

func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) CreateLink(ctx context.Context, slotID, userID string) (string, error) {
	input := struct {
		SlotID string `json:"slotId"`
		UserID string `json:"userId"`
	}{
		SlotID: slotID,
		UserID: userID,
	}

	body, err := json.Marshal(input)
	if err != nil {
		return "", fmt.Errorf("marshal conference request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/conference-links", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("build conference request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("call conference service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("conference service returned status %d", resp.StatusCode)
	}

	var result createLinkResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode conference response: %w", err)
	}
	if strings.TrimSpace(result.URL) == "" {
		return "", fmt.Errorf("conference service returned empty url")
	}

	return result.URL, nil
}
