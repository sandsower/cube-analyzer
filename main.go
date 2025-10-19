package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cube-analyzer/analyzer"
	"cube-analyzer/manabox"
	"cube-analyzer/output"
)

func main() {
	// Define CLI flags
	manaboxFile := flag.String("collection", "", "Path to ManaBox CSV export file (required)")
	cubeURLs := flag.String("cubes", "", "Comma-separated list of CubeCobra URLs")
	minPrice := flag.Float64("min-price", 0.0, "Minimum card price in USD (default: 0.0)")
	currency := flag.String("currency", "usd", "Currency for prices: usd, eur, or tix (default: usd)")

	flag.Parse()

	// Validate required arguments
	if *manaboxFile == "" {
		fmt.Fprintln(os.Stderr, "Error: -collection flag is required")
		flag.Usage()
		os.Exit(1)
	}

	if *cubeURLs == "" {
		fmt.Fprintln(os.Stderr, "Error: -cubes flag is required")
		flag.Usage()
		os.Exit(1)
	}

	// Run the analyzer
	if err := run(*manaboxFile, *cubeURLs, *minPrice, *currency); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(manaboxFile, cubeURLs string, minPrice float64, currency string) error {
	fmt.Printf("Cube Analyzer - MTG Collection Analysis Tool\n")
	fmt.Printf("============================================\n\n")
	fmt.Printf("Collection file: %s\n", manaboxFile)
	fmt.Printf("Minimum price: %s%.2f\n", getCurrencySymbol(currency), minPrice)
	fmt.Printf("Currency: %s\n\n", strings.ToUpper(currency))

	// Parse ManaBox CSV
	fmt.Println("Parsing ManaBox collection...")
	cards, err := manabox.ParseCSV(manaboxFile)
	if err != nil {
		return fmt.Errorf("failed to parse ManaBox file: %w", err)
	}
	fmt.Printf("Loaded %d cards from collection\n", len(cards))

	// Split cube URLs
	cubeURLList := strings.Split(cubeURLs, ",")
	for i := range cubeURLList {
		cubeURLList[i] = strings.TrimSpace(cubeURLList[i])
	}

	// Create analyzer and run analysis
	a := analyzer.NewAnalyzer()
	results, err := a.Analyze(cards, cubeURLList, minPrice, currency)
	if err != nil {
		return fmt.Errorf("analysis failed: %w", err)
	}

	// Write output files
	fmt.Println("\n============================================")
	fmt.Println("Writing output files...")
	fmt.Println("============================================\n")

	// Extract base filename without extension
	baseName := filepath.Base(manaboxFile)
	ext := filepath.Ext(baseName)
	if ext != "" {
		baseName = baseName[:len(baseName)-len(ext)]
	}

	// Write cards IN cubes
	inCubesFile := baseName + "_in_cubes.csv"
	fmt.Printf("Writing %d cards to %s...\n", len(results.InCubes), inCubesFile)
	if err := output.WriteCSV(inCubesFile, results.InCubes, currency); err != nil {
		return fmt.Errorf("failed to write in-cubes file: %w", err)
	}
	fmt.Printf("✓ Successfully wrote %s\n\n", inCubesFile)

	// Write cards NOT in cubes
	notInCubesFile := baseName + "_not_in_cubes.csv"
	fmt.Printf("Writing %d cards to %s...\n", len(results.NotInCubes), notInCubesFile)
	if err := output.WriteCSV(notInCubesFile, results.NotInCubes, currency); err != nil {
		return fmt.Errorf("failed to write not-in-cubes file: %w", err)
	}
	fmt.Printf("✓ Successfully wrote %s\n\n", notInCubesFile)

	// Calculate total values
	totalInCubes := 0.0
	for _, result := range results.InCubes {
		totalInCubes += result.Card.Price * float64(result.Card.Quantity)
	}

	totalNotInCubes := 0.0
	for _, result := range results.NotInCubes {
		totalNotInCubes += result.Card.Price * float64(result.Card.Quantity)
	}

	// Summary
	fmt.Println("============================================")
	fmt.Println("Summary")
	fmt.Println("============================================")
	fmt.Printf("Cards IN cubes:     %d (value: %s%.2f)\n", len(results.InCubes), getCurrencySymbol(currency), totalInCubes)
	fmt.Printf("Cards NOT in cubes: %d (value: %s%.2f)\n", len(results.NotInCubes), getCurrencySymbol(currency), totalNotInCubes)
	fmt.Printf("Total value:        %s%.2f\n", getCurrencySymbol(currency), totalInCubes+totalNotInCubes)
	fmt.Println("============================================")

	return nil
}

func getCurrencySymbol(currency string) string {
	switch strings.ToLower(currency) {
	case "usd":
		return "$"
	case "eur":
		return "€"
	case "tix":
		return ""
	default:
		return ""
	}
}

