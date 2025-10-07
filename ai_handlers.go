package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strings"
)

// AIResponse represents the response from the AI system
type AIResponse struct {
	Response string      `json:"response"`
	Data     interface{} `json:"data,omitempty"`
	Error    string      `json:"error,omitempty"`
}

// AIRequest represents a request to the AI system
type AIRequest struct {
	Query string `json:"query"`
}

// SafeAIFunctions provides safe database access functions
type SafeAIFunctions struct {
	db *sql.DB
}

// NewSafeAIFunctions creates a new instance of safe AI functions
func NewSafeAIFunctions(db *sql.DB) *SafeAIFunctions {
	return &SafeAIFunctions{db: db}
}

// GetDatabaseSchema returns the database schema for AI understanding
func (ai *SafeAIFunctions) GetDatabaseSchema() string {
	return `
	Database Schema for Blog:
	
	Table: posts
	- id (TEXT, PRIMARY KEY) - Unique identifier for each post
	- title (TEXT, NOT NULL) - Title of the blog post
	- content (TEXT, NOT NULL) - Full content of the blog post
	- author (TEXT, NOT NULL) - Name of the post author
	- created_at (DATETIME) - When the post was created
	- updated_at (DATETIME) - When the post was last updated
	
	Table: comments
	- id (TEXT, PRIMARY KEY) - Unique identifier for each comment
	- post_id (TEXT, NOT NULL) - References posts.id (FOREIGN KEY)
	- author (TEXT, NOT NULL) - Name of the commenter
	- content (TEXT, NOT NULL) - Content of the comment
	- created_at (DATETIME) - When the comment was created
	
	Relationships:
	- comments.post_id -> posts.id (Many comments can belong to one post)
	- Comments are automatically deleted when their parent post is deleted (CASCADE)
	
	Available Functions:
	- get_recent_posts: Get the most recent blog posts
	- get_posts_by_author: Find posts by a specific author
	- get_post_details: Get a specific post with all its comments
	- search_posts: Search posts by title or content
	`
}

// ProcessAIQuery processes a natural language query and returns safe results
func (ai *SafeAIFunctions) ProcessAIQuery(query string) *AIResponse {
	query = strings.ToLower(strings.TrimSpace(query))

	// Safe keyword-based query processing
	switch {
	case strings.Contains(query, "recent") || strings.Contains(query, "latest") || strings.Contains(query, "new"):
		return ai.getRecentPosts(query)

	case strings.Contains(query, "author") || strings.Contains(query, "by"):
		return ai.getPostsByAuthor(query)

	case strings.Contains(query, "search") || strings.Contains(query, "find"):
		return ai.searchPosts(query)

	case strings.Contains(query, "post") && (strings.Contains(query, "id") || strings.Contains(query, "details")):
		return ai.getPostDetails(query)

	case strings.Contains(query, "comment") || strings.Contains(query, "reply"):
		return ai.getCommentsInfo(query)

	case strings.Contains(query, "stat") || strings.Contains(query, "count") || strings.Contains(query, "summary"):
		return ai.getBlogStats()

	default:
		return &AIResponse{
			Response: "I can help you with the following queries:\n" +
				"• Recent/latest posts\n" +
				"• Posts by specific author\n" +
				"• Search for posts\n" +
				"• Post details and comments\n" +
				"• Blog statistics\n\n" +
				"Please try rephrasing your question.",
		}
	}
}

// getRecentPosts safely retrieves recent posts
func (ai *SafeAIFunctions) getRecentPosts(query string) *AIResponse {
	limit := 5 // Default limit for safety

	// Extract number if specified (e.g., "5 recent posts")
	if strings.Contains(query, "5") {
		limit = 5
	} else if strings.Contains(query, "10") {
		limit = 10
	} else if strings.Contains(query, "3") {
		limit = 3
	}

	posts, err := getAllPosts(ai.db)
	if err != nil {
		return &AIResponse{
			Response: "Sorry, I couldn't retrieve the recent posts.",
			Error:    err.Error(),
		}
	}

	// Limit the results
	if len(posts) > limit {
		posts = posts[:limit]
	}

	response := fmt.Sprintf("Here are the %d most recent blog posts:\n\n", len(posts))
	for i, post := range posts {
		response += fmt.Sprintf("%d. **%s** by %s (%s)\n",
			i+1, post.Title, post.Author, post.CreatedAt.Format("Jan 2, 2006"))
	}

	return &AIResponse{
		Response: response,
		Data:     posts,
	}
}

