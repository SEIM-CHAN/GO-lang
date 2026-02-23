# フェーズ4: 実務的・Go特化型アプリケーション

## 📌 このフェーズの目標

Goの強みを活かした実務レベルのアプリケーションを構築し、実践的なスキルセットを完成させる。

**推奨学習期間**: 4-6週間  
**前提知識**: フェーズ1-3の内容を完了していること

---

## 🎯 プロジェクト選択肢

以下から1つ以上のプロジェクトを選択して実装します。複数実装することで理解が深まります。

### オプションA: 並行処理Webクローラー

### オプションB: CLIデプロイ自動化ツール

### オプションC: gRPCマイクロサービス

### オプションD: WebSocketチャットアプリ

---

## 📚 オプションA: 並行処理Webクローラー

### プロジェクト概要

**機能**:

- 指定URLから複数ページを並行クロール
- HTMLパース（タイトル、リンク抽出）
- 訪問済みURL管理（重複回避）
- 深さ制限とレート制限
- 結果のJSON/CSV出力
- プログレス表示

**学習ポイント**:

- Goroutineとチャネルの実践
- 並行制御パターン
- コンテキストによるキャンセル
- ワーカープールパターン

---

### プロジェクト構造

```
web-crawler/
├── go.mod
├── main.go
├── cmd/
│   └── crawler/
│       └── main.go
├── internal/
│   ├── crawler/
│   │   ├── crawler.go
│   │   ├── worker.go
│   │   └── url_manager.go
│   ├── parser/
│   │   └── parser.go
│   ├── storage/
│   │   └── storage.go
│   └── ratelimit/
│       └── limiter.go
└── config/
    └── config.go
```

---

### 実装

**internal/crawler/url_manager.go**:

```go
package crawler

import (
    "net/url"
    "sync"
)

// URLManager manages visited URLs
type URLManager struct {
    visited map[string]bool
    mu      sync.RWMutex
}

// NewURLManager creates a new URLManager
func NewURLManager() *URLManager {
    return &URLManager{
        visited: make(map[string]bool),
    }
}

// IsVisited checks if URL has been visited
func (m *URLManager) IsVisited(u string) bool {
    m.mu.RLock()
    defer m.mu.RUnlock()
    return m.visited[u]
}

// MarkVisited marks URL as visited
func (m *URLManager) MarkVisited(u string) {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.visited[u] = true
}

// NormalizeURL normalizes a URL
func NormalizeURL(rawURL, baseURL string) (string, error) {
    base, err := url.Parse(baseURL)
    if err != nil {
        return "", err
    }

    u, err := url.Parse(rawURL)
    if err != nil {
        return "", err
    }

    resolved := base.ResolveReference(u)
    resolved.Fragment = ""

    return resolved.String(), nil
}
```

**internal/parser/parser.go**:

```go
package parser

import (
    "fmt"
    "io"
    "net/http"
    "strings"

    "golang.org/x/net/html"
)

// PageData represents parsed page data
type PageData struct {
    URL   string
    Title string
    Links []string
}

// Parser parses HTML pages
type Parser struct {
    client *http.Client
}

// NewParser creates a new Parser
func NewParser() *Parser {
    return &Parser{
        client: &http.Client{},
    }
}

// Parse fetches and parses a URL
func (p *Parser) Parse(url string) (*PageData, error) {
    resp, err := p.client.Get(url)
    if err != nil {
        return nil, fmt.Errorf("failed to fetch %s: %w", url, err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("status code %d for %s", resp.StatusCode, url)
    }

    doc, err := html.Parse(resp.Body)
    if err != nil {
        return nil, fmt.Errorf("failed to parse HTML: %w", err)
    }

    data := &PageData{
        URL:   url,
        Links: []string{},
    }

    var f func(*html.Node)
    f = func(n *html.Node) {
        if n.Type == html.ElementNode {
            switch n.Data {
            case "title":
                if n.FirstChild != nil {
                    data.Title = n.FirstChild.Data
                }
            case "a":
                for _, attr := range n.Attr {
                    if attr.Key == "href" {
                        data.Links = append(data.Links, attr.Val)
                    }
                }
            }
        }
        for c := n.FirstChild; c != nil; c = c.NextSibling {
            f(c)
        }
    }
    f(doc)

    return data, nil
}

// FilterLinks filters links to only include HTTP(S) links
func FilterLinks(links []string) []string {
    var filtered []string
    for _, link := range links {
        if strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") {
            filtered = append(filtered, link)
        } else if strings.HasPrefix(link, "/") {
            filtered = append(filtered, link)
        }
    }
    return filtered
}
```

