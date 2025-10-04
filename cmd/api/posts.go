package main

import (
	"errors"
	"net/http"
	"social-app-backend/internal/store"
	"strconv"

	"github.com/go-chi/chi/v5"
	"golang.org/x/net/context"
)

// Custom type to use for context key
type postKey string

const postCtxKey postKey = "postID"

type CreatePostPayload struct {
	Title   string   `json:"title" validate:"required,max=100"`
	Content string   `json:"content" validate:"required,max=1000"`
	Tags    []string `json:"tags"`
}

type UpdatePostPayload struct {
	Title   *string `json:"title" validate:"omitempty,max=100"`
	Content *string `json:"content" validate:"omitempty,max=1000"`
}

// CreatePostHandler godoc
//
//	@Summary		Creates a post
//	@Description	Creates a post
//	@Tags			post
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		CreatePostPayload	true	"Create post payload"
//	@Success		201		{string}	string				"User followed successfully"
//	@Failure		400		{object}	error				"Bad request"
//	@Failure		500		{object}	error				"Internal server error"
//	@Security		ApiKeyAuth
//	@Router			/posts [post]
func (app *application) createPostHandler(w http.ResponseWriter, r *http.Request) {
	var postPayload CreatePostPayload
	if err := readJson(w, r, &postPayload); err != nil {
		app.badRequest(w, r, err)
	}
	if err := Validate.Struct(postPayload); err != nil {
		app.badRequest(w, r, err)
		return
	}
	user := getUserFromContext(r.Context())
	post := &store.Post{
		Title:   postPayload.Title,
		Content: postPayload.Content,
		UserID:  user.Id,
		Tags:    postPayload.Tags,
	}

	ctx := r.Context()
	err := app.store.Posts.Create(ctx, post)
	if err != nil {
		app.badRequest(w, r, err)
		return
	}
	if err := app.jsonResponse(w, http.StatusCreated, post); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

// GetPostHandler godoc
//
//	@Summary		Fetch a post
//	@Description	Fetch a post from DB by ID
//	@Tags			post
//	@Accept			json
//	@Produce		json
//	@Param			postID	path		int		true	"ID of post to fetch"
//	@Success		200		{string}	string	"Post fetched successfully"
//	@Failure		500		{object}	error	"Internal server error"
//	@Security		ApiKeyAuth
//	@Router			/posts/{postID} [get]
func (app *application) getPostHandler(w http.ResponseWriter, r *http.Request) {

	post := getPostFromCtx(r.Context())
	//if err := app.jsonResponse(w, http.StatusOK, post); err != nil {
	//	app.internalServerError(w, r, err)
	//	return
	//}
	comments, err := app.store.Comments.GetByPostId(r.Context(), post.ID)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	post.Comment = comments
	if err := app.jsonResponse(w, http.StatusOK, post); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

// DeletePostHandler godoc
//
//	@Summary		Deletes a post
//	@Description	Deletes a post from DB by ID
//	@Tags			post
//	@Accept			json
//	@Produce		json
//	@Param			postID	path		int		true	"ID of post to delete"
//	@Success		204		{string}	string	"Post deleted successfully"
//	@Failure		500		{object}	error	"Internal server error"
//	@Failure		404		{object}	error	"Post not found"
//	@Security		ApiKeyAuth
//	@Router			/posts/{postID} [delete]
func (app *application) deletePostHandler(w http.ResponseWriter, r *http.Request) {
	postID := chi.URLParam(r, "postID")
	id, err := strconv.ParseInt(postID, 10, 64)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	ctx := r.Context()
	err = app.store.Posts.DeleteByID(ctx, id)
	if err != nil {
		switch {
		// Catch errors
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
		return
	}
}

// UpdatePostHandler godoc
//
//	@Summary		Updates a post
//	@Description	Updates a post from DB by ID
//	@Tags			post
//	@Accept			json
//	@Produce		json
//	@Param			postID	path		int					true	"ID of post to update"
//	@Param			payload	body		UpdatePostPayload	true	"Update post payload"
//	@Success		200		{string}	string				"Post updated successfully"
//	@Failure		500		{object}	error				"Internal server error"
//	@Failure		404		{object}	error				"Post not found"
//	@Failure		400		{object}	error				"Bad request"
//	@Security		ApiKeyAuth
//	@Router			/posts/{postID} [patch]
func (app *application) updatePostHandler(w http.ResponseWriter, r *http.Request) {
	post := getPostFromCtx(r.Context())
	var payload UpdatePostPayload
	if err := readJson(w, r, &payload); err != nil {
		app.badRequest(w, r, err)
		return
	}
	if err := Validate.Struct(payload); err != nil {
		app.badRequest(w, r, err)
		return
	}
	if payload.Content != nil {
		post.Content = *payload.Content
	}
	if payload.Title != nil {
		post.Title = *payload.Title
	}
	err := app.store.Posts.UpdateByID(r.Context(), post)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := app.jsonResponse(w, http.StatusOK, post); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

func (app *application) postsContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		postID := chi.URLParam(r, "postID")
		id, err := strconv.ParseInt(postID, 10, 64)
		if err != nil {
			app.internalServerError(w, r, err)
			return
		}
		ctx := r.Context()
		post, err := app.store.Posts.GetByID(ctx, id)
		if err != nil {
			switch {
			case errors.Is(err, store.ErrNotFound):
				//app.internalServerError(w, r, err)
				app.notFound(w, r, err)
				return
			default:
				app.internalServerError(w, r, err)
				return
			}
		}
		// We're using the context here to pass values - there's a unique key as well
		ctx = context.WithValue(ctx, postCtxKey, post)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func getPostFromCtx(ctx context.Context) *store.Post {
	return ctx.Value(postCtxKey).(*store.Post)
}