// getPostsByAuthor safely retrieves posts by a specific author
func (ai *SafeAIFunctions) getPostsByAuthor(query string) *AIResponse {
	// Extract author name from query
	author := extractAuthorFromQuery(query)
	if author == "" {
		return &AIResponse{
			Response: "Please specify which author you'd like to find posts for.",
		}
	}

	posts, err := getAllPosts(ai.db)
	if err != nil {
		return &AIResponse{
			Response: "Sorry, I couldn't retrieve the posts.",
			Error:    err.Error(),
		}
	}

	// Filter posts by author (case-insensitive)
	var authorPosts []Post
	for _, post := range posts {
		if strings.Contains(strings.ToLower(post.Author), strings.ToLower(author)) {
			authorPosts = append(authorPosts, post)
		}
	}

	if len(authorPosts) == 0 {
		return &AIResponse{
			Response: fmt.Sprintf("I couldn't find any posts by '%s'.", author),
		}
	}

	response := fmt.Sprintf("Found %d post(s) by %s:\n\n", len(authorPosts), author)
	for i, post := range authorPosts {
		response += fmt.Sprintf("%d. **%s** (%s)\n",
			i+1, post.Title, post.CreatedAt.Format("Jan 2, 2006"))
	}

	return &AIResponse{
		Response: response,
		Data:     authorPosts,
	}
}

// searchPosts safely searches posts by title or content
func (ai *SafeAIFunctions) searchPosts(query string) *AIResponse {
	// Extract search term
	searchTerm := extractSearchTerm(query)
	if searchTerm == "" {
		return &AIResponse{
			Response: "Please specify what you'd like to search for.",
		}
	}

	posts, err := getAllPosts(ai.db)
	if err != nil {
		return &AIResponse{
			Response: "Sorry, I couldn't search the posts.",
			Error:    err.Error(),
		}
	}

	// Safe search through posts
	var matchingPosts []Post
	for _, post := range posts {
		if strings.Contains(strings.ToLower(post.Title), strings.ToLower(searchTerm)) ||
			strings.Contains(strings.ToLower(post.Content), strings.ToLower(searchTerm)) {
			matchingPosts = append(matchingPosts, post)
		}
	}

	if len(matchingPosts) == 0 {
		return &AIResponse{
			Response: fmt.Sprintf("No posts found matching '%s'.", searchTerm),
		}
	}

	response := fmt.Sprintf("Found %d post(s) matching '%s':\n\n", len(matchingPosts), searchTerm)
	for i, post := range matchingPosts {
		response += fmt.Sprintf("%d. **%s** by %s (%s)\n",
			i+1, post.Title, post.Author, post.CreatedAt.Format("Jan 2, 2006"))
	}

	return &AIResponse{
		Response: response,
		Data:     matchingPosts,
	}
}

// getPostDetails safely retrieves post details and comments
func (ai *SafeAIFunctions) getPostDetails(query string) *AIResponse {
	postID := extractPostID(query)
	if postID == "" {
		return &AIResponse{
			Response: "Please specify which post you'd like to see details for.",
		}
	}

	post, err := getPostByID(ai.db, postID)
	if err != nil {
		return &AIResponse{
			Response: "Sorry, I couldn't retrieve the post details.",
			Error:    err.Error(),
		}
	}

	if post == nil {
		return &AIResponse{
			Response: "Post not found. Please check the post ID.",
		}
	}

	comments, err := getCommentsByPostID(ai.db, postID)
	if err != nil {
		return &AIResponse{
			Response: "I found the post but couldn't retrieve the comments.",
			Error:    err.Error(),
		}
	}

	response := fmt.Sprintf("**%s**\n\n", post.Title)
	response += fmt.Sprintf("By: %s\n", post.Author)
	response += fmt.Sprintf("Posted: %s\n\n", post.CreatedAt.Format("Jan 2, 2006 at 3:04 PM"))
	response += fmt.Sprintf("Content:\n%s\n\n", post.Content)
	response += fmt.Sprintf("Comments (%d):\n", len(comments))

	for i, comment := range comments {
		response += fmt.Sprintf("%d. **%s** says: %s (%s)\n",
			i+1, comment.Author, comment.Content, comment.CreatedAt.Format("Jan 2, 2006"))
	}

	return &AIResponse{
		Response: response,
		Data: map[string]interface{}{
			"post":     post,
			"comments": comments,
		},
	}
}

