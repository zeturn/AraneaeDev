package control

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Users 7 (in team 1) and 8 (in no team); team 2 belongs to somebody else.
func newTeamTestApp(t *testing.T) *App {
	t.Helper()
	reply := func(w http.ResponseWriter, data any) {
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("client_id") != "client-123" || r.Header.Get("client_secret") != "secret-123" {
			t.Errorf("missing client headers on %s", r.URL.Path)
		}
		switch r.URL.Path {
		case "/api/v1/s2s/users/lookup":
			ids := map[string]int{"member@example.com": 7, "loner@example.com": 8}
			users := []any{}
			if id, ok := ids[r.URL.Query().Get("email")]; ok {
				users = append(users, map[string]any{"id": id})
			}
			reply(w, map[string]any{"users": users})
		case "/api/v1/s2s/users/7/teams":
			reply(w, map[string]any{"teams": []any{map[string]any{"id": 1, "name": "Mine", "role": "owner"}}})
		case "/api/v1/s2s/users/8/teams":
			reply(w, map[string]any{"teams": []any{}})
		case "/api/v1/s2s/teams/1", "/api/v1/s2s/teams/2":
			reply(w, map[string]any{"id": r.URL.Path[len(r.URL.Path)-1:], "members": []any{
				map[string]any{"role": "owner", "user": map[string]any{"id": 7, "email": "private@example.com"}},
			}})
		default:
			t.Errorf("unexpected call to %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	app := newTestControlApp(t)
	app.cfg.BasaltOAuthEnabled = true
	app.cfg.BasaltInternalBaseURL = server.URL
	app.cfg.BasaltClientID = "client-123"
	app.cfg.BasaltClientSecret = "secret-123"
	return app
}

func teamToken(t *testing.T, app *App, role, email string) string {
	t.Helper()
	token, err := app.issueTokenWithIdentity("user-1", role, "", email)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	return token
}

func TestMyTeams_ShowsOnlyOwnTeams(t *testing.T) {
	app := newTeamTestApp(t)
	for email, want := range map[string]string{
		"member@example.com":  `"count":1`,
		"loner@example.com":   `"count":0,"results":[]`,
		"unknown@example.com": `"count":0,"results":[]`,
	} {
		rec := doJSONRequest(t, app, http.MethodGet, "/api/v1/teams/my_teams", teamToken(t, app, "operator", email), nil)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
			t.Errorf("%s: got %d %s, want %s", email, rec.Code, rec.Body.String(), want)
		}
	}
}

func TestTeamDetailAndMembers_AreForMembersAndAdmins(t *testing.T) {
	app := newTeamTestApp(t)
	for _, tc := range []struct {
		role, email, team string
		want              int
	}{
		{"operator", "member@example.com", "1", http.StatusOK},
		{"operator", "member@example.com", "2", http.StatusNotFound},
		{"operator", "loner@example.com", "1", http.StatusNotFound},
		{"operator", "unknown@example.com", "1", http.StatusNotFound},
		{"operator", "", "1", http.StatusNotFound},
		{"admin", "", "2", http.StatusOK},
	} {
		for _, path := range []string{"/api/v1/teams/" + tc.team, "/api/v1/teams/" + tc.team + "/members"} {
			rec := doJSONRequest(t, app, http.MethodGet, path, teamToken(t, app, tc.role, tc.email), nil)
			if rec.Code != tc.want {
				t.Errorf("%s %q %s: got %d %s, want %d", tc.role, tc.email, path, rec.Code, rec.Body.String(), tc.want)
			}
			if tc.want != http.StatusOK && strings.Contains(rec.Body.String(), "private@example.com") {
				t.Errorf("%s leaks a member to %q", path, tc.email)
			}
		}
	}
}
