package pages

import (
	"errors"
	"fmt"
	"go/socialMedia/configs"
	"go/socialMedia/internal/auth"
	"go/socialMedia/internal/feed"
	"go/socialMedia/internal/profile"
	"go/socialMedia/pkg/jwt"
	"go/socialMedia/pkg/render"
	"net/http"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
)

const (
	loginTemplate     = "login.content"
	registerTemplate  = "register.content"
	feedTemplate      = "feed.content"
	profileTemplate   = "profile.content"
	commentsTemplate  = "comments.content"
	followingTemplate = "following.content"
	searchTemplate    = "search.content"

	loginTitle     = "Sign in to Social Media"
	registerTitle  = "Create an account"
	feedTitle      = "My Feed"
	profileTitle   = "My Profile"
	commentsTitle  = "Post Comments"
	followingTitle = "Following"
	searchTitle    = "Find People"
)

type HandlerDeps struct {
	Config         *configs.Config
	AuthService    *auth.AuthService
	ProfileService *profile.ProfileService
	FeedService    *feed.FeedService
}

type Handler struct {
	config         *configs.Config
	authService    *auth.AuthService
	profileService *profile.ProfileService
	feedService    *feed.FeedService
}

type LoginPageData struct {
	Email string
	Error string
}

type RegisterPageData struct {
	Email    string
	Username string
	Name     string
	Error    string
}

type FeedPageData struct {
	Profile *profile.Profile
	Posts   []feed.CreatePostResponse
	Error   string
	Success string
}

type ProfilePageData struct {
	Profile *profile.Profile
	Posts   []feed.CreatePostResponse
	Error   string
	Success string
}

type CommentsPageData struct {
	Profile  *profile.Profile
	Post     *feed.CreatePostResponse
	Comments []feed.CreateCommentResponse
	Error    string
	Draft    string
}

type FollowingPageData struct {
	Profile   *profile.Profile
	Following []feed.AuthorDTO
	Message   string
	Redirect  string
}

type SearchResult struct {
	Profile     *profile.Profile
	IsFollowing bool
}

type SearchPageData struct {
	Profile  *profile.Profile
	Query    string
	Results  []SearchResult
	Message  string
	Error    string
	Redirect string
}

func RegisterHandlers(router *http.ServeMux, deps HandlerDeps) {
	handler := &Handler{
		config:         deps.Config,
		authService:    deps.AuthService,
		profileService: deps.ProfileService,
		feedService:    deps.FeedService,
	}

	router.HandleFunc("GET /login", handler.showLogin())
	router.HandleFunc("POST /login", handler.processLogin())
	router.HandleFunc("GET /register", handler.showRegister())
	router.HandleFunc("POST /register", handler.processRegister())
	router.HandleFunc("POST /logout", handler.logout())

	router.HandleFunc("GET /feed", handler.feedPage())
	router.HandleFunc("POST /feed/posts", handler.createPost())
	router.HandleFunc("POST /feed/posts/{id}/like", handler.likePost())
	router.HandleFunc("POST /feed/posts/{id}/unlike", handler.unlikePost())
	router.HandleFunc("GET /feed/posts/{id}/comments", handler.showComments())
	router.HandleFunc("POST /feed/posts/{id}/comments", handler.addComment())

	router.HandleFunc("GET /profile", handler.profilePage())
	router.HandleFunc("POST /profile", handler.updateProfile())
	router.HandleFunc("GET /profile/following", handler.followingPage())
	router.HandleFunc("POST /profile/follow/{id}", handler.followUser())
	router.HandleFunc("POST /profile/unfollow/{id}", handler.unfollowUser())
	router.HandleFunc("GET /search", handler.searchPage())
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (handler *Handler) showLogin() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if email, ok := handler.currentEmail(r); ok && email != "" {
			http.Redirect(w, r, "/feed", http.StatusSeeOther)
			return
		}
		render.Render(w, render.Page{
			Title:    loginTitle,
			Template: loginTemplate,
			Data:     LoginPageData{},
		})
	}
}

func (handler *Handler) processLogin() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			handler.renderLoginError(w, "Unable to process form data", "")
			return
		}

		email := strings.TrimSpace(r.FormValue("email"))
		password := strings.TrimSpace(r.FormValue("password"))
		if email == "" || password == "" {
			handler.renderLoginError(w, "Please provide email and password", email)
			return
		}

		if !isValidEmail(email) {
			handler.renderLoginError(w, "Enter a valid email address", email)
			return
		}

		user, err := handler.authService.Login(email, password)
		if err != nil {
			handler.renderLoginError(w, "Incorrect email or password", email)
			return
		}

		if err := handler.issueAuthCookie(w, user.Email); err != nil {
			http.Error(w, "Failed to create session", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/feed", http.StatusSeeOther)
	}
}

