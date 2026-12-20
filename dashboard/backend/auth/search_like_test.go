package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

// A sign-up search for an address with an underscore finds that account,
// and only that one: _ and % are matched as the characters they are.
func TestAdminSignupSearchMatchesUnderscoreLiterally(t *testing.T) {
	svc := newSignupService(t, SignupConfig{Open: true}, "")
	admin := newTestUser(t, svc, "admin@example.test", RoleAdmin, "active")
	for _, email := range []string{"first_last@example.test", "firstxlast@example.test", "firstlast@example.test"} {
		if got := signUp(t, svc, email, "198.51.100.7:1"); got.Code != http.StatusCreated {
			t.Fatalf("sign-up %s answered %d", email, got.Code)
		}
	}
	mux := http.NewServeMux()
	RegisterAdminRoutes(mux, svc)
	recorder := httptest.NewRecorder()
	AuthenticateRequest(svc)(mux).ServeHTTP(recorder, newAuthenticatedRequest(t, svc, admin, http.MethodGet, "/api/admin/signups?search=first_last", ""))
	var list SignupList
	if err := json.Unmarshal(recorder.Body.Bytes(), &list); err != nil || recorder.Code != http.StatusOK {
		t.Fatalf("list: %d %s", recorder.Code, recorder.Body.String())
	}
	if list.Total != 1 || len(list.Signups) != 1 || list.Signups[0].Email != "first_last@example.test" {
		t.Fatalf("search first_last listed %d: %s", list.Total, recorder.Body.String())
	}
}

// A user-directory search treats _ and % as text, not LIKE wildcards.
func TestUserListSearchMatchesWildcardsLiterally(t *testing.T) {
	t.Parallel()
	store, err := NewStore(filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatalf("NewStore() error = %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	ctx := context.Background()
	for _, email := range []string{"first_last@example.com", "firstxlast@example.com", "ops@example.com"} {
		if _, err := store.CreateUser(ctx, email, "", "hash", RoleRead, "active"); err != nil {
			t.Fatalf("CreateUser(%q) error = %v", email, err)
		}
	}
	for query, want := range map[string]int{"first_last": 1, "%": 0, "first%last": 0} {
		options := UserListOptions{Query: query, Sort: "email", Order: "asc"}
		users, err := store.ListUsers(ctx, options)
		if err != nil {
			t.Fatalf("ListUsers(%q) error = %v", query, err)
		}
		total, err := store.CountFilteredUsers(ctx, options)
		if err != nil || len(users) != want || total != want {
			emails := []string{}
			for _, user := range users {
				emails = append(emails, user.Email)
			}
			t.Errorf("search %q = %v (total %d, %v), want %d", query, emails, total, err, want)
		}
	}
}
