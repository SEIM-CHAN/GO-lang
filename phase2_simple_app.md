# フェーズ2: 簡単なアプリケーション開発

## 📌 このフェーズの目標

フェーズ1で学習した知識を統合し、実用的なコマンドラインアプリケーションを作成する。実務で使えるコーディングパターンとベストプラクティスを習得する。

**推奨学習期間**: 2-3週間  
**前提知識**: フェーズ1の内容をすべて完了していること

---

## 🎯 このフェーズで作成するアプリケーション

1. **TODOアプリ（CLI版）** - CRUD操作の実装
2. **ログ解析ツール** - ファイル処理とデータ集計
3. **データ変換ツール** - JSON/CSV変換

---

## 📚 学習内容

### Week 1: プロジェクト設計とTODOアプリ

#### 1.1 プロジェクト構成のベストプラクティス (Day 1)

**推奨ディレクトリ構造**:

```
todo-app/
├── go.mod
├── go.sum
├── main.go              # エントリーポイント
├── README.md
├── cmd/                 # コマンド実装
│   ├── add.go
│   ├── list.go
│   ├── complete.go
│   └── delete.go
├── internal/            # 内部パッケージ（外部から使用不可）
│   ├── todo/
│   │   ├── todo.go      # TODOの定義
│   │   └── todo_test.go
│   └── storage/
│       ├── storage.go   # データ永続化
│       └── storage_test.go
└── testdata/            # テストデータ
    └── todos.json
```

**学習ポイント**:

- `internal/`ディレクトリの特別な意味
- パッケージの責務分離
- テスタビリティを考慮した設計

**ハンズオン: プロジェクトの初期化**

```bash
# プロジェクトディレクトリを作成
mkdir todo-app
cd todo-app

# Go Modulesを初期化
go mod init github.com/yourname/todo-app

# ディレクトリ構造を作成
mkdir -p cmd internal/todo internal/storage testdata

# READMEを作成
echo "# TODO App" > README.md
```

---

#### 1.2 TODOアプリの設計 (Day 2)

**要件定義**:

- TODOの追加
- TODO一覧の表示
- TODOの完了マーク
- TODOの削除
- データの永続化（JSON形式）

**データモデルの設計**:

**internal/todo/todo.go**:

```go
package todo

import (
    "fmt"
    "time"
)

// TODO represents a single todo item
type TODO struct {
    ID          int       `json:"id"`
    Title       string    `json:"title"`
    Description string    `json:"description,omitempty"`
    Completed   bool      `json:"completed"`
    CreatedAt   time.Time `json:"created_at"`
    CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// NewTODO creates a new TODO item
func NewTODO(id int, title, description string) *TODO {
    return &TODO{
        ID:          id,
        Title:       title,
        Description: description,
        Completed:   false,
        CreatedAt:   time.Now(),
    }
}

// Complete marks the TODO as completed
func (t *TODO) Complete() {
    t.Completed = true
    now := time.Now()
    t.CompletedAt = &now
}

// String returns a string representation of the TODO
func (t *TODO) String() string {
    status := "[ ]"
    if t.Completed {
        status = "[✓]"
    }
    return fmt.Sprintf("%s %d: %s", status, t.ID, t.Title)
}

// Validate checks if the TODO is valid
func (t *TODO) Validate() error {
    if t.Title == "" {
        return fmt.Errorf("タイトルは必須です")
    }
    if len(t.Title) > 100 {
        return fmt.Errorf("タイトルは100文字以内にしてください")
    }
    return nil
}
```

**internal/todo/todo_test.go**:

