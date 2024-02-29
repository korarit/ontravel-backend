package usecase

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"backend/modules/contentSafety/entities"
)

func ContentTextSafety(text string) (entities.AnalysisTextContent, error) {
	posturl := "https://ontravel.cognitiveservices.azure.com/contentsafety/text:analyze?api-version=2023-10-01"

	body := []byte(`{
		"text": "`+text+`",
		"categories": ["Hate","Sexual","SelfHarm","Violence"],
		"haltOnBlocklistHit": true,
		"outputType": "EightSeverityLevels"
	}`)

	r, err := http.NewRequest("POST", posturl, bytes.NewBuffer(body))
	if err != nil {
		log.Fatal(err)
		return entities.AnalysisTextContent{}, err
	}

	r.Header.Add("Content-Type", "application/json")
	r.Header.Add("Ocp-Apim-Subscription-Key", os.Getenv("CONTENTSAFETY_TEXT_KEY"))

	client := &http.Client{}
	res, err := client.Do(r)
	if err != nil {
		log.Fatal(err)
		return entities.AnalysisTextContent{}, err
	}

	defer res.Body.Close()

	analysis := &entities.AnalysisTextContent{}
	derr := json.NewDecoder(res.Body).Decode(analysis)
	if derr != nil {
		log.Fatal(err)
		return entities.AnalysisTextContent{}, derr
	}
	return *analysis , nil
}