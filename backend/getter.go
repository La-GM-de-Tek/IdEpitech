package main

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func getMe(c *gin.Context, db *gorm.DB, user *User, fields ...string) bool {
	query := db.WithContext(c.Request.Context())
	if len(fields) > 0 {
		query = query.Select(fields)
	}
	err := query.First(user, c.GetUint(userIDCtxKey)).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		respondError(c, http.StatusNotFound, "NOT_FOUND", "user not found")
		return false
	}
	if err != nil {
		log.Printf("getMe: select: %v", err)
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		return false
	}
	return true
}

func getUserById(c *gin.Context, db *gorm.DB, user *User, id int) bool {
	err := db.WithContext(c.Request.Context()).First(user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		respondError(c, http.StatusNotFound, "NOT_FOUND", "user not found")
		return false
	}
	if err != nil {
		log.Printf("getUserById: select: %v", err)
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		return false
	}
	return true
}

func getListUsers(c *gin.Context, db *gorm.DB, users *[]User, total *int64, q listUsersQuery) bool {
	query := db.WithContext(c.Request.Context()).Model(&User{})
	if q.Search != "" {
		p := "%" + escapeLike(q.Search) + "%"
		query = query.Where("username ILIKE ? OR mail ILIKE ?", p, p)
	}
	switch q.Role {
	case roleAdmin:
		query = query.Where("role = ?", roleAdmin)
	case roleUser:
		query = query.Where("role IS NULL OR role = ?", roleUser)
	}
	query = query.Session(&gorm.Session{})

	if err := query.Count(total).Error; err != nil {
		log.Printf("getListUsers: count: %v", err)
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		return false
	}

	err := query.
		Order(q.Sort + " " + q.Order).
		Limit(q.Limit).
		Offset((q.Page - 1) * q.Limit).
		Find(users).Error
	if err != nil {
		log.Printf("getListUsers: select: %v", err)
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		return false
	}
	return true
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(s)
}

func getSubject(c *gin.Context, db *gorm.DB, idOrSlug string, subject *Subject) bool {
	query := db.WithContext(c.Request.Context())
	if id, err := strconv.ParseUint(idOrSlug, 10, 64); err == nil {
		query = query.Where("id = ?", id)
	} else {
		query = query.Where("slug = ?", idOrSlug)
	}

	err := query.First(subject).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		respondError(c, http.StatusNotFound, "NOT_FOUND", "subject not found")
		return false
	}
	if err != nil {
		log.Printf("getSubject: select: %v", err)
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		return false
	}
	return true
}
