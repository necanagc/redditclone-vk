package repository

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"redditclone/internal/model"
	"sort"
	"sync"
	"time"
)

var (
	ErrPostNotFound    = errors.New("post not found")
	ErrCommentNotFound = errors.New("comment not found")
	ErrForbidden       = errors.New("forbidden")
	ErrInvalidVote     = errors.New("invalid vote")
)

type MemoryPostsRepository struct {
	mu    sync.RWMutex
	posts []model.Post
}

func NewMemoryPostRepository() *MemoryPostsRepository {
	return &MemoryPostsRepository{
		posts: []model.Post{
			{
				ID:       "507f1f77bcf86cd799439012",
				Title:    "The Go programming language",
				Category: "programming",
				Type:     "link",
				Url:      "https://go.dev/",
				Author: model.User{
					ID:       "507f1f77bcf86cd799439011",
					Username: "alice",
				},
				Score: 1,
				Votes: []model.Vote{
					{
						User: "507f1f77bcf86cd799439011",
						Vote: 1,
					},
				},
				Comments:         []model.Comment{},
				Created:          time.Date(2026, time.November, 2, 10, 0, 0, 0, time.UTC),
				Views:            0,
				UpvotePercentage: 100,
			},
			{
				ID:       "507f1f77bcf86cd799439014",
				Title:    "Learning Go",
				Category: "programming",
				Type:     "text",
				Text:     "What are your favorite resources for learning Go?",
				Author: model.User{
					ID:       "507f1f77bcf86cd799439011",
					Username: "Alice",
				},
				Score: 1,
				Votes: []model.Vote{
					{
						User: "507f1f77bcf86cd799439011",
						Vote: 1,
					},
				},
				Comments:         []model.Comment{},
				Created:          time.Date(2026, time.November, 2, 10, 0, 0, 0, time.UTC),
				Views:            0,
				UpvotePercentage: 100,
			},
		},
	}
}

func (r *MemoryPostsRepository) List() []model.Post {
	r.mu.RLock()
	posts := make([]model.Post, len(r.posts))
	copy(posts, r.posts)
	r.mu.RUnlock()

	sort.SliceStable(posts, func(i, j int) bool {
		return posts[i].Score > posts[j].Score
	})
	r.posts = posts
	return r.posts
}

func (r *MemoryPostsRepository) GetPostByID(id string) (model.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.posts == nil {
		return model.Post{}, errors.New("not found")
	}

	for i := range r.posts {
		if r.posts[i].ID == id {
			r.posts[i].Views++
			return r.posts[i], nil
		}
	}

	return model.Post{}, errors.New("not found")
}

func (r *MemoryPostsRepository) GetPostsByCategory(category string) []model.Post {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.posts == nil {
		return []model.Post{}
	}

	posts := make([]model.Post, 0)
	for i := range r.posts {
		if r.posts[i].Category == category {
			posts = append(posts, r.posts[i])
		}
	}

	sort.SliceStable(posts, func(i, j int) bool {
		return posts[i].Score > posts[j].Score
	})

	return posts

}

