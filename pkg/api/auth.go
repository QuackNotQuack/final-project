package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// jwtPayload represents the data stored inside a JWT token
type jwtPayload struct {
	Hash string `json:"hash"`
	Exp  int64  `json:"exp"`
}

// auth is a middleware that checks JWT token validity
func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if pass == "" {
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err != nil || !validateJWT(cookie.Value, pass) {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

// signinHandler authenticates a user by comparing the provided password
// with the value stored in TODO_PASSWORD
func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, jsonErr{Error: "method not allowed"})
		return
	}

	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: "invalid json"})
		return
	}

	pass := os.Getenv("TODO_PASSWORD")
	if pass == "" {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: "auth disabled"})
		return
	}
	if req.Password != pass {
		writeJSON(w, http.StatusUnauthorized, jsonErr{Error: "invalid password"})
		return
	}

	tok, err := makeJWT(pass, 8*time.Hour)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, jsonErr{Error: "token generation failed"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"token": tok})
}

// makeJWT creates a JWT token signed with HMAC-SHA256 using the given password
// The payload contains a hash of the password and expiration timestamp
func makeJWT(password string, ttl time.Duration) (string, error) {
	header := base64URLEncode([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload, _ := json.Marshal(jwtPayload{
		Hash: sha256Hex(password),
		Exp:  time.Now().Add(ttl).Unix(),
	})
	body := base64URLEncode(payload)
	signature := signHS256(fmt.Sprintf("%s.%s", header, body), password)
	return fmt.Sprintf("%s.%s", fmt.Sprintf("%s.%s", header, body), signature), nil
}

// validateJWT verifies token signature, expiration, and password hash
func validateJWT(token, password string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false
	}

	unsigned := parts[0] + "." + parts[1]
	expected := signHS256(unsigned, password)
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return false
	}

	payloadJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}

	var payload jwtPayload
	if err := json.Unmarshal(payloadJSON, &payload); err != nil {
		return false
	}

	if time.Now().Unix() > payload.Exp {
		return false
	}

	return payload.Hash == sha256Hex(password)
}

// signHS256 signs a message using HMAC-SHA256 with the provided secret key
func signHS256(message, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(message))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// sha256Hex returns the SHA-256 hash of a string
func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%x", sum)
}

// base64URLEncode encodes data using URL-safe base64
func base64URLEncode(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}
