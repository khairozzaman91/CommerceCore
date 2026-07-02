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
	Sub         uint   `json:"sub"` 
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
	IsShopOwner bool   `json:"is_shop_owner"`
}

func CreateJwt(secret string, data Payload) (string, error) {

	header := Header{
		Alg: "HS256",
		Typ: "JWT",
	}

	bytearrHeader, err := json.Marshal(header)
	if err != nil {
		return "", err
	}

	byteArrPayload, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	headerbB64 := Base64UrlEncode(bytearrHeader)
	payloadB64 := Base64UrlEncode(byteArrPayload)

	msg := headerbB64 + "." + payloadB64

	byteArrMessage := []byte(msg)
	byteArrSecret := []byte(secret)

	h := hmac.New(sha256.New, byteArrSecret)
	h.Write(byteArrMessage)

	signature := h.Sum(nil)
	signatureB64 := Base64UrlEncode(signature)

	jwt := headerbB64 + "." + payloadB64 + "." + signatureB64

	return jwt, nil
}