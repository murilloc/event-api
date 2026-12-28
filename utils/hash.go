package utils

import "golang.org/x/crypto/bcrypt"

func HashPassword(passord string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(passord), 14)
	return string(bytes), err
}


func CheckPassword(password,hashedPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil 
}