```go
package todo

import (
    "testing"
    "time"
)

func TestNewTODO(t *testing.T) {
    todo := NewTODO(1, "買い物", "牛乳を買う")

    if todo.ID != 1 {
        t.Errorf("expected ID 1, got %d", todo.ID)
    }

    if todo.Title != "買い物" {
        t.Errorf("expected title '買い物', got '%s'", todo.Title)
    }

    if todo.Completed {
        t.Error("new TODO should not be completed")
    }
}

func TestTODO_Complete(t *testing.T) {
    todo := NewTODO(1, "テスト", "")

    if todo.Completed {
        t.Error("new TODO should not be completed")
    }

    todo.Complete()

    if !todo.Completed {
        t.Error("TODO should be completed")
    }

    if todo.CompletedAt == nil {
        t.Error("CompletedAt should be set")
    }
}

func TestTODO_Validate(t *testing.T) {
    tests := []struct {
        name    string
        todo    *TODO
        wantErr bool
    }{
        {
            name:    "valid todo",
            todo:    NewTODO(1, "有効なTODO", ""),
            wantErr: false,
        },
        {
            name:    "empty title",
            todo:    &TODO{ID: 1, Title: "", CreatedAt: time.Now()},
            wantErr: true,
        },
        {
            name:    "too long title",
            todo:    &TODO{ID: 1, Title: string(make([]byte, 101)), CreatedAt: time.Now()},
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.todo.Validate()
            if (err != nil) != tt.wantErr {
                t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

---

#### 1.3 ストレージ層の実装 (Day 3-4)

**internal/storage/storage.go**:

```go
package storage

import (
    "encoding/json"
    "fmt"
    "os"
    "sync"

    "github.com/yourname/todo-app/internal/todo"
)

// Storage represents the storage interface
type Storage interface {
    Load() ([]*todo.TODO, error)
    Save(todos []*todo.TODO) error
}

// FileStorage implements Storage using JSON file
type FileStorage struct {
    filepath string
    mu       sync.RWMutex
}

// NewFileStorage creates a new FileStorage
func NewFileStorage(filepath string) *FileStorage {
    return &FileStorage{
        filepath: filepath,
    }
}

// Load reads todos from the file
func (fs *FileStorage) Load() ([]*todo.TODO, error) {
    fs.mu.RLock()
    defer fs.mu.RUnlock()

    // ファイルが存在しない場合は空のスライスを返す
    if _, err := os.Stat(fs.filepath); os.IsNotExist(err) {
        return []*todo.TODO{}, nil
    }

    data, err := os.ReadFile(fs.filepath)
    if err != nil {
        return nil, fmt.Errorf("failed to read file: %w", err)
    }

    var todos []*todo.TODO
    if err := json.Unmarshal(data, &todos); err != nil {
        return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
    }

    return todos, nil
}

// Save writes todos to the file
func (fs *FileStorage) Save(todos []*todo.TODO) error {
    fs.mu.Lock()
    defer fs.mu.Unlock()

    data, err := json.MarshalIndent(todos, "", "  ")
    if err != nil {
        return fmt.Errorf("failed to marshal JSON: %w", err)
    }

    if err := os.WriteFile(fs.filepath, data, 0644); err != nil {
        return fmt.Errorf("failed to write file: %w", err)
    }

    return nil
}
```

**internal/storage/storage_test.go**:

```go
package storage

import (
    "os"
    "path/filepath"
    "testing"
    "time"

    "github.com/yourname/todo-app/internal/todo"
)

func TestFileStorage_SaveAndLoad(t *testing.T) {
    // 一時ファイルを作成
    tmpDir := t.TempDir()
    testFile := filepath.Join(tmpDir, "test_todos.json")

    storage := NewFileStorage(testFile)

    // テストデータ
    todos := []*todo.TODO{
        {
            ID:        1,
            Title:     "テスト1",
            Completed: false,
            CreatedAt: time.Now(),
        },
        {
            ID:        2,
            Title:     "テスト2",
            Completed: true,
            CreatedAt: time.Now(),
        },
    }

    // 保存
    if err := storage.Save(todos); err != nil {
        t.Fatalf("Save failed: %v", err)
    }

    // ファイルが存在することを確認
    if _, err := os.Stat(testFile); os.IsNotExist(err) {
        t.Fatal("file was not created")
    }

    // 読み込み
    loaded, err := storage.Load()
    if err != nil {
        t.Fatalf("Load failed: %v", err)
    }

    // 検証
    if len(loaded) != len(todos) {
        t.Errorf("expected %d todos, got %d", len(todos), len(loaded))
    }

    for i, td := range todos {
        if loaded[i].ID != td.ID {
            t.Errorf("expected ID %d, got %d", td.ID, loaded[i].ID)
        }
        if loaded[i].Title != td.Title {
            t.Errorf("expected title %s, got %s", td.Title, loaded[i].Title)
        }
    }
}