func (handler *Handler) showRegister() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if email, ok := handler.currentEmail(r); ok && email != "" {
			http.Redirect(w, r, "/feed", http.StatusSeeOther)
			return
		}
		render.Render(w, render.Page{
			Title:    registerTitle,
			Template: registerTemplate,
			Data:     RegisterPageData{},
		})
	}
}

func (handler *Handler) processRegister() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			handler.renderRegisterError(w, "Unable to process form data", "", "", "")
			return
		}

		email := strings.TrimSpace(r.FormValue("email"))
		usernameInput := strings.TrimSpace(r.FormValue("username"))
		password := strings.TrimSpace(r.FormValue("password"))
		name := strings.TrimSpace(r.FormValue("name"))
		if email == "" || password == "" || name == "" || usernameInput == "" {
			handler.renderRegisterError(w, "Fill in every field", email, usernameInput, name)
			return
		}

		if !isValidEmail(email) {
			handler.renderRegisterError(w, "Enter a valid email address", email, usernameInput, name)
			return
		}

		normalizedUsername := auth.NormalizeUsername(usernameInput)
		if !auth.IsValidUsername(normalizedUsername) {
			handler.renderRegisterError(w, "Username must be 3-30 characters, contain lowercase letters, digits, dots or underscores, and cannot start or end with a dot/underscore", email, usernameInput, name)
			return
		}

		user, err := handler.authService.Register(email, usernameInput, password, name)
		if err != nil {
			errorText := "Unable to finish registration"
			switch err.Error() {
			case auth.ErrUserExists:
				errorText = "User with this email already exists"
			case auth.ErrUsernameExists:
				errorText = "Username is already taken"
			case auth.ErrInvalidUsername:
				errorText = "Username must be 3-30 characters, contain lowercase letters, digits, dots or underscores, and cannot start or end with a dot/underscore"
			case auth.ErrUsernameRequired:
				errorText = "Username is required"
			}
			handler.renderRegisterError(w, errorText, email, usernameInput, name)
			return
		}

		if err := handler.issueAuthCookie(w, user.Email); err != nil {
			http.Error(w, "Failed to create session", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/feed?welcome=1", http.StatusSeeOther)
	}
}

func (handler *Handler) logout() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		handler.clearAuthCookie(w)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

func (handler *Handler) feedPage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, ok := handler.requireAuth(w, r)
		if !ok {
			return
		}
		var success string
		if r.URL.Query().Get("welcome") == "1" {
			success = "Welcome aboard!"
		}
		handler.renderFeedPage(w, email, "", success)
	}
}

func (handler *Handler) createPost() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		email, ok := handler.requireAuth(w, r)
		if !ok {
			return
		}
		if err := r.ParseForm(); err != nil {
			handler.renderFeedPage(w, email, "Unable to process form data", "")
			return
		}
		content := strings.TrimSpace(r.FormValue("content"))
		if content == "" {
			handler.renderFeedPage(w, email, "Post cannot be empty", "")
			return
		}
		if len(content) > 500 {
			handler.renderFeedPage(w, email, "Post is too long (max 500 characters)", "")
			return
		}
		if _, err := handler.feedService.CreatePost(email, content); err != nil {
			if errors.Is(err, feed.ErrAuthorNotFound) {
				handler.clearAuthCookie(w)
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			handler.renderFeedPage(w, email, "Failed to publish post", "")
			return
		}
		http.Redirect(w, r, "/feed", http.StatusSeeOther)
	}
}

func (handler *Handler) likePost() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, ok := handler.requireAuth(w, r)
		if !ok {
			return
		}
		postID, err := parseUintParam(r.PathValue("id"))
		if err != nil {
			handler.renderFeedPage(w, email, "Invalid post identifier", "")
			return
		}
		if err := handler.feedService.LikePost(email, postID); err != nil {
			handler.handleFeedActionError(w, r, email, err)
			return
		}
		handler.renderFeedPage(w, email, "", "")
	}
}

func (handler *Handler) unlikePost() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, ok := handler.requireAuth(w, r)
		if !ok {
			return
		}
		postID, err := parseUintParam(r.PathValue("id"))
		if err != nil {
			handler.renderFeedPage(w, email, "Invalid post identifier", "")
			return
		}
		if err := handler.feedService.UnlikePost(email, postID); err != nil {
			handler.handleFeedActionError(w, r, email, err)
			return
		}
		handler.renderFeedPage(w, email, "", "")
	}
}

