package feed

import (
	"errors"
	"go/socialMedia/configs"
	"go/socialMedia/pkg/middleware"
	"go/socialMedia/pkg/req"
	"go/socialMedia/pkg/res"
	"net/http"
	"strconv"
)

type FeedHandlerDeps struct {
	*configs.Config
	*FeedService
}

type FeedHandler struct {
	*configs.Config
	*FeedService
}

func NewFeedHandler(router *http.ServeMux, deps FeedHandlerDeps) {

	handler := &FeedHandler{
		Config:      deps.Config,
		FeedService: deps.FeedService,
	}
	router.Handle("GET /api/feed", middleware.IsAuthed(http.HandlerFunc(handler.getFeed), deps.Config))
	router.Handle("POST /api/posts", middleware.IsAuthed(http.HandlerFunc(handler.createPost), deps.Config))
	router.Handle("POST /api/posts/{id}/like", middleware.IsAuthed(http.HandlerFunc(handler.likePost), deps.Config))
	router.Handle("DELETE /api/posts/{id}/like", middleware.IsAuthed(http.HandlerFunc(handler.unlikePost), deps.Config))
	router.Handle("POST /api/posts/{id}/comments", middleware.IsAuthed(http.HandlerFunc(handler.createComment), deps.Config))
	router.HandleFunc("GET /api/posts/{id}/comments", handler.listComments)
	router.Handle("POST /api/users/{id}/follow", middleware.IsAuthed(http.HandlerFunc(handler.followUser), deps.Config))
	router.Handle("DELETE /api/users/{id}/follow", middleware.IsAuthed(http.HandlerFunc(handler.unfollowUser), deps.Config))
}

// getFeed godoc
// @Summary      Get feed
// @Description  Returns a personalized list of posts for the authenticated user.
// @Tags         feed
// @Produce      json
// @Success      200  {array}   CreatePostResponse
// @Failure      401  {object}  res.ErrorResponse
// @Failure      500  {object}  res.ErrorResponse
// @Security     BearerAuth
// @Router       /feed [get]
func (handler *FeedHandler) getFeed(w http.ResponseWriter, r *http.Request) {
	email, ok := handler.currentUserEmail(w, r)
	if !ok {
		return
	}

	limit := parsePositiveInt(r.URL.Query().Get("limit"), 20)
	offset := parsePositiveInt(r.URL.Query().Get("offset"), 0)

	items, err := handler.FeedService.GetFeed(email, Pagination{Limit: limit, Offset: offset})
	if err != nil {
		handler.writeError(w, err)
		return
	}

	res.Json(w, items, http.StatusOK)
}

// createPost godoc
// @Summary      Create post
// @Description  Publishes a new post on behalf of the authenticated user.
// @Tags         feed
// @Accept       json
// @Produce      json
// @Param        payload  body      CreatePostRequest  true  "Post content"
// @Success      201      {object}  CreatePostResponse
// @Failure      400      {object}  res.ErrorResponse
// @Failure      401      {object}  res.ErrorResponse
// @Failure      500      {object}  res.ErrorResponse
// @Security     BearerAuth
// @Router       /posts [post]
func (handler *FeedHandler) createPost(w http.ResponseWriter, r *http.Request) {
	email, ok := handler.currentUserEmail(w, r)
	if !ok {
		return
	}

	body, err := req.HandleBody[CreatePostRequest](&w, r)
	if err != nil {
		return
	}

	created, err := handler.FeedService.CreatePost(email, body.Content)
	if err != nil {
		handler.writeError(w, err)
		return
	}

	res.Json(w, created, http.StatusCreated)
}

