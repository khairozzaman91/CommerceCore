package middlewares

import (
	"Ecommerce/config"
	"Ecommerce/utils"
	"crypto/hmac"
	"crypto/sha256"
	"net/http"
	"strings"
)

func Authorization(cnf *config.Config) Middleware {

	return func(next http.Handler) http.Handler {

		authHandler := func(w http.ResponseWriter, r *http.Request) {

			header := r.Header.Get("Authorization")

			if header == "" {
				http.Error(w, "Unauthorized: No token provided", http.StatusUnauthorized)
				return
			}

			headerArr := strings.Split(header, " ")

			if len(headerArr) != 2 || headerArr[0] != "Bearer" {
				http.Error(w, "Unauthorized: Invalid token format", http.StatusUnauthorized)
				return
			}

			accesstoken := headerArr[1]
			tokenPart := strings.Split(accesstoken, ".")

			if len(tokenPart) != 3 {
				http.Error(w, "Unauthorized: Token structure is invalid", http.StatusUnauthorized)
				return
			}

			headerPart := tokenPart[0]
			claimPart := tokenPart[1]
			signaturePart := tokenPart[2]

			headerPayloadMessage := headerPart + "." + claimPart
			byteheaderPayloadMessage := []byte(headerPayloadMessage)

			secretKeyMsg := []byte(cnf.JwtSecertKey)

			h := hmac.New(sha256.New, secretKeyMsg)
			h.Write(byteheaderPayloadMessage)

			signature := h.Sum(nil)
			newSignature := utils.Base64UrlEncode(signature)

			if newSignature != signaturePart {
				http.Error(w, "Unauthorized: Signature mismatch", http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		}

		return http.HandlerFunc(authHandler)
	}
}