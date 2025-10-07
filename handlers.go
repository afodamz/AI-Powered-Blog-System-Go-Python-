package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	posts, err := getAllPosts(db)
	if err != nil {
		http.Error(w, "Error fetching posts", http.StatusInternalServerError)
		return
	}

	tmpl := template.Must(template.New("home").Parse(homeTemplate))
	tmpl.Execute(w, posts)
}

func postHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	postID := vars["id"]

	post, err := getPostByID(db, postID)
	if err != nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	comments, err := getCommentsByPostID(db, postID)
	if err != nil {
		http.Error(w, "Error fetching comments", http.StatusInternalServerError)
		return
	}

	data := struct {
		Post     *Post
		Comments []Comment
	}{
		Post:     post,
		Comments: comments,
	}

	tmpl := template.Must(template.New("post").Parse(postTemplate))
	tmpl.Execute(w, data)
}

func createPostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tmpl := template.Must(template.New("create").Parse(createPostTemplate))
		tmpl.Execute(w, nil)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")
	author := r.FormValue("author")

	if title == "" || content == "" || author == "" {
		http.Error(w, "All fields are required", http.StatusBadRequest)
		return
	}

	now := time.Now()
	post := &Post{
		ID:        uuid.New().String(),
		Title:     title,
		Content:   content,
		Author:    author,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := createPost(db, post); err != nil {
		http.Error(w, "Error creating post", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/post/%s", post.ID), http.StatusSeeOther)
}

func createCommentHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	postID := r.FormValue("post_id")
	author := r.FormValue("author")
	content := r.FormValue("content")

	if postID == "" || author == "" || content == "" {
		http.Error(w, "All fields are required", http.StatusBadRequest)
		return
	}

	comment := &Comment{
		ID:        uuid.New().String(),
		PostID:    postID,
		Author:    author,
		Content:   content,
		CreatedAt: time.Now(),
	}

	if err := createComment(db, comment); err != nil {
		http.Error(w, "Error creating comment", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/post/%s", postID), http.StatusSeeOther)
}

func adminHandler(w http.ResponseWriter, r *http.Request) {
	posts, err := getAllPosts(db)
	if err != nil {
		http.Error(w, "Error fetching posts", http.StatusInternalServerError)
		return
	}

	tmpl := template.Must(template.New("admin").Parse(adminTemplate))
	tmpl.Execute(w, posts)
}

// API handlers for JSON responses
func apiGetPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := getAllPosts(db)
	if err != nil {
		http.Error(w, "Error fetching posts", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

func apiGetPost(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	postID := vars["id"]

	post, err := getPostByID(db, postID)
	if err != nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	comments, err := getCommentsByPostID(db, postID)
	if err != nil {
		http.Error(w, "Error fetching comments", http.StatusInternalServerError)
		return
	}

	data := struct {
		Post     *Post     `json:"post"`
		Comments []Comment `json:"comments"`
	}{
		Post:     post,
		Comments: comments,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
