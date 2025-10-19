package cubecobra

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"cube-analyzer/types"
)

const (
	baseURL = "https://cubecobra.com"
)

// Client handles CubeCobra API requests
type Client struct {
	httpClient *http.Client
}

// NewClient creates a new CubeCobra API client
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// ExtractCubeID extracts the cube ID from a CubeCobra URL
func ExtractCubeID(cubeURL string) (string, error) {
	// Handle various CubeCobra URL formats:
	// - https://cubecobra.com/cube/overview/abc123
	// - https://cubecobra.com/cube/list/abc123
	// - https://www.cubecobra.com/cube/overview/abc123
	// - Just the ID: abc123

	cubeURL = strings.TrimSpace(cubeURL)

	// If it doesn't contain a slash, assume it's just the ID
	if !strings.Contains(cubeURL, "/") {
		return cubeURL, nil
	}

	// Extract ID from URL
	re := regexp.MustCompile(`cubecobra\.com/cube/[^/]+/([^/?]+)`)
	matches := re.FindStringSubmatch(cubeURL)

	if len(matches) < 2 {
		return "", fmt.Errorf("invalid CubeCobra URL format: %s", cubeURL)
	}

	return matches[1], nil
}

// GetCube fetches cube data from CubeCobra
func (c *Client) GetCube(cubeID string) (*types.CubeData, error) {
	// The API returns plaintext, one card name per line
	apiURL := fmt.Sprintf("%s/cube/api/cubelist/%s", baseURL, cubeID)

	resp, err := c.httpClient.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch cube: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("cube not found: %s", cubeID)
	}

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	// Read the plaintext response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Parse card names (one per line)
	cardNames := []string{}
	lines := strings.Split(string(body), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			// Normalize card name
			cardNames = append(cardNames, strings.ToLower(line))
		}
	}

	return &types.CubeData{
		ID:       cubeID,
		Name:     fmt.Sprintf("Cube %s", cubeID), // We don't get the name from plaintext API
		CardList: cardNames,
	}, nil
}

// GetCardGlobalStats fetches global statistics for a card across all cubes
// Note: This is a placeholder as CubeCobra doesn't have a well-documented public API for this
// In practice, you might need to scrape the card page or use alternative methods
func (c *Client) GetCardGlobalStats(cardName string) (float64, error) {
	// For now, return 0 as we don't have a reliable way to get this data
	// This would require either:
	// 1. Scraping the card page HTML
	// 2. Using an undocumented API endpoint
	// 3. Maintaining a local database of cube statistics

	// TODO: Implement this when we find a reliable data source
	return 0.0, nil
}
