package main

import (
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/gosimple/slug"
)

func formatUsername(c *gin.Context, username string) (string, bool) {
	result := strings.TrimSpace(username)
	length := utf8.RuneCountInString(result)

	if length < 3 || length > 32 {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "username must be between 3 and 32 characters")
		return "", false
	}

	return result, true
}

func formatRole(c *gin.Context, role string) (string, bool) {
	result := strings.TrimSpace(role)

	if result != "user" && result != "admin" {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "role must be 'user' or 'admin'")
		return "", false
	}

	return result, true
}

func formatSort(c *gin.Context, sort string) (string, bool) {
	result := strings.TrimSpace(sort)

	if result != "id" && result != "username" {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "sort must be 'id' or 'username'")
		return "", false
	}

	return result, true
}

func formatOrder(c *gin.Context, order string) (string, bool) {
	result := strings.TrimSpace(order)

	if result != "asc" && result != "desc" {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "order must be 'asc' or 'desc'")
		return "", false
	}

	return result, true
}

func formatMail(c *gin.Context, email string) (string, bool) {
	result := strings.ToLower(strings.TrimSpace(email))

	if len(result) < 1 || len(result) > 255 {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "mail must be a valid email address")
		return "", false
	}

	addr, err := mail.ParseAddress(result)
	if err != nil || addr.Address != result {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "mail must be a valid email address")
		return "", false
	}

	return result, true
}

func formatImage(c *gin.Context, image string) (string, bool) {
	result := strings.TrimSpace(image)

	if len(result) < 1 || len(result) > 255 {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "image must be between 1 and 255 characters")
		return "", false
	}

	return result, true
}

func formatPassword(c *gin.Context, password string) bool {
	if utf8.RuneCountInString(password) < 8 || len(password) > 72 {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "password must be between 8 and 72 characters")
		return false
	}

	return true
}

func formatRegisterRequest(c *gin.Context, req *registerRequest) bool {
	var ok bool
	if req.Username, ok = formatUsername(c, req.Username); !ok {
		return false
	}
	if req.Mail, ok = formatMail(c, req.Mail); !ok {
		return false
	}
	return formatPassword(c, req.Password)
}

func formatLoginRequest(c *gin.Context, req *loginRequest) bool {
	req.Login = strings.TrimSpace(req.Login)
	if req.Login == "" || req.Password == "" {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "login and password are required")
		return false
	}
	return true
}

func formatMePasswordRequest(c *gin.Context, req *updateMePasswordRequest) bool {
	if req.CurrentPassword == "" {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "current password is required")
		return false
	}
	return formatPassword(c, req.NewPassword)
}

func formatDeleteMeRequest(c *gin.Context, req *deleteMeRequest) bool {
	if req.Password == "" {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "password is required")
		return false
	}
	return true
}

func formatPage(c *gin.Context, page int) bool {
	if page < 0 {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "page must be greater than 0")
		return false
	}
	return true
}

func formatLimit(c *gin.Context, limit int) bool {
	if limit < 0 || limit > 100 {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "limit must be between 1 and 100")
		return false
	}
	return true
}

func formatSearch(c *gin.Context, search string) (string, bool) {
	result := strings.TrimSpace(search)

	if utf8.RuneCountInString(result) > 255 {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "search must be at most 255 characters")
		return "", false
	}

	return result, true
}

func formatListUsersRequest(c *gin.Context, query *listUsersQuery) bool {
	if query.Page == 0 {
		query.Page = 1
	} else if !formatPage(c, query.Page) {
		return false
	}

	if query.Limit == 0 {
		query.Limit = 20
	} else if !formatLimit(c, query.Limit) {
		return false
	}

	search, ok := formatSearch(c, query.Search)
	if !ok {
		return false
	}
	query.Search = search

	if query.Role != "" {
		role, ok := formatRole(c, query.Role)
		if !ok {
			return false
		}
		query.Role = role
	}

	if query.Sort != "" {
		sort, ok := formatSort(c, query.Sort)
		if !ok {
			return false
		}
		query.Sort = sort
	} else {
		query.Sort = "id"
	}

	if query.Order != "" {
		order, ok := formatOrder(c, query.Order)
		if !ok {
			return false
		}
		query.Order = order
	} else {
		query.Order = "asc"
	}

	return true
}

func formatSubjectName(c *gin.Context, name string) (string, bool) {
	result := strings.TrimSpace(name)
	length := utf8.RuneCountInString(result)

	if length < 1 || length > 255 {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "name must be between 1 and 255 characters")
		return "", false
	}

	return result, true
}

func formatSlug(c *gin.Context, text string) (string, bool) {
	result := slug.Make(text)

	if len(result) < 1 || len(result) > 255 {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "slug must contain between 1 and 255 letters, digits or dashes")
		return "", false
	}

	return result, true
}

func formatDifficulty(c *gin.Context, difficulty int) bool {
	if difficulty < 0 || difficulty > 3 {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "difficulty must be between 0 and 3")
		return false
	}

	return true
}

func formatStepTitle(c *gin.Context, title string) (string, bool) {
	result := strings.TrimSpace(title)
	length := utf8.RuneCountInString(result)

	if length < 1 || length > 255 {
		respondError(c, http.StatusBadRequest, "VALIDATION_ERROR", "step title must be between 1 and 255 characters")
		return "", false
	}

	return result, true
}

func formatCreateSubjectRequest(c *gin.Context, req *createSubjectRequest) bool {
	var ok bool
	if req.Name, ok = formatSubjectName(c, req.Name); !ok {
		return false
	}

	slugText := req.Name
	if req.Slug != nil && strings.TrimSpace(*req.Slug) != "" {
		slugText = *req.Slug
	}
	if slugText, ok = formatSlug(c, slugText); !ok {
		return false
	}
	req.Slug = &slugText

	if !formatDifficulty(c, req.Difficulty) {
		return false
	}
	for i := range req.Steps {
		if req.Steps[i].Title, ok = formatStepTitle(c, req.Steps[i].Title); !ok {
			return false
		}
	}
	return true
}
