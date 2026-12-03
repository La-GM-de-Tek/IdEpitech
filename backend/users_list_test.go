package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

const usersPath = "/api/users"

type listUsersResponse struct {
	Items []User `json:"items"`
	Total int64  `json:"total"`
	Page  int    `json:"page"`
	Limit int    `json:"limit"`
}

func createListedUser(t *testing.T, app *App, tag, name string, role *string) User {
	t.Helper()
	user := User{
		Username: fmt.Sprintf("%s_%s", tag, name),
		Mail:     fmt.Sprintf("%s_%s@list.local", tag, name),
		Password: "unused",
		Role:     role,
	}
	if err := app.db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	t.Cleanup(func() { app.db.Delete(&User{}, user.ID) })
	return user
}

func listUsers(t *testing.T, r http.Handler, token string, params url.Values) *httptest.ResponseRecorder {
	t.Helper()
	path := usersPath
	if len(params) > 0 {
		path += "?" + params.Encode()
	}
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func decodeList(t *testing.T, w *httptest.ResponseRecorder) listUsersResponse {
	t.Helper()
	var resp listUsersResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode list body %q: %v", w.Body.String(), err)
	}
	return resp
}

func usernames(users []User) []string {
	names := make([]string, len(users))
	for i, u := range users {
		names[i] = u.Username
	}
	return names
}

func assertUsernames(t *testing.T, got []User, want ...string) {
	t.Helper()
	names := usernames(got)
	if len(names) != len(want) {
		t.Fatalf("usernames = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("usernames = %v, want %v", names, want)
		}
	}
}

func strPtr(s string) *string { return &s }

func TestListUsersDefaults(t *testing.T) {
	app, r := newTestApp(t)
	token := createTestAdmin(t, app)

	w := listUsers(t, r, token, nil)
	assertStatus(t, w, http.StatusOK)
	resp := decodeList(t, w)

	if resp.Page != 1 || resp.Limit != 20 {
		t.Errorf("page/limit = %d/%d, want 1/20", resp.Page, resp.Limit)
	}
	if resp.Total < 1 {
		t.Errorf("total = %d, want at least the admin", resp.Total)
	}
	if resp.Items == nil {
		t.Error("items must be a JSON array, got null")
	}
}

func TestListUsersEmptyResultIsArray(t *testing.T) {
	app, r := newTestApp(t)
	token := createTestAdmin(t, app)

	w := listUsers(t, r, token, url.Values{"search": {"nobody_" + randomHex(8)}})
	assertStatus(t, w, http.StatusOK)
	resp := decodeList(t, w)

	if resp.Total != 0 || resp.Items == nil || len(resp.Items) != 0 {
		t.Fatalf("want total 0 and items [], got %s", w.Body.String())
	}
}

func TestListUsersHidesPassword(t *testing.T) {
	app, r := newTestApp(t)
	token := createTestAdmin(t, app)
	tag := "l" + randomHex(4)
	createListedUser(t, app, tag, "a", nil)

	w := listUsers(t, r, token, url.Values{"search": {tag}})
	assertStatus(t, w, http.StatusOK)

	var raw struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &raw); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(raw.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(raw.Items))
	}
	if _, ok := raw.Items[0]["password"]; ok {
		t.Fatal("password must not be exposed")
	}
	for _, field := range []string{"id", "username", "mail", "role"} {
		if _, ok := raw.Items[0][field]; !ok {
			t.Errorf("missing field %q", field)
		}
	}
}

func TestListUsersSearch(t *testing.T) {
	app, r := newTestApp(t)
	token := createTestAdmin(t, app)
	tag := "l" + randomHex(4)
	createListedUser(t, app, tag, "alice", nil)
	createListedUser(t, app, tag, "bob", nil)

	cases := []struct {
		name   string
		search string
		want   []string
	}{
		{"partial username", tag + "_ali", []string{tag + "_alice"}},
		{"case insensitive", tag + "_BOB", []string{tag + "_bob"}},
		{"partial mail", tag + "_bob@list", []string{tag + "_bob"}},
		{"short search", tag, []string{tag + "_alice", tag + "_bob"}},
		{"trimmed", "  " + tag + "_alice  ", []string{tag + "_alice"}},
		{"underscore is literal", tag + "_", []string{tag + "_alice", tag + "_bob"}},
		{"percent is literal", tag + "%", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := listUsers(t, r, token, url.Values{"search": {tc.search}})
			assertStatus(t, w, http.StatusOK)
			resp := decodeList(t, w)
			assertUsernames(t, resp.Items, tc.want...)
			if resp.Total != int64(len(tc.want)) {
				t.Errorf("total = %d, want %d", resp.Total, len(tc.want))
			}
		})
	}
}

