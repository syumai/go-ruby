package internal

import (
	"encoding/base64"
	"golang.org/x/crypto/bcrypt"
)

func password(op, encoded, hash string, cost int) response {
	secret, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(secret) > 72 {
		return response{"error": "invalid password length"}
	}
	switch op {
	case "create":
		if cost >= 4 && cost <= 14 {
			h, err := bcrypt.GenerateFromPassword(secret, cost)
			if err == nil {
				return response{"hash": string(h)}
			}
		}
	case "compare":
		if n, err := bcrypt.Cost([]byte(hash)); err == nil && n <= 14 {
			return response{"valid": bcrypt.CompareHashAndPassword([]byte(hash), secret) == nil}
		}
	}
	return response{"error": "invalid bcrypt hash or unsupported cost"}
}
