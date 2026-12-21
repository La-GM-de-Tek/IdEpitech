package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

func loginError(t *testing.T, login, password string) (int, apiError) {
	t.Helper()
	_, r := newTestApp(t)
	w := doRequest(t, r, http.MethodPost, "/api/auth/login", "", map[string]string{"login": login, "password": password})
	var resp errorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode error body %q: %v", w.Body.String(), err)
	}
	return w.Code, resp.Error
}

func TestLoginDoesNotRevealExistingAccounts(t *testing.T) {
	app, _ := newTestApp(t)
	user, _ := createTestUser(t, app, "right-password")

	unknownStatus, unknown := loginError(t, "nobody_"+randomHex(4), "right-password")
	wrongStatus, wrong := loginError(t, user.Username, "wrong-password")

	if unknownStatus != http.StatusUnauthorized || wrongStatus != http.StatusUnauthorized {
		t.Fatalf("status: unknown login = %d, wrong password = %d, want 401 for both", unknownStatus, wrongStatus)
	}
	if unknown != wrong {
		t.Errorf("responses differ: unknown login %+v, wrong password %+v", unknown, wrong)
	}
}
