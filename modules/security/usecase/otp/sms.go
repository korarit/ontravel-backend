package otp

import (
	"errors"
	"log"
	"math/rand"
	"os"
	"strconv"
	"time"

	"golang.org/x/crypto/bcrypt"

	"backend/modules/security/entities"
	"backend/modules/security/repository/api/thsms"
	"backend/modules/security/repository/mongodb/otpdb"
)

func generateOTP(length int) string {
	rand.Seed(time.Now().UnixNano())
	otp := make([]rune, length)
	digits := []rune("0123456789")

	for i := range otp {
		otp[i] = digits[rand.Intn(len(digits))]
	}

	return string(otp)
}

func generateOTPCode(length int) string {
	rand.Seed(time.Now().UnixNano())
	otp := make([]rune, length)
	alphanumerics := []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

	for i := range otp {
		otp[i] = alphanumerics[rand.Intn(len(alphanumerics))]
	}

	return string(otp)
}

func SendSMS(phone_number string, IPAddress string, UseFor string) (entities.OTPData, error) {

	OTP := generateOTP(6)
	OTPCode := generateOTPCode(8)

	text := "OnTravel OTP: " + OTP + " Code: " + OTPCode

	//ส่ง SMS ไปยังเบอร์โทรศัพท์ที่ผู้ใช้กรอกเข้ามา
	result, err := thsms.SendSMSApi(text, phone_number)
	if result != true {
		return entities.OTPData{}, errors.New("send SMS failed") // Fix: Changed "Send SMS failed" to "send SMS failed"
	}

	//ดูเวลาปัจจุบัน UTC+7
	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		return entities.OTPData{}, errors.New("Load Location failed")
	}

	now := time.Now().In(loc)
	//เวลาปัจจุบันเป็น Milisencond;
	NowTime := now.UnixMilli()

	//เวลาหมดอายุตามที่ตั้งค่าไว้ในไฟล์ .env
	//string to int64
	expire_time, errz := strconv.Atoi(os.Getenv("OTP_TIME_EXPIRE"))
	if errz != nil {
		log.Println(err)
		return entities.OTPData{}, errors.New("OTP_TIME_EXPIRE is invalid")
	}

	//เวลาหมดอายุของ OTP คือ 1800 วินาหลังจากนี้
	ExpireTime := now.Add(time.Duration(expire_time) * time.Second).UnixMilli()

	//encrypt OTP
	OTPhash, err := bcrypt.GenerateFromPassword([]byte(OTP), 14)
	if err != nil {
		return entities.OTPData{}, errors.New("encrypt OTP failed")
	}

	//เก็บข้อมูลลงฐานข้อมูล
	d, err := otpdb.InsertToDB("sms", phone_number, UseFor, string(OTPhash), OTPCode, NowTime, ExpireTime, IPAddress)
	if d != true || err != nil {
		return entities.OTPData{}, errors.New("Insert to DB failed")
	}

	return entities.OTPData{OTPCode: OTPCode, NowTime: NowTime, ExpireTime: ExpireTime}, nil
}

func VerifySMS(OTP string, OTPCode string, Receiver string, UseFor string) (bool, error) {
	//ดูเวลาปัจจุบัน UTC+7
	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		return false, errors.New("Load Location failed")
	}
	now := time.Now().In(loc).UnixMilli()

	//ดึงข้อมูล OTP จากฐานข้อมูล
	var data entities.OtpDBFind
	status, data, err := otpdb.FindOtpByCode(OTPCode)

	if status != true || err != nil {
		return false, errors.New("OTP not found")
	}

	//เช็คว่า OTP ที่ผู้ใช้กรอกเข้ามาตรงกับที่อยู่ในฐานข้อมูลหรือไม่
	HashCheck := bcrypt.CompareHashAndPassword([]byte(data.Otp), []byte(OTP))
	if HashCheck != nil {
		return false, errors.New("OTP not match")
	}

	if data.ExpireTime < now {
		return false, errors.New("OTP expired")
	}

	if data.Receiver != Receiver {
		return false, errors.New("Receiver not match")
	}

	if data.UseFor != UseFor {
		return false, errors.New("UseFor not match")
	}

	//เปลี่ยนสถานะ OTP ในฐานข้อมูลเป็น verify
	results := otpdb.UpdateVerify(OTPCode)
	if results != true {
		return false, errors.New("Update verify failed")
	}

	return true, nil

}
