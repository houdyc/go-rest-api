package utils

import (
	"auth-module/pkg/config"

	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/pbkdf2"
)

const (
	iterations = 100000
	keyLength  = 64
)

func GenerateSalt() string {
	random := make([]byte, 60)
	rand.Read(random)
	hash := sha256.Sum256(random)
	return hex.EncodeToString(hash[:])
}

func HashPassword(password string) string {
	salt := GenerateSalt()
	hashed := pbkdf2.Key([]byte(password), []byte(salt), iterations, keyLength, sha512.New)
	return salt + hex.EncodeToString(hashed)
}

func CheckPassword(storedPassword, providedPassword string) bool {
	if len(storedPassword) < 64 {
		return false
	}
	salt := storedPassword[:64]
	storedHash := storedPassword[64:]
	hashed := pbkdf2.Key([]byte(providedPassword), []byte(salt), iterations, keyLength, sha512.New)
	return subtle.ConstantTimeCompare([]byte(storedHash), []byte(hex.EncodeToString(hashed))) == 1
}

func EncryptSession(token string) (string, error) {
	cfg := config.Load()
	key, err := base64.URLEncoding.DecodeString(cfg.FERNET_KEY)
	if err != nil {
		return "", errors.New("invalid fernet key")
	}
	if len(key) != 32 {
		return "", errors.New("fernet key must be 32 bytes")
	}

	signingKey := key[:16]
	encryptionKey := key[16:]

	plaintext := []byte(token)
	padLen := aes.BlockSize - (len(plaintext) % aes.BlockSize)
	for i := 0; i < padLen; i++ {
		plaintext = append(plaintext, byte(padLen))
	}

	iv := make([]byte, aes.BlockSize)
	if _, err := rand.Read(iv); err != nil {
		return "", err
	}

	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return "", err
	}
	ciphertext := make([]byte, len(plaintext))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ciphertext, plaintext)

	now := make([]byte, 8)
	binary.BigEndian.PutUint64(now, uint64(time.Now().Unix()))

	var payload []byte
	payload = append(payload, 0x80)
	payload = append(payload, now...)
	payload = append(payload, iv...)
	payload = append(payload, ciphertext...)

	mac := hmac.New(sha256.New, signingKey)
	mac.Write(payload)
	payload = append(payload, mac.Sum(nil)...)

	return base64.URLEncoding.EncodeToString(payload), nil
}

func DecryptSession(encoded string) (string, error) {
	cfg := config.Load()
	key, err := base64.URLEncoding.DecodeString(cfg.FERNET_KEY)
	if err != nil {
		return "", errors.New("invalid fernet key")
	}
	if len(key) != 32 {
		return "", errors.New("fernet key must be 32 bytes")
	}

	signingKey := key[:16]
	encryptionKey := key[16:]

	payload, err := base64.URLEncoding.DecodeString(encoded)
	if err != nil {
		return "", errors.New("invalid token encoding")
	}

	if len(payload) < 73 {
		return "", errors.New("token too short")
	}

	if payload[0] != 0x80 {
		return "", errors.New("unsupported fernet version")
	}

	macStart := len(payload) - 32
	message := payload[:macStart]
	tokenMAC := payload[macStart:]

	mac := hmac.New(sha256.New, signingKey)
	mac.Write(message)
	expectedMAC := mac.Sum(nil)
	if !hmac.Equal(tokenMAC, expectedMAC) {
		return "", errors.New("invalid token signature")
	}

	iv := message[9:25]
	ciphertext := message[25:]

	if len(ciphertext)%aes.BlockSize != 0 {
		return "", errors.New("invalid ciphertext length")
	}

	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return "", err
	}
	plaintext := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plaintext, ciphertext)

	if len(plaintext) == 0 {
		return "", errors.New("empty plaintext")
	}
	padLen := int(plaintext[len(plaintext)-1])
	if padLen < 1 || padLen > aes.BlockSize {
		return "", errors.New("invalid padding")
	}
	for i := 0; i < padLen; i++ {
		if plaintext[len(plaintext)-1-i] != byte(padLen) {
			return "", errors.New("invalid padding")
		}
	}
	plaintext = plaintext[:len(plaintext)-padLen]

	return string(plaintext), nil
}

func CreateAccessToken(data AccessTokenPayload) (AccessToken, error) {
	cfg := config.Load()
	payloadBytes, err := json.Marshal(data)
	if err != nil {
		return AccessToken{}, err
	}

	var payloadMap map[string]interface{}
	if err := json.Unmarshal(payloadBytes, &payloadMap); err != nil {
		return AccessToken{}, err
	}

	exp := time.Now().Add(24 * time.Hour).Unix()
	payloadMap["exp"] = float64(exp)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims(payloadMap))

	tokenString, err := token.SignedString([]byte(cfg.JWT_SECRET))
	if err != nil {
		return AccessToken{}, err
	}

	return AccessToken{
		AccessToken: tokenString,
	}, nil
}

func DecodeAccessToken(tokenString string) (map[string]interface{}, error) {
	cfg := config.Load()

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(cfg.JWT_SECRET), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return map[string]interface{}(claims), nil
}
