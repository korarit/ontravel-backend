package thsms

import (
	"bytes"
	"encoding/json"
	"net/http"
	"log"
	"os"
	"errors"

	"backend/modules/security/entities"
)

func SendSMSApi(text string, phone_number string) (bool, error) {
	posturl := "https://thsms.com/api/send-sms"

	body := []byte(`{
		"sender": "`+os.Getenv("THSMS_SENDER")+`",
		"msisdn": ["`+phone_number+`"],
		"message": "`+text+`"
	}`)

	r, err := http.NewRequest("POST", posturl, bytes.NewBuffer(body))
	r.Header.Add("Content-Type", "application/json")
	r.Header.Add("Authorization", "Bearer "+os.Getenv("THSMS_API_KEY"))

	client := &http.Client{}
	res, err := client.Do(r)
	if err != nil {
		log.Fatal("send sms failed (API error)")
		return false, errors.New("send sms failed (API error)")
	}

	defer res.Body.Close()

	result := &entities.THSMSResponse{}
	derr := json.NewDecoder(res.Body).Decode(result)
	if derr != nil {
		log.Fatal("sms failed json decode (API error)")
		return false, errors.New("sms failed json decode (API error)")
	}

	if result.Code != 200 || result.Message != "OK" {
		return false, nil
	}

	//ส่ง SMS สำเร็จ
	return true, nil
}