func TestFileStorage_LoadNonExistentFile(t *testing.T) {
    storage := NewFileStorage("/nonexistent/path/todos.json")

    todos, err := storage.Load()
    if err != nil {
        t.Fatalf("Load should not fail for non-existent file: %v", err)
    }

    if len(todos) != 0 {
        t.Errorf("expected empty slice, got %d todos", len(todos))
    }
}
```

---

#### 1.4 TODO管理ロジックの実装 (Day 5-6)

**internal/todo/manager.go**:

```go
package todo

import (
    "fmt"
    "sort"
)

// Manager manages TODO items
type Manager struct {
    todos   []*TODO
    storage Storage
}

// Storage interface for data persistence
type Storage interface {
    Load() ([]*TODO, error)
    Save(todos []*TODO) error
}

// NewManager creates a new Manager
func NewManager(storage Storage) (*Manager, error) {
    m := &Manager{
        storage: storage,
        todos:   []*TODO{},
    }

    // ストレージからTODOを読み込む
    if err := m.Load(); err != nil {
        return nil, err
    }

    return m, nil
}

// Add adds a new TODO
func (m *Manager) Add(title, description string) (*TODO, error) {
    id := m.nextID()
    todo := NewTODO(id, title, description)

    if err := todo.Validate(); err != nil {
        return nil, err
    }

    m.todos = append(m.todos, todo)

    if err := m.Save(); err != nil {
        return nil, fmt.Errorf("failed to save: %w", err)
    }

    return todo, nil
}

// List returns all todos
func (m *Manager) List() []*TODO {
    // ソートして返す
    sorted := make([]*TODO, len(m.todos))
    copy(sorted, m.todos)

    sort.Slice(sorted, func(i, j int) bool {
        return sorted[i].ID < sorted[j].ID
    })

    return sorted
}

// ListPending returns uncompleted todos
func (m *Manager) ListPending() []*TODO {
    var pending []*TODO
    for _, todo := range m.todos {
        if !todo.Completed {
            pending = append(pending, todo)
        }
    }
    return pending
}

// ListCompleted returns completed todos
func (m *Manager) ListCompleted() []*TODO {
    var completed []*TODO
    for _, todo := range m.todos {
        if todo.Completed {
            completed = append(completed, todo)
        }
    }
    return completed
}

// Get returns a TODO by ID
func (m *Manager) Get(id int) (*TODO, error) {
    for _, todo := range m.todos {
        if todo.ID == id {
            return todo, nil
        }
    }
    return nil, fmt.Errorf("TODO with ID %d not found", id)
}

// Complete marks a TODO as completed
func (m *Manager) Complete(id int) error {
    todo, err := m.Get(id)
    if err != nil {
        return err
    }

    todo.Complete()

    if err := m.Save(); err != nil {
        return fmt.Errorf("failed to save: %w", err)
    }

    return nil
}

// Delete removes a TODO by ID
func (m *Manager) Delete(id int) error {
    index := -1
    for i, todo := range m.todos {
        if todo.ID == id {
            index = i
            break
        }
    }

    if index == -1 {
        return fmt.Errorf("TODO with ID %d not found", id)
    }

    m.todos = append(m.todos[:index], m.todos[index+1:]...)

    if err := m.Save(); err != nil {
        return fmt.Errorf("failed to save: %w", err)
    }

    return nil
}

// Load loads todos from storage
func (m *Manager) Load() error {
    todos, err := m.storage.Load()
    if err != nil {
        return err
    }
    m.todos = todos
    return nil
}

// Save saves todos to storage
func (m *Manager) Save() error {
    return m.storage.Save(m.todos)
}

// nextID returns the next available ID
func (m *Manager) nextID() int {
    maxID := 0
    for _, todo := range m.todos {
        if todo.ID > maxID {
            maxID = todo.ID
        }
    }
    return maxID + 1
}
```

---

#### 1.5 CLIコマンドの実装 (Day 7-8)

**main.go**:

```go
package main

import (
    "flag"
    "fmt"
    "os"
    "path/filepath"

    "github.com/yourname/todo-app/internal/storage"
    "github.com/yourname/todo-app/internal/todo"
)

