package entities

type CategoryAnalysisTextContent struct {
	Category string `json:"category"`
	Severity int    `json:"severity"`
}
type AnalysisTextContent struct {
	BlocklistsMatch   []string `json:"blocklistsMatch"`
	CategoriesAnalysis []CategoryAnalysisTextContent `json:"categoriesAnalysis"`
}

type InputsafetyTextType struct {
	Input []string `json:"input"`
}