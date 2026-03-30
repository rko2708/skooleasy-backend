package authn

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Identity struct {
	TeacherID string
	SchoolID  string
	Role      string
}

type Manager struct {
	secret []byte
}

func NewManager(secret string) Manager {
	return Manager{secret: []byte(secret)}
}

func (m Manager) IssueAccessToken(identity Identity, ttl time.Duration) (string, error) {
	expiresAt := time.Now().Add(ttl).Unix()
	payload := strings.Join([]string{
		identity.TeacherID,
		identity.SchoolID,
		identity.Role,
		strconv.FormatInt(expiresAt, 10),
	}, "|")

	sig := m.sign(payload)

	return fmt.Sprintf(
		"%s.%s",
		base64.RawURLEncoding.EncodeToString([]byte(payload)),
		base64.RawURLEncoding.EncodeToString(sig),
	), nil
}

func (m Manager) ParseAccessToken(token string) (Identity, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return Identity{}, errors.New("invalid access token format")
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Identity{}, fmt.Errorf("decode payload: %w", err)
	}

	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Identity{}, fmt.Errorf("decode signature: %w", err)
	}

	payload := string(payloadBytes)
	expectedSig := m.sign(payload)
	if !hmac.Equal(signature, expectedSig) {
		return Identity{}, errors.New("invalid access token signature")
	}

	fields := strings.Split(payload, "|")
	if len(fields) != 4 {
		return Identity{}, errors.New("invalid access token payload")
	}

	expiresAt, err := strconv.ParseInt(fields[3], 10, 64)
	if err != nil {
		return Identity{}, errors.New("invalid access token expiry")
	}

	if time.Now().Unix() > expiresAt {
		return Identity{}, errors.New("access token expired")
	}

	return Identity{
		TeacherID: fields[0],
		SchoolID:  fields[1],
		Role:      fields[2],
	}, nil
}

func (m Manager) NewRefreshToken(ctx context.Context) (plain string, hashed string, expiresAt time.Time, err error) {
	_ = ctx

	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", time.Time{}, fmt.Errorf("generate refresh token: %w", err)
	}

	plain = base64.RawURLEncoding.EncodeToString(buf)
	hashed = hashToken(plain)
	expiresAt = time.Now().Add(30 * 24 * time.Hour)
	return plain, hashed, expiresAt, nil
}

func HashRefreshToken(token string) string {
	return hashToken(token)
}

func (m Manager) sign(payload string) []byte {
	mac := hmac.New(sha256.New, m.secret)
	_, _ = mac.Write([]byte(payload))
	return mac.Sum(nil)
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
