package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
)

type Header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

type Payload struct {
	Sub         int    `json:"sub"` // user id
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	IsShopOwner bool   `json:"is_shop_owner"`
}

func CreateJwt(secert string, data Payload) (string, error) {

	// object create

	header := Header{
		Alg: "HS256",
		Typ: "JWT",
	}

	// header k marshal use kore byte array te convert korthe hobe.......

	bytearrHeader, err := json.Marshal(header)

	if err != nil {
		return "", err
	}

	// payload k byte arr te convert korthe hobe

	byteArrPayload, err := json.Marshal(data)

	if err != nil {
		return "", err
	}

	// header & payload byte k base64 convert

	headerbB64 := Base64UrlEncode(bytearrHeader)
	payloadB64 := Base64UrlEncode(byteArrPayload)

	// headerb64 and payloadb64 (.) diye connect korbo

	msg := headerbB64 + "." + payloadB64

	// msg k abr byte arr te convert korbo

	byteArrMessage := []byte(msg)

	// singture ready kora  & secert k byte convert korlm

	byteArrSecert := []byte(secert)

	// hmac use kore

	h := hmac.New(sha256.New, byteArrSecert)
	h.Write(byteArrMessage)

	// signature banabo

	signature := h.Sum(nil)
	signatureB64 := Base64UrlEncode(signature)

	jwt := headerbB64 + "." + payloadB64 + "." + signatureB64

	return jwt, nil

}