**internal/ratelimit/limiter.go**:

```go
package ratelimit

import (
    "context"
    "time"
)

// Limiter manages rate limiting
type Limiter struct {
    ticker   *time.Ticker
    requests chan struct{}
}

// NewLimiter creates a new rate limiter
// requestsPerSecond: number of requests allowed per second
func NewLimiter(requestsPerSecond int) *Limiter {
    interval := time.Second / time.Duration(requestsPerSecond)
    ticker := time.NewTicker(interval)

    limiter := &Limiter{
        ticker:   ticker,
        requests: make(chan struct{}, 1),
    }

    go func() {
        for range ticker.C {
            select {
            case limiter.requests <- struct{}{}:
            default:
            }
        }
    }()

    return limiter
}

// Wait waits for permission to proceed
func (l *Limiter) Wait(ctx context.Context) error {
    select {
    case <-l.requests:
        return nil
    case <-ctx.Done():
        return ctx.Err()
    }
}

// Stop stops the limiter
func (l *Limiter) Stop() {
    l.ticker.Stop()
}
```

**internal/crawler/crawler.go**:

```go
package crawler

import (
    "context"
    "fmt"
    "log"
    "sync"

    "github.com/yourname/web-crawler/internal/parser"
    "github.com/yourname/web-crawler/internal/ratelimit"
)

// Config holds crawler configuration
type Config struct {
    MaxDepth      int
    MaxWorkers    int
    RateLimit     int
    MaxPages      int
    StartURL      string
    AllowedDomain string
}

// Crawler represents a web crawler
type Crawler struct {
    config      Config
    urlManager  *URLManager
    parser      *parser.Parser
    limiter     *ratelimit.Limiter
    results     []*parser.PageData
    resultsMu   sync.Mutex
    pagesCount  int
    pagesCountMu sync.Mutex
}

// NewCrawler creates a new Crawler
func NewCrawler(config Config) *Crawler {
    return &Crawler{
        config:     config,
        urlManager: NewURLManager(),
        parser:     parser.NewParser(),
        limiter:    ratelimit.NewLimiter(config.RateLimit),
        results:    make([]*parser.PageData, 0),
    }
}

// Crawl starts crawling
func (c *Crawler) Crawl(ctx context.Context) error {
    defer c.limiter.Stop()

    jobs := make(chan CrawlJob, 100)
    var wg sync.WaitGroup

    // ワーカープールを起動
    for i := 0; i < c.config.MaxWorkers; i++ {
        wg.Add(1)
        go c.worker(ctx, i, jobs, &wg)
    }

    // 初期URLをキューに追加
    jobs <- CrawlJob{
        URL:   c.config.StartURL,
        Depth: 0,
    }
    c.urlManager.MarkVisited(c.config.StartURL)

    go func() {
        wg.Wait()
        close(jobs)
    }()

    // ジョブの監視
    go c.monitor(ctx, jobs, &wg)

    <-ctx.Done()
    return nil
}

// CrawlJob represents a crawl job
type CrawlJob struct {
    URL   string
    Depth int
}

// worker processes crawl jobs
func (c *Crawler) worker(ctx context.Context, id int, jobs <-chan CrawlJob, wg *sync.WaitGroup) {
    defer wg.Done()

    for job := range jobs {
        select {
        case <-ctx.Done():
            return
        default:
            // レート制限
            if err := c.limiter.Wait(ctx); err != nil {
                return
            }

            // 最大ページ数チェック
            c.pagesCountMu.Lock()
            if c.pagesCount >= c.config.MaxPages {
                c.pagesCountMu.Unlock()
                return
            }
            c.pagesCount++
            c.pagesCountMu.Unlock()

            log.Printf("Worker %d: Crawling %s (depth: %d)", id, job.URL, job.Depth)

            // ページをパース
            data, err := c.parser.Parse(job.URL)
            if err != nil {
                log.Printf("Worker %d: Error parsing %s: %v", id, job.URL, err)
                continue
            }

            // 結果を保存
            c.resultsMu.Lock()
            c.results = append(c.results, data)
            c.resultsMu.Unlock()

            // 深さ制限チェック
            if job.Depth >= c.config.MaxDepth {
                continue
            }

            // リンクを処理
            for _, link := range parser.FilterLinks(data.Links) {
                normalized, err := NormalizeURL(link, job.URL)
                if err != nil {
                    continue
                }

                // 訪問済みチェック
                if !c.urlManager.IsVisited(normalized) {
                    c.urlManager.MarkVisited(normalized)

                    wg.Add(1)
                    go func(url string, depth int) {
                        defer wg.Done()
                        select {
                        case jobs <- CrawlJob{URL: url, Depth: depth + 1}:
                        case <-ctx.Done():
                        }
                    }(normalized, job.Depth)
                }
            }
        }
    }
}

// monitor monitors crawling progress
func (c *Crawler) monitor(ctx context.Context, jobs <-chan CrawlJob, wg *sync.WaitGroup) {
    ticker := time.NewTicker(5 * time.Second)
    defer ticker.Stop()

    for {
        select {
        case <-ticker.C:
            c.resultsMu.Lock()
            resultCount := len(c.results)
            c.resultsMu.Unlock()

            log.Printf("Progress: %d pages crawled", resultCount)
        case <-ctx.Done():
            return
        }
    }
}

// Results returns crawled results
func (c *Crawler) Results() []*parser.PageData {
    c.resultsMu.Lock()
    defer c.resultsMu.Unlock()
    return c.results
}
```