func (handler *Handler) showComments() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, ok := handler.requireAuth(w, r)
		if !ok {
			return
		}
		postID, err := parseUintParam(r.PathValue("id"))
		if err != nil {
			http.Redirect(w, r, "/feed?error=invalid", http.StatusSeeOther)
			return
		}
		handler.renderCommentsPage(w, email, postID, "", "")
	}
}

func (handler *Handler) addComment() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, ok := handler.requireAuth(w, r)
		if !ok {
			return
		}
		postID, err := parseUintParam(r.PathValue("id"))
		if err != nil {
			http.Redirect(w, r, "/feed", http.StatusSeeOther)
			return
		}
		if err := r.ParseForm(); err != nil {
			handler.renderCommentsPage(w, email, postID, "Unable to process comment", "")
			return
		}
		text := strings.TrimSpace(r.FormValue("text"))
		if text == "" {
			handler.renderCommentsPage(w, email, postID, "Comment cannot be empty", "")
			return
		}
		if len(text) > 500 {
			handler.renderCommentsPage(w, email, postID, "Comment is too long (max 500 characters)", text)
			return
		}
		if _, err := handler.feedService.AddComment(email, postID, text); err != nil {
			if errors.Is(err, feed.ErrPostNotFound) {
				handler.renderCommentsPage(w, email, postID, "Post not found", text)
				return
			}
			handler.renderCommentsPage(w, email, postID, "Failed to add comment", text)
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/feed/posts/%d/comments", postID), http.StatusSeeOther)
	}
}

func (handler *Handler) profilePage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, ok := handler.requireAuth(w, r)
		if !ok {
			return
		}
		success := ""
		if r.URL.Query().Get("updated") == "1" {
			success = "Profile updated"
		}
		handler.renderProfilePage(w, email, "", success)
	}
}

func (handler *Handler) updateProfile() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, ok := handler.requireAuth(w, r)
		if !ok {
			return
		}
		if err := r.ParseForm(); err != nil {
			handler.renderProfilePage(w, email, "Unable to process form data", "")
			return
		}

		name := strings.TrimSpace(r.FormValue("name"))
		bio := strings.TrimSpace(r.FormValue("bio"))

		updateInput := profile.UpdateInput{}
		updateInput.Name = &name
		updateInput.Bio = &bio

		if len(name) > 0 && len(name) < 2 {
			handler.renderProfilePage(w, email, "Name must contain at least 2 characters", "")
			return
		}
		if len(name) > 100 {
			handler.renderProfilePage(w, email, "Name is too long (max 100 characters)", "")
			return
		}
		if len(bio) > 500 {
			handler.renderProfilePage(w, email, "Bio is too long (max 500 characters)", "")
			return
		}

		if _, err := handler.profileService.UpdateProfile(email, updateInput); err != nil {
			handler.renderProfilePage(w, email, "Failed to update profile", "")
			return
		}

		http.Redirect(w, r, "/profile?updated=1", http.StatusSeeOther)
	}
}

func (handler *Handler) followingPage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, ok := handler.requireAuth(w, r)
		if !ok {
			return
		}
		handler.renderFollowingPage(w, email, "")
	}
}

func (handler *Handler) followUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, ok := handler.requireAuth(w, r)
		if !ok {
			return
		}
		targetID, err := parseUintParam(r.PathValue("id"))
		if err != nil {
			handler.renderFollowFeedback(w, email, r.FormValue("redirect"), "Invalid user identifier")
			return
		}
		if followErr := handler.feedService.Follow(email, targetID); followErr != nil {
			switch {
			case errors.Is(followErr, feed.ErrCannotFollowSelf):
				handler.renderFollowFeedback(w, email, r.FormValue("redirect"), "You cannot follow yourself")
			case errors.Is(followErr, feed.ErrTargetProfileNotFound):
				handler.renderFollowFeedback(w, email, r.FormValue("redirect"), "User not found")
			default:
				handler.renderFollowFeedback(w, email, r.FormValue("redirect"), "Failed to follow user")
			}
			return
		}
		http.Redirect(w, r, redirectTarget(r, "/profile/following"), http.StatusSeeOther)
	}
}

func (handler *Handler) unfollowUser() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, ok := handler.requireAuth(w, r)
		if !ok {
			return
		}
		targetID, err := parseUintParam(r.PathValue("id"))
		if err != nil {
			handler.renderFollowFeedback(w, email, r.FormValue("redirect"), "Invalid user identifier")
			return
		}
		if err := handler.feedService.Unfollow(email, targetID); err != nil {
			handler.renderFollowFeedback(w, email, r.FormValue("redirect"), "Failed to unfollow user")
			return
		}
		http.Redirect(w, r, redirectTarget(r, "/profile/following"), http.StatusSeeOther)
	}
}

