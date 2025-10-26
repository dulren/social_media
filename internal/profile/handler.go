package profile

import (
	"errors"
	"go/socialMedia/configs"
	"go/socialMedia/pkg/middleware"
	"go/socialMedia/pkg/req"
	"go/socialMedia/pkg/res"
	"net/http"
	"strconv"
	"strings"
)

type ProfileHandlerDeps struct {
	*configs.Config
	*ProfileService
}

type ProfileHandler struct {
	*configs.Config
	*ProfileService
}

func NewProfileHandler(router *http.ServeMux, deps ProfileHandlerDeps) {
	handler := &ProfileHandler{
		Config:         deps.Config,
		ProfileService: deps.ProfileService,
	}

	router.Handle("GET /api/profile/me", middleware.IsAuthed(http.HandlerFunc(handler.getMe), deps.Config))
	router.Handle("PATCH /api/profile/me", middleware.IsAuthed(http.HandlerFunc(handler.updateMe), deps.Config))
	router.Handle("GET /api/users/search", middleware.IsAuthed(http.HandlerFunc(handler.searchUsers), deps.Config))
	router.HandleFunc("GET /api/profile/{id}", handler.getByID)
}

func (handler *ProfileHandler) getMe(w http.ResponseWriter, r *http.Request) {
	emailValue := r.Context().Value(middleware.ContextEmailKey)
	if emailValue == nil {
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	profile, err := handler.ProfileService.GetByEmail(emailValue.(string))
	if err != nil {
		handler.writeError(w, err)
		return
	}

	res.Json(w, profile, http.StatusOK)
}

func (handler *ProfileHandler) updateMe(w http.ResponseWriter, r *http.Request) {
	emailValue := r.Context().Value(middleware.ContextEmailKey)
	if emailValue == nil {
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	body, err := req.HandleBody[UpdateProfileRequest](&w, r)
	if err != nil {
		return
	}

	input := UpdateInput{
		Name: body.Name,
		Bio:  body.Bio,
	}

	profile, err := handler.ProfileService.UpdateProfile(emailValue.(string), input)
	if err != nil {
		handler.writeError(w, err)
		return
	}

	res.Json(w, profile, http.StatusOK)
}

func (handler *ProfileHandler) getByID(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("id")
	if idParam == "me" {
		// allow shortcut to authenticated handler
		if r.Method == http.MethodGet {
			handler.getMe(w, r)
			return
		}
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		http.Error(w, "invalid profile id", http.StatusBadRequest)
		return
	}

	profile, err := handler.ProfileService.GetByID(uint(id))
	if err != nil {
		handler.writeError(w, err)
		return
	}

	res.Json(w, profile, http.StatusOK)
}

func (handler *ProfileHandler) searchUsers(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	limit := parsePositiveInt(r.URL.Query().Get("limit"), 20)
	if query == "" {
		res.Json(w, []*Profile{}, http.StatusOK)
		return
	}
	profiles, err := handler.ProfileService.Search(query, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	res.Json(w, profiles, http.StatusOK)
}

func (handler *ProfileHandler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrProfileNotFound):
		http.Error(w, ErrProfileNotFound.Error(), http.StatusNotFound)
	default:
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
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
