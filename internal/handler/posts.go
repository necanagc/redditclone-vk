package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"redditclone/internal/middleware"
	"redditclone/internal/model"
	"redditclone/internal/repository"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,32}$`)

type addCommentRequest struct {
	Comment string `json:"comment"`
}

type createPostRequest struct {
	Title    string `json:"title"`
	Category string `json:"category"`
	Type     string `json:"type"`
	Text     string `json:"text"`
	URL      string `json:"url"`
}

type PostHandler struct {
	repo     repository.Repository
	findUser func(string) (model.User, error)
}

func NewPostHandler(repo repository.Repository, findUser func(string) (model.User, error)) *PostHandler {
	return &PostHandler{
		repo:     repo,
		findUser: findUser,
	}
}

func (h *PostHandler) List(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	posts := h.repo.List()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(posts); err != nil {
		log.Printf("encode pasts: %v", err)
		http.Error(w, "encoding error", http.StatusInternalServerError)
		return
	}
}

func (h *PostHandler) GetPostByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("postId")
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	post, err := h.repo.GetPostByID(id)

	if err != nil {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(post); err != nil {
		log.Printf("encode pasts: %v", err)
		http.Error(w, "encoding error", http.StatusInternalServerError)
		return
	}
}

func (h *PostHandler) GetPostsByCategory(w http.ResponseWriter, r *http.Request) {
	category := r.PathValue("category")

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	posts := h.repo.GetPostsByCategory(category)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(posts); err != nil {
		log.Printf("encode pasts: %v", err)
		http.Error(w, "encoding error", http.StatusInternalServerError)
		return
	}
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var post *createPostRequest

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&post); err != nil || post == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	title := post.Title
	category := post.Category
	typePost := post.Type
	text := post.Text
	urlPost := post.URL

	if strings.TrimSpace(title) == "" {
		writeValidationError(w, "title", "is required")
		return
	}
	if strings.TrimSpace(title) != title {
		writeValidationError(w, "title", "must not start or end with whitespace")
		return
	}
	if utf8.RuneCountInString(title) > 100 {
		writeValidationError(w, "title", "must be at most 100 characters long")
		return
	}

	if strings.TrimSpace(category) == "" {
		writeValidationError(w, "category", "is required")
		return
	}

	switch typePost {
	case "text":
		if utf8.RuneCountInString(text) < 4 {
			writeValidationError(w, "text", "must be at least 4 characters long")
			return
		}
	case "link":
		u, err := url.Parse(urlPost)
		if err != nil || !u.IsAbs() || u.Host == "" {
			writeValidationError(w, "url", "must be an absolute URL")
			return
		}
	default:
		writeValidationError(w, "type", "must be either text or link")
		return
	}

	newPost := model.Post{
		Title:            title,
		Category:         category,
		Type:             typePost,
		Author:           user,
		Created:          time.Now(),
		Score:            1,
		Votes:            []model.Vote{{User: user.ID, Vote: 1}},
		Comments:         []model.Comment{},
		Views:            0,
		UpvotePercentage: 100,
	}

	if typePost == "text" {
		newPost.Text = text
	} else {
		newPost.Url = urlPost
	}

	createdPost, err := h.repo.CreatePost(newPost)
	if err != nil {
		log.Printf("created post: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	writeJSON(w, http.StatusCreated, createdPost)
}

func (h *PostHandler) ListByUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	username := r.PathValue("username")
	if strings.TrimSpace(username) == "" {
		writeValidationError(w, "username", "must be not empty")
		return
	}

	if !usernamePattern.MatchString(username) {
		writeValidationError(w, "username", "wrong username")
		return
	}

	user, err := h.findUser(username)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"message": "user not found",
			})
			return
		}
		log.Println("list by user: %w", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return

	}

	posts := h.repo.GetPostsByUsername(user.Username)

	writeJSON(w, http.StatusOK, posts)
}

func (h *PostHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postID := r.PathValue("postId")
	if strings.TrimSpace(postID) == "" {
		writeValidationError(w, "postId", "must be not empty")
		return
	}

	var request addCommentRequest

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "bad request"})
		return
	}

	commentText := request.Comment
	if strings.TrimSpace(commentText) == "" || utf8.RuneCountInString(commentText) > 2000 {
		writeValidationError(w, "comment", "must be not empty and less than 2000 chars")
		return
	}

	createdTime := time.Now()

	comment := model.Comment{
		Author:  user,
		Body:    commentText,
		Created: createdTime,
	}

	updatedPost, err := h.repo.AddComment(postID, comment)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"message": "post not found",
			})
			return
		}

		log.Printf("add comment: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	writeJSON(w, http.StatusCreated, updatedPost)
}

func (h *PostHandler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		w.Header().Set("Allow", "DELETE")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}

	postId := r.PathValue("postId")
	if postId == "" {
		writeValidationError(w, "postId", "postId must not be empty")
		return
	}

	commentId := r.PathValue("commentId")
	if commentId == "" {
		writeValidationError(w, "commentId", "commentId must not be empty")
		return
	}

	post, err := h.repo.DeleteComment(user, postId, commentId)

	if err != nil {
		if errors.Is(err, repository.ErrCommentNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"message": "comment not found"})
			return
		}
		if errors.Is(err, repository.ErrPostNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"message": "post not found"})
			return
		}
		if errors.Is(err, repository.ErrForbidden) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "forbidden"})
			return
		}

		log.Printf("delete comment: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	writeJSON(w, http.StatusOK, post)
}

func (h *PostHandler) UpVote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}

	postId := r.PathValue("postId")
	if postId == "" {
		writeValidationError(w, "postId", "postId must not be empty")
		return
	}

	post, err := h.repo.Upvote(user, postId)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"message": "post not found"})
			return
		}
		log.Printf("upvote: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	writeJSON(w, http.StatusOK, post)
}

func (h *PostHandler) DownVote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}

	postId := r.PathValue("postId")
	if postId == "" {
		writeValidationError(w, "postId", "postId must not be empty")
		return
	}

	post, err := h.repo.Downvote(user, postId)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"message": "post not found"})
			return
		}
		log.Printf("upvote: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	writeJSON(w, http.StatusOK, post)
}

func (h *PostHandler) UnVote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}

	postId := r.PathValue("postId")
	if postId == "" {
		writeValidationError(w, "postId", "postId must not be empty")
		return
	}

	post, err := h.repo.Unvote(user, postId)
	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"message": "post not found"})
			return
		}
		log.Printf("upvote: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	writeJSON(w, http.StatusOK, post)
}

func (h *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		w.Header().Set("Allow", "DELETE")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "unauthorized"})
		return
	}

	postId := r.PathValue("postId")
	if postId == "" {
		writeValidationError(w, "postId", "postId must not be empty")
		return
	}

	err := h.repo.DeletePost(user, postId)

	if err != nil {
		if errors.Is(err, repository.ErrPostNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"message": "post not found"})
			return
		}
		if errors.Is(err, repository.ErrForbidden) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "forbidden"})
			return
		}
		log.Printf("delete post: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "internal server error",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "success"})
}
