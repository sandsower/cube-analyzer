package scryfall

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	baseURL     = "https://api.scryfall.com"
	rateLimitMS = 100 // Scryfall requests 50-100ms between requests
)

// Client handles Scryfall API requests
type Client struct {
	httpClient *http.Client
	lastRequest time.Time
}

// NewClient creates a new Scryfall API client
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// CardResponse represents a card from Scryfall API
type CardResponse struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Colors        []string `json:"colors"`
	ColorIdentity []string `json:"color_identity"`
	Rarity        string   `json:"rarity"`
	Prices        struct {
		USD     *string `json:"usd"`
		USDFoil *string `json:"usd_foil"`
		EUR     *string `json:"eur"`
		EURFoil *string `json:"eur_foil"`
		TIX     *string `json:"tix"`
	} `json:"prices"`
	EdhrecRank *int `json:"edhrec_rank"`
}

// GetCardByName fetches card data by name from Scryfall
func (c *Client) GetCardByName(name string) (*CardResponse, error) {
	c.rateLimit()

	encodedName := url.QueryEscape(name)
	apiURL := fmt.Sprintf("%s/cards/named?fuzzy=%s", baseURL, encodedName)

	resp, err := c.httpClient.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch card: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("card not found: %s", name)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var card CardResponse
	if err := json.NewDecoder(resp.Body).Decode(&card); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &card, nil
}

// GetCardByScryfallID fetches card data by Scryfall ID
func (c *Client) GetCardByScryfallID(id string) (*CardResponse, error) {
	c.rateLimit()

	apiURL := fmt.Sprintf("%s/cards/%s", baseURL, id)

	resp, err := c.httpClient.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch card: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("card not found with ID: %s", id)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var card CardResponse
	if err := json.NewDecoder(resp.Body).Decode(&card); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &card, nil
}

// GetCardBySetAndNumber fetches card data by set code and collector number
func (c *Client) GetCardBySetAndNumber(setCode, collectorNumber string) (*CardResponse, error) {
	c.rateLimit()

	// API: /cards/:set/:number
	apiURL := fmt.Sprintf("%s/cards/%s/%s", baseURL, strings.ToLower(setCode), collectorNumber)

	resp, err := c.httpClient.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch card: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("card not found with set %s #%s", setCode, collectorNumber)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var card CardResponse
	if err := json.NewDecoder(resp.Body).Decode(&card); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &card, nil
}

// rateLimit ensures we don't exceed Scryfall's rate limits
func (c *Client) rateLimit() {
	elapsed := time.Since(c.lastRequest)
	if elapsed < rateLimitMS*time.Millisecond {
		time.Sleep(rateLimitMS*time.Millisecond - elapsed)
	}
	c.lastRequest = time.Now()
}

// GetPrice extracts the appropriate price from a CardResponse
func GetPrice(card *CardResponse, currency string, foil bool) (float64, error) {
	var priceStr *string

	switch currency {
	case "usd":
		if foil {
			priceStr = card.Prices.USDFoil
		} else {
			priceStr = card.Prices.USD
		}
	case "eur":
		if foil {
			priceStr = card.Prices.EURFoil
		} else {
			priceStr = card.Prices.EUR
		}
	case "tix":
		priceStr = card.Prices.TIX
	default:
		return 0, fmt.Errorf("unsupported currency: %s", currency)
	}

	if priceStr == nil || *priceStr == "" {
		return 0, fmt.Errorf("price not available for currency: %s (foil: %v)", currency, foil)
	}

	var price float64
	if _, err := fmt.Sscanf(*priceStr, "%f", &price); err != nil {
		return 0, fmt.Errorf("failed to parse price: %w", err)
	}

	return price, nil
}
