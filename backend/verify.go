package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func verifyPassword(c *gin.Context, hash string, password string) bool {
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		respondError(c, http.StatusUnauthorized, "UNAUTHORIZED", "password is incorrect")
		return false
	}

	return true
}
