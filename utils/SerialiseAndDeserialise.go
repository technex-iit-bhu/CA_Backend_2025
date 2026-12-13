package utils

import (
	"CA_Portal_backend/config"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func getSerialKey() ([]byte, error) {
	secret := config.Config("JWT_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("JWT_SECRET is not configured")
	}
	return []byte(secret), nil
}

func getRecoveryKey() ([]byte, error) {
	secret := config.Config("RECOVERY_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("RECOVERY_SECRET is not configured")
	}
	return []byte(secret), nil
}

func SerialiseUser(username string) (string, error) {
	key, err := getSerialKey()
	if err != nil {
		return "", err
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": username,
		"exp":      time.Now().Add(7 * 24 * time.Hour).Unix(),
	})
	signedToken, err := token.SignedString(key)
	if err != nil {
		return "", err
	}
	return signedToken, nil
}

func DeserialiseUser(signedToken string) (string, error) {
	key, err := getSerialKey()
	if err != nil {
		return "", err
	}
	token, err := jwt.Parse(signedToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return key, nil
	})

	if err != nil {
		return "", fmt.Errorf("error parsing token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", fmt.Errorf("invalid token or claims")
	}

	exp, ok := claims["exp"].(float64)
	if !ok {
		return "", fmt.Errorf("invalid token: expiration claim missing")
	}

	if time.Now().After(time.Unix(int64(exp), 0)) {
		return "", fmt.Errorf("token expired")
	}

	username, ok := claims["username"].(string)
	if !ok || username == "" {
		return "", fmt.Errorf("username claim is missing or not a string")
	}

	return username, nil
}

func SerialiseRecovery(username string) (string, error) {
	key, err := getRecoveryKey()
	if err != nil {
		return "", err
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username":   username,
		"expires_at": time.Now().Add(10 * time.Minute).Unix(),
	})
	signedToken, err := token.SignedString(key)
	if err != nil {
		return "", err
	}
	return signedToken, nil
}

func DeserialiseRecovery(signedToken string) (string, error) {
	key, err := getRecoveryKey()
	if err != nil {
		return "", err
	}
	token, err := jwt.Parse(signedToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return key, nil
	})

	if err != nil || token == nil || !token.Valid {
		return "", fmt.Errorf("invalid recovery token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", fmt.Errorf("invalid recovery claims")
	}
	exp, ok := claims["expires_at"].(float64)
	if !ok {
		return "", fmt.Errorf("missing expiration claim")
	}
	if time.Now().After(time.Unix(int64(exp), 0)) {
		return "", fmt.Errorf("expired")
	}
	username, ok := claims["username"].(string)
	if !ok || username == "" {
		return "", fmt.Errorf("invalid username claim")
	}
	return username, nil
}