// likePost godoc
// @Summary      Like post
// @Description  Adds a like to the specified post.
// @Tags         feed
// @Param        id   path      int  true  "Post ID"
// @Success      204  {string}  string  "No Content"
// @Failure      401  {object}  res.ErrorResponse
// @Failure      404  {object}  res.ErrorResponse
// @Failure      500  {object}  res.ErrorResponse
// @Security     BearerAuth
// @Router       /posts/{id}/like [post]
func (handler *FeedHandler) likePost(w http.ResponseWriter, r *http.Request) {
	email, ok := handler.currentUserEmail(w, r)
	if !ok {
		return
	}

	postID, err := parseUintParam(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid post id", http.StatusBadRequest)
		return
	}

	if err := handler.FeedService.LikePost(email, postID); err != nil {
		handler.writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// unlikePost godoc
// @Summary      Unlike post
// @Description  Removes the like from the specified post.
// @Tags         feed
// @Param        id   path      int  true  "Post ID"
// @Success      204  {string}  string  "No Content"
// @Failure      401  {object}  res.ErrorResponse
// @Failure      404  {object}  res.ErrorResponse
// @Failure      500  {object}  res.ErrorResponse
// @Security     BearerAuth
// @Router       /posts/{id}/like [delete]
func (handler *FeedHandler) unlikePost(w http.ResponseWriter, r *http.Request) {
	email, ok := handler.currentUserEmail(w, r)
	if !ok {
		return
	}

	postID, err := parseUintParam(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid post id", http.StatusBadRequest)
		return
	}

	if err := handler.FeedService.UnlikePost(email, postID); err != nil {
		handler.writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// createComment godoc
// @Summary      Create comment
// @Description  Adds a new comment to the specified post.
// @Tags         feed
// @Accept       json
// @Produce      json
// @Param        id       path      int                   true  "Post ID"
// @Param        payload  body      CreateCommentRequest  true  "Comment content"
// @Success      201      {object}  CreateCommentResponse
// @Failure      400      {object}  res.ErrorResponse
// @Failure      401      {object}  res.ErrorResponse
// @Failure      404      {object}  res.ErrorResponse
// @Failure      500      {object}  res.ErrorResponse
// @Security     BearerAuth
// @Router       /posts/{id}/comments [post]
func (handler *FeedHandler) createComment(w http.ResponseWriter, r *http.Request) {
	email, ok := handler.currentUserEmail(w, r)
	if !ok {
		return
	}

	postID, err := parseUintParam(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid post id", http.StatusBadRequest)
		return
	}

	body, err := req.HandleBody[CreateCommentRequest](&w, r)
	if err != nil {
		return
	}

	comment, err := handler.FeedService.AddComment(email, postID, body.Content)
	if err != nil {
		handler.writeError(w, err)
		return
	}

	res.Json(w, comment, http.StatusCreated)
}

// listComments godoc
// @Summary      List comments
// @Description  Returns comments for the specified post.
// @Tags         feed
// @Produce      json
// @Param        id  path     int  true  "Post ID"
// @Success      200  {array}  CreateCommentResponse
// @Failure      404  {object}  res.ErrorResponse
// @Failure      500  {object}  res.ErrorResponse
// @Router       /posts/{id}/comments [get]
func (handler *FeedHandler) listComments(w http.ResponseWriter, r *http.Request) {
	postID, err := parseUintParam(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid post id", http.StatusBadRequest)
		return
	}

	limit := parsePositiveInt(r.URL.Query().Get("limit"), 50)
	offset := parsePositiveInt(r.URL.Query().Get("offset"), 0)

	comments, err := handler.FeedService.ListComments(postID, limit, offset)
	if err != nil {
		handler.writeError(w, err)
		return
	}

	res.Json(w, comments, http.StatusOK)
}

// followUser godoc
// @Summary      Follow user
// @Description  Starts following a user identified by the given ID.
// @Tags         relationships
// @Param        id   path      int  true  "User ID"
// @Success      204  {string}  string  "No Content"
// @Failure      401  {object}  res.ErrorResponse
// @Failure      404  {object}  res.ErrorResponse
// @Failure      500  {object}  res.ErrorResponse
// @Security     BearerAuth
// @Router       /users/{id}/follow [post]
func (handler *FeedHandler) followUser(w http.ResponseWriter, r *http.Request) {
	email, ok := handler.currentUserEmail(w, r)
	if !ok {
		return
	}

	targetID, err := parseUintParam(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}

	if err := handler.FeedService.Follow(email, targetID); err != nil {
		handler.writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// unfollowUser godoc
// @Summary      Unfollow user
// @Description  Stops following a user identified by the given ID.
// @Tags         relationships
// @Param        id   path      int  true  "User ID"
// @Success      204  {string}  string  "No Content"
// @Failure      401  {object}  res.ErrorResponse
// @Failure      404  {object}  res.ErrorResponse
// @Failure      500  {object}  res.ErrorResponse
// @Security     BearerAuth
// @Router       /users/{id}/follow [delete]
func (handler *FeedHandler) unfollowUser(w http.ResponseWriter, r *http.Request) {
	email, ok := handler.currentUserEmail(w, r)
	if !ok {
		return
	}

	targetID, err := parseUintParam(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}

	if err := handler.FeedService.Unfollow(email, targetID); err != nil {
		handler.writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (handler *FeedHandler) currentUserEmail(w http.ResponseWriter, r *http.Request) (string, bool) {
	emailValue := r.Context().Value(middleware.ContextEmailKey)
	if emailValue == nil {
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return "", false
	}
	return emailValue.(string), true
}

func (handler *FeedHandler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrAuthorNotFound):
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
	case errors.Is(err, ErrPostNotFound), errors.Is(err, ErrTargetProfileNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, ErrCannotFollowSelf):
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func parseUintParam(value string) (uint, error) {
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

func parsePositiveInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 0 {
		return fallback
	}
	return n
}