func (handler *Handler) renderFollowFeedback(w http.ResponseWriter, email, redirectValue, message string) {
	redirectValue = strings.TrimSpace(redirectValue)
	if redirectValue != "" && strings.HasPrefix(redirectValue, "/search") {
		query := ""
		if u, err := url.Parse(redirectValue); err == nil {
			query = strings.TrimSpace(u.Query().Get("q"))
		}
		handler.renderSearchPage(w, email, query, message)
		return
	}
	handler.renderFollowingPage(w, email, message)
}

func (handler *Handler) searchPage() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email, ok := handler.requireAuth(w, r)
		if !ok {
			return
		}
		query := strings.TrimSpace(r.URL.Query().Get("q"))
		errorMessage := ""
		switch r.URL.Query().Get("error") {
		case "follow":
			errorMessage = "Unable to update follow state"
		}
		handler.renderSearchPage(w, email, query, errorMessage)
	}
}

func (handler *Handler) renderLoginError(w http.ResponseWriter, message, email string) {
	render.Render(w, render.Page{
		Title:    loginTitle,
		Template: loginTemplate,
		Status:   http.StatusBadRequest,
		Data: LoginPageData{
			Email: email,
			Error: message,
		},
	})
}

func (handler *Handler) renderRegisterError(w http.ResponseWriter, message, email, username, name string) {
	render.Render(w, render.Page{
		Title:    registerTitle,
		Template: registerTemplate,
		Status:   http.StatusBadRequest,
		Data: RegisterPageData{
			Email:    email,
			Username: username,
			Name:     name,
			Error:    message,
		},
	})
}

func (handler *Handler) renderFeedPage(w http.ResponseWriter, email, errorMessage, successMessage string) {
	profileData, err := handler.profileService.GetByEmail(email)
	if err != nil || profileData == nil {
		http.Error(w, "Failed to load profile", http.StatusInternalServerError)
		return
	}
	posts, err := handler.feedService.GetFeed(email, feed.Pagination{Limit: 50})
	if err != nil {
		http.Error(w, "Failed to load feed", http.StatusInternalServerError)
		return
	}
	render.Render(w, render.Page{
		Title:       feedTitle,
		Template:    feedTemplate,
		DisableCard: true,
		Data: FeedPageData{
			Profile: profileData,
			Posts:   posts,
			Error:   errorMessage,
			Success: successMessage,
		},
	})
}

func (handler *Handler) renderProfilePage(w http.ResponseWriter, email, errorMessage, successMessage string) {
	profileData, err := handler.profileService.GetByEmail(email)
	if err != nil || profileData == nil {
		http.Error(w, "Failed to load profile", http.StatusInternalServerError)
		return
	}
	posts, err := handler.feedService.ListOwnPosts(email)
	if err != nil {
		http.Error(w, "Failed to load posts", http.StatusInternalServerError)
		return
	}
	render.Render(w, render.Page{
		Title:       profileTitle,
		Template:    profileTemplate,
		DisableCard: true,
		Data: ProfilePageData{
			Profile: profileData,
			Posts:   posts,
			Error:   errorMessage,
			Success: successMessage,
		},
	})
}

