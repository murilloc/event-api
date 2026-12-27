package utils

import "golang.org/x/crypto/bcrypt"

func HashPassword(passord string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(passord), 14)

	return string(bytes), err
}