// getCommentsInfo provides information about comments
func (ai *SafeAIFunctions) getCommentsInfo(query string) *AIResponse {
	posts, err := getAllPosts(ai.db)
	if err != nil {
		return &AIResponse{
			Response: "Sorry, I couldn't retrieve comment information.",
			Error:    err.Error(),
		}
	}

	totalComments := 0
	postsWithComments := 0

	for _, post := range posts {
		comments, err := getCommentsByPostID(ai.db, post.ID)
		if err == nil {
			if len(comments) > 0 {
				postsWithComments++
				totalComments += len(comments)
			}
		}
	}

	response := fmt.Sprintf("Comment Statistics:\n\n")
	response += fmt.Sprintf("• Total comments: %d\n", totalComments)
	response += fmt.Sprintf("• Posts with comments: %d\n", postsWithComments)
	response += fmt.Sprintf("• Total posts: %d\n", len(posts))

	if totalComments > 0 {
		response += fmt.Sprintf("• Average comments per post: %.1f\n", float64(totalComments)/float64(len(posts)))
	}

	return &AIResponse{
		Response: response,
		Data: map[string]interface{}{
			"total_comments":      totalComments,
			"posts_with_comments": postsWithComments,
			"total_posts":         len(posts),
		},
	}
}

// getBlogStats provides overall blog statistics
func (ai *SafeAIFunctions) getBlogStats() *AIResponse {
	posts, err := getAllPosts(ai.db)
	if err != nil {
		return &AIResponse{
			Response: "Sorry, I couldn't retrieve blog statistics.",
			Error:    err.Error(),
		}
	}

	if len(posts) == 0 {
		return &AIResponse{
			Response: "No posts found in the blog yet.",
		}
	}

	// Calculate statistics
	authors := make(map[string]int)
	totalComments := 0

	for _, post := range posts {
		authors[post.Author]++

		comments, err := getCommentsByPostID(ai.db, post.ID)
		if err == nil {
			totalComments += len(comments)
		}
	}

	// Find most active author
	var mostActiveAuthor string
	maxPosts := 0
	for author, count := range authors {
		if count > maxPosts {
			maxPosts = count
			mostActiveAuthor = author
		}
	}

	response := fmt.Sprintf("Blog Statistics:\n\n")
	response += fmt.Sprintf("• Total posts: %d\n", len(posts))
	response += fmt.Sprintf("• Total comments: %d\n", totalComments)
	response += fmt.Sprintf("• Number of authors: %d\n", len(authors))
	response += fmt.Sprintf("• Most active author: %s (%d posts)\n", mostActiveAuthor, maxPosts)

	if len(posts) > 1 {
		oldestPost := posts[len(posts)-1]
		newestPost := posts[0]
		response += fmt.Sprintf("• Oldest post: %s by %s\n", oldestPost.CreatedAt.Format("Jan 2, 2006"), oldestPost.Author)
		response += fmt.Sprintf("• Newest post: %s by %s\n", newestPost.CreatedAt.Format("Jan 2, 2006"), newestPost.Author)
	}

	return &AIResponse{
		Response: response,
		Data: map[string]interface{}{
			"total_posts":        len(posts),
			"total_comments":     totalComments,
			"number_of_authors":  len(authors),
			"most_active_author": mostActiveAuthor,
			"most_active_count":  maxPosts,
		},
	}
}

// Helper functions for extracting information from queries
func extractAuthorFromQuery(query string) string {
	// Look for patterns like "by [author]", "author [name]", etc.
	query = strings.ToLower(query)

	if strings.Contains(query, "by ") {
		parts := strings.Split(query, "by ")
		if len(parts) > 1 {
			return strings.TrimSpace(parts[1])
		}
	}

	if strings.Contains(query, "author ") {
		parts := strings.Split(query, "author ")
		if len(parts) > 1 {
			return strings.TrimSpace(parts[1])
		}
	}

	return ""
}

func extractSearchTerm(query string) string {
	// Look for patterns like "search for [term]", "find [term]", etc.
	query = strings.ToLower(query)

	searchPatterns := []string{"search for ", "find ", "look for ", "search "}

	for _, pattern := range searchPatterns {
		if strings.Contains(query, pattern) {
			parts := strings.Split(query, pattern)
			if len(parts) > 1 {
				return strings.TrimSpace(parts[1])
			}
		}
	}

	return ""
}

func extractPostID(query string) string {
	// Look for UUID patterns or post references
	query = strings.ToLower(query)

	// Simple extraction - in a real system, you might want more sophisticated parsing
	if strings.Contains(query, "post ") {
		parts := strings.Split(query, "post ")
		if len(parts) > 1 {
			potentialID := strings.TrimSpace(parts[1])
			// Basic UUID validation (simplified)
			if len(potentialID) > 20 {
				return potentialID
			}
		}
	}

	return ""
}

// HTTP handlers for AI functionality
func aiChatHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tmpl := template.Must(template.New("ai_chat").Parse(aiChatTemplate))
		tmpl.Execute(w, nil)
		return
	}

	var req AIRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	ai := NewSafeAIFunctions(db)
	response := ai.ProcessAIQuery(req.Query)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func aiSchemaHandler(w http.ResponseWriter, r *http.Request) {
	ai := NewSafeAIFunctions(db)
	schema := ai.GetDatabaseSchema()

	response := map[string]string{
		"schema": schema,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