func (handler *Handler) renderCommentsPage(w http.ResponseWriter, email string, postID uint, errorMessage, draft string) {
	profileData, err := handler.profileService.GetByEmail(email)
	if err != nil || profileData == nil {
		http.Error(w, "Failed to load profile", http.StatusInternalServerError)
		return
	}
	postDTO, err := handler.feedService.GetPost(email, postID)
	if err != nil {
		if errors.Is(err, feed.ErrPostNotFound) {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to load post", http.StatusInternalServerError)
		return
	}
	comments, err := handler.feedService.ListComments(postID, 100, 0)
	if err != nil {
		http.Error(w, "Failed to load comments", http.StatusInternalServerError)
		return
	}
	render.Render(w, render.Page{
		Title:       commentsTitle,
		Template:    commentsTemplate,
		DisableCard: true,
		Data: CommentsPageData{
			Profile:  profileData,
			Post:     postDTO,
			Comments: comments,
			Error:    errorMessage,
			Draft:    draft,
		},
	})
}

func (handler *Handler) renderSearchPage(w http.ResponseWriter, email, query, errorMessage string) {
	profileData, err := handler.profileService.GetByEmail(email)
	if err != nil || profileData == nil {
		http.Error(w, "Failed to load profile", http.StatusInternalServerError)
		return
	}
	redirect := "/search"
	if query != "" {
		redirect = "/search?q=" + url.QueryEscape(query)
	}
	results := make([]SearchResult, 0)
	message := ""
	if query == "" {
		message = "Enter a name or username to find people."
	} else {
		matches, err := handler.profileService.Search(query, 50)
		if err != nil {
			http.Error(w, "Failed to search users", http.StatusInternalServerError)
			return
		}
		following, err := handler.feedService.ListFollowing(email)
		if err != nil {
			http.Error(w, "Failed to load following list", http.StatusInternalServerError)
			return
		}
		followed := make(map[uint]struct{}, len(following))
		for _, f := range following {
			followed[f.ID] = struct{}{}
		}
		for _, prof := range matches {
			if prof.ID == profileData.ID {
				continue
			}
			_, isFollowing := followed[prof.ID]
			results = append(results, SearchResult{
				Profile:     prof,
				IsFollowing: isFollowing,
			})
		}
		if len(results) == 0 {
			message = fmt.Sprintf("No users found for \"%s\".", query)
		} else {
			message = fmt.Sprintf("Found %d user(s).", len(results))
		}
	}
	render.Render(w, render.Page{
		Title:       searchTitle,
		Template:    searchTemplate,
		DisableCard: true,
		Data: SearchPageData{
			Profile:  profileData,
			Query:    query,
			Results:  results,
			Message:  message,
			Error:    errorMessage,
			Redirect: redirect,
		},
	})
}

func (handler *Handler) renderFollowingPage(w http.ResponseWriter, email, message string) {
	profileData, err := handler.profileService.GetByEmail(email)
	if err != nil || profileData == nil {
		http.Error(w, "Failed to load profile", http.StatusInternalServerError)
		return
	}
	following, err := handler.feedService.ListFollowing(email)
	if err != nil {
		http.Error(w, "Failed to load following users", http.StatusInternalServerError)
		return
	}
	render.Render(w, render.Page{
		Title:       followingTitle,
		Template:    followingTemplate,
		DisableCard: true,
		Data: FollowingPageData{
			Profile:   profileData,
			Following: following,
			Message:   message,
			Redirect:  "/profile/following",
		},
	})
}

func (handler *Handler) requireAuth(w http.ResponseWriter, r *http.Request) (string, bool) {
	cookie, err := r.Cookie("token")
	if err != nil || cookie.Value == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return "", false
	}
	valid, data := jwt.NewJWT(handler.config.Auth.Secret).Parse(cookie.Value)
	if !valid || data == nil || data.Email == "" {
		handler.clearAuthCookie(w)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return "", false
	}
	return data.Email, true
}

func (handler *Handler) currentEmail(r *http.Request) (string, bool) {
	cookie, err := r.Cookie("token")
	if err != nil || cookie.Value == "" {
		return "", false
	}
	valid, data := jwt.NewJWT(handler.config.Auth.Secret).Parse(cookie.Value)
	if !valid || data == nil {
		return "", false
	}
	return data.Email, true
}

func (handler *Handler) issueAuthCookie(w http.ResponseWriter, email string) error {
	token, err := jwt.NewJWT(handler.config.Auth.Secret).Create(jwt.JWTData{Email: email})
	if err != nil {
		return err
	}
	cookie := &http.Cookie{
		Name:     "token",
		Value:    token,
		Path:     "/",
		MaxAge:   7 * 24 * 60 * 60,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, cookie)
	return nil
}

func (handler *Handler) clearAuthCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func (handler *Handler) handleFeedActionError(w http.ResponseWriter, r *http.Request, email string, err error) {
	switch {
	case errors.Is(err, feed.ErrAuthorNotFound):
		handler.clearAuthCookie(w)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	case errors.Is(err, feed.ErrPostNotFound):
		handler.renderFeedPage(w, email, "Post not found", "")
	default:
		handler.renderFeedPage(w, email, "Action failed", "")
	}
}

func isValidEmail(value string) bool {
	if value == "" || len(value) > 254 {
		return false
	}
	addr, err := mail.ParseAddress(value)
	if err != nil {
		return false
	}
	return addr.Address == value
}

func parseUintParam(value string) (uint, error) {
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

func redirectTarget(r *http.Request, fallback string) string {
	if err := r.ParseForm(); err == nil {
		if redirect := strings.TrimSpace(r.FormValue("redirect")); redirect != "" {
			return redirect
		}
	}
	if ref := r.Referer(); ref != "" {
		if u, err := url.Parse(ref); err == nil {
			if u.Host == "" {
				path := u.Path
				if u.RawQuery != "" {
					path += "?" + u.RawQuery
				}
				return path
			}
		}
	}
	return fallback
}
