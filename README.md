# GolangAI - Hybrid Go & Python AI-Powered Blog System

A sophisticated blog application that combines the performance of Go with the power of Python AI for intelligent database operations and content management.

## 🚀 Features

### Core Blog Functionality
- ✨ **Blog Posts**: Create, view, edit, and manage blog posts with rich content
- 💬 **Comments System**: Interactive commenting with author attribution
- 🎨 **Modern UI**: Beautiful, responsive design with CSS animations
- 🗄️ **SQLite Database**: Lightweight, file-based database storage
- 🚀 **High Performance**: Built with Go for excellent speed and efficiency
- 📱 **Responsive Design**: Optimized for desktop and mobile devices

### AI-Powered Features
- 🤖 **Advanced Database AI**: Intelligent query generation and optimization
- 🧠 **Smart Schema Analysis**: Automatic relationship detection and data pattern analysis
- 🔍 **Query Complexity Assessment**: Intelligent query complexity scoring
- 📊 **Data Insights**: AI-driven database analytics and recommendations
- 🛡️ **Query Validation**: AI-powered SQL injection prevention and query safety
- ⚡ **Performance Optimization**: Intelligent caching and query optimization

## 🏗️ Architecture

This project combines two powerful technologies:

- **Go Backend**: High-performance web server handling HTTP requests, database operations, and API endpoints
- **Python AI Engine**: Advanced AI system for database analysis, query generation, and intelligent operations

## 📋 Prerequisites

### Required Software
- **Go 1.23.2+**: For the web server and core functionality
- **Python 3.8+**: For AI-powered database operations
- **Git**: For version control

### Python Dependencies
- `google-generativeai>=0.3.0`: Google's Generative AI library
- `sqlite3`: SQLite database interface (built-in)

### Go Dependencies
- `github.com/google/uuid`: UUID generation
- `github.com/gorilla/mux`: HTTP router and URL matcher
- `github.com/mattn/go-sqlite3`: SQLite driver for Go

## 🛠️ Installation & Setup

### 1. Clone the Repository
```bash
git clone <your-repo-url>
cd golangAI
```

### 2. Install Go Dependencies
```bash
go mod tidy
```

### 3. Install Python Dependencies
```bash
pip install -r requirements.txt
```

### 4. Environment Configuration
Create a `.env` file in the project root (this file is gitignored for security):
```bash
# OpenAI API Key (if using OpenAI instead of Google AI)
OPENAI_API_KEY=your_openai_api_key_here

# Google AI API Key (if using Google AI)
GOOGLE_AI_API_KEY=your_google_ai_api_key_here

# Database Configuration
DB_PATH=./blog.db

# Server Configuration
PORT=8080
```

### 5. Run the Application
```bash
# Start the Go web server
go run .

# In another terminal, run the Python AI system (optional)
python main.py
```

The application will be available at `http://localhost:8080`.

## 📖 Usage Guide

### Web Interface

#### Home Page (`/`)
- View all blog posts in chronological order
- Click post titles to read full content
- Navigate using the responsive menu

#### Create Post (`/post`)
- Write new blog posts with title, author, and content
- Form validation ensures data integrity
- Posts are automatically saved to the database

#### View Post (`/post/{id}`)
- Read complete blog post content
- View post metadata (author, creation date)
- Add and view comments
- AI-powered content suggestions (if AI system is running)

#### Admin Panel (`/admin`)
- View blog statistics and analytics
- Manage all posts in a table format
- Quick access to individual posts
- AI-generated insights about your content

### AI-Powered Features

#### Advanced Database AI System
The `main.py` script provides:

- **Schema Analysis**: Automatic detection of table relationships and data patterns
- **Query Generation**: AI-powered SQL query creation from natural language
- **Performance Optimization**: Intelligent query optimization and caching
- **Data Insights**: Advanced analytics and pattern recognition

#### Usage Examples
```python
from main import BlogAISQL

# Initialize the AI system
ai = BlogAISQL("blog.db", api_key="your_api_key")

# Generate a complex query
query = ai.chat_with_ai("Show me posts with the most comments")

# Analyze database performance
analysis = ai.get_table_statistics()
```

## 🗂️ Project Structure

```
golangAI/
├── 📁 Core Go Application
│   ├── main.go              # Application entry point
│   ├── models.go            # Database models and operations
│   ├── handlers.go          # HTTP request handlers
│   ├── templates.go         # HTML templates
│   ├── go.mod              # Go module dependencies
│   └── go.sum              # Go dependency checksums
│
├── 🤖 AI System
│   └── main.py              # Main AI database system
│
├── 📋 Configuration
│   ├── requirements.txt     # Python dependencies
│   ├── .env                # Environment variables (gitignored)
│   └── .gitignore          # Git ignore rules
│
└── 📚 Documentation
    ├── README.md           # This file
    └── AI_README.md        # AI system documentation
```