func TestListUsersRole(t *testing.T) {
	app, r := newTestApp(t)
	token := createTestAdmin(t, app)
	tag := "l" + randomHex(4)
	createListedUser(t, app, tag, "admin", strPtr(roleAdmin))
	createListedUser(t, app, tag, "explicit", strPtr(roleUser))
	createListedUser(t, app, tag, "null", nil)

	cases := []struct {
		role string
		want []string
	}{
		{"admin", []string{tag + "_admin"}},
		{"user", []string{tag + "_explicit", tag + "_null"}},
		{"", []string{tag + "_admin", tag + "_explicit", tag + "_null"}},
	}
	for _, tc := range cases {
		t.Run("role="+tc.role, func(t *testing.T) {
			params := url.Values{"search": {tag}, "sort": {"username"}}
			if tc.role != "" {
				params.Set("role", tc.role)
			}
			w := listUsers(t, r, token, params)
			assertStatus(t, w, http.StatusOK)
			resp := decodeList(t, w)
			assertUsernames(t, resp.Items, tc.want...)
			if resp.Total != int64(len(tc.want)) {
				t.Errorf("total = %d, want %d", resp.Total, len(tc.want))
			}
		})
	}
}

func TestListUsersSortAndOrder(t *testing.T) {
	app, r := newTestApp(t)
	token := createTestAdmin(t, app)
	tag := "l" + randomHex(4)
	createListedUser(t, app, tag, "b", nil)
	createListedUser(t, app, tag, "c", nil)
	createListedUser(t, app, tag, "a", nil)

	cases := []struct {
		sort, order string
		want        []string
	}{
		{"", "", []string{tag + "_b", tag + "_c", tag + "_a"}},
		{"id", "desc", []string{tag + "_a", tag + "_c", tag + "_b"}},
		{"username", "", []string{tag + "_a", tag + "_b", tag + "_c"}},
		{"username", "desc", []string{tag + "_c", tag + "_b", tag + "_a"}},
	}
	for _, tc := range cases {
		t.Run(tc.sort+"_"+tc.order, func(t *testing.T) {
			params := url.Values{"search": {tag}}
			if tc.sort != "" {
				params.Set("sort", tc.sort)
			}
			if tc.order != "" {
				params.Set("order", tc.order)
			}
			w := listUsers(t, r, token, params)
			assertStatus(t, w, http.StatusOK)
			assertUsernames(t, decodeList(t, w).Items, tc.want...)
		})
	}
}

func TestListUsersPagination(t *testing.T) {
	app, r := newTestApp(t)
	token := createTestAdmin(t, app)
	tag := "l" + randomHex(4)
	for _, name := range []string{"a", "b", "c", "d", "e"} {
		createListedUser(t, app, tag, name, nil)
	}

	cases := []struct {
		page string
		want []string
	}{
		{"1", []string{tag + "_a", tag + "_b"}},
		{"2", []string{tag + "_c", tag + "_d"}},
		{"3", []string{tag + "_e"}},
		{"4", nil},
	}
	for _, tc := range cases {
		t.Run("page="+tc.page, func(t *testing.T) {
			params := url.Values{"search": {tag}, "sort": {"username"}, "limit": {"2"}, "page": {tc.page}}
			w := listUsers(t, r, token, params)
			assertStatus(t, w, http.StatusOK)
			resp := decodeList(t, w)
			assertUsernames(t, resp.Items, tc.want...)
			if resp.Total != 5 {
				t.Errorf("total = %d, want 5 whatever the page", resp.Total)
			}
			if resp.Limit != 2 || fmt.Sprint(resp.Page) != tc.page {
				t.Errorf("page/limit = %d/%d, want %s/2", resp.Page, resp.Limit, tc.page)
			}
		})
	}
}

func TestListUsersRejectsInvalidQuery(t *testing.T) {
	app, r := newTestApp(t)
	token := createTestAdmin(t, app)

	cases := []struct {
		name   string
		params url.Values
	}{
		{"negative page", url.Values{"page": {"-1"}}},
		{"non numeric page", url.Values{"page": {"abc"}}},
		{"negative limit", url.Values{"limit": {"-1"}}},
		{"limit over 100", url.Values{"limit": {"101"}}},
		{"unknown role", url.Values{"role": {"superadmin"}}},
		{"unknown sort", url.Values{"sort": {"mail"}}},
		{"sql in sort", url.Values{"sort": {"id; DROP TABLE users--"}}},
		{"unknown order", url.Values{"order": {"random"}}},
		{"search too long", url.Values{"search": {strings.Repeat("a", 256)}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := listUsers(t, r, token, tc.params)
			assertStatus(t, w, http.StatusBadRequest)
			if code := errorCode(t, w); code != "VALIDATION_ERROR" {
				t.Errorf("code = %q, want VALIDATION_ERROR", code)
			}
		})
	}
}

func TestListUsersAccessControl(t *testing.T) {
	app, r := newTestApp(t)
	_, userToken := createTestUser(t, app, "user-password")

	w := listUsers(t, r, userToken, nil)
	assertStatus(t, w, http.StatusForbidden)

	w = doRequest(t, r, http.MethodGet, usersPath, "", nil)
	assertStatus(t, w, http.StatusUnauthorized)
}