**cmd/crawler/main.go**:

```go
package main

import (
    "context"
    "encoding/json"
    "flag"
    "fmt"
    "log"
    "os"
    "os/signal"
    "time"

    "github.com/yourname/web-crawler/internal/crawler"
)

func main() {
    // コマンドラインフラグ
    startURL := flag.String("url", "", "Start URL to crawl")
    maxDepth := flag.Int("depth", 2, "Maximum crawl depth")
    maxWorkers := flag.Int("workers", 5, "Number of concurrent workers")
    rateLimit := flag.Int("rate", 5, "Requests per second")
    maxPages := flag.Int("max-pages", 100, "Maximum pages to crawl")
    output := flag.String("output", "results.json", "Output file")

    flag.Parse()

    if *startURL == "" {
        log.Fatal("Start URL is required")
    }

    // クローラー設定
    config := crawler.Config{
        MaxDepth:   *maxDepth,
        MaxWorkers: *maxWorkers,
        RateLimit:  *rateLimit,
        MaxPages:   *maxPages,
        StartURL:   *startURL,
    }

    // クローラーを作成
    c := crawler.NewCrawler(config)

    // コンテキストとシグナル処理
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    // Ctrl+Cのハンドリング
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt)

    go func() {
        <-sigChan
        log.Println("\nReceived interrupt signal, shutting down...")
        cancel()
    }()

    // タイムアウト設定
    ctx, cancel = context.WithTimeout(ctx, 5*time.Minute)
    defer cancel()

    // クローリング開始
    log.Printf("Starting crawler: %s", *startURL)

    go func() {
        if err := c.Crawl(ctx); err != nil {
            log.Printf("Crawl error: %v", err)
        }
    }()

    // 完了を待つ
    <-ctx.Done()

    // 結果を保存
    results := c.Results()
    log.Printf("Crawled %d pages", len(results))

    if err := saveResults(*output, results); err != nil {
        log.Fatalf("Failed to save results: %v", err)
    }

    log.Printf("Results saved to %s", *output)
}

func saveResults(filename string, results interface{}) error {
    file, err := os.Create(filename)
    if err != nil {
        return err
    }
    defer file.Close()

    encoder := json.NewEncoder(file)
    encoder.SetIndent("", "  ")

    return encoder.Encode(results)
}
```

**使い方**:

```bash
# ビルド
go build -o crawler cmd/crawler/main.go

# 実行
./crawler -url https://example.com -depth 2 -workers 10 -rate 10 -max-pages 50 -output results.json
```

---

## 📚 オプションB: CLIデプロイ自動化ツール

### プロジェクト概要

SSH経由でリモートサーバーにアプリケーションをデプロイするCLIツール。

**機能**:

- 設定ファイルからデプロイ先管理
- Git pullによるコード更新
- ビルドとデプロイの自動化
- systemdサービスの再起動
- ロールバック機能
- マルチサーバー対応（並行デプロイ）

**学習ポイント**:

- SSH接続の実装
- コマンド実行の自動化
- 並行処理とエラーハンドリング
- CLIツール設計

---

## 📚 オプションC: gRPCマイクロサービス

### プロジェクト概要

gRPCを使った分散システム。

**サービス構成**:

- User Service（ユーザー管理）
- Product Service（商品管理）
- Order Service（注文管理）
- API Gateway（HTTPからgRPCへの変換）

**学習ポイント**:

- Protocol Buffers
- gRPCサーバー・クライアント実装
- サービス間通信
- エラーハンドリングとリトライ
- インターセプター（ミドルウェア）

**プロジェクト構造**:

```
grpc-microservices/
├── proto/
│   ├── user.proto
│   ├── product.proto
│   └── order.proto
├── services/
│   ├── user/
│   ├── product/
│   └── order/
├── gateway/
└── pkg/
    └── interceptor/
```

