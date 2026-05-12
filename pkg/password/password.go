package password

import "golang.org/x/crypto/bcrypt"

// Hash bcrypt hashes the plain password
func Hash(plain string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(plain), 12)
	return string(bytes), err
}

// Check compares plain password against stored hash
func Check(plain, hash string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
