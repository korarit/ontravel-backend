package entities

type LocationHotel struct {
	Latitude 	float64 	`json:"latitude"`
	Longitude 	float64 	`json:"longitude"`

	Province 	string 	`json:"province"`
	Amphoe 	string 	`json:"amphoe"`
	District 	string 	`json:"district"`
	Zipcode 	string 	`json:"zipcode"`
}

type ContactsHotel struct {
	ContactType 	string 	`json:"type"`
	ContactData 	string 	`json:"data"`
}

type RoomData struct {
	RoomId					int64
	RoomName				string
	Scenery					string
	Price					float64
	BedType					string
	Size					string
}

type HotelData struct {
	Name				string 				`json:"name"` //Key
	Description 		string 				`json:"description"` //New value
	TypeHotel 			[]string 			`json:"type_hotel"` //New value 
	Contacts 			[]ContactsHotel 	`json:"contacts"` //New value 
	Location 			LocationHotel 		`json:"location"` //New value 


	Service 			[]string 			`json:"service"`
	Facilities 			[]string 			`json:"facilities"`
	Rooms 				[]RoomData 		`json:"rooms"`
}