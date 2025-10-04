package main

import (
	"context"
	"errors"
	"net/http"
	"social-app-backend/internal/store"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type userKey string

const userCtx userKey = "userKey"

// GetUser godoc
//
//	@Summary		Fetches a user profile
//	@Description	Fetches a user profile by ID
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			userID	path		int	true	"User ID"
//	@Success		200		{object}	store.User
//	@Failure		400		{object}	error
//	@Failure		404		{object}	error
//	@Failure		500		{object}	error
//	@Security		ApiKeyAuth
//	@Router			/users/{userID} [get]
func (app *application) getUserHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(chi.URLParam(r, "userID"), 10, 64)
	if err != nil || userID < 1 {
		app.badRequest(w, r, err)
		return
	}
	ctx := r.Context()
	user, err := app.getUser(ctx, userID)

	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			app.notFound(w, r, err)
			return
		default:
			app.internalServerError(w, r, err)
			return
		}

	}

	//	user := getUserFromContext(r.Context())

	if err := app.jsonResponse(w, http.StatusOK, user); err != nil {
		app.internalServerError(w, r, err)
	}
}

type FollowUser struct {
	UserId int64 `json:"userId"`
}

// FollowUser godoc
//
//	@Summary		Follows a user
//	@Description	Follows a user by ID
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			userID	path		int			true	"User ID to follow"
//	@Param			payload	body		FollowUser	true	"Follow user payload"
//	@Success		204		{string}	string		"User followed successfully"
//	@Failure		400		{object}	error		"Bad request"
//	@Failure		404		{object}	error		"User not found"
//	@Failure		409		{object}	error		"Already following user"
//	@Failure		500		{object}	error		"Internal server error"
//	@Security		ApiKeyAuth
//	@Router			/users/{userID}/follow [put]
func (app *application) followUserHandler(w http.ResponseWriter, r *http.Request) {
	currentUser := getUserFromContext(r.Context())
	userToFollowID, err := strconv.ParseInt(chi.URLParam(r, "userID"), 10, 64)
	if err != nil {
		app.badRequest(w, r, err)
		return
	}

	//TODO: Revert back to auth user id from context.
	//var payload FollowUser
	//if err := readJson(w, r, &payload); err != nil {
	//	app.badRequest(w, r, err)
	//	return
	//}
	ctx := r.Context()
	err = app.store.Users.Follow(ctx, currentUser.Id, userToFollowID)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrConflict):
			app.conflict(w, r, err)
			return
		default:
			app.internalServerError(w, r, err)
			return
		}

	}
	if err := app.jsonResponse(w, http.StatusNoContent, nil); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