## 🗄️ Database Schema

### Posts Table
| Column | Type | Description |
|--------|------|-------------|
| `id` | UUID | Unique identifier |
| `title` | TEXT | Post title |
| `content` | TEXT | Post content |
| `author` | TEXT | Author name |
| `created_at` | TIMESTAMP | Creation timestamp |
| `updated_at` | TIMESTAMP | Last update timestamp |

### Comments Table
| Column | Type | Description |
|--------|------|-------------|
| `id` | UUID | Unique identifier |
| `post_id` | UUID | Reference to parent post |
| `author` | TEXT | Commenter's name |
| `content` | TEXT | Comment content |
| `created_at` | TIMESTAMP | Comment timestamp |

## 🔌 API Endpoints

### Core Blog API
- `GET /` - Home page with all posts
- `GET /post` - Create post form
- `POST /post` - Create new post
- `GET /post/{id}` - View specific post
- `POST /comment` - Add comment to post
- `GET /admin` - Admin dashboard

### AI-Powered Endpoints (if AI system is running)
- `POST /api/ai/query` - Generate AI-powered database queries
- `GET /api/ai/insights` - Get AI-generated data insights
- `POST /api/ai/optimize` - Optimize database performance

## ⚙️ Configuration

### Environment Variables
| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `DB_PATH` | Database file path | `./blog.db` |
| `OPENAI_API_KEY` | OpenAI API key | None |
| `GOOGLE_AI_API_KEY` | Google AI API key | None |

### Customization Options

#### Changing the Server Port
```bash
export PORT=3000
go run .
```

#### Database Location
Modify the database path in your `.env` file or directly in `main.go`.

#### AI Model Configuration
Configure AI models in `main.py`:
```python
# Use Gemini AI models (default)
ai = BlogAISQL("blog.db", api_key="your_gemini_key", provider="gemini")

# Use OpenAI GPT models
ai = BlogAISQL("blog.db", api_key="your_openai_key", provider="openai")
```

## 🧪 Development

### Adding New Features

#### Go Backend
1. Add new routes in `main.go`
2. Create handlers in `handlers.go`
3. Add database operations in `models.go`
4. Create HTML templates in `templates.go`

#### Python AI System
1. Extend functionality in `main.py`
2. Add new AI interfaces and methods
3. Test features with the built-in testing capabilities

### Database Migrations
The application automatically creates tables on startup. For production deployments, consider implementing proper database migration scripts.

### Testing
```bash
# Test Go application
go test ./...

# Test Python AI system
python main.py

# Test AI database operations
python -c "from main import BlogAISQL; ai = BlogAISQL('blog.db'); print('AI system ready!')"
```

## 🚨 Troubleshooting

### Common Issues

#### Port Already in Use
```bash
# Change port using environment variable
export PORT=3000
go run .
```

#### Database Errors
```bash
# Reset database (WARNING: This will delete all data)
rm blog.db
go run .
```

#### AI System Not Working
1. Check API key configuration in `.env`
2. Verify Python dependencies are installed
3. Check network connectivity for AI API calls

#### Template Errors
- Ensure all template variables are properly defined
- Check HTML syntax in `templates.go`
- Verify Go template syntax

### Performance Optimization

#### Database Optimization
- Use the AI system's query optimization features
- Implement proper indexing for large datasets
- Consider database connection pooling for high traffic

#### AI System Optimization
- Configure appropriate model parameters
- Implement caching for frequently used queries
- Monitor API usage and costs

## 🔒 Security Considerations

- **API Keys**: Never commit API keys to version control
- **SQL Injection**: The AI system includes built-in SQL injection prevention
- **Input Validation**: All user inputs are validated and sanitized
- **Environment Variables**: Sensitive data is stored in `.env` files

## 📈 Performance Metrics

The AI system tracks and optimizes:
- Query execution time
- Database connection efficiency
- Cache hit rates
- AI model response times
- Memory usage patterns

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Guidelines
- Follow Go and Python best practices
- Add tests for new features
- Update documentation for API changes
- Ensure AI features are properly tested

## 📄 License

This project is open source and available under the MIT License.

## 🆘 Support

- **Issues**: Open an issue on the GitHub repository
- **Documentation**: Check `AI_README.md` for AI-specific documentation
- **Community**: Join our discussions for help and feature requests

## 🔮 Future Roadmap

- [ ] Multi-language support
- [ ] Advanced AI content generation
- [ ] Real-time collaboration features
- [ ] Mobile app integration
- [ ] Advanced analytics dashboard
- [ ] Plugin system for extensibility

---

**Built with ❤️ using Go, Python, and AI**