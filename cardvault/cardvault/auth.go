package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

const passwordIterations = 120000

type tokenStore struct {
	sync.RWMutex
	users map[string]string
}

func newTokenStore() *tokenStore {
	return &tokenStore{users: make(map[string]string)}
}

func (s *tokenStore) issue(username string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)
	s.Lock()
	s.users[token] = username
	s.Unlock()
	return token, nil
}

func (s *tokenStore) resolve(token string) (string, bool) {
	s.RLock()
	defer s.RUnlock()
	username, ok := s.users[token]
	return username, ok
}

type app struct {
	db        *sql.DB
	tokens    *tokenStore
	assetRoot string
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

func readCredentials(w http.ResponseWriter, r *http.Request) (string, string, error) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(&body); err != nil {
		return "", "", err
	}
	if body.Username == "" || body.Password == "" {
		return "", "", fmt.Errorf("username and password are required")
	}
	if len(body.Username) > 64 {
		return "", "", fmt.Errorf("username is too long")
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return "", "", fmt.Errorf("unexpected data after credentials")
	}
	return body.Username, body.Password, nil
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	derived := pbkdf2SHA256([]byte(password), salt, passwordIterations, sha256.Size)
	return fmt.Sprintf("cv1$%d$%s$%s", passwordIterations,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(derived)), nil
}

func verifyPassword(stored, password string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 4 || parts[0] != "cv1" {
		// Existing accounts created before password hashing are upgraded on login.
		return subtle.ConstantTimeCompare([]byte(stored), []byte(password)) == 1
	}
	var iterations int
	if _, err := fmt.Sscanf(parts[1], "%d", &iterations); err != nil || iterations < 1 || iterations > 1000000 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil || len(salt) < 8 || len(salt) > 64 {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil || len(want) != sha256.Size {
		return false
	}
	got := pbkdf2SHA256([]byte(password), salt, iterations, len(want))
	return subtle.ConstantTimeCompare(got, want) == 1
}

func pbkdf2SHA256(password, salt []byte, iterations, keyLength int) []byte {
	result := make([]byte, 0, keyLength)
	for block := uint32(1); len(result) < keyLength; block++ {
		mac := hmacSHA256(password, salt, block)
		u := mac
		for i := 1; i < iterations; i++ {
			u = hmacDigest(password, u)
			for j := range mac {
				mac[j] ^= u[j]
			}
		}
		result = append(result, mac...)
	}
	return result[:keyLength]
}

func hmacSHA256(key, salt []byte, block uint32) []byte {
	var counter [4]byte
	binary.BigEndian.PutUint32(counter[:], block)
	data := make([]byte, 0, len(salt)+len(counter))
	data = append(data, salt...)
	data = append(data, counter[:]...)
	return hmacDigest(key, data)
}

func hmacDigest(key, data []byte) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write(data)
	return mac.Sum(nil)
}

func (a *app) withAuth(next func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		username, ok := a.tokens.resolve(strings.TrimPrefix(header, "Bearer "))
		if !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r, username)
	}
}

func (a *app) register(w http.ResponseWriter, r *http.Request) {
	username, password, err := readCredentials(w, r)
	if err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	encoded, err := hashPassword(password)
	if err != nil {
		http.Error(w, "could not secure password", http.StatusInternalServerError)
		return
	}
	if _, err := a.db.Exec(`INSERT INTO users(username, password) VALUES(?, ?)`, username, encoded); err != nil {
		http.Error(w, "username already exists", http.StatusConflict)
		return
	}
	token, err := a.tokens.issue(username)
	if err != nil {
		http.Error(w, "could not issue token", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]string{"token": token})
}

func (a *app) login(w http.ResponseWriter, r *http.Request) {
	username, password, err := readCredentials(w, r)
	if err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	var stored string
	if err := a.db.QueryRow(`SELECT password FROM users WHERE username=?`, username).Scan(&stored); err != nil || !verifyPassword(stored, password) {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	if !strings.HasPrefix(stored, "cv1$") {
		if encoded, err := hashPassword(password); err == nil {
			_, _ = a.db.Exec(`UPDATE users SET password=? WHERE username=?`, encoded, username)
		}
	}
	token, err := a.tokens.issue(username)
	if err != nil {
		http.Error(w, "could not issue token", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]string{"token": token})
}

func (a *app) me(w http.ResponseWriter, _ *http.Request, username string) {
	var bankroll int
	if err := a.db.QueryRow(`SELECT bankroll FROM users WHERE username=?`, username).Scan(&bankroll); err != nil {
		http.Error(w, "user not found", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{"username": username, "bankroll": bankroll})
}
