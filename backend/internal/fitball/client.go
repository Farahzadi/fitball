package fitball

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client talks to a Fitball server's /api/v1 REST endpoints.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a Fitball REST API client.
func NewClient(baseURL string, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// Health checks GET /healthz on the Fitball server.
func (c *Client) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/healthz", nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("reach fitball server: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fitball health check returned %s", resp.Status)
	}
	return nil
}

func (c *Client) ListPlayers(ctx context.Context) ([]Player, error) {
	var resp struct {
		Players []Player `json:"players"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v1/players", nil, &resp); err != nil {
		return nil, err
	}
	if resp.Players == nil {
		return []Player{}, nil
	}
	return resp.Players, nil
}

func (c *Client) CreatePlayer(ctx context.Context, input PlayerInput) (Player, error) {
	var player Player
	err := c.do(ctx, http.MethodPost, "/api/v1/players", input, &player)
	return player, err
}

func (c *Client) UpdatePlayer(ctx context.Context, playerID string, input PlayerInput) (Player, error) {
	var player Player
	path := "/api/v1/players/" + url.PathEscape(playerID)
	err := c.do(ctx, http.MethodPut, path, input, &player)
	return player, err
}

func (c *Client) GetTeamCount(ctx context.Context) (int, error) {
	var resp struct {
		TeamCount int `json:"teamCount"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v1/settings/team-count", nil, &resp); err != nil {
		return 0, err
	}
	return resp.TeamCount, nil
}

func (c *Client) UpdateTeamCount(ctx context.Context, teamCount int) (int, error) {
	var resp struct {
		TeamCount int `json:"teamCount"`
	}
	body := struct {
		TeamCount int `json:"teamCount"`
	}{TeamCount: teamCount}
	if err := c.do(ctx, http.MethodPut, "/api/v1/settings/team-count", body, &resp); err != nil {
		return 0, err
	}
	return resp.TeamCount, nil
}

func (c *Client) PreviewDraft(ctx context.Context, req PreviewDraftRequest) (DraftPreview, error) {
	var preview DraftPreview
	err := c.do(ctx, http.MethodPost, "/api/v1/drafts/preview", req, &preview)
	return preview, err
}

func (c *Client) SaveDraft(ctx context.Context, req SaveDraftRequest) (DraftResult, error) {
	var result DraftResult
	err := c.do(ctx, http.MethodPost, "/api/v1/drafts", req, &result)
	return result, err
}

func (c *Client) ListDrafts(ctx context.Context) ([]DraftHistoryEntry, error) {
	var resp struct {
		Drafts []DraftHistoryEntry `json:"drafts"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v1/drafts", nil, &resp); err != nil {
		return nil, err
	}
	if resp.Drafts == nil {
		return []DraftHistoryEntry{}, nil
	}
	return resp.Drafts, nil
}

func (c *Client) GetDraft(ctx context.Context, draftID string) (DraftResult, error) {
	var result DraftResult
	path := "/api/v1/drafts/" + url.PathEscape(draftID)
	err := c.do(ctx, http.MethodGet, path, nil, &result)
	return result, err
}

func (c *Client) GetMatchSession(ctx context.Context, draftID string) (MatchSession, error) {
	var session MatchSession
	path := "/api/v1/drafts/" + url.PathEscape(draftID) + "/matches"
	err := c.do(ctx, http.MethodGet, path, nil, &session)
	return session, err
}

func (c *Client) CreateMatch(ctx context.Context, draftID string, input MatchInput) (MatchSession, error) {
	var session MatchSession
	path := "/api/v1/drafts/" + url.PathEscape(draftID) + "/matches"
	err := c.do(ctx, http.MethodPost, path, input, &session)
	return session, err
}

func (c *Client) ReplaceMatch(ctx context.Context, draftID, matchID string, input MatchInput) (MatchSession, error) {
	var session MatchSession
	path := "/api/v1/drafts/" + url.PathEscape(draftID) + "/matches/" + url.PathEscape(matchID)
	err := c.do(ctx, http.MethodPut, path, input, &session)
	return session, err
}

func (c *Client) DeleteMatch(ctx context.Context, draftID, matchID string) (MatchSession, error) {
	var session MatchSession
	path := "/api/v1/drafts/" + url.PathEscape(draftID) + "/matches/" + url.PathEscape(matchID)
	err := c.do(ctx, http.MethodDelete, path, nil, &session)
	return session, err
}

func (c *Client) GetAttendance(ctx context.Context) (AttendanceState, error) {
	var state AttendanceState
	if err := c.do(ctx, http.MethodGet, "/api/v1/attendance", nil, &state); err != nil {
		return AttendanceState{}, err
	}
	if state.PresentPlayerIDs == nil {
		state.PresentPlayerIDs = []string{}
	}
	if state.Entries == nil {
		state.Entries = []AttendanceEntry{}
	}
	return state, nil
}

func (c *Client) SetPlayerAttendance(ctx context.Context, playerID string, present bool) (AttendanceState, error) {
	var state AttendanceState
	path := "/api/v1/attendance/" + url.PathEscape(playerID)
	body := struct {
		Present bool `json:"present"`
	}{Present: present}
	if err := c.do(ctx, http.MethodPut, path, body, &state); err != nil {
		return AttendanceState{}, err
	}
	if state.PresentPlayerIDs == nil {
		state.PresentPlayerIDs = []string{}
	}
	if state.Entries == nil {
		state.Entries = []AttendanceEntry{}
	}
	return state, nil
}

func (c *Client) ClearAttendance(ctx context.Context) (AttendanceState, error) {
	var state AttendanceState
	if err := c.do(ctx, http.MethodDelete, "/api/v1/attendance", nil, &state); err != nil {
		return AttendanceState{}, err
	}
	if state.PresentPlayerIDs == nil {
		state.PresentPlayerIDs = []string{}
	}
	if state.Entries == nil {
		state.Entries = []AttendanceEntry{}
	}
	return state, nil
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("unable to reach Fitball server: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return fmt.Errorf("read Fitball response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var envelope struct {
			Error *APIError `json:"error"`
		}
		if err := json.Unmarshal(raw, &envelope); err == nil && envelope.Error != nil && envelope.Error.Code != "" {
			envelope.Error.Status = resp.StatusCode
			return envelope.Error
		}
		return &APIError{
			Status:  resp.StatusCode,
			Code:    "HTTP_ERROR",
			Message: fmt.Sprintf("Fitball server returned HTTP %d", resp.StatusCode),
		}
	}

	if out == nil || len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("decode Fitball response: %w", err)
	}
	return nil
}
