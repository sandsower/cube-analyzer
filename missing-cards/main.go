package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"cube-analyzer/cubecobra"
	"cube-analyzer/manabox"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Println("Usage: missing-cards <collection1.csv> <collection2.csv> <cube-urls>")
		os.Exit(1)
	}

	collection1 := os.Args[1]
	collection2 := os.Args[2]
	cubeURLs := os.Args[3]

	if err := run(collection1, collection2, cubeURLs); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(collection1Path, collection2Path, cubeURLs string) error {
	fmt.Printf("Missing Cards Analyzer - Find cards from cubes you don't own\n")
	fmt.Printf("=========================================================\n\n")

	// Load both collections
	fmt.Println("Loading collections...")
	cards1, err := manabox.ParseCSV(collection1Path)
	if err != nil {
		return fmt.Errorf("failed to parse collection 1: %w", err)
	}
	fmt.Printf("Loaded %d cards from %s\n", len(cards1), filepath.Base(collection1Path))

	cards2, err := manabox.ParseCSV(collection2Path)
	if err != nil {
		return fmt.Errorf("failed to parse collection 2: %w", err)
	}
	fmt.Printf("Loaded %d cards from %s\n", len(cards2), filepath.Base(collection2Path))

	// Build owned cards set (normalized names)
	ownedCards := make(map[string]bool)
	for _, card := range cards1 {
		normalized := normalizeCardName(card.Name)
		ownedCards[normalized] = true
	}
	for _, card := range cards2 {
		normalized := normalizeCardName(card.Name)
		ownedCards[normalized] = true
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
			// Write ManaBox format
			manaboxFile := fmt.Sprintf("%s_missing_manabox.csv", cubeID)
			if err := writeManaBoxFormat(manaboxFile, missingCards); err != nil {
				return fmt.Errorf("failed to write manabox file: %w", err)
			}
			fmt.Printf("  ✓ Wrote %s\n", manaboxFile)

			// Write Deckbox format
			deckboxFile := fmt.Sprintf("%s_missing_deckbox.csv", cubeID)
			if err := writeDeckboxFormat(deckboxFile, missingCards); err != nil {
				return fmt.Errorf("failed to write deckbox file: %w", err)
			}
			fmt.Printf("  ✓ Wrote %s\n", deckboxFile)
		}
	}

	// Write combined files with all unique missing cards
	if len(allMissingCards) > 0 {
		fmt.Printf("\n=========================================================\n")
		fmt.Printf("Creating combined files with all unique missing cards...\n")

		// Convert map to sorted slice
		var combinedCards []string
		for card := range allMissingCards {
			combinedCards = append(combinedCards, card)
		}
		sort.Strings(combinedCards)

		fmt.Printf("Total unique missing cards across all cubes: %d\n\n", len(combinedCards))

		// Write combined ManaBox format
		combinedManaboxFile := "all_cubes_missing_manabox.csv"
		if err := writeManaBoxFormat(combinedManaboxFile, combinedCards); err != nil {
			return fmt.Errorf("failed to write combined manabox file: %w", err)
		}
		fmt.Printf("✓ Wrote %s\n", combinedManaboxFile)

		// Write combined Deckbox format
		combinedDeckboxFile := "all_cubes_missing_deckbox.csv"
		if err := writeDeckboxFormat(combinedDeckboxFile, combinedCards); err != nil {
			return fmt.Errorf("failed to write combined deckbox file: %w", err)
		}
		fmt.Printf("✓ Wrote %s\n", combinedDeckboxFile)
	}

	fmt.Println("\n=========================================================")
	fmt.Println("Analysis complete!")
	fmt.Println("=========================================================")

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
