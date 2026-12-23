package repository

import "redditclone/internal/model"

type Repository interface {
	List() []model.Post
	GetPostByID(id string) (model.Post, error)
	GetPostsByCategory(category string) []model.Post
	CreatePost(post model.Post) (model.Post, error)
	GetPostsByUsername(username string) []model.Post
	AddComment(postID string, comment model.Comment) (model.Post, error)
	DeleteComment(user model.User, postId string, commentId string) (model.Post, error)
	Upvote(user model.User, postId string) (model.Post, error)
	Downvote(user model.User, postId string) (model.Post, error)
	Unvote(user model.User, postId string) (model.Post, error)
	DeletePost(user model.User, postId string) error
}

type AuthRepository interface {
	Create(username string, passwordHash []byte) (model.User, error)
	Find(username string) (model.User, []byte, error)
	FindUser(username string) (model.User, error)
}
