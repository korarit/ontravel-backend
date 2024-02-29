package entities

type ForgetAPI struct {
	Type		string 	`json:"type"`
	Username 	string 	`json:"username"`
	OTP			string 	`json:"otp"`
	OTPCode 	string 	`json:"otp_code"`
	NewPassword string 	`json:"new_password"`
}

type ForgetGetOTP struct {
	Type		string 	`json:"type"`
	Username 	string 	`json:"username"`
}

type HaveUserRequest struct {
	Type	 string `json:"type"`
	Username string `json:"username"`
}