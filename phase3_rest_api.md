# フェーズ3: REST API開発

## 📌 このフェーズの目標

GoでモダンなREST APIを設計・実装し、データベース連携、認証、テストなど実務で必要なスキルを習得する。

**推奨学習期間**: 3-4週間  
**前提知識**: フェーズ1、2の内容を完了していること

---

## 🎯 このフェーズで作成するアプリケーション

**ブログAPI** - 完全機能を持つREST APIバックエンド

**機能**:

- ユーザー登録・ログイン（JWT認証）
- 記事のCRUD操作
- タグ機能
- ページネーション
- バリデーション
- エラーハンドリング
- データベース連携（PostgreSQL）

---

## 📚 学習内容

### Week 1: HTTPサーバーの基礎

#### 1.1 net/httpパッケージの基本 (Day 1-2)

**ハンズオン: シンプルなHTTPサーバー**

```go
package main

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
)

// レスポンス用の構造体
type Response struct {
    Message string `json:"message"`
    Status  string `json:"status"`
}

// ハンドラー関数
func homeHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Welcome to Blog API!")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    response := Response{
        Message: "API is running",
        Status:  "healthy",
    }

    json.NewEncoder(w).Encode(response)
}

// POSTリクエストの処理
func echoHandler(w http.ResponseWriter, r *http.Request) {
    // メソッドチェック
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    var input map[string]interface{}

    // JSONデコード
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(input)
}

func main() {
    // ルーティング設定
    http.HandleFunc("/", homeHandler)
    http.HandleFunc("/health", healthHandler)
    http.HandleFunc("/echo", echoHandler)

    fmt.Println("Server is running on :8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

**ハンズオン: HTTPクライアント**

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
)

func main() {
    // GETリクエスト
    resp, err := http.Get("http://localhost:8080/health")
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    defer resp.Body.Close()

    body, _ := io.ReadAll(resp.Body)
    fmt.Println("GET Response:", string(body))

    // POSTリクエスト
    payload := map[string]string{
        "message": "Hello, API!",
    }

    jsonData, _ := json.Marshal(payload)

    resp, err = http.Post(
        "http://localhost:8080/echo",
        "application/json",
        bytes.NewBuffer(jsonData),
    )
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    defer resp.Body.Close()

    body, _ = io.ReadAll(resp.Body)
    fmt.Println("POST Response:", string(body))
}
```

---

#### 1.2 ルーターとミドルウェア (Day 3-4)

**プロジェクト構造**:

```
blog-api/
├── go.mod
├── go.sum
├── main.go
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── handler/
│   │   ├── user.go
│   │   └── post.go
│   ├── middleware/
│   │   ├── logging.go
│   │   ├── cors.go
│   │   └── auth.go
│   ├── model/
│   │   ├── user.go
│   │   └── post.go
│   ├── repository/
│   │   ├── user.go
│   │   └── post.go
│   ├── database/
│   │   └── db.go
│   └── router/
│       └── router.go
├── config/
│   └── config.go
└── migrations/
    ├── 001_create_users.sql
    └── 002_create_posts.sql
```

**依存パッケージのインストール**:

```bash
# ルーター
go get github.com/gorilla/mux

# 環境変数
go get github.com/joho/godotenv

# データベース
go get github.com/lib/pq
go get github.com/jmoiron/sqlx

# JWT
go get github.com/golang-jwt/jwt/v5

# バリデーション
go get github.com/go-playground/validator/v10

# パスワードハッシュ
go get golang.org/x/crypto/bcrypt
```

**internal/middleware/logging.go**:

```go
package middleware

import (
    "log"
    "net/http"
    "time"
)

// ログ出力用の構造体
type responseWriter struct {
    http.ResponseWriter
    status int
    size   int
}

func (rw *responseWriter) WriteHeader(status int) {
    rw.status = status
    rw.ResponseWriter.WriteHeader(status)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
    size, err := rw.ResponseWriter.Write(b)
    rw.size += size
    return size, err
}

// Logging middleware
func Logging(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()

        wrapped := &responseWriter{
            ResponseWriter: w,
            status:         http.StatusOK,
        }

        next.ServeHTTP(wrapped, r)

        log.Printf(
            "%s %s %d %d %s",
            r.Method,
            r.RequestURI,
            wrapped.status,
            wrapped.size,
            time.Since(start),
        )
    })
}
```

