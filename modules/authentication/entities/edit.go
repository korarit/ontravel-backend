package entities

type EditUserAPI struct {
	Key		string 	`json:"data_key"` //Key for edit
	NewValue 	string 	`json:"new_value"` //New value for edit
}