const (
    dataFile = "todos.json"
)

func main() {
    // ホームディレクトリにデータファイルを配置
    homeDir, err := os.UserHomeDir()
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }

    dataPath := filepath.Join(homeDir, ".todo", dataFile)

    // .todoディレクトリを作成
    if err := os.MkdirAll(filepath.Dir(dataPath), 0755); err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }

    // Storageとmanagerの初期化
    st := storage.NewFileStorage(dataPath)
    manager, err := todo.NewManager(st)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }

    // サブコマンドの定義
    if len(os.Args) < 2 {
        printUsage()
        os.Exit(1)
    }

    switch os.Args[1] {
    case "add":
        addCommand(manager, os.Args[2:])
    case "list":
        listCommand(manager, os.Args[2:])
    case "complete":
        completeCommand(manager, os.Args[2:])
    case "delete":
        deleteCommand(manager, os.Args[2:])
    default:
        fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
        printUsage()
        os.Exit(1)
    }
}

func printUsage() {
    fmt.Println("TODO Application")
    fmt.Println("\nUsage:")
    fmt.Println("  todo add <title> [description]    - Add a new TODO")
    fmt.Println("  todo list [--all|--pending|--completed] - List TODOs")
    fmt.Println("  todo complete <id>                - Mark TODO as completed")
    fmt.Println("  todo delete <id>                  - Delete a TODO")
}

func addCommand(m *todo.Manager, args []string) {
    fs := flag.NewFlagSet("add", flag.ExitOnError)
    fs.Parse(args)

    if fs.NArg() < 1 {
        fmt.Fprintln(os.Stderr, "Error: title is required")
        os.Exit(1)
    }

    title := fs.Arg(0)
    description := ""
    if fs.NArg() > 1 {
        description = fs.Arg(1)
    }

    todo, err := m.Add(title, description)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }

    fmt.Printf("Added: %s\n", todo)
}

func listCommand(m *todo.Manager, args []string) {
    fs := flag.NewFlagSet("list", flag.ExitOnError)
    all := fs.Bool("all", false, "Show all todos")
    pending := fs.Bool("pending", false, "Show pending todos only")
    completed := fs.Bool("completed", false, "Show completed todos only")
    fs.Parse(args)

    var todos []*todo.TODO

    switch {
    case *pending:
        todos = m.ListPending()
    case *completed:
        todos = m.ListCompleted()
    default:
        todos = m.List()
    }

    if len(todos) == 0 {
        fmt.Println("No TODOs found")
        return
    }

    for _, t := range todos {
        fmt.Println(t)
        if t.Description != "" {
            fmt.Printf("    %s\n", t.Description)
        }
    }
}

func completeCommand(m *todo.Manager, args []string) {
    fs := flag.NewFlagSet("complete", flag.ExitOnError)
    fs.Parse(args)

    if fs.NArg() < 1 {
        fmt.Fprintln(os.Stderr, "Error: ID is required")
        os.Exit(1)
    }

    var id int
    _, err := fmt.Sscanf(fs.Arg(0), "%d", &id)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: invalid ID: %v\n", err)
        os.Exit(1)
    }

    if err := m.Complete(id); err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }

    fmt.Printf("Completed TODO %d\n", id)
}

func deleteCommand(m *todo.Manager, args []string) {
    fs := flag.NewFlagSet("delete", flag.ExitOnError)
    fs.Parse(args)

    if fs.NArg() < 1 {
        fmt.Fprintln(os.Stderr, "Error: ID is required")
        os.Exit(1)
    }

    var id int
    _, err := fmt.Sscanf(fs.Arg(0), "%d", &id)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: invalid ID: %v\n", err)
        os.Exit(1)
    }

    if err := m.Delete(id); err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }

    fmt.Printf("Deleted TODO %d\n", id)
}
```

**使い方**:

```bash
# ビルド
go build -o todo

# TODOを追加
./todo add "牛乳を買う" "スーパーで"
./todo add "レポートを書く"

# 一覧表示
./todo list

# 完了マーク
./todo complete 1

# 削除
./todo delete 2

