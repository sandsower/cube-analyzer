package manabox

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"cube-analyzer/types"
)

// ParseCSV reads a ManaBox CSV export and returns a list of cards
func ParseCSV(filename string) ([]types.Card, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Read header row
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	// Map column names to indices
	colMap := make(map[string]int)
	for i, col := range header {
		colMap[strings.TrimSpace(col)] = i
	}

	// Validate required columns
	requiredCols := []string{"Name"}
	for _, col := range requiredCols {
		if _, ok := colMap[col]; !ok {
			return nil, fmt.Errorf("missing required column: %s", col)
		}
	}

	// Read all cards
	var cards []types.Card
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read record: %w", err)
		}

		card := types.Card{
			Name:          getValue(record, colMap, "Name"),
			SetCode:       getValue(record, colMap, "Set Code"),
			SetName:       getValue(record, colMap, "Set Name"),
			CollectorNum:  getValue(record, colMap, "Collector Number"),
			ScryfallID:    getValue(record, colMap, "Scryfall ID"),
			Condition:     getValue(record, colMap, "Condition"),
			Language:      getValue(record, colMap, "Language"),
			Rarity:        getValue(record, colMap, "Rarity"),
		}

		// Parse boolean Foil field
		foilStr := getValue(record, colMap, "Foil")
		card.Foil = strings.ToLower(foilStr) == "true" || foilStr == "1" || strings.ToLower(foilStr) == "foil"

		// Parse integer Quantity field
		if qtyStr := getValue(record, colMap, "Quantity"); qtyStr != "" {
			if qty, err := strconv.Atoi(qtyStr); err == nil {
				card.Quantity = qty
			} else {
				card.Quantity = 1 // Default to 1 if parsing fails
			}
		} else {
			card.Quantity = 1
		}

		// Parse float PurchasePrice field
		if priceStr := getValue(record, colMap, "Purchase Price"); priceStr != "" {
			if price, err := strconv.ParseFloat(priceStr, 64); err == nil {
				card.PurchasePrice = price
			}
		}

		cards = append(cards, card)
	}

	return cards, nil
}

// getValue safely retrieves a value from a CSV record by column name
func getValue(record []string, colMap map[string]int, colName string) string {
	if idx, ok := colMap[colName]; ok && idx < len(record) {
		return strings.TrimSpace(record[idx])
	}
	return ""
}
