// @title           Social Network API
// @version         1.0
// @description     REST API for the Social Network service.
// @BasePath        /api
// @schemes         http
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
package main

import (
	"fmt"
	"go/socialMedia/configs"
	"go/socialMedia/internal/auth"
	"go/socialMedia/internal/comment"
	"go/socialMedia/internal/feed"
	"go/socialMedia/internal/follow"
	"go/socialMedia/internal/like"
	"go/socialMedia/internal/pages"
	"go/socialMedia/internal/post"
	"go/socialMedia/internal/profile"
	"go/socialMedia/internal/user"
	"go/socialMedia/pkg/db"
	"go/socialMedia/pkg/render"
	"log"
	"net/http"

	_ "go/socialMedia/docs"

	httpSwagger "github.com/swaggo/http-swagger"
)

func App() http.Handler {
	render.InitTemplates()
	conf := configs.LoadConfig()
	database, err := db.NewDb(conf)
	if err != nil {
		log.Fatal(err)
	}
	if err := database.AutoMigrate(
		&user.User{},
		&follow.Follow{},
		&post.Post{},
		&like.Like{},
		&comment.Comment{},
	); err != nil {
		log.Fatalf("failed to run database migrations: %v", err)
	}

	router := http.NewServeMux()
	router.HandleFunc("/", pages.HomeHandler)
	router.Handle("/swagger/", httpSwagger.WrapHandler)

	userRepository := user.NewUserRepository(database)
	followRepository := follow.NewFollowRepository(database)
	postRepository := post.NewPostRepository(database)
	likeRepository := like.NewLikeRepository(database)
	commentRepository := comment.NewCommentRepository(database)

	authService := auth.NewAuthService(userRepository)
	profileService := profile.NewProfileService(userRepository)
	feedService := feed.NewFeedService(userRepository, postRepository, likeRepository, commentRepository, followRepository)

	auth.NewAuthHandler(router, auth.AuthHandlerDeps{
		Config:      conf,
		AuthService: authService,
	})

	pages.RegisterHandlers(router, pages.HandlerDeps{
		Config:         conf,
		AuthService:    authService,
		ProfileService: profileService,
		FeedService:    feedService,
	})
	profile.NewProfileHandler(router, profile.ProfileHandlerDeps{
		Config:         conf,
		ProfileService: profileService,
	})
	feed.NewFeedHandler(router, feed.FeedHandlerDeps{
		Config:      conf,
		FeedService: feedService,
	})

	fileServer := http.FileServer(http.Dir("./web/static"))
	router.Handle("/static/", http.StripPrefix("/static/", fileServer))

	return router
}

func main() {
	app := App()
	server := http.Server{
		Addr:    ":8080",
		Handler: app,
	}
	fmt.Println("Server is listening on port 8080")
	server.ListenAndServe()
}