**internal/middleware/cors.go**:

```go
package middleware

import "net/http"

// CORS middleware
func CORS(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

        // プリフライトリクエストの処理
        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusOK)
            return
        }

        next.ServeHTTP(w, r)
    })
}
```

**internal/router/router.go**:

```go
package router

import (
    "github.com/gorilla/mux"
    "github.com/yourname/blog-api/internal/handler"
    "github.com/yourname/blog-api/internal/middleware"
)

// NewRouter creates a new router
func NewRouter(
    userHandler *handler.UserHandler,
    postHandler *handler.PostHandler,
) *mux.Router {
    r := mux.NewRouter()

    // ミドルウェアを適用
    r.Use(middleware.Logging)
    r.Use(middleware.CORS)

    // APIバージョニング
    api := r.PathPrefix("/api/v1").Subrouter()

    // Public routes
    api.HandleFunc("/health", healthHandler).Methods("GET")
    api.HandleFunc("/signup", userHandler.SignUp).Methods("POST")
    api.HandleFunc("/login", userHandler.Login).Methods("POST")

    // Protected routes
    protected := api.PathPrefix("").Subrouter()
    protected.Use(middleware.Auth)

    // User routes
    protected.HandleFunc("/users/{id}", userHandler.GetUser).Methods("GET")
    protected.HandleFunc("/users/{id}", userHandler.UpdateUser).Methods("PUT")

    // Post routes
    protected.HandleFunc("/posts", postHandler.CreatePost).Methods("POST")
    protected.HandleFunc("/posts", postHandler.ListPosts).Methods("GET")
    protected.HandleFunc("/posts/{id}", postHandler.GetPost).Methods("GET")
    protected.HandleFunc("/posts/{id}", postHandler.UpdatePost).Methods("PUT")
    protected.HandleFunc("/posts/{id}", postHandler.DeletePost).Methods("DELETE")

    return r
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    w.Write([]byte(`{"status":"healthy"}`))
}
```

---

### Week 2: データベース連携

#### 2.1 PostgreSQLのセットアップ (Day 5-6)

**docker-compose.yml**:

```yaml
version: "3.8"

services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_USER: bloguser
      POSTGRES_PASSWORD: blogpass
      POSTGRES_DB: blogdb
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data

volumes:
  postgres_data:
```

**起動**:

```bash
docker-compose up -d
```

**migrations/001_create_users.sql**:

```sql
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_email ON users(email);
```

**migrations/002_create_posts.sql**:

```sql
CREATE TABLE IF NOT EXISTS posts (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(200) NOT NULL,
    content TEXT NOT NULL,
    published BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_posts_user_id ON posts(user_id);
CREATE INDEX idx_posts_created_at ON posts(created_at DESC);
```

**internal/database/db.go**:

```go
package database

import (
    "fmt"
    "log"

    "github.com/jmoiron/sqlx"
    _ "github.com/lib/pq"
)

// Config holds database configuration
type Config struct {
    Host     string
    Port     int
    User     string
    Password string
    DBName   string
    SSLMode  string
}

// NewDB creates a new database connection
func NewDB(cfg Config) (*sqlx.DB, error) {
    dsn := fmt.Sprintf(
        "host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
        cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
    )

    db, err := sqlx.Connect("postgres", dsn)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to database: %w", err)
    }

    // コネクションプール設定
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(5)

    log.Println("Database connected successfully")

    return db, nil
}
```

---

#### 2.2 モデルとリポジトリ (Day 7-9)

**internal/model/user.go**:

```go
package model

import (
    "time"

    "golang.org/x/crypto/bcrypt"
)

// User represents a user
type User struct {
    ID           int       `json:"id" db:"id"`
    Username     string    `json:"username" db:"username" validate:"required,min=3,max=50"`
    Email        string    `json:"email" db:"email" validate:"required,email"`
    PasswordHash string    `json:"-" db:"password_hash"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`
    UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// SignUpRequest represents a signup request
type SignUpRequest struct {
    Username string `json:"username" validate:"required,min=3,max=50"`
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=8"`
}

