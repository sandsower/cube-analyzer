package types

// Card represents a Magic: The Gathering card
type Card struct {
	Name           string
	SetCode        string
	SetName        string
	CollectorNum   string
	Foil           bool
	Quantity       int
	ScryfallID     string
	PurchasePrice  float64
	Condition      string
	Language       string
	Rarity         string

	// Price data from Scryfall
	Price          float64
	PriceCurrency  string

	// Card properties from Scryfall
	Colors         []string  // Color identity: W, U, B, R, G
	ColorIdentity  string    // Derived string for sorting

	// Cube data
	InCubes        []string  // List of cube IDs/names this card is in
	CubePercentage float64   // Percentage of cubes on CubeCobra containing this card
}

// CubeData represents data from a CubeCobra cube
type CubeData struct {
	ID       string
	Name     string
	CardList []string // List of card names in the cube
}

// AnalysisResult represents the final analysis result for a card
type AnalysisResult struct {
	Card           Card
	InUserCubes    []string  // Which of the user's specified cubes contain this card
	GlobalPercent  float64   // Percentage across all cubes on CubeCobra
}
