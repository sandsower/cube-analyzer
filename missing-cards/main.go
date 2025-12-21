package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"cube-analyzer/cubecobra"
	"cube-analyzer/manabox"
)

func main() {
	collections := flag.String("collections", "", "Comma-separated list of collection CSV paths (required)")
	cubeURLs := flag.String("cubes", "", "Comma-separated list of CubeCobra URLs or cube IDs (required)")
	format := flag.String("format", "text", "Output format: text, manabox, or deckbox")

	flag.Parse()

	if *collections == "" {
		fmt.Fprintln(os.Stderr, "Error: -collections flag is required")
		flag.Usage()
		os.Exit(1)
	}

	if *cubeURLs == "" {
		fmt.Fprintln(os.Stderr, "Error: -cubes flag is required")
		flag.Usage()
		os.Exit(1)
	}

	validFormats := map[string]bool{"text": true, "manabox": true, "deckbox": true}
	if !validFormats[*format] {
		fmt.Fprintln(os.Stderr, "Error: -format must be text, manabox, or deckbox")
		os.Exit(1)
	}

	collectionList := strings.Split(*collections, ",")
	for i := range collectionList {
		collectionList[i] = strings.TrimSpace(collectionList[i])
	}

	if err := run(collectionList, *cubeURLs, *format); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(collectionPaths []string, cubeURLs string, format string) error {
	fmt.Printf("Missing Cards Analyzer - Find cards from cubes you don't own\n")
	fmt.Printf("=========================================================\n\n")

	// Load all collections
	fmt.Println("Loading collections...")
	ownedCards := make(map[string]bool)

	for _, collectionPath := range collectionPaths {
		cards, err := manabox.ParseCSV(collectionPath)
		if err != nil {
			return fmt.Errorf("failed to parse %s: %w", collectionPath, err)
		}
		fmt.Printf("Loaded %d cards from %s\n", len(cards), filepath.Base(collectionPath))

		for _, card := range cards {
			normalized := normalizeCardName(card.Name)
			ownedCards[normalized] = true
		}
	}
	fmt.Printf("Total unique cards owned: %d\n\n", len(ownedCards))

	// Parse cube URLs
	cubeURLList := strings.Split(cubeURLs, ",")
	for i := range cubeURLList {
		cubeURLList[i] = strings.TrimSpace(cubeURLList[i])
	}

	// Fetch cubes and find missing cards
	fmt.Printf("Analyzing %d cubes...\n", len(cubeURLList))
	client := cubecobra.NewClient()

	// Track all unique missing cards across all cubes
	allMissingCards := make(map[string]bool)

	for i, cubeURL := range cubeURLList {
		cubeID, err := cubecobra.ExtractCubeID(cubeURL)
		if err != nil {
			return fmt.Errorf("invalid cube URL %s: %w", cubeURL, err)
		}

		fmt.Printf("\n[%d/%d] Fetching cube: %s...", i+1, len(cubeURLList), cubeID)
		cube, err := client.GetCube(cubeID)
		if err != nil {
			fmt.Printf(" ERROR: %v\n", err)
			return fmt.Errorf("failed to fetch cube %s: %w", cubeID, err)
		}
		fmt.Printf(" OK (%s, %d cards)\n", cube.Name, len(cube.CardList))

		// Find missing cards
		var missingCards []string
		for _, cardName := range cube.CardList {
			normalized := normalizeCardName(cardName)
			if !ownedCards[normalized] {
				missingCards = append(missingCards, cardName)
				// Add to global list (will be deduplicated by map)
				allMissingCards[cardName] = true
			}
		}

		// Sort missing cards alphabetically
		sort.Strings(missingCards)

		fmt.Printf("  Missing %d cards from this cube\n", len(missingCards))

		if len(missingCards) > 0 {
			if err := writeOutput(cubeID+"_missing", missingCards, format); err != nil {
				return fmt.Errorf("failed to write output file: %w", err)
			}
		}
	}

	// Write combined files with all unique missing cards
	if len(allMissingCards) > 0 {
		fmt.Printf("\n=========================================================\n")
		fmt.Printf("Creating combined file with all unique missing cards...\n")

		// Convert map to sorted slice
		var combinedCards []string
		for card := range allMissingCards {
			combinedCards = append(combinedCards, card)
		}
		sort.Strings(combinedCards)

		fmt.Printf("Total unique missing cards across all cubes: %d\n\n", len(combinedCards))

		if err := writeOutput("all_cubes_missing", combinedCards, format); err != nil {
			return fmt.Errorf("failed to write combined file: %w", err)
		}
	}

	fmt.Println("\n=========================================================")
	fmt.Println("Analysis complete!")
	fmt.Println("=========================================================")

	return nil
}

func writeOutput(baseName string, cards []string, format string) error {
	var filename string
	var err error

	switch format {
	case "text":
		filename = baseName + ".txt"
		err = writeTextFormat(filename, cards)
	case "manabox":
		filename = baseName + "_manabox.csv"
		err = writeManaBoxFormat(filename, cards)
	case "deckbox":
		filename = baseName + "_deckbox.csv"
		err = writeDeckboxFormat(filename, cards)
	}

	if err != nil {
		return err
	}
	fmt.Printf("  ✓ Wrote %s\n", filename)
	return nil
}

func writeTextFormat(filename string, cards []string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, cardName := range cards {
		if _, err := fmt.Fprintln(file, cardName); err != nil {
			return err
		}
	}

	return nil
}

func writeManaBoxFormat(filename string, cards []string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// ManaBox header
	header := []string{"Name", "Quantity"}
	if err := writer.Write(header); err != nil {
		return err
	}

	for _, cardName := range cards {
		record := []string{cardName, "1"}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}

func writeDeckboxFormat(filename string, cards []string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Deckbox header
	header := []string{
		"Count",
		"Tradelist Count",
		"Name",
		"Edition",
		"Card Number",
		"Condition",
		"Language",
		"Foil",
		"Signed",
		"Artist Proof",
		"Altered Art",
		"Misprint",
		"Promo",
		"Textless",
		"My Price",
	}
	if err := writer.Write(header); err != nil {
		return err
	}

	for _, cardName := range cards {
		record := []string{
			"1",         // Count
			"0",         // Tradelist Count
			cardName,    // Name
			"",          // Edition
			"",          // Card Number
			"Near Mint", // Condition
			"English",   // Language
			"",          // Foil
			"",          // Signed
			"",          // Artist Proof
			"",          // Altered Art
			"",          // Misprint
			"",          // Promo
			"",          // Textless
			"",          // My Price
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}

func normalizeCardName(name string) string {
	// Convert to lowercase and trim whitespace
	normalized := strings.ToLower(strings.TrimSpace(name))

	// Handle double-faced cards (e.g., "Front // Back" -> "Front")
	if idx := strings.Index(normalized, "//"); idx != -1 {
		normalized = strings.TrimSpace(normalized[:idx])
	}

	return normalized
}
