package entities

type LocationPlace struct {
	Latitude 	float64 	`json:"latitude"`
	Longitude 	float64 	`json:"longitude"`

	Province 	string 	`json:"province"`
	Amphoe 	string 	`json:"amphoe"`
	District 	string 	`json:"district"`
	Zipcode 	string 	`json:"zipcode"`
}

type ContactsPlace struct {
	ContactType 	string 	`json:"type"`
	ContactData 	string 	`json:"data"`
}

type PlaceData struct {
	Name				string 				`json:"name"` //Key
	Description 		string 				`json:"description"` //New value
	TypePlace 			[]string 			`json:"type_place"` //New value 
	Contacts 			[]ContactsPlace 	`json:"contacts"` //New value 
	Location 			LocationPlace 		`json:"location"` //New value 
}