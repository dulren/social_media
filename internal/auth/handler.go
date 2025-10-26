package auth

import (
	"go/socialMedia/configs"
	"go/socialMedia/pkg/jwt"
	"go/socialMedia/pkg/req"
	"go/socialMedia/pkg/res"
	"net/http"
)

type AuthHandlerDeps struct {
	*configs.Config
	*AuthService
}

type AuthHandler struct {
	*configs.Config
	*AuthService
}

func NewAuthHandler(router *http.ServeMux, deps AuthHandlerDeps) {
	handler := &AuthHandler{
		Config:      deps.Config,
		AuthService: deps.AuthService,
	}
	router.HandleFunc("POST /auth/login", handler.Login())
	router.HandleFunc("POST /auth/register", handler.Register())
}

// Login godoc
// @Summary      Authenticate user
// @Description  Authenticates a user with email and password and returns a JWT token.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        credentials  body      LoginRequest  true  "User credentials"
// @Success      200          {object}  LoginResponse
// @Failure      400          {object}  res.ErrorResponse
// @Failure      401          {object}  res.ErrorResponse
// @Router       /auth/login [post]
func (handler *AuthHandler) Login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := req.HandleBody[LoginRequest](&w, r)
		if err != nil {
			return
		}
		authenticatedUser, err := handler.AuthService.Login(body.Email, body.Password)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		token, err := jwt.NewJWT(handler.Config.Auth.Secret).Create(jwt.JWTData{
			Email: authenticatedUser.Email,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		data := LoginResponse{
			Token:    token,
			Name:     authenticatedUser.Name,
			Email:    authenticatedUser.Email,
			Username: authenticatedUser.Username,
		}
		res.Json(w, data, 200)
	}
}

// Register godoc
// @Summary      Register user
// @Description  Creates a new account and returns profile data for the registered user.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        payload  body      RegisterRequest  true  "Registration data"
// @Success      201      {object}  RegisterResponse
// @Failure      400      {object}  res.ErrorResponse
// @Router       /auth/register [post]
func (handler *AuthHandler) Register() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := req.HandleBody[RegisterRequest](&w, r)
		if err != nil {
			return
		}
		registeredUser, err := handler.AuthService.Register(body.Email, body.Username, body.Password, body.Name)
		if err != nil {
			status := http.StatusBadRequest
			switch err.Error() {
			case ErrUserExists, ErrUsernameExists:
				status = http.StatusConflict
			case ErrWrongCredetials:
				status = http.StatusUnauthorized
			}
			http.Error(w, err.Error(), status)
			return
		}
		data := RegisterResponse{
			Name:     registeredUser.Name,
			Email:    registeredUser.Email,
			Username: registeredUser.Username,
		}
		res.Json(w, data, 201)
	}
}