# 未完了のみ表示
./todo list --pending
```

---

### Week 2: ログ解析ツール

#### 2.1 ログ解析ツールの設計 (Day 9-10)

**要件**:

- ログファイルを読み込み
- アクセス数、エラー数を集計
- HTTPステータスコード別の統計
- 結果をコンソールに表示

**プロジェクト構造**:

```
log-analyzer/
├── go.mod
├── main.go
├── internal/
│   ├── parser/
│   │   ├── parser.go
│   │   └── parser_test.go
│   └── analyzer/
│       ├── analyzer.go
│       └── analyzer_test.go
└── testdata/
    └── sample.log
```

**internal/parser/parser.go**:

```go
package parser

import (
    "bufio"
    "fmt"
    "os"
    "regexp"
    "strconv"
    "time"
)

// LogEntry represents a parsed log entry
type LogEntry struct {
    Timestamp  time.Time
    Method     string
    Path       string
    StatusCode int
    Size       int
    Duration   float64
}

// Parser parses log files
type Parser struct {
    // Apache Combined Log Format
    pattern *regexp.Regexp
}

// NewParser creates a new Parser
func NewParser() *Parser {
    // 簡略化したログパターン
    // Format: timestamp method path status_code size duration_ms
    pattern := regexp.MustCompile(`(\S+)\s+(\S+)\s+(\S+)\s+(\d+)\s+(\d+)\s+([\d.]+)`)

    return &Parser{
        pattern: pattern,
    }
}

// ParseLine parses a single log line
func (p *Parser) ParseLine(line string) (*LogEntry, error) {
    matches := p.pattern.FindStringSubmatch(line)
    if matches == nil {
        return nil, fmt.Errorf("failed to parse line: %s", line)
    }

    timestamp, _ := time.Parse(time.RFC3339, matches[1])
    statusCode, _ := strconv.Atoi(matches[4])
    size, _ := strconv.Atoi(matches[5])
    duration, _ := strconv.ParseFloat(matches[6], 64)

    return &LogEntry{
        Timestamp:  timestamp,
        Method:     matches[2],
        Path:       matches[3],
        StatusCode: statusCode,
        Size:       size,
        Duration:   duration,
    }, nil
}

// ParseFile parses an entire log file
func (p *Parser) ParseFile(filename string) ([]*LogEntry, error) {
    file, err := os.Open(filename)
    if err != nil {
        return nil, fmt.Errorf("failed to open file: %w", err)
    }
    defer file.Close()

    var entries []*LogEntry
    scanner := bufio.NewScanner(file)

    for scanner.Scan() {
        entry, err := p.ParseLine(scanner.Text())
        if err != nil {
            // エラー行はスキップ
            continue
        }
        entries = append(entries, entry)
    }

    if err := scanner.Err(); err != nil {
        return nil, fmt.Errorf("error reading file: %w", err)
    }

    return entries, nil
}
```

**internal/analyzer/analyzer.go**:

```go
package analyzer

import (
    "fmt"
    "sort"

    "github.com/yourname/log-analyzer/internal/parser"
)

// Stats represents analysis statistics
type Stats struct {
    TotalRequests    int
    SuccessRequests  int
    ErrorRequests    int
    StatusCodeCount  map[int]int
    PathCount        map[string]int
    MethodCount      map[string]int
    AverageDuration  float64
    TotalSize        int64
}

// Analyzer analyzes log entries
type Analyzer struct {
    entries []*parser.LogEntry
}

// NewAnalyzer creates a new Analyzer
func NewAnalyzer(entries []*parser.LogEntry) *Analyzer {
    return &Analyzer{
        entries: entries,
    }
}

// Analyze performs analysis on the log entries
func (a *Analyzer) Analyze() *Stats {
    stats := &Stats{
        StatusCodeCount: make(map[int]int),
        PathCount:       make(map[string]int),
        MethodCount:     make(map[string]int),
    }

    totalDuration := 0.0

    for _, entry := range a.entries {
        stats.TotalRequests++

        // ステータスコード集計
        stats.StatusCodeCount[entry.StatusCode]++

        if entry.StatusCode >= 200 && entry.StatusCode < 400 {
            stats.SuccessRequests++
        } else if entry.StatusCode >= 400 {
            stats.ErrorRequests++
        }

        // パス集計
        stats.PathCount[entry.Path]++

        // メソッド集計
        stats.MethodCount[entry.Method]++

        // サイズ集計
        stats.TotalSize += int64(entry.Size)

        // レスポンス時間集計
        totalDuration += entry.Duration
    }

    if stats.TotalRequests > 0 {
        stats.AverageDuration = totalDuration / float64(stats.TotalRequests)
    }

    return stats
}

