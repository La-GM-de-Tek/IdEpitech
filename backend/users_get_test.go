package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func userPath(id any) string {
	return fmt.Sprintf("%s/%v", usersPath, id)
}

func decodeObject(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body %q: %v", w.Body.String(), err)
	}
	return body
}

func TestGetUserSuccess(t *testing.T) {
	app, r := newTestApp(t)
	_, token := createTestUser(t, app, "caller-password")
	target, _ := createTestUser(t, app, "target-password")

	w := doRequest(t, r, http.MethodGet, userPath(target.ID), token, nil)
	assertStatus(t, w, http.StatusOK)
	body := decodeObject(t, w)

	if id, _ := body["id"].(float64); uint(id) != target.ID {
		t.Errorf("id = %v, want %d", body["id"], target.ID)
	}
	if body["username"] != target.Username {
		t.Errorf("username = %v, want %q", body["username"], target.Username)
	}
	if _, ok := body["image"]; !ok {
		t.Error("missing field \"image\"")
	}
	if _, ok := body["password"]; ok {
		t.Error("password must not be exposed")
	}
}

func TestGetUserPublicProfileHidesPrivateFields(t *testing.T) {
	app, r := newTestApp(t)
	_, token := createTestUser(t, app, "caller-password")
	target, _ := createTestUser(t, app, "target-password")

	w := doRequest(t, r, http.MethodGet, userPath(target.ID), token, nil)
	assertStatus(t, w, http.StatusOK)
	body := decodeObject(t, w)

	for _, field := range []string{"mail", "session", "password"} {
		if _, ok := body[field]; ok {
			t.Errorf("field %q must not be exposed to another user", field)
		}
	}
}

func TestGetUserAdminSeesFullProfile(t *testing.T) {
	app, r := newTestApp(t)
	token := createTestAdmin(t, app)
	target, _ := createTestUser(t, app, "target-password")

	w := doRequest(t, r, http.MethodGet, userPath(target.ID), token, nil)
	assertStatus(t, w, http.StatusOK)
	body := decodeObject(t, w)

	if body["mail"] != target.Mail {
		t.Errorf("mail = %v, want %q", body["mail"], target.Mail)
	}
	for _, field := range []string{"id", "username", "mail", "role", "image", "session"} {
		if _, ok := body[field]; !ok {
			t.Errorf("missing field %q", field)
		}
	}
	if _, ok := body["password"]; ok {
		t.Error("password must not be exposed")
	}
}

func TestGetUserNotFound(t *testing.T) {
	app, r := newTestApp(t)
	_, token := createTestUser(t, app, "caller-password")
	gone, _ := createTestUser(t, app, "gone-password")
	if err := app.db.Delete(&User{}, gone.ID).Error; err != nil {
		t.Fatalf("delete user: %v", err)
	}

	for _, id := range []any{gone.ID, 0} {
		t.Run(fmt.Sprint(id), func(t *testing.T) {
			w := doRequest(t, r, http.MethodGet, userPath(id), token, nil)
			assertStatus(t, w, http.StatusNotFound)
			if code := errorCode(t, w); code != "NOT_FOUND" {
				t.Errorf("error code = %q, want NOT_FOUND", code)
			}
		})
	}
}

func TestGetUserInvalidID(t *testing.T) {
	app, r := newTestApp(t)
	_, token := createTestUser(t, app, "caller-password")

	for _, id := range []string{"abc", "-1", "1.5", "99999999999999999999"} {
		t.Run(id, func(t *testing.T) {
			w := doRequest(t, r, http.MethodGet, userPath(id), token, nil)
			assertStatus(t, w, http.StatusBadRequest)
			if code := errorCode(t, w); code != "VALIDATION_ERROR" {
				t.Errorf("error code = %q, want VALIDATION_ERROR", code)
			}
		})
	}
}

func TestGetUserAuth(t *testing.T) {
	app, r := newTestApp(t)
	target, _ := createTestUser(t, app, "target-password")

	for _, header := range []string{"", "Bearer not-a-jwt"} {
		t.Run(fmt.Sprintf("%q", header), func(t *testing.T) {
			w := doRequestAuthHeader(t, r, http.MethodGet, userPath(target.ID), header, nil)
			assertStatus(t, w, http.StatusUnauthorized)
			if code := errorCode(t, w); code != "UNAUTHORIZED" {
				t.Errorf("error code = %q, want UNAUTHORIZED", code)
			}
		})
	}
}