// UnfollowUser godoc
//
//	@Summary		Unfollows a user
//	@Description	Unfollows a user by ID
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			userID	path		int			true	"User ID to unfollow"
//	@Param			payload	body		FollowUser	true	"Unfollow user payload"
//	@Success		204		{string}	string		"User unfollowed successfully"
//	@Failure		400		{object}	error		"Bad request"
//	@Failure		404		{object}	error		"User not found"
//	@Failure		500		{object}	error		"Internal server error"
//	@Security		ApiKeyAuth
//	@Router			/users/{userID}/unfollow [put]
func (app *application) unfollowUserHandler(w http.ResponseWriter, r *http.Request) {
	currentUser := getUserFromContext(r.Context())
	userToUnFollowID, err := strconv.ParseInt(chi.URLParam(r, "userID"), 10, 64)
	if err != nil {
		app.badRequest(w, r, err)
		return
	}
	ctx := r.Context()
	err = app.store.Users.Unfollow(ctx, currentUser.Id, userToUnFollowID)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := app.jsonResponse(w, http.StatusNoContent, nil); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

// GetUserFeed godoc
//
//	@Summary		Gets user feed
//	@Description	Retrieves paginated posts from user's feed with optional filtering
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			limit	query		int						false	"Number of posts to return (1-20)"	default(20)
//	@Param			offset	query		int						false	"Number of posts to skip"			default(0)
//	@Param			sort	query		string					false	"Sort order (asc/desc)"				default(desc)	Enums(asc, desc)
//	@Param			search	query		string					false	"Search term to filter posts"		maxlength(100)
//	@Param			tags	query		string					false	"Filter by tags (comma-separated)"	example(lifestyle,fitness)
//	@Param			since	query		string					false	"Return posts since this date"		example(2025-09-12T18:30:00Z)
//	@Param			until	query		string					false	"Return posts until this date"		example(2025-09-14T18:30:00Z)
//	@Success		200		{array}		store.PostWithMetadata	"User feed posts"
//	@Failure		400		{object}	error					"Bad request - invalid parameters"
//	@Failure		500		{object}	error					"Internal server error"
//	@Security		ApiKeyAuth
//	@Router			/users/feed [get]
func (app *application) getUserFeedHandler(w http.ResponseWriter, r *http.Request) {
	//TODO: pagination, filters, sort
	fq := store.PaginatedFeedQuery{
		Limit:  2,
		Offset: 0,
		Sort:   "desc",
	}
	fq, err := fq.Parse(r)
	if err != nil {
		app.badRequest(w, r, err)
		return
	}
	if err := Validate.Struct(fq); err != nil {
		app.badRequest(w, r, err)
		return
	}
	ctx := r.Context()
	posts, err := app.store.Posts.GetUserFeed(ctx, int64(12), fq)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := app.jsonResponse(w, http.StatusOK, posts); err != nil {
		app.internalServerError(w, r, err)
	}
}

// ActivateUserHandler godoc
//
//	@Summary		Activates a user
//	@Description	Activates a user with token
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			token	path		string	true	"token for activation"
//	@Success		204		{string}	string	"User activated successfully"
//	@Failure		404		{object}	error	"Bad request"
//	@Failure		500		{object}	error	"Internal server error"
//	@Security		ApiKeyAuth
//	@Router			/users/activate/{token} [put]
func (app *application) activateUserHandler(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	err := app.store.Users.Activate(r.Context(), token)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			app.notFound(w, r, err)
			return
		default:
			app.internalServerError(w, r, err)
			return
		}
	}
	if err := app.jsonResponse(w, http.StatusNoContent, nil); err != nil {
		app.internalServerError(w, r, err)
	}
}

// FetchFollowedUsers godoc
//
//	@Summary		Fetches followed users
//	@Description	Fetches all users that current user is following
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	[]store.User
//	@Failure		400	{object}	error
//	@Failure		404	{object}	error
//	@Failure		500	{object}	error
//	@Security		ApiKeyAuth
//	@Router			/users/followedUsers [get]
func (app *application) fetchFollowedUsersHandler(w http.ResponseWriter, r *http.Request) {
	currentUser := getUserFromContext(r.Context())

	users, err := app.store.Users.FetchFollowedUsersList(r.Context(), strconv.FormatInt(currentUser.Id, 10))
	//log.Printf("DEBUG: Returning %d users", len(users))

	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	app.logger.Debugf("users: %v", users)
	if err := app.jsonResponse(w, http.StatusOK, users); err != nil {
		app.internalServerError(w, r, err)
		return
	}

}

func (app *application) userContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, err := strconv.ParseInt(chi.URLParam(r, "userID"), 10, 64)
		if err != nil {
			app.badRequest(w, r, err)
			return

		}
		ctx := r.Context()

		user, err := app.store.Users.GetByID(ctx, userID)
		if err != nil {
			switch {
			case errors.Is(err, store.ErrNotFound):
				app.notFound(w, r, err)
				return
			default:
				app.internalServerError(w, r, err)
				return
			}

		}
		ctx = context.WithValue(ctx, userCtx, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func getUserFromContext(ctx context.Context) *store.User {
	user, ok := ctx.Value(userCtx).(*store.User)
	if !ok {
		return nil
	}
	return user
}
