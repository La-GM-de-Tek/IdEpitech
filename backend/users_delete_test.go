package main

import (
	"net/http"
	"testing"
)

const (
	mePath         = "/api/users/me"
	deletePassword = "delete-password"
)

func deleteBody(password string) map[string]string {
	return map[string]string{"password": password}
}

func userExists(t *testing.T, app *App, id uint) bool {
	t.Helper()
	var count int64
	if err := app.db.Model(&User{}).Where("id = ?", id).Count(&count).Error; err != nil {
		t.Fatalf("count user: %v", err)
	}
	return count > 0
}

func createTestTheme(t *testing.T, app *App) Theme {
	t.Helper()
	theme := Theme{Name: "theme_" + randomHex(4)}
	if err := app.db.Create(&theme).Error; err != nil {
		t.Fatalf("create theme: %v", err)
	}
	t.Cleanup(func() { app.db.Delete(&Theme{}, theme.ID) })
	return theme
}

func TestDeleteMeSuccess(t *testing.T) {
	app, r := newTestApp(t)
	user, token := createTestUser(t, app, deletePassword)

	w := doRequest(t, r, http.MethodDelete, mePath, token, deleteBody(deletePassword))
	assertStatus(t, w, http.StatusNoContent)
	if w.Body.Len() != 0 {
		t.Errorf("204 must have an empty body, got %q", w.Body.String())
	}

	if userExists(t, app, user.ID) {
		t.Fatal("user still exists after deletion")
	}
}

func TestDeleteMeCascades(t *testing.T) {
	app, r := newTestApp(t)
	user, token := createTestUser(t, app, deletePassword)
	theme := createTestTheme(t, app)
	if err := app.db.Create(&ThemeToUser{ThemeID: theme.ID, UserID: user.ID}).Error; err != nil {
		t.Fatalf("create theme link: %v", err)
	}

	w := doRequest(t, r, http.MethodDelete, mePath, token, deleteBody(deletePassword))
	assertStatus(t, w, http.StatusNoContent)

	var links int64
	if err := app.db.Model(&ThemeToUser{}).Where("user_id = ?", user.ID).Count(&links).Error; err != nil {
		t.Fatalf("count theme links: %v", err)
	}
	if links != 0 {
		t.Fatalf("%d ThemeToUser rows left after deletion", links)
	}

	var themes int64
	if err := app.db.Model(&Theme{}).Where("id = ?", theme.ID).Count(&themes).Error; err != nil {
		t.Fatalf("count themes: %v", err)
	}
	if themes != 1 {
		t.Fatal("the theme itself was deleted with the user")
	}
}

func TestDeleteMeOnlyDeletesCaller(t *testing.T) {
	app, r := newTestApp(t)
	_, token := createTestUser(t, app, deletePassword)
	other, _ := createTestUser(t, app, deletePassword)

	w := doRequest(t, r, http.MethodDelete, mePath, token, deleteBody(deletePassword))
	assertStatus(t, w, http.StatusNoContent)

	if !userExists(t, app, other.ID) {
		t.Fatal("another user was deleted")
	}
}

func TestDeleteMeThenLogin(t *testing.T) {
	app, r := newTestApp(t)
	user, token := createTestUser(t, app, deletePassword)

	w := doRequest(t, r, http.MethodDelete, mePath, token, deleteBody(deletePassword))
	assertStatus(t, w, http.StatusNoContent)

	if code := login(t, app, user.Username, deletePassword); code != http.StatusUnauthorized {
		t.Errorf("login after deletion: status = %d, want 401", code)
	}
}

func TestDeleteMeShortPassword(t *testing.T) {
	app, r := newTestApp(t)
	user, token := createTestUser(t, app, "short")

	w := doRequest(t, r, http.MethodDelete, mePath, token, deleteBody("short"))
	assertStatus(t, w, http.StatusNoContent)

	if userExists(t, app, user.ID) {
		t.Fatal("user still exists after deletion")
	}
}

func TestDeleteMeRejected(t *testing.T) {
	tests := []struct {
		name       string
		body       any
		wantStatus int
		wantCode   string
	}{
		{"wrong password", deleteBody("wrong-password"), http.StatusUnauthorized, "UNAUTHORIZED"},
		{"short wrong password", deleteBody("abc"), http.StatusUnauthorized, "UNAUTHORIZED"},
		{"password with extra space", deleteBody(deletePassword + " "), http.StatusUnauthorized, "UNAUTHORIZED"},
		{"empty password", deleteBody(""), http.StatusBadRequest, "VALIDATION_ERROR"},
		{"missing password", map[string]string{}, http.StatusBadRequest, "VALIDATION_ERROR"},
		{"no body", nil, http.StatusBadRequest, "VALIDATION_ERROR"},
		{"malformed JSON", `{"password":`, http.StatusBadRequest, "VALIDATION_ERROR"},
		{"wrong JSON type", `{"password":123}`, http.StatusBadRequest, "VALIDATION_ERROR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, r := newTestApp(t)
			user, token := createTestUser(t, app, deletePassword)

			w := doRequest(t, r, http.MethodDelete, mePath, token, tt.body)
			assertStatus(t, w, tt.wantStatus)
			if code := errorCode(t, w); code != tt.wantCode {
				t.Errorf("error code = %q, want %q", code, tt.wantCode)
			}
			if !userExists(t, app, user.ID) {
				t.Fatal("user deleted on a rejected request")
			}
		})
	}
}

func TestDeleteMeAuth(t *testing.T) {
	app, r := newTestApp(t)
	user, _ := createTestUser(t, app, deletePassword)

	wrongSecret := &App{jwtSecret: []byte("another-secret")}
	forged, err := wrongSecret.signToken(user.ID)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	tests := []struct {
		name   string
		header string
	}{
		{"no header", ""},
		{"not bearer", "Basic abc"},
		{"empty bearer", "Bearer "},
		{"garbage token", "Bearer not-a-jwt"},
		{"token signed with another secret", "Bearer " + forged},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := doRequestAuthHeader(t, r, http.MethodDelete, mePath, tt.header, deleteBody(deletePassword))
			assertStatus(t, w, http.StatusUnauthorized)
			if code := errorCode(t, w); code != "UNAUTHORIZED" {
				t.Errorf("error code = %q, want UNAUTHORIZED", code)
			}
		})
	}

	if !userExists(t, app, user.ID) {
		t.Fatal("user deleted without valid authentication")
	}
}

func TestDeleteMeTwice(t *testing.T) {
	app, r := newTestApp(t)
	_, token := createTestUser(t, app, deletePassword)

	w := doRequest(t, r, http.MethodDelete, mePath, token, deleteBody(deletePassword))
	assertStatus(t, w, http.StatusNoContent)

	w = doRequest(t, r, http.MethodDelete, mePath, token, deleteBody(deletePassword))
	assertStatus(t, w, http.StatusNotFound)
	if code := errorCode(t, w); code != "NOT_FOUND" {
		t.Errorf("error code = %q, want NOT_FOUND", code)
	}
}
