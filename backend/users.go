package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type userURI struct {
	ID uint `uri:"id"`
}

type updateMeRequest struct {
	Username *string `json:"username"`
	Mail     *string `json:"mail"`
	Image    *string `json:"image"`
}

type updateMePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type deleteMeRequest struct {
	Password string `json:"password"`
}

type listUsersQuery struct {
	pageQuery
	sortQuery
	Search string `form:"search"`
	Role   string `form:"role"`
}

type publicUser struct {
	ID       uint    `json:"id"`
	Username string  `json:"username"`
	Image    *string `json:"image"`
}

func toPublicUser(u User) publicUser {
	return publicUser{ID: u.ID, Username: u.Username, Image: u.Image}
}

type updateUserRequest struct {
	Role     *string `json:"role"`
	Username *string `json:"username"`
	Image    *string `json:"image"`
}

func (app *App) handleMe(c *gin.Context) {
	var user User
	if !getMe(c, app.db, &user) {
		return
	}

	c.JSON(http.StatusOK, user)
}

func (app *App) handleUpdateMe(c *gin.Context) {
	var req updateMeRequest
	if !bindBody(c, &req) {
		return
	}
	updates, ok := buildMeUpdates(c, req)
	if !ok {
		return
	}

	var user User
	if !getMe(c, app.db, &user) {
		return
	}
	if !applyUserUpdates(c, app.db, &user, updates) {
		return
	}

	c.JSON(http.StatusOK, user)
}

// TODO: Les JWT restent valides après le changement
// TODO: Rate Limit
func (app *App) handleUpdateMePassword(c *gin.Context) {
	var req updateMePasswordRequest
	if !bindBody(c, &req) {
		return
	}
	if !formatMePasswordRequest(c, &req) {
		return
	}

	var user User
	if !getMe(c, app.db, &user, "id", "password") {
		return
	}

	updates, ok := buildMePasswordUpdates(c, req, user.Password)
	if !ok {
		return
	}
	if !applyUserUpdates(c, app.db, &user, updates) {
		return
	}

	c.Status(http.StatusNoContent)
}

func (app *App) handleDeleteMe(c *gin.Context) {
	var req deleteMeRequest
	if !bindBody(c, &req) {
		return
	}
	if !formatDeleteMeRequest(c, &req) {
		return
	}

	var user User
	if !getMe(c, app.db, &user, "id", "password") {
		return
	}

	if !verifyPassword(c, user.Password, req.Password) {
		return
	}
	if !applyUserDelete(c, app.db, &user) {
		return
	}

	c.Status(http.StatusNoContent)
}

func (app *App) handleListUsers(c *gin.Context) {
	var query listUsersQuery
	if !bindQuery(c, &query) {
		return
	}
	if !formatListUsersRequest(c, &query) {
		return
	}

	users := []User{}
	var total int64
	if !getListUsers(c, app.db, &users, &total, query) {
		return
	}

	c.JSON(http.StatusOK, pageResponse[User]{
		Items: users,
		Total: total,
		Page:  query.Page,
		Limit: query.Limit,
	})
}

func (app *App) handleGetUser(c *gin.Context) {
	var uri userURI
	if !bindURI(c, &uri) {
		return
	}

	var me User
	if !getMe(c, app.db, &me, "id", "role") {
		return
	}

	var user User
	if !getUserById(c, app.db, &user, int(uri.ID)) {
		return
	}

	if me.Role != nil && *me.Role == roleAdmin {
		c.JSON(http.StatusOK, user)
		return
	}
	c.JSON(http.StatusOK, toPublicUser(user))
}

func (app *App) handleUpdateUser(c *gin.Context) {
	var uri userURI
	var req updateUserRequest
	if !bindURI(c, &uri) {
		return
	}
	if !bindBody(c, &req) {
		return
	}
	// TODO
	respondNotImplemented(c)
}

func (app *App) handleDeleteUser(c *gin.Context) {
	var uri userURI
	if !bindURI(c, &uri) {
		return
	}
	// TODO
	respondNotImplemented(c)
}
