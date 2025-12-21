package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: deckbox-converter <input.csv>")
		os.Exit(1)
	}

	inputFile := os.Args[1]

	// Create output filename with _deckbox suffix
	ext := filepath.Ext(inputFile)
	baseName := strings.TrimSuffix(inputFile, ext)
	outputFile := baseName + "_deckbox" + ext

	if err := convertToDeckbox(inputFile, outputFile); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Converted %s -> %s\n", inputFile, outputFile)
}

func convertToDeckbox(inputFile, outputFile string) error {
	// Open input file
	inFile, err := os.Open(inputFile)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer inFile.Close()

	// Read input CSV
	reader := csv.NewReader(inFile)
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) == 0 {
		return fmt.Errorf("empty CSV file")
	}

	// Create output file
	outFile, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	writer := csv.NewWriter(outFile)
	defer writer.Flush()

	// Check if this is a $1min file or has "deckbox" in the name (should mark for tradelist)
	isTradelistFile := strings.Contains(inputFile, "$1min") || strings.Contains(strings.ToLower(inputFile), "deckbox")

	// Map column names to indices
	header := records[0]
	colMap := make(map[string]int)
	for i, col := range header {
		colMap[col] = i
	}

	// Write Deckbox header
	deckboxHeader := []string{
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
	if err := writer.Write(deckboxHeader); err != nil {
		return fmt.Errorf("failed to write header: %w", err)
	}

	// Convert each record
	for i := 1; i < len(records); i++ {
		record := records[i]

		name := getValue(record, colMap, "Name")
		quantity := getValue(record, colMap, "Quantity")

		// Try both analysis format and ManaBox format column names
		setCode := getValue(record, colMap, "Set Code")
		if setCode == "" {
			setCode = getValue(record, colMap, "Set code")
		}

		collectorNum := getValue(record, colMap, "Collector Number")
		if collectorNum == "" {
			collectorNum = getValue(record, colMap, "Collector number")
		}

		foil := getValue(record, colMap, "Foil")

		// Try to get price from different possible columns
		price := getValue(record, colMap, "Price")
		if price == "" {
			price = getValue(record, colMap, "Purchase price")
		}

		// Convert foil to deckbox format
		foilVal := ""
		if strings.ToLower(foil) == "true" || strings.ToLower(foil) == "foil" {
			foilVal = "foil"
		}

		// Set tradelist count based on whether this is a $1min file
		tradelistCount := "0"
		if isTradelistFile {
			tradelistCount = quantity
		}

		deckboxRecord := []string{
			quantity,        // Count
			tradelistCount,  // Tradelist Count
			name,           // Name
			setCode,        // Edition (Set Code)
			collectorNum,   // Card Number
			"Near Mint",    // Condition (default)
			"English",      // Language (default)
			foilVal,        // Foil
			"",             // Signed
			"",             // Artist Proof
			"",             // Altered Art
			"",             // Misprint
			"",             // Promo
			"",             // Textless
			price,          // My Price
		}

		if err := writer.Write(deckboxRecord); err != nil {
			return fmt.Errorf("failed to write record: %w", err)
		}
	}

	return nil
}

func getValue(record []string, colMap map[string]int, colName string) string {
	if idx, ok := colMap[colName]; ok && idx < len(record) {
		return record[idx]
	}
	return ""
}
