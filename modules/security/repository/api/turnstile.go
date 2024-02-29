package api

import (
	"bytes"
	"encoding/json"
	"log"
	"mime/multipart"
	"net/http"

	"os"

	"backend/modules/security/entities"
)


func TurnstileVeify(token string) (entities.TurnstileType, error) {
	posturl := "https://challenges.cloudflare.com/turnstile/v0/siteverify";

	//formdata body
	body := &bytes.Buffer{};
	writer := multipart.NewWriter(body);
	_ = writer.WriteField("secret", os.Getenv("TURNSTILE_SECRET"));
	_ = writer.WriteField("response", token);
	err := writer.Close();

	r, err := http.NewRequest("POST", posturl, body);
	if err != nil {
		log.Fatalln(err);
		return entities.TurnstileType{}, err;
	}

	r.Header.Add("Content-Type", writer.FormDataContentType());

	client := &http.Client{};
	res, err := client.Do(r);
	if err != nil {
		log.Fatalln(err);
		return entities.TurnstileType{}, err;
	}

	defer res.Body.Close()

	turnstile := entities.TurnstileType{};
	//turnstile := make(map[string]interface{})

	derr := json.NewDecoder(res.Body).Decode(&turnstile);
	if derr != nil {
		return entities.TurnstileType{}, derr
	}

	return turnstile , nil
}