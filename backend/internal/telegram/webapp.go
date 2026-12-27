package telegram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const webAppFutureSkew = 5 * time.Minute

var (
	ErrInvalidInitData = errors.New("invalid telegram initData")
	ErrExpiredInitData = errors.New("expired telegram initData")
)

// VerifyWebAppInitData verifies Telegram Mini App window.Telegram.WebApp.initData
// using Telegram's official HMAC-SHA256 algorithm and returns the authenticated user.
func VerifyWebAppInitData(initData, botToken string, now time.Time, maxAge time.Duration) (User, error) {
	initData = strings.TrimSpace(initData)
	botToken = strings.TrimSpace(botToken)
	if initData == "" || botToken == "" {
		return User{}, ErrInvalidInitData
	}

	values, err := url.ParseQuery(initData)
	if err != nil {
		return User{}, fmt.Errorf("%w: parse query", ErrInvalidInitData)
	}

	providedHash := strings.TrimSpace(values.Get("hash"))
	if providedHash == "" {
		return User{}, fmt.Errorf("%w: missing hash", ErrInvalidInitData)
	}
	providedBytes, err := hex.DecodeString(providedHash)
	if err != nil || len(providedBytes) != sha256.Size {
		return User{}, fmt.Errorf("%w: malformed hash", ErrInvalidInitData)
	}

	keys := make([]string, 0, len(values))
	for key := range values {
		if key == "hash" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)

	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, key+"="+values.Get(key))
	}
	dataCheckString := strings.Join(pairs, "\n")

	secretMAC := hmac.New(sha256.New, []byte("WebAppData"))
	secretMAC.Write([]byte(botToken))
	secretKey := secretMAC.Sum(nil)

	checkMAC := hmac.New(sha256.New, secretKey)
	checkMAC.Write([]byte(dataCheckString))
	expectedBytes := checkMAC.Sum(nil)

	if !hmac.Equal(providedBytes, expectedBytes) {
		return User{}, fmt.Errorf("%w: signature mismatch", ErrInvalidInitData)
	}

	if maxAge > 0 {
		rawAuthDate := strings.TrimSpace(values.Get("auth_date"))
		authUnix, err := strconv.ParseInt(rawAuthDate, 10, 64)
		if err != nil || authUnix <= 0 {
			return User{}, fmt.Errorf("%w: invalid auth_date", ErrInvalidInitData)
		}
		authTime := time.Unix(authUnix, 0)
		if now.Sub(authTime) > maxAge || authTime.Sub(now) > webAppFutureSkew {
			return User{}, ErrExpiredInitData
		}
	}

	rawUser := strings.TrimSpace(values.Get("user"))
	if rawUser == "" {
		return User{}, fmt.Errorf("%w: missing user", ErrInvalidInitData)
	}
	var user User
	if err := json.Unmarshal([]byte(rawUser), &user); err != nil || user.ID <= 0 {
		return User{}, fmt.Errorf("%w: invalid user payload", ErrInvalidInitData)
	}
	return user, nil
}
