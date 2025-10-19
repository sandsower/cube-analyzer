package analyzer

import (
	"fmt"
	"sort"
	"strings"

	"cube-analyzer/cubecobra"
	"cube-analyzer/scryfall"
	"cube-analyzer/types"
)

// Analyzer handles the analysis logic
type Analyzer struct {
	scryfallClient   *scryfall.Client
	cubecobraClient  *cubecobra.Client
}

// NewAnalyzer creates a new Analyzer
func NewAnalyzer() *Analyzer {
	return &Analyzer{
		scryfallClient:  scryfall.NewClient(),
		cubecobraClient: cubecobra.NewClient(),
	}
}

// AnalysisResults contains both lists of cards
type AnalysisResults struct {
	InCubes    []types.AnalysisResult
	NotInCubes []types.AnalysisResult
}

// Analyze performs the complete analysis
func (a *Analyzer) Analyze(cards []types.Card, cubeURLs []string, minPrice float64, currency string) (*AnalysisResults, error) {
	fmt.Printf("\nFetching cube data for %d cubes...\n", len(cubeURLs))

	// Fetch all cube data
	cubes := make([]*types.CubeData, 0, len(cubeURLs))
	for i, cubeURL := range cubeURLs {
		cubeID, err := cubecobra.ExtractCubeID(cubeURL)
		if err != nil {
			return nil, fmt.Errorf("invalid cube URL %s: %w", cubeURL, err)
		}

		fmt.Printf("  [%d/%d] Fetching cube: %s...", i+1, len(cubeURLs), cubeID)
		cube, err := a.cubecobraClient.GetCube(cubeID)
		if err != nil {
			fmt.Printf(" ERROR: %v\n", err)
			return nil, fmt.Errorf("failed to fetch cube %s: %w", cubeID, err)
		}
		fmt.Printf(" OK (%s, %d cards)\n", cube.Name, len(cube.CardList))
		cubes = append(cubes, cube)
	}

	// Build a map of card names to cubes for fast lookup
	cardToCubes := make(map[string][]string)
	for _, cube := range cubes {
		for _, cardName := range cube.CardList {
			normalizedName := normalizeCardName(cardName)
			cardToCubes[normalizedName] = append(cardToCubes[normalizedName], cube.Name)
		}
	}

	fmt.Printf("\nAnalyzing %d cards from collection...\n", len(cards))

	// Analyze each card and separate into two lists
	cardsInCubes := make([]types.AnalysisResult, 0)
	cardsNotInCubes := make([]types.AnalysisResult, 0)
	cardCount := 0

	for i, card := range cards {
		cardCount++
		if cardCount%10 == 0 || cardCount == len(cards) {
			fmt.Printf("  Progress: %d/%d cards...\r", cardCount, len(cards))
		}

		// Fetch price from Scryfall using the most specific method available
		var scryfallCard *scryfall.CardResponse
		var err error

		// Priority 1: Use Scryfall ID if available (most accurate)
		if card.ScryfallID != "" {
			scryfallCard, err = a.scryfallClient.GetCardByScryfallID(card.ScryfallID)
		} else if card.SetCode != "" && card.CollectorNum != "" {
			// Priority 2: Use Set Code + Collector Number (accurate for specific printing)
			scryfallCard, err = a.scryfallClient.GetCardBySetAndNumber(card.SetCode, card.CollectorNum)
		} else {
			// Priority 3: Fall back to fuzzy name search (may return wrong printing)
			scryfallCard, err = a.scryfallClient.GetCardByName(card.Name)
		}

		if err != nil {
			fmt.Printf("\n  [%d] Warning: Could not fetch card data for %s: %v\n", i+1, card.Name, err)
			continue
		}

		// Get price
		price, err := scryfall.GetPrice(scryfallCard, currency, card.Foil)
		if err != nil {
			// Try non-foil price if foil is not available
			if card.Foil {
				price, err = scryfall.GetPrice(scryfallCard, currency, false)
				if err != nil {
					fmt.Printf("\n  [%d] Warning: No price available for %s\n", i+1, card.Name)
					continue
				}
			} else {
				fmt.Printf("\n  [%d] Warning: No price available for %s\n", i+1, card.Name)
				continue
			}
		}

		// Filter by minimum price
		if price < minPrice {
			continue
		}

		// Check which cubes contain this card
		normalizedName := normalizeCardName(card.Name)
		inCubes := cardToCubes[normalizedName]

		// Update card with price and color info
		card.Price = price
		card.PriceCurrency = currency
		card.Colors = scryfallCard.ColorIdentity
		card.ColorIdentity = deriveColorIdentity(scryfallCard.ColorIdentity)

		// Use rarity from Scryfall if not already set from ManaBox
		if card.Rarity == "" {
			card.Rarity = scryfallCard.Rarity
		}

		// Get global percentage (placeholder for now)
		globalPercent, _ := a.cubecobraClient.GetCardGlobalStats(card.Name)

		result := types.AnalysisResult{
			Card:          card,
			InUserCubes:   inCubes,
			GlobalPercent: globalPercent,
		}

		// Separate into two lists based on cube presence
		if len(inCubes) > 0 {
			cardsInCubes = append(cardsInCubes, result)
		} else {
			cardsNotInCubes = append(cardsNotInCubes, result)
		}
	}

	fmt.Printf("\n\nFound %d cards IN cubes and %d cards NOT in cubes (price >= $%.2f)\n",
		len(cardsInCubes), len(cardsNotInCubes), minPrice)

	// Sort function for both lists
	sortFunc := func(results []types.AnalysisResult) {
		sort.Slice(results, func(i, j int) bool {
			cardI, cardJ := results[i].Card, results[j].Card

			// 1. Price (highest first)
			if cardI.Price != cardJ.Price {
				return cardI.Price > cardJ.Price
			}

			// 2. Color identity
			if cardI.ColorIdentity != cardJ.ColorIdentity {
				return cardI.ColorIdentity < cardJ.ColorIdentity
			}

			// 3. Rarity (mythic > rare > uncommon > common)
			rarityOrder := map[string]int{
				"mythic":   0,
				"rare":     1,
				"uncommon": 2,
				"common":   3,
				"special":  4,
				"bonus":    5,
			}
			rarityI := rarityOrder[strings.ToLower(cardI.Rarity)]
			rarityJ := rarityOrder[strings.ToLower(cardJ.Rarity)]
			if rarityI != rarityJ {
				return rarityI < rarityJ
			}

			// 4. Alphabetically by name
			return cardI.Name < cardJ.Name
		})
	}

	// Sort both lists
	sortFunc(cardsInCubes)
	sortFunc(cardsNotInCubes)

	return &AnalysisResults{
		InCubes:    cardsInCubes,
		NotInCubes: cardsNotInCubes,
	}, nil
}

// normalizeCardName normalizes card names for comparison
func normalizeCardName(name string) string {
	// Convert to lowercase and trim whitespace
	normalized := strings.ToLower(strings.TrimSpace(name))

	// Handle double-faced cards (e.g., "Front // Back" -> "Front")
	if idx := strings.Index(normalized, "//"); idx != -1 {
		normalized = strings.TrimSpace(normalized[:idx])
	}

	return normalized
}

// deriveColorIdentity creates a sortable string from color identity
// Order: Colorless, White, Blue, Black, Red, Green, Multicolor
func deriveColorIdentity(colors []string) string {
	if len(colors) == 0 {
		return "0-Colorless"
	}

	if len(colors) > 1 {
		return "6-Multicolor"
	}

	// Single color
	colorOrder := map[string]string{
		"W": "1-White",
		"U": "2-Blue",
		"B": "3-Black",
		"R": "4-Red",
		"G": "5-Green",
	}

	if identity, ok := colorOrder[colors[0]]; ok {
		return identity
	}

	return "0-Colorless"
}