// PrintStats prints statistics in a formatted way
func (s *Stats) Print() {
    fmt.Println("=== ログ解析結果 ===")
    fmt.Printf("\n総リクエスト数: %d\n", s.TotalRequests)
    fmt.Printf("成功: %d (%.1f%%)\n", s.SuccessRequests,
        float64(s.SuccessRequests)/float64(s.TotalRequests)*100)
    fmt.Printf("エラー: %d (%.1f%%)\n", s.ErrorRequests,
        float64(s.ErrorRequests)/float64(s.TotalRequests)*100)

    fmt.Println("\n--- HTTPステータスコード ---")
    printMapSorted(s.StatusCodeCount)

    fmt.Println("\n--- HTTPメソッド ---")
    printMapSorted(s.MethodCount)

    fmt.Println("\n--- トップ10パス ---")
    printTopPaths(s.PathCount, 10)

    fmt.Printf("\n平均レスポンス時間: %.2fms\n", s.AverageDuration)
    fmt.Printf("総転送量: %s\n", formatBytes(s.TotalSize))
}

func printMapSorted(m map[string]int) {
    type kv struct {
        Key   string
        Value int
    }

    var sorted []kv
    for k, v := range m {
        sorted = append(sorted, kv{k, v})
    }

    sort.Slice(sorted, func(i, j int) bool {
        return sorted[i].Value > sorted[j].Value
    })

    for _, item := range sorted {
        fmt.Printf("  %s: %d\n", item.Key, item.Value)
    }
}

func printTopPaths(paths map[string]int, top int) {
    type pathCount struct {
        Path  string
        Count int
    }

    var sorted []pathCount
    for path, count := range paths {
        sorted = append(sorted, pathCount{path, count})
    }

    sort.Slice(sorted, func(i, j int) bool {
        return sorted[i].Count > sorted[j].Count
    })

    limit := top
    if len(sorted) < limit {
        limit = len(sorted)
    }

    for i := 0; i < limit; i++ {
        fmt.Printf("  %s: %d回\n", sorted[i].Path, sorted[i].Count)
    }
}

func formatBytes(bytes int64) string {
    const unit = 1024
    if bytes < unit {
        return fmt.Sprintf("%d B", bytes)
    }
    div, exp := int64(unit), 0
    for n := bytes / unit; n >= unit; n /= unit {
        div *= unit
        exp++
    }
    return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
```

---

### Week 3: データ変換ツール

_(簡略版)_

**CSV → JSON 変換ツール**:

```go
package main

import (
    "encoding/csv"
    "encoding/json"
    "os"
)

func main() {
    // CSVを読み込む
    csvFile, _ := os.Open("data.csv")
    defer csvFile.Close()

    reader := csv.NewReader(csvFile)
    records, _ := reader.ReadAll()

    // ヘッダー取得
    headers := records[0]

    // マップのスライスに変換
    var data []map[string]string
    for _, record := range records[1:] {
        item := make(map[string]string)
        for i, header := range headers {
            item[header] = record[i]
        }
        data = append(data, item)
    }

    // JSONに出力
    jsonData, _ := json.MarshalIndent(data, "", "  ")
    os.WriteFile("data.json", jsonData, 0644)
}
```

---

## 🎓 フェーズ2完了チェックリスト

- [ ] プロジェクト構造の設計ができる
- [ ] データの永続化を実装できる
- [ ] エラーハンドリングを適切に行える
- [ ] テストコードを書ける
- [ ] CLIツールを作成できる
- [ ] ファイル処理を実装できる
- [ ] データ変換処理を実装できる

---

**次のステップ**: [phase3_rest_api.md](phase3_rest_api.md) へ進む
