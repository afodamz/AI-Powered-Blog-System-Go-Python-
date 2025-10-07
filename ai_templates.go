package main

const aiChatTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>AI Chat - Go Blog</title>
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
        .chat-container {
            display: grid;
            grid-template-columns: 1fr 300px;
            gap: 2rem;
        }
        .chat-main {
            background: white;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
            overflow: hidden;
        }
        .chat-header {
            background: #f8f9fa;
            padding: 1rem;
            border-bottom: 1px solid #eee;
        }
        .chat-messages {
            height: 400px;
            overflow-y: auto;
            padding: 1rem;
        }
        .message {
            margin-bottom: 1rem;
            padding: 0.8rem;
            border-radius: 8px;
            max-width: 80%;
        }
        .message.user {
            background: #e3f2fd;
            margin-left: auto;
            text-align: right;
        }
        .message.ai {
            background: #f3e5f5;
            margin-right: auto;
        }
        .message-time {
            font-size: 0.8rem;
            color: #666;
            margin-top: 0.3rem;
        }
        .chat-input {
            padding: 1rem;
            border-top: 1px solid #eee;
            display: flex;
            gap: 1rem;
        }
        .chat-input input {
            flex: 1;
            padding: 10px;
            border: 1px solid #ddd;
            border-radius: 5px;
            font-size: 1rem;
        }
        .chat-input button {
            background: #667eea;
            color: white;
            padding: 10px 20px;
            border: none;
            border-radius: 5px;
            cursor: pointer;
            font-size: 1rem;
            transition: background 0.3s ease;
        }
        .chat-input button:hover {
            background: #5a6fd8;
        }
        .chat-input button:disabled {
            background: #ccc;
            cursor: not-allowed;
        }
        .sidebar {
            background: white;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
            padding: 1.5rem;
        }
        .sidebar h3 {
            margin-top: 0;
            color: #333;
            border-bottom: 2px solid #667eea;
            padding-bottom: 0.5rem;
        }
        .example-queries {
            margin-bottom: 2rem;
        }
        .example-query {
            background: #f8f9fa;
            padding: 0.8rem;
            margin-bottom: 0.5rem;
            border-radius: 5px;
            cursor: pointer;
            transition: background 0.2s ease;
            border-left: 3px solid #667eea;
        }
        .example-query:hover {
            background: #e9ecef;
        }
        .schema-info {
            font-size: 0.9rem;
            color: #666;
        }
        .schema-info pre {
            background: #f8f9fa;
            padding: 1rem;
            border-radius: 5px;
            overflow-x: auto;
            font-size: 0.8rem;
            white-space: pre-wrap;
        }
        .loading {
            display: none;
            text-align: center;
            padding: 1rem;
            color: #666;
        }
        .loading.show {
            display: block;
        }
        .spinner {
            border: 2px solid #f3f3f3;
            border-top: 2px solid #667eea;
            border-radius: 50%;
            width: 20px;
            height: 20px;
            animation: spin 1s linear infinite;
            margin: 0 auto 0.5rem;
        }
        @keyframes spin {
            0% { transform: rotate(0deg); }
            100% { transform: rotate(360deg); }
        }
        .error {
            background: #ffebee;
            color: #c62828;
            padding: 0.8rem;
            border-radius: 5px;
            margin-bottom: 1rem;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🤖 AI Blog Assistant</h1>
            <p>Ask me anything about the blog - I can help you find posts, authors, and more!</p>
            <div class="nav">
                <a href="/">Home</a>
                <a href="/post">Write Post</a>
                <a href="/admin">Admin</a>
                <a href="/ai">AI Chat</a>
            </div>
        </div>

        <div class="chat-container">
            <div class="chat-main">
                <div class="chat-header">
                    <h3>💬 Chat with AI</h3>
                    <p>I can help you explore the blog safely and efficiently</p>
                </div>
                
                <div class="chat-messages" id="chatMessages">
                    <div class="message ai">
                        <div>Hello! I'm your AI blog assistant. I can help you:</div>
                        <div>• Find recent posts</div>
                        <div>• Search for specific content</div>
                        <div>• Get posts by author</div>
                        <div>• View post details and comments</div>
                        <div>• See blog statistics</div>
                        <div class="message-time">Just now</div>
                    </div>
                </div>
                
                <div class="loading" id="loading">
                    <div class="spinner"></div>
                    <div>AI is thinking...</div>
                </div>
                
                <div class="chat-input">
                    <input type="text" id="userInput" placeholder="Ask me about the blog..." maxlength="500">
                    <button id="sendButton" onclick="sendMessage()">Send</button>
                </div>
            </div>
            
            <div class="sidebar">
                <div class="example-queries">
                    <h3>💡 Example Queries</h3>
                    <div class="example-query" onclick="useExample('Show me the 5 most recent posts')">
                        Show me the 5 most recent posts
                    </div>
                    <div class="example-query" onclick="useExample('Find posts by John')">
                        Find posts by John
                    </div>
                    <div class="example-query" onclick="useExample('Search for posts about technology')">
                        Search for posts about technology
                    </div>
                    <div class="example-query" onclick="useExample('Show me blog statistics')">
                        Show me blog statistics
                    </div>
                    <div class="example-query" onclick="useExample('How many comments are there?')">
                        How many comments are there?
                    </div>
                </div>
                
                <div class="schema-info">
                    <h3>🗄️ Database Schema</h3>
                    <p>I understand the blog structure:</p>
                    <pre id="schemaInfo">Loading schema...</pre>
                </div>
            </div>
        </div>
    </div>

    <script>
        let messageId = 1;
        
        // Load schema on page load
        window.onload = function() {
            loadSchema();
        };
        
        // Load database schema
        async function loadSchema() {
            try {
                const response = await fetch('/ai/schema');
                const data = await response.json();
                document.getElementById('schemaInfo').textContent = data.schema;
            } catch (error) {
                document.getElementById('schemaInfo').textContent = 'Error loading schema';
            }
        }
        
        // Use example query
        function useExample(query) {
            document.getElementById('userInput').value = query;
            sendMessage();
        }
        
        // Send message to AI
        async function sendMessage() {
            const input = document.getElementById('userInput');
            const message = input.value.trim();
            
            if (!message) return;
            
            // Add user message to chat
            addMessage(message, 'user');
            input.value = '';
            
            // Show loading
            document.getElementById('loading').classList.add('show');
            document.getElementById('sendButton').disabled = true;
            
            try {
                const response = await fetch('/ai/chat', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json',
                    },
                    body: JSON.stringify({ query: message })
                });
                
                const data = await response.json();
                
                if (data.error) {
                    addMessage('Sorry, I encountered an error: ' + data.error, 'ai');
                } else {
                    addMessage(data.response, 'ai');
                }
                
            } catch (error) {
                addMessage('Sorry, I encountered an error while processing your request.', 'ai');
            } finally {
                // Hide loading
                document.getElementById('loading').classList.remove('show');
                document.getElementById('sendButton').disabled = false;
            }
        }
        
        // Add message to chat
        function addMessage(content, sender) {
            const messagesDiv = document.getElementById('chatMessages');
            const messageDiv = document.createElement('div');
            messageDiv.className = 'message ' + sender;
            
            const now = new Date();
            const timeString = now.toLocaleTimeString();
            
            messageDiv.innerHTML = '<div>' + content + '</div><div class="message-time">' + timeString + '</div>';
            
            messagesDiv.appendChild(messageDiv);
            messagesDiv.scrollTop = messagesDiv.scrollHeight;
        }
        
        // Handle Enter key
        document.getElementById('userInput').addEventListener('keypress', function(e) {
            if (e.key === 'Enter') {
                sendMessage();
            }
        });
    </script>
</body>
</html>
`
