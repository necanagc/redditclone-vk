package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"redditclone/internal/auth"
	"redditclone/internal/handler"
	"redditclone/internal/middleware"
	"redditclone/internal/repository"
	"time"
)

func main() {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("set JWT_SECRET before starting the server")
	}

	repoPosts := repository.NewMemoryPostRepository()
	repoAuth := repository.NewAuthRepository()
	handlePosts := handler.NewPostHandler(repoPosts, repoAuth.FindUser)
	service := auth.NewService(repoAuth, secret)
	handleAuth := handler.NewAuthHandler(service)

	protected := middleware.MiddlewareCheckJWT(service.ValidateToken)

	mux := newMux("./static", handlePosts, handleAuth, protected)

	log.Println("starting server at http://localhost:8080")
	server := http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func newMux(
	staticDir string,
	handlePosts *handler.PostHandler,
	handleAuth *handler.AuthHandler,
	protected func(http.Handler) http.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	// убираем static из URL
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(staticDir, "html", "favicon.ico"))
	})
	mux.HandleFunc("GET /manifest.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(staticDir, "html", "manifest.json"))
	})

	mux.Handle("GET /api/post/{postId}/upvote", protected(http.HandlerFunc(handlePosts.UpVote)))
	mux.Handle("GET /api/post/{postId}/downvote", protected(http.HandlerFunc(handlePosts.DownVote)))
	mux.Handle("GET /api/post/{postId}/unvote", protected(http.HandlerFunc(handlePosts.UnVote)))

	mux.HandleFunc("GET /api/post/{postId}", handlePosts.GetPostByID)
	mux.HandleFunc("GET /api/posts/{category}", handlePosts.GetPostsByCategory)
	mux.HandleFunc("GET /api/posts", handlePosts.List)
	mux.HandleFunc("GET /api/posts/", handlePosts.List)

	mux.HandleFunc("GET /api/user/{username}", handlePosts.ListByUser)

	mux.Handle("POST /api/post/{postId}", protected(http.HandlerFunc(handlePosts.AddComment)))
	mux.Handle("POST /api/posts", protected(http.HandlerFunc(handlePosts.CreatePost)))
	mux.HandleFunc("POST /api/register", handleAuth.Register)
	mux.HandleFunc("POST /api/login", handleAuth.Login)

	mux.Handle("DELETE /api/post/{postId}/{commentId}", protected(http.HandlerFunc(handlePosts.DeleteComment)))
	mux.Handle("DELETE /api/post/{postId}", protected(http.HandlerFunc(handlePosts.DeletePost)))

	mux.Handle("/api", http.NotFoundHandler())
	mux.Handle("/api/", http.NotFoundHandler())

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		http.ServeFile(w, r, filepath.Join(staticDir, "html", "index.html"))

	})

	return mux
}
