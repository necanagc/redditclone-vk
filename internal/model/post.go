package model

import "time"

type Vote struct {
	User string `json:"user"`
	Vote int    `json:"vote"`
}

type Comment struct {
	ID      string    `json:"id"`
	Author  User      `json:"author"`
	Body    string    `json:"body"`
	Created time.Time `json:"created"`
}

type Post struct {
	ID               string    `json:"id"`
	Title            string    `json:"title"`
	Category         string    `json:"category"`
	Author           User      `json:"author"`
	Score            int       `json:"score"`
	Votes            []Vote    `json:"votes"`
	Comments         []Comment `json:"comments"`
	Views            int       `json:"views"`
	UpvotePercentage int       `json:"upvotePercentage"`
	Type             string    `json:"type"`
	Url              string    `json:"url"`
	Created          time.Time `json:"created"`
	Text             string    `json:"text"`
}