func (r *MemoryPostsRepository) CreatePost(post model.Post) (model.Post, error) {

	id, err := newID()
	if err != nil {
		return model.Post{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	post.ID = id
	r.posts = append(r.posts, post)

	return post, nil
}

func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate ID: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

func (r *MemoryPostsRepository) GetPostsByUsername(username string) []model.Post {
	r.mu.RLock()
	defer r.mu.RUnlock()

	posts := make([]model.Post, 0)
	for i := range r.posts {
		if r.posts[i].Author.Username == username {
			posts = append(posts, r.posts[i])
		}
	}

	sort.SliceStable(posts, func(i, j int) bool {
		return posts[i].Created.After(posts[j].Created)
	})

	return posts
}

func (r *MemoryPostsRepository) AddComment(postID string, comment model.Comment) (model.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := range r.posts {
		if r.posts[i].ID == postID {

			commentID, err := newID()
			if err != nil {
				return model.Post{}, err
			}

			comment.ID = commentID
			r.posts[i].Comments = append(r.posts[i].Comments, comment)
			return r.posts[i], nil
		}
	}

	return model.Post{}, ErrPostNotFound
}

func (r *MemoryPostsRepository) DeleteComment(user model.User, postID string, commentID string) (model.Post, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	postIndex := -1
	for i := range r.posts {
		if r.posts[i].ID == postID {
			postIndex = i
			break
		}
	}

	if postIndex == -1 {
		return model.Post{}, ErrPostNotFound
	}

	commentIndex := -1
	for i := range r.posts[postIndex].Comments {
		if r.posts[postIndex].Comments[i].ID == commentID {
			commentIndex = i
			break
		}
	}

	if commentIndex == -1 {
		return model.Post{}, ErrCommentNotFound
	}

	post := &r.posts[postIndex]
	comment := post.Comments[commentIndex]

	allowed := user.Admin || post.Author.ID == user.ID || comment.Author.ID == user.ID

	if !allowed {
		return model.Post{}, ErrForbidden
	}

	comments := post.Comments
	lastIndex := len(comments) - 1
	copy(comments[commentIndex:], comments[commentIndex+1:])
	comments[lastIndex] = model.Comment{}
	post.Comments = comments[:lastIndex]

	return *post, nil

}

func (r *MemoryPostsRepository) Upvote(user model.User, postID string) (model.Post, error) {
	return r.setVote(user, postID, 1)
}

func (r *MemoryPostsRepository) Downvote(user model.User, postID string) (model.Post, error) {
	return r.setVote(user, postID, -1)
}

func (r *MemoryPostsRepository) Unvote(user model.User, postID string) (model.Post, error) {
	return r.setVote(user, postID, 0)
}

func (r *MemoryPostsRepository) DeletePost(user model.User, postID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	postIndex := -1
	for i := range r.posts {
		if r.posts[i].ID == postID {
			postIndex = i
			break
		}
	}

	if postIndex == -1 {
		return ErrPostNotFound
	}

	allow := user.Admin || user.ID == r.posts[postIndex].Author.ID
	if !allow {
		return ErrForbidden
	}

	posts := r.posts
	lastIndex := len(posts) - 1
	copy(posts[postIndex:], posts[postIndex+1:])
	posts[lastIndex] = model.Post{}
	r.posts = posts[:lastIndex]

	return nil
}

func (r *MemoryPostsRepository) setVote(user model.User, postID string, value int) (model.Post, error) {
	if value != -1 && value != 0 && value != 1 {
		return model.Post{}, ErrInvalidVote
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	postIndex := -1
	for i := range r.posts {
		if r.posts[i].ID == postID {
			postIndex = i
			break
		}
	}
	if postIndex == -1 {
		return model.Post{}, ErrPostNotFound
	}

	post := &r.posts[postIndex]
	voteIndex := -1
	for i := range post.Votes {
		if post.Votes[i].User == user.ID {
			voteIndex = i
			break
		}
	}

	if value == 0 && voteIndex == -1 {
		return *post, nil
	}

	switch {
	case value == 0 && voteIndex >= 0:
		votes := post.Votes
		copy(votes[voteIndex:], votes[voteIndex+1:])
		votes[len(votes)-1] = model.Vote{}
		post.Votes = votes[:len(votes)-1]

	case value != 0 && voteIndex == -1:
		post.Votes = append(post.Votes, model.Vote{
			User: user.ID,
			Vote: value,
		})

	case value != 0:
		post.Votes[voteIndex].Vote = value
	}

	post.Score = recalculatePostVotes(post.Votes)
	post.UpvotePercentage = recalculatePostsUpvotePercentage(post.Votes)

	return *post, nil
}

func recalculatePostVotes(votes []model.Vote) int {
	if len(votes) == 0 {
		return 0
	}

	score := 0
	for i := range votes {
		score += votes[i].Vote
	}

	return score
}

func recalculatePostsUpvotePercentage(votes []model.Vote) int {
	if len(votes) == 0 {
		return 0
	}

	upVotesCount := 0
	for i := range votes {
		if votes[i].Vote == 1 {
			upVotesCount++
		}
	}

	return 100 * upVotesCount / len(votes)
}