**proto/user.proto**:

```protobuf
syntax = "proto3";

package user;

option go_package = "github.com/yourname/grpc-microservices/proto/user";

service UserService {
    rpc CreateUser (CreateUserRequest) returns (User);
    rpc GetUser (GetUserRequest) returns (User);
    rpc ListUsers (ListUsersRequest) returns (ListUsersResponse);
}

message User {
    int32 id = 1;
    string username = 2;
    string email = 3;
    string created_at = 4;
}

message CreateUserRequest {
    string username = 1;
    string email = 2;
    string password = 3;
}

message GetUserRequest {
    int32 id = 1;
}

message ListUsersRequest {
    int32 page = 1;
    int32 page_size = 2;
}

message ListUsersResponse {
    repeated User users = 1;
    int32 total = 2;
}
```

**生成コマンド**:

```bash
# Protocol Buffersコンパイラをインストール
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# コード生成
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/user.proto
```

---

## 📚 オプションD: WebSocketチャットアプリ

### プロジェクト概要

リアルタイムチャットアプリケーション。

**機能**:

- リアルタイムメッセージング
- ルーム機能
- ユーザーオンライン状態表示
- メッセージ履歴
- ファイル共有

**学習ポイント**:

- WebSocket通信
- ブロードキャスト実装
- 接続管理
- リアルタイム処理

**プロジェクト構造**:

```
chat-app/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── hub/
│   │   └── hub.go
│   ├── client/
│   │   └── client.go
│   ├── room/
│   │   └── room.go
│   └── handler/
│       └── websocket.go
└── web/
    ├── index.html
    └── app.js
```

**internal/hub/hub.go**:

```go
package hub

import (
    "log"
    "sync"
)

// Message represents a chat message
type Message struct {
    RoomID string
    UserID string
    Content string
}

// Hub maintains active clients and broadcasts messages
type Hub struct {
    clients    map[*Client]bool
    broadcast  chan Message
    register   chan *Client
    unregister chan *Client
    rooms      map[string]*Room
    mu         sync.RWMutex
}

// NewHub creates a new Hub
func NewHub() *Hub {
    return &Hub{
        clients:    make(map[*Client]bool),
        broadcast:  make(chan Message),
        register:   make(chan *Client),
        unregister: make(chan *Client),
        rooms:      make(map[string]*Room),
    }
}

// Run starts the hub
func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.mu.Lock()
            h.clients[client] = true
            h.mu.Unlock()
            log.Printf("Client registered: %s", client.ID)

        case client := <-h.unregister:
            h.mu.Lock()
            if _, ok := h.clients[client]; ok {
                delete(h.clients, client)
                close(client.send)
                log.Printf("Client unregistered: %s", client.ID)
            }
            h.mu.Unlock()

        case message := <-h.broadcast:
            h.broadcastToRoom(message)
        }
    }
}

// broadcastToRoom sends message to all clients in a room
func (h *Hub) broadcastToRoom(message Message) {
    h.mu.RLock()
    defer h.mu.RUnlock()

    for client := range h.clients {
        if client.RoomID == message.RoomID {
            select {
            case client.send <- message:
            default:
                close(client.send)
                delete(h.clients, client)
            }
        }
    }
}
```

---

## 🎓 フェーズ4完了チェックリスト

- [ ] 選択したプロジェクトを完成させた
- [ ] 並行処理を効果的に活用できる
- [ ] コンテキストによる制御ができる
- [ ] エラーハンドリングが適切にできる
- [ ] パフォーマンスを考慮した実装ができる
- [ ] テストとドキュメントが整備されている
- [ ] デプロイ可能な状態にできる

---

## 🚀 次のステップ

### 継続的な学習

1. **Goの最新機能をキャッチアップ**
   - Go公式ブログを定期的に読む
   - リリースノートを確認する

2. **オープンソースへの貢献**
   - GitHubでGoプロジェクトを探す
   - イシューやプルリクエストを送る

3. **実務経験を積む**
   - 個人プロジェクトを公開する
   - 業務でGoを使う機会を作る

4. **コミュニティ参加**
   - Go Meetupに参加する
   - 技術ブログを書く

### 推奨書籍・リソース

- **公式ドキュメント**: https://go.dev/doc/
- **Effective Go**: https://go.dev/doc/effective_go
- **Go by Example**: https://gobyexample.com/
- **Awesome Go**: https://github.com/avelino/awesome-go

---

**おめでとうございます！ Go言語の学習ルートを完走しました！ 🎉**
