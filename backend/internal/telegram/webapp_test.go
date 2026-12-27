package telegram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

func signTestInitData(botToken string, params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	values := url.Values{}
	for _, k := range keys {
		lines = append(lines, k+"="+params[k])
		values.Set(k, params[k])
	}
	secret := hmac.New(sha256.New, []byte("WebAppData"))
	secret.Write([]byte(botToken))
	mac := hmac.New(sha256.New, secret.Sum(nil))
	mac.Write([]byte(strings.Join(lines, "\n")))
	values.Set("hash", hex.EncodeToString(mac.Sum(nil)))
	return values.Encode()
}

func TestVerifyWebAppInitData(t *testing.T) {
	const token = "123456:test-bot-token"
	now := time.Unix(1700000100, 0)

	valid := signTestInitData(token, map[string]string{
		"auth_date": strconv.FormatInt(now.Unix()-60, 10),
		"query_id":  "AAHdF6IQAAAAAN0XohDhrOrc",
		"user":      `{"id":424242,"first_name":"Reza","username":"reza"}`,
	})

	user, err := VerifyWebAppInitData(valid, token, now, 24*time.Hour)
	if err != nil {
		t.Fatalf("VerifyWebAppInitData valid failed: %v", err)
	}
	if user.ID != 424242 || user.FirstName != "Reza" || user.Username != "reza" {
		t.Fatalf("unexpected user: %+v", user)
	}

	if _, err := VerifyWebAppInitData(valid, "wrong:token", now, 24*time.Hour); !errors.Is(err, ErrInvalidInitData) {
		t.Fatalf("wrong token err = %v, want ErrInvalidInitData", err)
	}

	tampered := strings.Replace(valid, "424242", "999999", 1)
	if _, err := VerifyWebAppInitData(tampered, token, now, 24*time.Hour); !errors.Is(err, ErrInvalidInitData) {
		t.Fatalf("tampered err = %v, want ErrInvalidInitData", err)
	}

	expired := signTestInitData(token, map[string]string{
		"auth_date": strconv.FormatInt(now.Add(-25*time.Hour).Unix(), 10),
		"user":      `{"id":424242,"first_name":"Reza"}`,
	})
	if _, err := VerifyWebAppInitData(expired, token, now, 24*time.Hour); !errors.Is(err, ErrExpiredInitData) {
		t.Fatalf("expired err = %v, want ErrExpiredInitData", err)
	}
}
