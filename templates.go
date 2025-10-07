package main

const homeTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Go Blog</title>
    <style>
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            line-height: 1.6;
            margin: 0;
            padding: 0;
            background-color: #f5f5f5;
        }
        .container {
            max-width: 800px;
            margin: 0 auto;
            padding: 20px;
        }
        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 2rem;
            text-align: center;
            margin-bottom: 2rem;
            border-radius: 10px;
        }
        .header h1 {
            margin: 0;
            font-size: 2.5rem;
        }
        .nav {
            margin-top: 1rem;
        }
        .nav a {
            color: white;
            text-decoration: none;
            margin: 0 10px;
            padding: 8px 16px;
            border: 2px solid white;
            border-radius: 20px;
            transition: all 0.3s ease;
        }
        .nav a:hover {
            background: white;
            color: #667eea;
        }
        .post-card {
            background: white;
            margin-bottom: 1.5rem;
            padding: 1.5rem;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
            transition: transform 0.2s ease;
        }
        .post-card:hover {
            transform: translateY(-2px);
            box-shadow: 0 4px 20px rgba(0,0,0,0.15);
        }
        .post-title {
            color: #333;
            text-decoration: none;
            font-size: 1.5rem;
            font-weight: bold;
        }
        .post-title:hover {
            color: #667eea;
        }
        .post-meta {
            color: #666;
            font-size: 0.9rem;
            margin: 0.5rem 0;
        }
        .post-excerpt {
            color: #555;
            line-height: 1.6;
        }
        .read-more {
            display: inline-block;
            margin-top: 1rem;
            padding: 8px 16px;
            background: #667eea;
            color: white;
            text-decoration: none;
            border-radius: 20px;
            transition: background 0.3s ease;
        }
        .read-more:hover {
            background: #5a6fd8;
        }
        .no-posts {
            text-align: center;
            color: #666;
            font-style: italic;
            padding: 2rem;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🚀 Go Blog</h1>
            <p>A simple and elegant blog built with Go</p>
            <div class="nav">
                <a href="/">Home</a>
                <a href="/post">Write Post</a>
                <a href="/admin">Admin</a>
                <a href="/ai">AI Chat</a>
            </div>
        </div>

        {{if .}}
            {{range .}}
            <div class="post-card">
                <a href="/post/{{.ID}}" class="post-title">{{.Title}}</a>
                <div class="post-meta">
                    By {{.Author}} • {{.CreatedAt.Format "Jan 2, 2006 at 3:04 PM"}}
                </div>
                <div class="post-excerpt">
                    {{if gt (len .Content) 200}}
                        {{slice .Content 0 200}}...
                    {{else}}
                        {{.Content}}
                    {{end}}
                </div>
                <a href="/post/{{.ID}}" class="read-more">Read More</a>
            </div>
            {{end}}
        {{else}}
            <div class="no-posts">
                <h3>No posts yet!</h3>
                <p>Be the first to <a href="/post">create a post</a>.</p>
            </div>
        {{end}}
    </div>
</body>
</html>
`

const postTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Post.Title}} - Go Blog</title>
    <style>
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            line-height: 1.6;
            margin: 0;
            padding: 0;
            background-color: #f5f5f5;
        }
        .container {
            max-width: 800px;
            margin: 0 auto;
            padding: 20px;
        }
        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 2rem;
            text-align: center;
            margin-bottom: 2rem;
            border-radius: 10px;
        }
        .header h1 {
            margin: 0;
            font-size: 2.5rem;
        }
        .nav {
            margin-top: 1rem;
        }
        .nav a {
            color: white;
            text-decoration: none;
            margin: 0 10px;
            padding: 8px 16px;
            border: 2px solid white;
            border-radius: 20px;
            transition: all 0.3s ease;
        }
        .nav a:hover {
            background: white;
            color: #667eea;
        }
        .post {
            background: white;
            padding: 2rem;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
            margin-bottom: 2rem;
        }
        .post-title {
            font-size: 2rem;
            color: #333;
            margin-bottom: 1rem;
        }
        .post-meta {
            color: #666;
            font-size: 0.9rem;
            margin-bottom: 2rem;
            padding-bottom: 1rem;
            border-bottom: 1px solid #eee;
        }
        .post-content {
            color: #555;
            line-height: 1.8;
            font-size: 1.1rem;
        }
        .comments-section {
            background: white;
            padding: 2rem;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        .comment-form {
            margin-bottom: 2rem;
            padding-bottom: 2rem;
            border-bottom: 1px solid #eee;
        }
        .form-group {
            margin-bottom: 1rem;
        }
        .form-group label {
            display: block;
            margin-bottom: 0.5rem;
            font-weight: bold;
            color: #333;
        }
        .form-group input, .form-group textarea {
            width: 100%;
            padding: 10px;
            border: 1px solid #ddd;
            border-radius: 5px;
            font-size: 1rem;
            font-family: inherit;
        }
        .form-group textarea {
            height: 100px;
            resize: vertical;
        }
        .submit-btn {
            background: #667eea;
            color: white;
            padding: 10px 20px;
            border: none;
            border-radius: 5px;
            cursor: pointer;
            font-size: 1rem;
            transition: background 0.3s ease;
        }
        .submit-btn:hover {
            background: #5a6fd8;
        }
        .comment {
            padding: 1rem;
            border: 1px solid #eee;
            border-radius: 5px;
            margin-bottom: 1rem;
            background: #fafafa;
        }
        .comment-author {
            font-weight: bold;
            color: #333;
            margin-bottom: 0.5rem;
        }
        .comment-content {
            color: #555;
            margin-bottom: 0.5rem;
        }
        .comment-date {
            color: #999;
            font-size: 0.8rem;
        }
        .no-comments {
            color: #666;
            font-style: italic;
            text-align: center;
            padding: 2rem;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🚀 Go Blog</h1>
            <div class="nav">
                <a href="/">Home</a>
                <a href="/post">Write Post</a>
                <a href="/admin">Admin</a>
                <a href="/ai">AI Chat</a>
            </div>
        </div>

        <div class="post">
            <h1 class="post-title">{{.Post.Title}}</h1>
            <div class="post-meta">
                By {{.Post.Author}} • {{.Post.CreatedAt.Format "Jan 2, 2006 at 3:04 PM"}}
            </div>
            <div class="post-content">
                {{.Post.Content}}
            </div>
        </div>

        <div class="comments-section">
            <h3>Comments</h3>
            
            <form class="comment-form" action="/comment" method="POST">
                <input type="hidden" name="post_id" value="{{.Post.ID}}">
                <div class="form-group">
                    <label for="author">Name:</label>
                    <input type="text" id="author" name="author" required>
                </div>
                <div class="form-group">
                    <label for="content">Comment:</label>
                    <textarea id="content" name="content" required></textarea>
                </div>
                <button type="submit" class="submit-btn">Post Comment</button>
            </form>

            {{if .Comments}}
                {{range .Comments}}
                <div class="comment">
                    <div class="comment-author">{{.Author}}</div>
                    <div class="comment-content">{{.Content}}</div>
                    <div class="comment-date">{{.CreatedAt.Format "Jan 2, 2006 at 3:04 PM"}}</div>
                </div>
                {{end}}
            {{else}}
                <div class="no-comments">
                    <p>No comments yet. Be the first to comment!</p>
                </div>
            {{end}}
        </div>
    </div>
</body>
</html>
`

const createPostTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Create Post - Go Blog</title>
    <style>
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            line-height: 1.6;
            margin: 0;
            padding: 0;
            background-color: #f5f5f5;
        }
        .container {
            max-width: 800px;
            margin: 0 auto;
            padding: 20px;
        }
        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 2rem;
            text-align: center;
            margin-bottom: 2rem;
            border-radius: 10px;
        }
        .header h1 {
            margin: 0;
            font-size: 2.5rem;
        }
        .nav {
            margin-top: 1rem;
        }
        .nav a {
            color: white;
            text-decoration: none;
            margin: 0 10px;
            padding: 8px 16px;
            border: 2px solid white;
            border-radius: 20px;
            transition: all 0.3s ease;
        }
        .nav a:hover {
            background: white;
            color: #667eea;
        }
        .form-container {
            background: white;
            padding: 2rem;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        .form-group {
            margin-bottom: 1.5rem;
        }
        .form-group label {
            display: block;
            margin-bottom: 0.5rem;
            font-weight: bold;
            color: #333;
        }
        .form-group input, .form-group textarea {
            width: 100%;
            padding: 12px;
            border: 1px solid #ddd;
            border-radius: 5px;
            font-size: 1rem;
            font-family: inherit;
            box-sizing: border-box;
        }
        .form-group textarea {
            height: 300px;
            resize: vertical;
        }
        .submit-btn {
            background: #667eea;
            color: white;
            padding: 12px 24px;
            border: none;
            border-radius: 5px;
            cursor: pointer;
            font-size: 1rem;
            transition: background 0.3s ease;
        }
        .submit-btn:hover {
            background: #5a6fd8;
        }
        .cancel-btn {
            background: #6c757d;
            color: white;
            padding: 12px 24px;
            border: none;
            border-radius: 5px;
            cursor: pointer;
            font-size: 1rem;
            text-decoration: none;
            margin-left: 10px;
            transition: background 0.3s ease;
        }
        .cancel-btn:hover {
            background: #5a6268;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🚀 Go Blog</h1>
            <div class="nav">
                <a href="/">Home</a>
                <a href="/post">Write Post</a>
                <a href="/admin">Admin</a>
                <a href="/ai">AI Chat</a>
            </div>
        </div>

        <div class="form-container">
            <h2>Create New Post</h2>
            <form action="/post" method="POST">
                <div class="form-group">
                    <label for="title">Title:</label>
                    <input type="text" id="title" name="title" required>
                </div>
                <div class="form-group">
                    <label for="author">Author:</label>
                    <input type="text" id="author" name="author" required>
                </div>
                <div class="form-group">
                    <label for="content">Content:</label>
                    <textarea id="content" name="content" required></textarea>
                </div>
                <button type="submit" class="submit-btn">Create Post</button>
                <a href="/" class="cancel-btn">Cancel</a>
            </form>
        </div>
    </div>
</body>
</html>
`

const adminTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Admin - Go Blog</title>
    <style>
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            line-height: 1.6;
            margin: 0;
            padding: 0;
            background-color: #f5f5f5;
        }
        .container {
            max-width: 1000px;
            margin: 0 auto;
            padding: 20px;
        }
        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 2rem;
            text-align: center;
            margin-bottom: 2rem;
            border-radius: 10px;
        }
        .header h1 {
            margin: 0;
            font-size: 2.5rem;
        }
        .nav {
            margin-top: 1rem;
        }
        .nav a {
            color: white;
            text-decoration: none;
            margin: 0 10px;
            padding: 8px 16px;
            border: 2px solid white;
            border-radius: 20px;
            transition: all 0.3s ease;
        }
        .nav a:hover {
            background: white;
            color: #667eea;
        }
        .admin-panel {
            background: white;
            padding: 2rem;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        .stats {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 1rem;
            margin-bottom: 2rem;
        }
        .stat-card {
            background: #f8f9fa;
            padding: 1.5rem;
            border-radius: 8px;
            text-align: center;
            border-left: 4px solid #667eea;
        }
        .stat-number {
            font-size: 2rem;
            font-weight: bold;
            color: #667eea;
        }
        .stat-label {
            color: #666;
            margin-top: 0.5rem;
        }
        .posts-table {
            width: 100%;
            border-collapse: collapse;
            margin-top: 1rem;
        }
        .posts-table th,
        .posts-table td {
            padding: 12px;
            text-align: left;
            border-bottom: 1px solid #eee;
        }
        .posts-table th {
            background: #f8f9fa;
            font-weight: bold;
            color: #333;
        }
        .posts-table tr:hover {
            background: #f8f9fa;
        }
        .action-btn {
            padding: 6px 12px;
            border: none;
            border-radius: 4px;
            cursor: pointer;
            text-decoration: none;
            font-size: 0.9rem;
            margin-right: 5px;
        }
        .view-btn {
            background: #28a745;
            color: white;
        }
        .view-btn:hover {
            background: #218838;
        }
        .no-posts {
            text-align: center;
            color: #666;
            font-style: italic;
            padding: 2rem;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🚀 Go Blog</h1>
            <div class="nav">
                <a href="/">Home</a>
                <a href="/post">Write Post</a>
                <a href="/admin">Admin</a>
                <a href="/ai">AI Chat</a>
            </div>
        </div>

        <div class="admin-panel">
            <h2>Admin Dashboard</h2>
            
            <div class="stats">
                <div class="stat-card">
                    <div class="stat-number">{{len .}}</div>
                    <div class="stat-label">Total Posts</div>
                </div>
                <div class="stat-card">
                    <div class="stat-number">{{if gt (len .) 0}}{{index . 0 "CreatedAt" | date "2006"}}{{else}}0{{end}}</div>
                    <div class="stat-label">Latest Post Year</div>
                </div>
            </div>

            {{if .}}
            <h3>All Posts</h3>
            <table class="posts-table">
                <thead>
                    <tr>
                        <th>Title</th>
                        <th>Author</th>
                        <th>Created</th>
                        <th>Actions</th>
                    </tr>
                </thead>
                <tbody>
                    {{range .}}
                    <tr>
                        <td>{{.Title}}</td>
                        <td>{{.Author}}</td>
                        <td>{{.CreatedAt.Format "Jan 2, 2006"}}</td>
                        <td>
                            <a href="/post/{{.ID}}" class="action-btn view-btn">View</a>
                        </td>
                    </tr>
                    {{end}}
                </tbody>
            </table>
            {{else}}
            <div class="no-posts">
                <h3>No posts yet!</h3>
                <p>Start by <a href="/post">creating your first post</a>.</p>
            </div>
            {{end}}
        </div>
    </div>
</body>
</html>
`
