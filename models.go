package main

import (
	"database/sql"
	"time"
)

type Post struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Comment struct {
	ID        string    `json:"id"`
	PostID    string    `json:"post_id"`
	Author    string    `json:"author"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func createTables(db *sql.DB) error {
	// Create posts table
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS posts (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			content TEXT NOT NULL,
			author TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}

	// Create comments table
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS comments (
			id TEXT PRIMARY KEY,
			post_id TEXT NOT NULL,
			author TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (post_id) REFERENCES posts (id) ON DELETE CASCADE
		)
	`)
	if err != nil {
		return err
	}

	// Create index for faster queries
	_, err = db.Exec(`CREATE INDEX IF NOT EXISTS idx_comments_post_id ON comments (post_id)`)
	if err != nil {
		return err
	}

	return nil
}

func getAllPosts(db *sql.DB) ([]Post, error) {
	rows, err := db.Query(`
		SELECT id, title, content, author, created_at, updated_at 
		FROM posts 
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var post Post
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.Author, &post.CreatedAt, &post.UpdatedAt)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

func getPostByID(db *sql.DB, id string) (*Post, error) {
	var post Post
	err := db.QueryRow(`
		SELECT id, title, content, author, created_at, updated_at 
		FROM posts 
		WHERE id = ?
	`, id).Scan(&post.ID, &post.Title, &post.Content, &post.Author, &post.CreatedAt, &post.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &post, nil
}

func createPost(db *sql.DB, post *Post) error {
	_, err := db.Exec(`
		INSERT INTO posts (id, title, content, author, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, post.ID, post.Title, post.Content, post.Author, post.CreatedAt, post.UpdatedAt)
	return err
}

func getCommentsByPostID(db *sql.DB, postID string) ([]Comment, error) {
	rows, err := db.Query(`
		SELECT id, post_id, author, content, created_at 
		FROM comments 
		WHERE post_id = ? 
		ORDER BY created_at ASC
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var comment Comment
		err := rows.Scan(&comment.ID, &comment.PostID, &comment.Author, &comment.Content, &comment.CreatedAt)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	return comments, nil
}

func createComment(db *sql.DB, comment *Comment) error {
	_, err := db.Exec(`
		INSERT INTO comments (id, post_id, author, content, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, comment.ID, comment.PostID, comment.Author, comment.Content, comment.CreatedAt)
	return err
}