// LoginRequest represents a login request
type LoginRequest struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required"`
}

// HashPassword hashes a password
func HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    return string(bytes), err
}

// CheckPassword checks if password matches hash
func CheckPassword(password, hash string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
    return err == nil
}
```

**internal/model/post.go**:

```go
package model

import "time"

// Post represents a blog post
type Post struct {
    ID        int       `json:"id" db:"id"`
    UserID    int       `json:"user_id" db:"user_id"`
    Title     string    `json:"title" db:"title" validate:"required,min=1,max=200"`
    Content   string    `json:"content" db:"content" validate:"required"`
    Published bool      `json:"published" db:"published"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// CreatePostRequest represents a create post request
type CreatePostRequest struct {
    Title     string `json:"title" validate:"required,min=1,max=200"`
    Content   string `json:"content" validate:"required"`
    Published bool   `json:"published"`
}

// UpdatePostRequest represents an update post request
type UpdatePostRequest struct {
    Title     *string `json:"title,omitempty" validate:"omitempty,min=1,max=200"`
    Content   *string `json:"content,omitempty" validate:"omitempty"`
    Published *bool   `json:"published,omitempty"`
}
```

**internal/repository/user.go**:

```go
package repository

import (
    "database/sql"
    "fmt"

    "github.com/jmoiron/sqlx"
    "github.com/yourname/blog-api/internal/model"
)

// UserRepository handles user data access
type UserRepository struct {
    db *sqlx.DB
}

// NewUserRepository creates a new UserRepository
func NewUserRepository(db *sqlx.DB) *UserRepository {
    return &UserRepository{db: db}
}

// Create creates a new user
func (r *UserRepository) Create(user *model.User) error {
    query := `
        INSERT INTO users (username, email, password_hash)
        VALUES ($1, $2, $3)
        RETURNING id, created_at, updated_at
    `

    return r.db.QueryRowx(query, user.Username, user.Email, user.PasswordHash).
        Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
}

// GetByID retrieves a user by ID
func (r *UserRepository) GetByID(id int) (*model.User, error) {
    var user model.User
    query := `SELECT * FROM users WHERE id = $1`

    err := r.db.Get(&user, query, id)
    if err == sql.ErrNoRows {
        return nil, fmt.Errorf("user not found")
    }
    if err != nil {
        return nil, err
    }

    return &user, nil
}

// GetByEmail retrieves a user by email
func (r *UserRepository) GetByEmail(email string) (*model.User, error) {
    var user model.User
    query := `SELECT * FROM users WHERE email = $1`

    err := r.db.Get(&user, query, email)
    if err == sql.ErrNoRows {
        return nil, fmt.Errorf("user not found")
    }
    if err != nil {
        return nil, err
    }

    return &user, nil
}

// Update updates a user
func (r *UserRepository) Update(user *model.User) error {
    query := `
        UPDATE users
        SET username = $1, email = $2, updated_at = CURRENT_TIMESTAMP
        WHERE id = $3
        RETURNING updated_at
    `

    return r.db.QueryRowx(query, user.Username, user.Email, user.ID).
        Scan(&user.UpdatedAt)
}

// Delete deletes a user
func (r *UserRepository) Delete(id int) error {
    query := `DELETE FROM users WHERE id = $1`
    result, err := r.db.Exec(query, id)
    if err != nil {
        return err
    }

    rows, err := result.RowsAffected()
    if err != nil {
        return err
    }

    if rows == 0 {
        return fmt.Errorf("user not found")
    }

    return nil
}
```

**internal/repository/post.go**:

```go
package repository

import (
    "database/sql"
    "fmt"

    "github.com/jmoiron/sqlx"
    "github.com/yourname/blog-api/internal/model"
)

// PostRepository handles post data access
type PostRepository struct {
    db *sqlx.DB
}

// NewPostRepository creates a new PostRepository
func NewPostRepository(db *sqlx.DB) *PostRepository {
    return &PostRepository{db: db}
}

// Create creates a new post
func (r *PostRepository) Create(post *model.Post) error {
    query := `
        INSERT INTO posts (user_id, title, content, published)
        VALUES ($1, $2, $3, $4)
        RETURNING id, created_at, updated_at
    `

    return r.db.QueryRowx(query, post.UserID, post.Title, post.Content, post.Published).
        Scan(&post.ID, &post.CreatedAt, &post.UpdatedAt)
}

// GetByID retrieves a post by ID
func (r *PostRepository) GetByID(id int) (*model.Post, error) {
    var post model.Post
    query := `SELECT * FROM posts WHERE id = $1`

    err := r.db.Get(&post, query, id)
    if err == sql.ErrNoRows {
        return nil, fmt.Errorf("post not found")
    }
    if err != nil {
        return nil, err
    }

    return &post, nil
}

// List retrieves all posts with pagination
func (r *PostRepository) List(limit, offset int) ([]*model.Post, error) {
    var posts []*model.Post
    query := `
        SELECT * FROM posts
        ORDER BY created_at DESC
        LIMIT $1 OFFSET $2
    `

    err := r.db.Select(&posts, query, limit, offset)
    return posts, err
}

// ListByUserID retrieves posts by user ID
func (r *PostRepository) ListByUserID(userID, limit, offset int) ([]*model.Post, error) {
    var posts []*model.Post
    query := `
        SELECT * FROM posts
        WHERE user_id = $1
        ORDER BY created_at DESC
        LIMIT $2 OFFSET $3
    `

    err := r.db.Select(&posts, query, userID, limit, offset)
    return posts, err
}

// Update updates a post
func (r *PostRepository) Update(post *model.Post) error {
    query := `
        UPDATE posts
        SET title = $1, content = $2, published = $3, updated_at = CURRENT_TIMESTAMP
        WHERE id = $4
        RETURNING updated_at
    `

    return r.db.QueryRowx(query, post.Title, post.Content, post.Published, post.ID).
        Scan(&post.UpdatedAt)
}

// Delete deletes a post
func (r *PostRepository) Delete(id int) error {
    query := `DELETE FROM posts WHERE id = $1`
    result, err := r.db.Exec(query, id)
    if err != nil {
        return err
    }

    rows, err := result.RowsAffected()
    if err != nil {
        return err
    }

    if rows == 0 {
        return fmt.Errorf("post not found")
    }

    return nil
}
```

---

### Week 3: 認証とハンドラー

#### 3.1 JWT認証 (Day 10-12)

**internal/middleware/auth.go**:

```go
package middleware

import (
    "context"
    "fmt"
    "net/http"
    "strings"

    "github.com/golang-jwt/jwt/v5"
)

type contextKey string

const UserIDKey contextKey = "userID"

// Auth middleware checks JWT token
func Auth(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        authHeader := r.Header.Get("Authorization")
        if authHeader == "" {
            http.Error(w, "Authorization header required", http.StatusUnauthorized)
            return
        }

        // "Bearer <token>" から token 部分を取得
        parts := strings.Split(authHeader, " ")
        if len(parts) != 2 || parts[0] != "Bearer" {
            http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
            return
        }

        tokenString := parts[1]

        // トークンを検証
        token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
            if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, fmt.Errorf("unexpected signing method")
            }
            return []byte("your-secret-key"), nil // 実際は環境変数から取得
        })

        if err != nil || !token.Valid {
            http.Error(w, "Invalid token", http.StatusUnauthorized)
            return
        }

        // クレームからユーザーIDを取得
        claims, ok := token.Claims.(jwt.MapClaims)
        if !ok {
            http.Error(w, "Invalid token claims", http.StatusUnauthorized)
            return
        }

        userID := int(claims["user_id"].(float64))

        // コンテキストにユーザーIDを設定
        ctx := context.WithValue(r.Context(), UserIDKey, userID)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// GetUserID retrieves user ID from context
func GetUserID(ctx context.Context) (int, error) {
    userID, ok := ctx.Value(UserIDKey).(int)
    if !ok {
        return 0, fmt.Errorf("user ID not found in context")
    }
    return userID, nil
}
```

**internal/handler/user.go**:

```go
package handler

import (
    "encoding/json"
    "net/http"
    "time"

    "github.com/go-playground/validator/v10"
    "github.com/golang-jwt/jwt/v5"
    "github.com/yourname/blog-api/internal/middleware"
    "github.com/yourname/blog-api/internal/model"
    "github.com/yourname/blog-api/internal/repository"
)

// UserHandler handles user-related requests
type UserHandler struct {
    repo     *repository.UserRepository
    validate *validator.Validate
}

// NewUserHandler creates a new UserHandler
func NewUserHandler(repo *repository.UserRepository) *UserHandler {
    return &UserHandler{
        repo:     repo,
        validate: validator.New(),
    }
}

// SignUp handles user registration
func (h *UserHandler) SignUp(w http.ResponseWriter, r *http.Request) {
    var req model.SignUpRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        respondError(w, http.StatusBadRequest, "Invalid request body")
        return
    }

    if err := h.validate.Struct(req); err != nil {
        respondError(w, http.StatusBadRequest, err.Error())
        return
    }

    // パスワードをハッシュ化
    hash, err := model.HashPassword(req.Password)
    if err != nil {
        respondError(w, http.StatusInternalServerError, "Failed to hash password")
        return
    }

    user := &model.User{
        Username:     req.Username,
        Email:        req.Email,
        PasswordHash: hash,
    }

    if err := h.repo.Create(user); err != nil {
        respondError(w, http.StatusInternalServerError, "Failed to create user")
        return
    }

    respondJSON(w, http.StatusCreated, user)
}

// Login handles user login
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
    var req model.LoginRequest

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        respondError(w, http.StatusBadRequest, "Invalid request body")
        return
    }

    if err := h.validate.Struct(req); err != nil {
        respondError(w, http.StatusBadRequest, err.Error())
        return
    }

    user, err := h.repo.GetByEmail(req.Email)
    if err != nil {
        respondError(w, http.StatusUnauthorized, "Invalid credentials")
        return
    }

    if !model.CheckPassword(req.Password, user.PasswordHash) {
        respondError(w, http.StatusUnauthorized, "Invalid credentials")
        return
    }

    // JWTトークンを生成
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "user_id": user.ID,
        "exp":     time.Now().Add(24 * time.Hour).Unix(),
    })

    tokenString, err := token.SignedString([]byte("your-secret-key"))
    if err != nil {
        respondError(w, http.StatusInternalServerError, "Failed to generate token")
        return
    }

    respondJSON(w, http.StatusOK, map[string]interface{}{
        "token": tokenString,
        "user":  user,
    })
}

// GetUser retrieves a user by ID
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
    userID, err := middleware.GetUserID(r.Context())
    if err != nil {
        respondError(w, http.StatusUnauthorized, "Unauthorized")
        return
    }

    user, err := h.repo.GetByID(userID)
    if err != nil {
        respondError(w, http.StatusNotFound, "User not found")
        return
    }

    respondJSON(w, http.StatusOK, user)
}

// ヘルパー関数
func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(payload)
}

func respondError(w http.ResponseWriter, status int, message string) {
    respondJSON(w, status, map[string]string{"error": message})
}
```

---

### Week 4: テストとデプロイ

#### 4.1 統合テスト (Day 13-14)

**internal/handler/user_test.go**:

```go
package handler

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/yourname/blog-api/internal/model"
)

func TestSignUp(t *testing.T) {
    // テスト用リポジトリとハンドラーのセットアップ
    // (実際にはモックを使用)

    req := model.SignUpRequest{
        Username: "testuser",
        Email:    "test@example.com",
        Password: "password123",
    }

    body, _ := json.Marshal(req)

    r := httptest.NewRequest(http.MethodPost, "/signup", bytes.NewBuffer(body))
    w := httptest.NewRecorder()

    // handler.SignUp(w, r)

    // レスポンスの検証
    if w.Code != http.StatusCreated {
        t.Errorf("expected status %d, got %d", http.StatusCreated, w.Code)
    }
}
```

---

## 🎓 フェーズ3完了チェックリスト

- [ ] HTTPサーバーを実装できる
- [ ] ミドルウェアを作成できる
- [ ] データベース連携ができる
- [ ] JWT認証を実装できる
- [ ] RESTful APIを設計できる
- [ ] バリデーションを実装できる
- [ ] エラーハンドリングを適切に行える
- [ ] テストを書ける

---

**次のステップ**: [phase4_advanced.md](phase4_advanced.md) へ進む
