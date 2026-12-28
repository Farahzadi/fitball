package telegram

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestClientSendEditAndDocument(t *testing.T) {
	var seenMethods []string
	var docFilename string
	var docContent string

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
		method := parts[len(parts)-1]
		seenMethods = append(seenMethods, method)
		w.Header().Set("Content-Type", "application/json")

		switch method {
		case "sendMessage":
			var payload map[string]any
			_ = json.NewDecoder(r.Body).Decode(&payload)
			if payload["parse_mode"] != "HTML" {
				t.Errorf("expected HTML parse_mode, got %v", payload["parse_mode"])
			}
			_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":42,"chat":{"id":10,"type":"private"}}}`))
		case "editMessageText":
			_, _ = w.Write([]byte(`{"ok":false,"error_code":400,"description":"Bad Request: message is not modified"}`))
		case "sendDocument":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Fatalf("ParseMultipartForm: %v", err)
			}
			file, header, err := r.FormFile("document")
			if err != nil {
				t.Fatalf("FormFile: %v", err)
			}
			defer file.Close()
			raw, _ := io.ReadAll(file)
			docFilename = header.Filename
			docContent = string(raw)
			_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":43,"chat":{"id":10,"type":"private"}}}`))
		default:
			_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
		}
	})

	client := NewClient("TOKEN", 5*time.Second)
	client.SetBaseURL("https://telegram.test")
	client.httpClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Result(), nil
	})

	ctx := context.Background()
	msg, err := client.SendMessage(ctx, 10, "<b>Hello</b>", Keyboard(Row(WebAppBtn("Open", "https://fitball.example.com"))))
	if err != nil || msg.MessageID != 42 {
		t.Fatalf("SendMessage failed: msg=%+v err=%v", msg, err)
	}

	// "message is not modified" must be ignored cleanly.
	if err := client.EditMessageText(ctx, 10, 42, "<b>Hello</b>", nil); err != nil {
		t.Fatalf("expected message-not-modified to be ignored, got: %v", err)
	}

	if err := client.SendDocument(ctx, 10, "draft.csv", []byte("a,b\n1,2"), "CSV"); err != nil {
		t.Fatalf("SendDocument failed: %v", err)
	}
	if docFilename != "draft.csv" || docContent != "a,b\n1,2" {
		t.Fatalf("unexpected document upload: filename=%q content=%q", docFilename, docContent)
	}
	if len(seenMethods) != 3 {
		t.Fatalf("expected 3 API calls, got %v", seenMethods)
	}
}
