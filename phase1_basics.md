# フェーズ1: Go言語基礎の完全習得

## 📌 このフェーズの目標

Go言語の文法、標準ライブラリ、基本概念を網羅的に理解し、自信を持ってGoのコードを読み書きできるようになる。

**推奨学習期間**: 4-6週間  
**学習スタイル**: ハンズオン形式（すべてのコードをCopilotと共に実際に書く）

---

## 🗓 学習カリキュラム

### Week 1: 環境構築と基本文法

#### 1.1 環境構築とツールチェーン (Day 1)

**学習項目**:

- Go言語のインストール
- GOPATHとGo Modulesの理解
- VSCodeのセットアップ（Go拡張機能）
- 基本的なGoコマンド

**ハンズオン**:

```bash
# Goのバージョン確認
go version

# 新しいモジュールの作成
go mod init github.com/yourname/hello

# Goファイルの実行
go run main.go

# ビルドと実行
go build
./hello
```

**演習1**: Hello Worldプログラムの作成

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go!")
}
```

**確認事項**:

- [ ] Goが正しくインストールされている
- [ ] `go run`、`go build`、`go fmt`が使える
- [ ] VSCodeでGoのコード補完が動作する

---

#### 1.2 変数と基本データ型 (Day 2-3)

**学習項目**:

- 変数宣言の方法（var、:=）
- 基本データ型（int、float、bool、string）
- 型推論と型変換
- 定数の定義（const）
- ゼロ値の概念

**ハンズオン**:

**演習2**: 変数宣言の様々な方法

```go
package main

import "fmt"

func main() {
    // 明示的な型指定
    var age int = 25

    // 型推論
    var name = "太郎"

    // 短縮構文
    city := "東京"

    // 複数変数の宣言
    var x, y int = 1, 2
    a, b := 3, 4

    // 定数
    const Pi = 3.14159

    fmt.Println(age, name, city, x, y, a, b, Pi)
}
```

**演習3**: ゼロ値の理解

```go
package main

import "fmt"

func main() {
    var i int        // 0
    var f float64    // 0.0
    var b bool       // false
    var s string     // ""

    fmt.Printf("int: %v, float64: %v, bool: %v, string: %q\n", i, f, b, s)
}
```

**演習4**: 型変換の実践

```go
package main

import (
    "fmt"
    "strconv"
)

func main() {
    // 数値型の変換
    var i int = 42
    var f float64 = float64(i)
    var u uint = uint(f)

    fmt.Printf("i=%v, f=%v, u=%v\n", i, f, u)

    // 文字列と数値の変換
    str := "100"
    num, err := strconv.Atoi(str)
    if err != nil {
        fmt.Println("変換エラー:", err)
    }
    fmt.Println("変換結果:", num)

    // 数値から文字列
    numStr := strconv.Itoa(42)
    fmt.Printf("Type: %T, Value: %v\n", numStr, numStr)
}
```

**確認事項**:

- [ ] var、:=、constの使い分けができる
- [ ] ゼロ値の概念を理解している
- [ ] 基本的な型変換ができる
- [ ] strconvパッケージの基本的な使い方を知っている

---

#### 1.3 演算子と制御構文 (Day 3-4)

**学習項目**:

- 算術演算子、比較演算子、論理演算子
- if文（条件分岐）
- for文（ループ）
- switch文
- ラベル付きbreak/continue

**ハンズオン**:

**演習5**: 条件分岐の基本

```go
package main

import "fmt"

func main() {
    // if文の基本
    age := 20
    if age >= 20 {
        fmt.Println("成人です")
    } else {
        fmt.Println("未成年です")
    }

    // if文での初期化
    if num := 10; num%2 == 0 {
        fmt.Println(num, "は偶数です")
    }

    // 複数条件
    score := 85
    if score >= 90 {
        fmt.Println("A")
    } else if score >= 80 {
        fmt.Println("B")
    } else if score >= 70 {
        fmt.Println("C")
    } else {
        fmt.Println("D")
    }
}
```

**演習6**: ループの様々な形式

```go
package main

import "fmt"

func main() {
    // 基本的なforループ
    for i := 0; i < 5; i++ {
        fmt.Println(i)
    }

    // while風のforループ
    j := 0
    for j < 5 {
        fmt.Println(j)
        j++
    }

    // 無限ループ
    count := 0
    for {
        count++
        if count > 3 {
            break
        }
        fmt.Println("Count:", count)
    }

    // continueの使用
    for i := 0; i < 10; i++ {
        if i%2 == 0 {
            continue
        }
        fmt.Println("奇数:", i)
    }
}
```

**演習7**: switch文の活用

```go
package main

import (
    "fmt"
    "time"
)

func main() {
    // 基本的なswitch
    day := time.Now().Weekday()
    switch day {
    case time.Saturday, time.Sunday:
        fmt.Println("週末です")
    case time.Monday:
        fmt.Println("月曜日です")
    default:
        fmt.Println("平日です")
    }

    // 条件式を使ったswitch
    hour := time.Now().Hour()
    switch {
    case hour < 12:
        fmt.Println("午前中です")
    case hour < 18:
        fmt.Println("午後です")
    default:
        fmt.Println("夜です")
    }

    // 型switch（後で詳しく学習）
    var i interface{} = "hello"
    switch v := i.(type) {
    case int:
        fmt.Println("整数:", v)
    case string:
        fmt.Println("文字列:", v)
    default:
        fmt.Println("不明な型")
    }
}
```

**確認事項**:

- [ ] if文の初期化構文を理解している
- [ ] forループの3つの形式を使い分けられる
- [ ] switch文でのfallthroughの挙動を理解している
- [ ] break、continueの使い方を理解している

---

#### 1.4 関数 (Day 5-6)

**学習項目**:

- 関数の定義と呼び出し
- 複数の戻り値
- 名前付き戻り値
- 可変長引数
- 無名関数とクロージャ
- deferの仕組み

**ハンズオン**:

**演習8**: 関数の基本

```go
package main

import "fmt"

// 基本的な関数
func add(x int, y int) int {
    return x + y
}

// 同じ型の引数をまとめる
func multiply(x, y int) int {
    return x * y
}

// 複数の戻り値
func divide(x, y float64) (float64, error) {
    if y == 0 {
        return 0, fmt.Errorf("ゼロ除算エラー")
    }
    return x / y, nil
}

// 名前付き戻り値
func swap(x, y string) (first, second string) {
    first = y
    second = x
    return // naked return
}

func main() {
    fmt.Println("加算:", add(3, 5))
    fmt.Println("乗算:", multiply(4, 6))

    result, err := divide(10, 2)
    if err != nil {
        fmt.Println("エラー:", err)
    } else {
        fmt.Println("除算:", result)
    }

    a, b := swap("hello", "world")
    fmt.Println(a, b)
}
```

**演習9**: 可変長引数

```go
package main

import "fmt"

// 可変長引数
func sum(nums ...int) int {
    total := 0
    for _, num := range nums {
        total += num
    }
    return total
}

// 可変長引数と通常引数の組み合わせ
func average(name string, scores ...float64) float64 {
    if len(scores) == 0 {
        return 0
    }

    total := 0.0
    for _, score := range scores {
        total += score
    }

    avg := total / float64(len(scores))
    fmt.Printf("%sの平均点: %.2f\n", name, avg)
    return avg
}

func main() {
    fmt.Println("合計:", sum(1, 2, 3, 4, 5))
    fmt.Println("合計:", sum(10, 20))

    // スライスを展開して渡す
    numbers := []int{1, 2, 3, 4, 5}
    fmt.Println("合計:", sum(numbers...))

    average("太郎", 80, 90, 75, 88)
}
```

**演習10**: クロージャとdefer

```go
package main

import "fmt"

// クロージャを返す関数
func counter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}

// deferの動作確認
func deferExample() {
    defer fmt.Println("1番目のdefer")
    defer fmt.Println("2番目のdefer")
    defer fmt.Println("3番目のdefer")

    fmt.Println("関数の処理")
}

// deferの実用例：リソース管理
func processFile(filename string) error {
    fmt.Println("ファイルを開く:", filename)
    // file, err := os.Open(filename)
    // defer file.Close() // この位置でdeferを使うのが一般的

    defer fmt.Println("ファイルを閉じる")

    fmt.Println("ファイルを処理中...")
    return nil
}

func main() {
    // クロージャ
    c1 := counter()
    c2 := counter()

    fmt.Println("c1:", c1()) // 1
    fmt.Println("c1:", c1()) // 2
    fmt.Println("c2:", c2()) // 1
    fmt.Println("c1:", c1()) // 3

    fmt.Println("\n--- deferの動作 ---")
    deferExample()

    fmt.Println("\n--- リソース管理 ---")
    processFile("test.txt")
}
```

**演習11**: 高階関数の実装

```go
package main

import "fmt"

// 関数を引数として受け取る
func apply(nums []int, f func(int) int) []int {
    result := make([]int, len(nums))
    for i, v := range nums {
        result[i] = f(v)
    }
    return result
}

// フィルター関数
func filter(nums []int, predicate func(int) bool) []int {
    result := []int{}
    for _, v := range nums {
        if predicate(v) {
            result = append(result, v)
        }
    }
    return result
}

func main() {
    numbers := []int{1, 2, 3, 4, 5}

    // 各要素を2倍にする
    doubled := apply(numbers, func(x int) int {
        return x * 2
    })
    fmt.Println("2倍:", doubled)

    // 偶数だけをフィルター
    evens := filter(numbers, func(x int) bool {
        return x%2 == 0
    })
    fmt.Println("偶数:", evens)
}
```

**確認事項**:

- [ ] 複数の戻り値を使ったエラーハンドリングができる
- [ ] 可変長引数の関数を定義できる
- [ ] クロージャの仕組みを理解している
- [ ] deferの実行順序とユースケースを理解している
- [ ] 高階関数を実装できる

---

### Week 2: データ構造

#### 2.1 配列とスライス (Day 7-9)

**学習項目**:

- 配列の宣言と初期化
- スライスの概念と内部構造
- スライスの操作（append、copy、切り出し）
- len()とcap()の違い
- スライスのメモリ管理

**ハンズオン**:

**演習12**: 配列の基本

```go
package main

import "fmt"

func main() {
    // 配列の宣言
    var arr1 [5]int
    fmt.Println("ゼロ値の配列:", arr1)

    // 初期化付き宣言
    arr2 := [5]int{1, 2, 3, 4, 5}
    fmt.Println("初期化配列:", arr2)

    // サイズ自動推論
    arr3 := [...]int{10, 20, 30}
    fmt.Println("自動サイズ配列:", arr3)

    // 特定のインデックスのみ初期化
    arr4 := [5]int{0: 100, 4: 500}
    fmt.Println("部分初期化:", arr4)

    // 配列のイテレーション
    for i, v := range arr2 {
        fmt.Printf("arr2[%d] = %d\n", i, v)
    }

    // 配列は値型
    arr5 := arr2
    arr5[0] = 999
    fmt.Println("元の配列:", arr2)
    fmt.Println("コピー配列:", arr5)
}
```

**演習13**: スライスの詳細

```go
package main

import "fmt"

func main() {
    // スライスの作成方法

    // 1. リテラルから
    slice1 := []int{1, 2, 3, 4, 5}
    fmt.Println("slice1:", slice1)

    // 2. makeを使用
    slice2 := make([]int, 5)      // len=5, cap=5
    slice3 := make([]int, 3, 10)  // len=3, cap=10
    fmt.Printf("slice2: len=%d, cap=%d, %v\n", len(slice2), cap(slice2), slice2)
    fmt.Printf("slice3: len=%d, cap=%d, %v\n", len(slice3), cap(slice3), slice3)

    // 3. 配列からスライス
    arr := [5]int{1, 2, 3, 4, 5}
    slice4 := arr[1:4]  // インデックス1から3まで
    fmt.Println("slice4:", slice4)

    // スライスは参照型
    slice5 := slice1
    slice5[0] = 999
    fmt.Println("元のスライス:", slice1)
    fmt.Println("参照スライス:", slice5)
}
```

**演習14**: スライスの操作

```go
package main

import "fmt"

func main() {
    // append操作
    var s []int
    fmt.Printf("初期状態: len=%d, cap=%d, %v\n", len(s), cap(s), s)

    s = append(s, 1)
    fmt.Printf("要素1追加: len=%d, cap=%d, %v\n", len(s), cap(s), s)

    s = append(s, 2, 3, 4)
    fmt.Printf("複数追加: len=%d, cap=%d, %v\n", len(s), cap(s), s)

    // 別のスライスを展開して追加
    s2 := []int{5, 6, 7}
    s = append(s, s2...)
    fmt.Printf("スライス追加: len=%d, cap=%d, %v\n", len(s), cap(s), s)

    // スライスのコピー
    dest := make([]int, len(s))
    n := copy(dest, s)
    fmt.Printf("%d個の要素をコピー: %v\n", n, dest)

    // スライスの切り出し
    fmt.Println("s[2:5]:", s[2:5])
    fmt.Println("s[:3]:", s[:3])
    fmt.Println("s[4:]:", s[4:])
    fmt.Println("s[:]:", s[:])
}
```

**演習15**: スライスのメモリと容量管理

```go
package main

import "fmt"

func main() {
    // 容量の拡張を追跡
    s := make([]int, 0, 1)

    for i := 0; i < 20; i++ {
        oldCap := cap(s)
        s = append(s, i)
        newCap := cap(s)

        if oldCap != newCap {
            fmt.Printf("要素%d追加時: cap %d -> %d\n", i, oldCap, newCap)
        }
    }

    // メモリ効率的なスライスの作成
    fmt.Println("\n--- 効率的なスライス作成 ---")

    // 悪い例：何度も再割り当てが発生
    var bad []int
    for i := 0; i < 1000; i++ {
        bad = append(bad, i)
    }

    // 良い例：必要な容量を事前に確保
    good := make([]int, 0, 1000)
    for i := 0; i < 1000; i++ {
        good = append(good, i)
    }

    fmt.Println("効率的な方法では再割り当てが発生しない")
}
```

**演習16**: スライスの実践パターン

```go
package main

import "fmt"

func main() {
    // スライスから要素を削除
    s := []int{1, 2, 3, 4, 5}

    // インデックス2の要素を削除（順序を保持）
    index := 2
    s = append(s[:index], s[index+1:]...)
    fmt.Println("削除後（順序保持）:", s)

    // インデックス1の要素を削除（順序を保持しない高速版）
    s = []int{1, 2, 3, 4, 5}
    index = 1
    s[index] = s[len(s)-1]
    s = s[:len(s)-1]
    fmt.Println("削除後（高速）:", s)

    // スライスの挿入
    s = []int{1, 2, 3, 4, 5}
    index = 2
    value := 99
    s = append(s[:index], append([]int{value}, s[index:]...)...)
    fmt.Println("挿入後:", s)

    // スライスのフィルタリング
    s = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
    filtered := s[:0]
    for _, v := range s {
        if v%2 == 0 {
            filtered = append(filtered, v)
        }
    }
    fmt.Println("偶数のみ:", filtered)
}
```

**確認事項**:

- [ ] 配列とスライスの違いを説明できる
- [ ] len()とcap()の違いを理解している
- [ ] appendがどのように容量を拡張するか理解している
- [ ] スライスの切り出しが元のスライスを共有することを理解している
- [ ] 効率的なスライスの操作方法を知っている

---

#### 2.2 マップ (Day 10-11)

**学習項目**:

- マップの宣言と初期化
- マップの操作（追加、取得、削除）
- 存在確認イディオム
- マップのイテレーション
- マップの注意点（nil map、並行アクセス）

**ハンズオン**:

**演習17**: マップの基本操作

```go
package main

import "fmt"

func main() {
    // マップの作成方法

    // 1. makeを使用
    m1 := make(map[string]int)
    m1["apple"] = 100
    m1["banana"] = 200
    fmt.Println("m1:", m1)

    // 2. リテラルで初期化
    m2 := map[string]int{
        "apple":  100,
        "banana": 200,
        "orange": 300,
    }
    fmt.Println("m2:", m2)

    // 値の取得
    price := m2["apple"]
    fmt.Println("appleの価格:", price)

    // 存在しないキーへのアクセス
    price = m2["grape"] // ゼロ値が返る
    fmt.Println("grapeの価格:", price)

    // 存在確認イディオム
    price, exists := m2["grape"]
    if exists {
        fmt.Println("grapeの価格:", price)
    } else {
        fmt.Println("grapeは存在しません")
    }

    // 値の更新
    m2["apple"] = 150
    fmt.Println("更新後:", m2)

    // 値の削除
    delete(m2, "banana")
    fmt.Println("削除後:", m2)

    // マップのサイズ
    fmt.Println("要素数:", len(m2))
}
```

**演習18**: マップのイテレーション

```go
package main

import (
    "fmt"
    "sort"
)

func main() {
    scores := map[string]int{
        "太郎": 85,
        "花子": 92,
        "次郎": 78,
        "美咲": 88,
    }

    // マップのイテレーション（順序は保証されない）
    fmt.Println("--- 全員のスコア ---")
    for name, score := range scores {
        fmt.Printf("%s: %d点\n", name, score)
    }

    // キーだけを取得
    fmt.Println("\n--- 名前のみ ---")
    for name := range scores {
        fmt.Println(name)
    }

    // ソートされた順序で表示
    fmt.Println("\n--- ソート済み ---")
    names := make([]string, 0, len(scores))
    for name := range scores {
        names = append(names, name)
    }
    sort.Strings(names)

    for _, name := range names {
        fmt.Printf("%s: %d点\n", name, scores[name])
    }
}
```

**演習19**: マップの応用パターン

```go
package main

import "fmt"

func main() {
    // マップのマップ（ネスト）
    countries := map[string]map[string]int{
        "日本": {
            "東京":   1400,
            "大阪":   880,
            "名古屋": 230,
        },
        "アメリカ": {
            "ニューヨーク": 850,
            "ロサンゼルス": 400,
        },
    }

    fmt.Println("東京の人口:", countries["日本"]["東京"], "万人")

    // マップとスライスの組み合わせ
    groupedData := map[string][]int{
        "偶数": {2, 4, 6, 8, 10},
        "奇数": {1, 3, 5, 7, 9},
    }

    fmt.Println("偶数リスト:", groupedData["偶数"])

    // 文字カウント
    text := "hello world"
    charCount := make(map[rune]int)

    for _, char := range text {
        charCount[char]++
    }

    fmt.Println("\n--- 文字出現回数 ---")
    for char, count := range charCount {
        fmt.Printf("'%c': %d回\n", char, count)
    }
}
```

**演習20**: Nil mapの注意点

```go
package main

import "fmt"

func main() {
    // nil mapへの書き込みはパニックを引き起こす
    var m1 map[string]int
    fmt.Println("m1 == nil:", m1 == nil)

    // 読み込みは可能（ゼロ値が返る）
    value := m1["key"]
    fmt.Println("nil mapから読み込み:", value)

    // 書き込みはパニック（コメントアウトを外すとクラッシュ）
    // m1["key"] = 100 // panic: assignment to entry in nil map

    // 正しい初期化
    m2 := make(map[string]int)
    m2["key"] = 100
    fmt.Println("正しく初期化:", m2)

    // マップの値をクリア
    for k := range m2 {
        delete(m2, k)
    }
    fmt.Println("クリア後:", m2)
    fmt.Println("m2 == nil:", m2 == nil) // false（空だがnilではない）
}
```

**確認事項**:

- [ ] マップの初期化方法を理解している
- [ ] 存在確認イディオム（ok イディオム）を使える
- [ ] マップのイテレーション順序が保証されないことを理解している
- [ ] nil mapとempty mapの違いを理解している

---

#### 2.3 構造体 (Day 12-14)

**学習項目**:

- 構造体の定義と初期化
- フィールドのエクスポート（大文字/小文字）
- メソッドの定義
- ポインタレシーバーと値レシーバー
- 埋め込み（Embedding）
- 構造体タグ

**ハンズオン**:

**演習21**: 構造体の基本

```go
package main

import "fmt"

// 構造体の定義
type Person struct {
    Name string
    Age  int
    City string
}

// Address構造体
type Address struct {
    Street  string
    City    string
    ZipCode string
}

// ネストした構造体
type Employee struct {
    Person  Person
    Address Address
    Salary  int
}

func main() {
    // 構造体の初期化方法

    // 1. フィールド名を指定
    p1 := Person{
        Name: "太郎",
        Age:  30,
        City: "東京",
    }
    fmt.Println("p1:", p1)

    // 2. フィールド名を省略（順序で指定）
    p2 := Person{"花子", 25, "大阪"}
    fmt.Println("p2:", p2)

    // 3. ゼロ値で初期化
    var p3 Person
    fmt.Println("p3:", p3)

    // 4. 一部のフィールドだけ初期化
    p4 := Person{Name: "次郎"}
    fmt.Println("p4:", p4)

    // フィールドへのアクセス
    fmt.Println("p1の名前:", p1.Name)
    p1.Age = 31
    fmt.Println("更新後のp1:", p1)

    // ネストした構造体
    emp := Employee{
        Person: Person{
            Name: "山田太郎",
            Age:  35,
            City: "東京",
        },
        Address: Address{
            Street:  "渋谷1-1-1",
            City:    "東京",
            ZipCode: "150-0001",
        },
        Salary: 5000000,
    }
    fmt.Println("従業員:", emp)
    fmt.Println("住所:", emp.Address.City)
}
```

**演習22**: メソッドの定義

```go
package main

import (
    "fmt"
    "math"
)

// Circle構造体
type Circle struct {
    Radius float64
}

// Rectangle構造体
type Rectangle struct {
    Width  float64
    Height float64
}

// 値レシーバーのメソッド
func (c Circle) Area() float64 {
    return math.Pi * c.Radius * c.Radius
}

// 値レシーバーのメソッド
func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

// ポインタレシーバーのメソッド（構造体を変更する）
func (c *Circle) Scale(factor float64) {
    c.Radius *= factor
}

// ポインタレシーバーのメソッド
func (r *Rectangle) Scale(factor float64) {
    r.Width *= factor
    r.Height *= factor
}

// メソッドチェーンのための設計
func (r *Rectangle) SetWidth(w float64) *Rectangle {
    r.Width = w
    return r
}

func (r *Rectangle) SetHeight(h float64) *Rectangle {
    r.Height = h
    return r
}

func main() {
    // 円の面積計算
    c := Circle{Radius: 5}
    fmt.Printf("円の面積: %.2f\n", c.Area())

    // 円のスケール変更
    c.Scale(2)
    fmt.Printf("スケール後の円の面積: %.2f\n", c.Area())

    // 長方形の面積計算
    r := Rectangle{Width: 10, Height: 5}
    fmt.Printf("長方形の面積: %.2f\n", r.Area())

    // 長方形のスケール変更
    r.Scale(1.5)
    fmt.Printf("スケール後の長方形の面積: %.2f\n", r.Area())

    // メソッドチェーン
    r2 := &Rectangle{}
    r2.SetWidth(20).SetHeight(10)
    fmt.Printf("メソッドチェーンで設定: %.2f\n", r2.Area())
}
```

**演習23**: ポインタレシーバーと値レシーバーの違い

```go
package main

import "fmt"

type Counter struct {
    Count int
}

// 値レシーバー：元の構造体は変更されない
func (c Counter) IncrementValue() {
    c.Count++
    fmt.Println("値レシーバー内:", c.Count)
}

// ポインタレシーバー：元の構造体が変更される
func (c *Counter) IncrementPointer() {
    c.Count++
    fmt.Println("ポインタレシーバー内:", c.Count)
}

func main() {
    c := Counter{Count: 0}

    fmt.Println("初期値:", c.Count)

    c.IncrementValue()
    fmt.Println("値レシーバー呼び出し後:", c.Count) // 変更されていない

    c.IncrementPointer()
    fmt.Println("ポインタレシーバー呼び出し後:", c.Count) // 変更されている

    // ポインタからも値レシーバーを呼び出せる（Goが自動で解決）
    cp := &Counter{Count: 10}
    cp.IncrementValue()
    fmt.Println("ポインタから値レシーバー:", cp.Count)

    // 値からもポインタレシーバーを呼び出せる
    c.IncrementPointer()
    fmt.Println("値からポインタレシーバー:", c.Count)
}
```

**演習24**: 構造体の埋め込み（Embedding）

```go
package main

import "fmt"

// 基本構造体
type Animal struct {
    Name   string
    Age    int
    Species string
}

// Animalのメソッド
func (a Animal) Speak() {
    fmt.Printf("%sが鳴いています\n", a.Name)
}

func (a Animal) Info() {
    fmt.Printf("名前: %s, 種類: %s, 年齢: %d歳\n", a.Name, a.Species, a.Age)
}

// Animalを埋め込んだDog構造体
type Dog struct {
    Animal // 埋め込み
    Breed  string
}

// Dogの独自メソッド
func (d Dog) Bark() {
    fmt.Println("ワンワン！")
}

// メソッドのオーバーライド
func (d Dog) Speak() {
    fmt.Printf("%sが吠えています: ワンワン！\n", d.Name)
}

// Catも同様に
type Cat struct {
    Animal
    IndoorOnly bool
}

func (c Cat) Meow() {
    fmt.Println("ニャー！")
}

func main() {
    // Dogの作成
    dog := Dog{
        Animal: Animal{
            Name:    "ポチ",
            Age:     3,
            Species: "犬",
        },
        Breed: "柴犬",
    }

    // 埋め込まれたフィールドに直接アクセス可能
    fmt.Println("犬の名前:", dog.Name)
    fmt.Println("犬種:", dog.Breed)

    // 埋め込まれたメソッドを呼び出し
    dog.Info()

    // オーバーライドされたメソッド
    dog.Speak() // Dogのメソッドが呼ばれる

    // Dog独自のメソッド
    dog.Bark()

    // 元のAnimalのメソッドも明示的に呼び出せる
    dog.Animal.Speak()

    fmt.Println()

    // Catの作成
    cat := Cat{
        Animal: Animal{
            Name:    "タマ",
            Age:     2,
            Species: "猫",
        },
        IndoorOnly: true,
    }

    cat.Info()
    cat.Speak() // Animalのメソッドが呼ばれる
    cat.Meow()
}
```

**演習25**: 構造体タグ

```go
package main

import (
    "encoding/json"
    "fmt"
    "reflect"
)

// 構造体タグを使った定義
type User struct {
    ID        int    `json:"id" db:"user_id"`
    Name      string `json:"name" db:"user_name"`
    Email     string `json:"email" db:"user_email"`
    Password  string `json:"-" db:"password"` // JSONには含めない
    IsActive  bool   `json:"is_active,omitempty" db:"is_active"`
    CreatedAt string `json:"created_at,omitempty" db:"created_at"`
}

func main() {
    user := User{
        ID:       1,
        Name:     "太郎",
        Email:    "taro@example.com",
        Password: "secret123",
        IsActive: true,
    }

    // JSONへのシリアライズ
    jsonData, err := json.Marshal(user)
    if err != nil {
        fmt.Println("エラー:", err)
        return
    }
    fmt.Println("JSON:", string(jsonData))

    // JSONからのデシリアライズ
    jsonStr := `{"id":2,"name":"花子","email":"hanako@example.com","is_active":false}`
    var user2 User
    err = json.Unmarshal([]byte(jsonStr), &user2)
    if err != nil {
        fmt.Println("エラー:", err)
        return
    }
    fmt.Printf("デシリアライズ: %+v\n", user2)

    // リフレクションでタグを取得
    t := reflect.TypeOf(user)
    field, _ := t.FieldByName("Email")
    jsonTag := field.Tag.Get("json")
    dbTag := field.Tag.Get("db")
    fmt.Printf("Emailフィールドのタグ - json: %s, db: %s\n", jsonTag, dbTag)
}
```

**確認事項**:

- [ ] 構造体の定義と初期化ができる
- [ ] メソッドを定義できる
- [ ] ポインタレシーバーと値レシーバーの使い分けを理解している
- [ ] 構造体の埋め込みを使った継承的な実装ができる
- [ ] 構造体タグの使い方を理解している

---

### Week 3: インターフェースとエラーハンドリング

#### 3.1 インターフェース (Day 15-17)

**学習項目**:

- インターフェースの定義
- 暗黙的なインターフェース実装
- 空インターフェース (interface{} / any)
- 型アサーションと型スイッチ
- インターフェースの組み合わせ
- 標準ライブラリのインターフェース（io.Reader、io.Writer等）

**ハンズオン**:

**演習26**: インターフェースの基本

```go
package main

import (
    "fmt"
    "math"
)

// Shapeインターフェースの定義
type Shape interface {
    Area() float64
    Perimeter() float64
}

// Circle構造体
type Circle struct {
    Radius float64
}

func (c Circle) Area() float64 {
    return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
    return 2 * math.Pi * c.Radius
}

// Rectangle構造体
type Rectangle struct {
    Width  float64
    Height float64
}

func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Width + r.Height)
}

// インターフェースを引数に取る関数
func PrintShapeInfo(s Shape) {
    fmt.Printf("面積: %.2f, 周囲長: %.2f\n", s.Area(), s.Perimeter())
}

// 複数の図形を処理
func TotalArea(shapes []Shape) float64 {
    total := 0.0
    for _, shape := range shapes {
        total += shape.Area()
    }
    return total
}

func main() {
    c := Circle{Radius: 5}
    r := Rectangle{Width: 4, Height: 6}

    fmt.Println("--- Circle ---")
    PrintShapeInfo(c)

    fmt.Println("--- Rectangle ---")
    PrintShapeInfo(r)

    // スライスにインターフェース型で格納
    shapes := []Shape{
        Circle{Radius: 3},
        Rectangle{Width: 5, Height: 10},
        Circle{Radius: 7},
    }

    fmt.Printf("\n総面積: %.2f\n", TotalArea(shapes))
}
```

**演習27**: 空インターフェースと型アサーション

```go
package main

import "fmt"

// 空インターフェース（任意の型を受け取れる）
func describe(i interface{}) {
    fmt.Printf("値: %v, 型: %T\n", i, i)
}

// 型アサーション
func process(i interface{}) {
    // 型アサーション（安全でない方法）
    // s := i.(string) // 型が違う場合panicが発生

    // 型アサーション（安全な方法）
    s, ok := i.(string)
    if ok {
        fmt.Println("文字列:", s)
    } else {
        fmt.Println("文字列ではありません")
    }
}

// 型スイッチ
func handleValue(i interface{}) {
    switch v := i.(type) {
    case int:
        fmt.Printf("整数: %d（2倍は%d）\n", v, v*2)
    case string:
        fmt.Printf("文字列: %s（長さは%d）\n", v, len(v))
    case bool:
        fmt.Printf("真偽値: %t\n", v)
    case []int:
        fmt.Printf("整数スライス: %v（合計%d）\n", v, sum(v))
    case nil:
        fmt.Println("nilです")
    default:
        fmt.Printf("不明な型: %T\n", v)
    }
}

func sum(nums []int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}

func main() {
    // 空インターフェース
    describe(42)
    describe("Hello")
    describe(true)
    describe(3.14)

    fmt.Println()

    // 型アサーション
    process("文字列データ")
    process(123)

    fmt.Println()

    // 型スイッチ
    handleValue(100)
    handleValue("Go言語")
    handleValue(true)
    handleValue([]int{1, 2, 3, 4, 5})
    handleValue(nil)
    handleValue(3.14)
}
```

**演習28**: インターフェースの組み合わせ

```go
package main

import "fmt"

// 複数の小さなインターフェース
type Reader interface {
    Read() string
}

type Writer interface {
    Write(data string)
}

type Closer interface {
    Close() error
}

// インターフェースを組み合わせる
type ReadWriter interface {
    Reader
    Writer
}

type ReadWriteCloser interface {
    Reader
    Writer
    Closer
}

// File構造体がすべてのメソッドを実装
type File struct {
    name    string
    content string
    isOpen  bool
}

func (f *File) Read() string {
    if !f.isOpen {
        return "ファイルが開かれていません"
    }
    return f.content
}

func (f *File) Write(data string) {
    if !f.isOpen {
        fmt.Println("ファイルが開かれていません")
        return
    }
    f.content += data
}

func (f *File) Close() error {
    if !f.isOpen {
        return fmt.Errorf("ファイルは既に閉じられています")
    }
    f.isOpen = false
    fmt.Printf("ファイル %s を閉じました\n", f.name)
    return nil
}

func (f *File) Open() {
    f.isOpen = true
    fmt.Printf("ファイル %s を開きました\n", f.name)
}

// インターフェースを引数に取る関数
func processReadWriter(rw ReadWriter) {
    data := rw.Read()
    fmt.Println("読み込み:", data)
    rw.Write(" - 追記データ")
}

func main() {
    file := &File{name: "test.txt"}
    file.Open()

    file.Write("初期データ")

    // FileはReadWriterインターフェースを満たす
    processReadWriter(file)

    fmt.Println("最終内容:", file.Read())

    // FileはCloserも実装している
    file.Close()
}
```

**演習29**: 標準ライブラリのインターフェース

```go
package main

import (
    "fmt"
    "io"
    "strings"
)

// io.Readerインターフェースを実装
type CustomReader struct {
    data  string
    index int
}

func (cr *CustomReader) Read(p []byte) (n int, err error) {
    if cr.index >= len(cr.data) {
        return 0, io.EOF
    }

    n = copy(p, cr.data[cr.index:])
    cr.index += n
    return n, nil
}

// io.Writerインターフェースを実装
type CustomWriter struct {
    buffer strings.Builder
}

func (cw *CustomWriter) Write(p []byte) (n int, err error) {
    return cw.buffer.Write(p)
}

func (cw *CustomWriter) String() string {
    return cw.buffer.String()
}

func main() {
    // CustomReaderの使用
    reader := &CustomReader{data: "Hello, Go!"}

    buffer := make([]byte, 5)
    for {
        n, err := reader.Read(buffer)
        if err == io.EOF {
            break
        }
        if err != nil {
            fmt.Println("エラー:", err)
            break
        }
        fmt.Printf("読み込み: %s\n", buffer[:n])
    }

    fmt.Println()

    // CustomWriterの使用
    writer := &CustomWriter{}
    io.WriteString(writer, "Line 1\n")
    io.WriteString(writer, "Line 2\n")
    io.WriteString(writer, "Line 3\n")

    fmt.Println("書き込んだ内容:")
    fmt.Print(writer.String())

    // io.Copyの使用
    fmt.Println("\n--- io.Copy ---")
    source := strings.NewReader("Data to copy")
    destination := &CustomWriter{}

    io.Copy(destination, source)
    fmt.Println("コピー結果:", destination.String())
}
```

**演習30**: インターフェースのベストプラクティス

```go
package main

import "fmt"

// ❌ 悪い例：大きすぎるインターフェース
type BadDatabase interface {
    Connect() error
    Close() error
    Query(sql string) ([]map[string]interface{}, error)
    Insert(table string, data map[string]interface{}) error
    Update(table string, data map[string]interface{}) error
    Delete(table string, id int) error
    Transaction(fn func() error) error
}

// ✅ 良い例：小さなインターフェースに分割
type Connector interface {
    Connect() error
    Close() error
}

type Querier interface {
    Query(sql string) ([]map[string]interface{}, error)
}

type Inserter interface {
    Insert(table string, data map[string]interface{}) error
}

// ✅ 良い例：受け手を満足させる最小のインターフェース
type DataSource interface {
    Querier
}

// データ取得だけが必要な関数
func fetchUsers(ds DataSource) {
    users, _ := ds.Query("SELECT * FROM users")
    fmt.Println("Users:", users)
}

// ✅ 良い例：インターフェースは使う側のパッケージで定義
// （ここではデモのため同じファイルに記述）

// 消費者側がインターフェースを定義
type UserRepository interface {
    GetUser(id int) (string, error)
}

// 実装側は具体的な構造体
type MySQLUserRepo struct{}

func (m *MySQLUserRepo) GetUser(id int) (string, error) {
    return fmt.Sprintf("User %d", id), nil
}

func (m *MySQLUserRepo) ExtraMethod() {
    // 他のメソッドがあってもOK
}

// 消費者は必要なメソッドだけのインターフェースを使用
func displayUser(repo UserRepository, id int) {
    user, _ := repo.GetUser(id)
    fmt.Println(user)
}

func main() {
    repo := &MySQLUserRepo{}
    displayUser(repo, 1)
}
```

**確認事項**:

- [ ] インターフェースが暗黙的に実装されることを理解している
- [ ] 空インターフェースの使い方と注意点を理解している
- [ ] 型アサーションと型スイッチを使い分けられる
- [ ] 小さなインターフェースの設計原則を理解している
- [ ] 標準ライブラリのインターフェース（io.Reader、io.Writer等）を使える

---

#### 3.2 エラーハンドリング (Day 18-20)

**学習項目**:

- errorインターフェース
- エラーの生成（errors.New、fmt.Errorf）
- カスタムエラー型
- エラーのラッピングとアンラッピング
- エラー判定（errors.Is、errors.As）
- panic と recover

**ハンズオン**:

**演習31**: エラーハンドリングの基本

```go
package main

import (
    "errors"
    "fmt"
)

// エラーを返す関数
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("ゼロ除算エラー")
    }
    return a / b, nil
}

// fmt.Errorfでエラーメッセージをフォーマット
func getUser(id int) (string, error) {
    if id < 0 {
        return "", fmt.Errorf("無効なユーザーID: %d", id)
    }
    if id > 100 {
        return "", fmt.Errorf("ユーザーID %d は存在しません", id)
    }
    return fmt.Sprintf("User%d", id), nil
}

// 複数のエラーをチェック
func processData(data string) error {
    if data == "" {
        return errors.New("データが空です")
    }
    if len(data) > 100 {
        return errors.New("データが長すぎます")
    }
    return nil
}

func main() {
    // 基本的なエラーハンドリング
    result, err := divide(10, 2)
    if err != nil {
        fmt.Println("エラー:", err)
        return
    }
    fmt.Println("結果:", result)

    // ゼロ除算のエラー
    result, err = divide(10, 0)
    if err != nil {
        fmt.Println("エラー:", err)
    }

    // ユーザー取得
    user, err := getUser(50)
    if err != nil {
        fmt.Println("エラー:", err)
    } else {
        fmt.Println("ユーザー:", user)
    }

    user, err = getUser(-1)
    if err != nil {
        fmt.Println("エラー:", err)
    }

    // データ処理
    if err := processData(""); err != nil {
        fmt.Println("処理エラー:", err)
    }
}
```

**演習32**: カスタムエラー型

```go
package main

import (
    "fmt"
)

// カスタムエラー型の定義
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("検証エラー [%s]: %s", e.Field, e.Message)
}

// 別のカスタムエラー
type NotFoundError struct {
    Resource string
    ID       int
}

func (e *NotFoundError) Error() string {
    return fmt.Sprintf("%s (ID: %d) が見つかりません", e.Resource, e.ID)
}

// カスタムエラーを返す関数
func validateAge(age int) error {
    if age < 0 {
        return &ValidationError{
            Field:   "age",
            Message: "年齢は0以上である必要があります",
        }
    }
    if age > 150 {
        return &ValidationError{
            Field:   "age",
            Message: "年齢が無効です",
        }
    }
    return nil
}

func findUser(id int) (string, error) {
    if id != 1 {
        return "", &NotFoundError{
            Resource: "ユーザー",
            ID:       id,
        }
    }
    return "太郎", nil
}

func main() {
    // バリデーションエラー
    if err := validateAge(-5); err != nil {
        fmt.Println(err)

        // 型アサーションで詳細情報を取得
        if ve, ok := err.(*ValidationError); ok {
            fmt.Printf("フィールド: %s, メッセージ: %s\n", ve.Field, ve.Message)
        }
    }

    // NotFoundエラー
    user, err := findUser(999)
    if err != nil {
        fmt.Println(err)

        if nfe, ok := err.(*NotFoundError); ok {
            fmt.Printf("見つからない%s: ID=%d\n", nfe.Resource, nfe.ID)
        }
    } else {
        fmt.Println("ユーザー:", user)
    }
}
```

**演習33**: エラーのラッピング（Go 1.13+）

```go
package main

import (
    "errors"
    "fmt"
)

// 基本エラー
var (
    ErrDatabase     = errors.New("データベースエラー")
    ErrNotFound     = errors.New("見つかりません")
    ErrUnauthorized = errors.New("認証されていません")
)

// データベース層
func dbQuery(id int) (string, error) {
    if id < 0 {
        // エラーをラップ
        return "", fmt.Errorf("クエリ実行失敗: %w", ErrDatabase)
    }
    if id == 0 {
        return "", fmt.Errorf("レコードが見つかりません: %w", ErrNotFound)
    }
    return "データ", nil
}

// サービス層
func getUser(id int) (string, error) {
    data, err := dbQuery(id)
    if err != nil {
        // エラーをさらにラップ
        return "", fmt.Errorf("ユーザー取得エラー (ID: %d): %w", id, err)
    }
    return data, nil
}

// コントローラー層
func handleRequest(id int) {
    user, err := getUser(id)
    if err != nil {
        fmt.Println("エラー:", err)

        // errors.Isで元のエラーをチェック
        if errors.Is(err, ErrNotFound) {
            fmt.Println("→ 404 Not Foundを返す")
        } else if errors.Is(err, ErrDatabase) {
            fmt.Println("→ 500 Internal Server Errorを返す")
        }
        return
    }
    fmt.Println("ユーザー:", user)
}

func main() {
    fmt.Println("--- ケース1: 正常 ---")
    handleRequest(1)

    fmt.Println("\n--- ケース2: Not Found ---")
    handleRequest(0)

    fmt.Println("\n--- ケース3: Database Error ---")
    handleRequest(-1)
}
```

**演習34**: errors.Asの使い方

```go
package main

import (
    "errors"
    "fmt"
)

// 詳細情報を持つカスタムエラー
type APIError struct {
    StatusCode int
    Message    string
    Endpoint   string
}

func (e *APIError) Error() string {
    return fmt.Sprintf("API Error [%d] at %s: %s", e.StatusCode, e.Endpoint, e.Message)
}

// APIを呼び出す関数
func callAPI(endpoint string) error {
    // APIエラーが発生したとする
    apiErr := &APIError{
        StatusCode: 404,
        Message:    "リソースが見つかりません",
        Endpoint:   endpoint,
    }

    // エラーをラップ
    return fmt.Errorf("API呼び出し失敗: %w", apiErr)
}

// サービス層
func fetchData() error {
    err := callAPI("/api/users")
    if err != nil {
        return fmt.Errorf("データ取得失敗: %w", err)
    }
    return nil
}

func main() {
    err := fetchData()
    if err != nil {
        fmt.Println("エラー:", err)

        // errors.Asで特定のエラー型を取得
        var apiErr *APIError
        if errors.As(err, &apiErr) {
            fmt.Println("\nAPI Error詳細:")
            fmt.Println("  ステータスコード:", apiErr.StatusCode)
            fmt.Println("  メッセージ:", apiErr.Message)
            fmt.Println("  エンドポイント:", apiErr.Endpoint)

            // ステータスコードに応じた処理
            switch apiErr.StatusCode {
            case 404:
                fmt.Println("  → リソースが見つかりません")
            case 500:
                fmt.Println("  → サーバーエラー")
            }
        }
    }
}
```

**演習35**: panic と recover

```go
package main

import (
    "fmt"
)

// panicの基本
func causePanic() {
    fmt.Println("処理開始")
    panic("何か問題が発生しました！")
    fmt.Println("この行は実行されません")
}

// recoverを使ったパニックの回復
func safeFunction() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("パニックを回復:", r)
        }
    }()

    fmt.Println("処理開始")
    panic("パニック発生")
    fmt.Println("この行は実行されません")
}

// 実用的な例：配列の範囲外アクセスを安全に
func safeArrayAccess(arr []int, index int) (value int, err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("配列アクセスエラー: %v", r)
        }
    }()

    value = arr[index] // panicが発生する可能性
    return value, nil
}

// Webサーバーのミドルウェア風の実装
func handleRequest(handler func()) {
    defer func() {
        if r := recover(); r != nil {
            fmt.Printf("パニックを捕捉しました: %v\n", r)
            fmt.Println("500 Internal Server Errorを返します")
        }
    }()

    handler()
}

func main() {
    // panicの例（コメントアウトを外すとプログラムが停止）
    // causePanic()

    // recoverでパニックを回復
    fmt.Println("--- Safe Function ---")
    safeFunction()
    fmt.Println("プログラムは続行します\n")

    // 安全な配列アクセス
    fmt.Println("--- Safe Array Access ---")
    arr := []int{1, 2, 3}

    if val, err := safeArrayAccess(arr, 1); err != nil {
        fmt.Println("エラー:", err)
    } else {
        fmt.Println("値:", val)
    }

    if val, err := safeArrayAccess(arr, 10); err != nil {
        fmt.Println("エラー:", err)
    } else {
        fmt.Println("値:", val)
    }

    // リクエストハンドラー
    fmt.Println("\n--- Request Handler ---")

    handleRequest(func() {
        fmt.Println("正常なリクエスト処理")
    })

    handleRequest(func() {
        fmt.Println("問題のあるリクエスト処理")
        panic("予期しないエラー")
    })

    fmt.Println("\nサーバーは稼働し続けます")
}
```

**確認事項**:

- [ ] errorインターフェースを理解している
- [ ] カスタムエラー型を作成できる
- [ ] エラーのラッピング（%w）を使える
- [ ] errors.IsとErrors.Asの違いを理解している
- [ ] panic/recoverの適切な使い所を理解している

---

### Week 4: 並行処理とパッケージ管理

#### 4.1 Goroutine (Day 21-23)

**学習項目**:

- goroutineの基本
- goroutineのライフサイクル
- sync.WaitGroupの使い方
- 競合状態とデータ競合
- sync.Mutexによる排他制御

**ハンズオン**:

**演習36**: Goroutineの基本

```go
package main

import (
    "fmt"
    "time"
)

// 通常の関数
func printNumbers() {
    for i := 1; i <= 5; i++ {
        fmt.Printf("Number: %d\n", i)
        time.Sleep(100 * time.Millisecond)
    }
}

func printLetters() {
    for i := 'a'; i <= 'e'; i++ {
        fmt.Printf("Letter: %c\n", i)
        time.Sleep(150 * time.Millisecond)
    }
}

// goroutineでの並行実行
func demonstrateGoroutine() {
    fmt.Println("--- Goroutineのデモ ---")

    // goroutineで実行
    go printNumbers()
    go printLetters()

    // メインgoroutineが先に終了しないように待機
    time.Sleep(1 * time.Second)
    fmt.Println("メインgoroutine終了")
}

// 無名関数でgoroutineを使用
func demonstrateAnonymousGoroutine() {
    fmt.Println("\n--- 無名関数のGoroutine ---")

    for i := 0; i < 3; i++ {
        go func(n int) {
            fmt.Printf("Goroutine %d が実行中\n", n)
        }(i) // 注意：iを引数として渡す
    }

    time.Sleep(100 * time.Millisecond)
}

// クロージャの注意点
func demonstrateClosureProblem() {
    fmt.Println("\n--- クロージャの問題 ---")

    // ❌ 誤った例
    fmt.Println("誤った例:")
    for i := 0; i < 3; i++ {
        go func() {
            fmt.Printf("i = %d\n", i) // すべて同じ値（3）が表示される可能性
        }()
    }
    time.Sleep(100 * time.Millisecond)

    // ✅ 正しい例
    fmt.Println("\n正しい例:")
    for i := 0; i < 3; i++ {
        i := i // シャドウイング
        go func() {
            fmt.Printf("i = %d\n", i)
        }()
    }
    time.Sleep(100 * time.Millisecond)
}

func main() {
    demonstrateGoroutine()
    demonstrateAnonymousGoroutine()
    demonstrateClosureProblem()
}
```

**演習37**: sync.WaitGroupの使い方

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

// 基本的なWaitGroup
func basicWaitGroup() {
    var wg sync.WaitGroup

    // 3つのgoroutineを起動
    for i := 1; i <= 3; i++ {
        wg.Add(1) // カウンターを1増やす

        go func(id int) {
            defer wg.Done() // 関数終了時にカウンターを1減らす

            fmt.Printf("Worker %d: 処理開始\n", id)
            time.Sleep(time.Duration(id*100) * time.Millisecond)
            fmt.Printf("Worker %d: 処理完了\n", id)
        }(i)
    }

    fmt.Println("すべてのworkerを待機中...")
    wg.Wait() // カウンターが0になるまで待機
    fmt.Println("すべてのworkerが完了しました")
}

// 実用的な例：複数のURLを並行取得
func fetchURLs() {
    urls := []string{
        "https://example.com",
        "https://golang.org",
        "https://github.com",
    }

    var wg sync.WaitGroup

    for _, url := range urls {
        wg.Add(1)

        go func(u string) {
            defer wg.Done()

            fmt.Printf("Fetching %s...\n", u)
            time.Sleep(500 * time.Millisecond) // 実際にはhttp.Getを使う
            fmt.Printf("Completed %s\n", u)
        }(url)
    }

    wg.Wait()
    fmt.Println("すべてのURLを取得しました")
}

// ワーカープールパターン
func workerPool() {
    jobs := make(chan int, 10)
    var wg sync.WaitGroup

    // 3つのワーカーを起動
    for w := 1; w <= 3; w++ {
        wg.Add(1)

        go func(id int) {
            defer wg.Done()

            for job := range jobs {
                fmt.Printf("Worker %d: ジョブ %d を処理中\n", id, job)
                time.Sleep(100 * time.Millisecond)
                fmt.Printf("Worker %d: ジョブ %d 完了\n", id, job)
            }
        }(w)
    }

    // ジョブを送信
    for j := 1; j <= 5; j++ {
        jobs <- j
    }
    close(jobs)

    wg.Wait()
    fmt.Println("すべてのジョブが完了しました")
}

func main() {
    fmt.Println("--- 基本的なWaitGroup ---")
    basicWaitGroup()

    fmt.Println("\n--- URL並行取得 ---")
    fetchURLs()

    fmt.Println("\n--- ワーカープール ---")
    workerPool()
}
```

**演習38**: データ競合とMutex

```go
package main

import (
    "fmt"
    "sync"
)

// ❌ データ競合がある例
func raceConditionExample() {
    counter := 0
    var wg sync.WaitGroup

    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            counter++ // 競合状態！
        }()
    }

    wg.Wait()
    fmt.Printf("競合あり Counter: %d（期待値: 1000）\n", counter)
}

// ✅ Mutexで保護された例
func mutexExample() {
    counter := 0
    var mu sync.Mutex
    var wg sync.WaitGroup

    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            mu.Lock()   // ロック取得
            counter++   // クリティカルセクション
            mu.Unlock() // ロック解放
        }()
    }

    wg.Wait()
    fmt.Printf("Mutex使用 Counter: %d\n", counter)
}

// RWMutexの使い方
type SafeMap struct {
    mu sync.RWMutex
    data map[string]int
}

func NewSafeMap() *SafeMap {
    return &SafeMap{
        data: make(map[string]int),
    }
}

func (sm *SafeMap) Set(key string, value int) {
    sm.mu.Lock()
    defer sm.mu.Unlock()
    sm.data[key] = value
}

func (sm *SafeMap) Get(key string) (int, bool) {
    sm.mu.RLock() // 読み取り専用ロック
    defer sm.mu.RUnlock()
    val, ok := sm.data[key]
    return val, ok
}

func rwMutexExample() {
    sm := NewSafeMap()
    var wg sync.WaitGroup

    // 書き込みgoroutine
    for i := 0; i < 10; i++ {
        wg.Add(1)
        go func(n int) {
            defer wg.Done()
            key := fmt.Sprintf("key%d", n)
            sm.Set(key, n*10)
        }(i)
    }

    // 読み取りgoroutine
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(n int) {
            defer wg.Done()
            key := fmt.Sprintf("key%d", n%10)
            if val, ok := sm.Get(key); ok {
                _ = val // 値を使用
            }
        }(i)
    }

    wg.Wait()
    fmt.Println("RWMutex処理完了")
}

// sync.Onceの使い方
var (
    instance *Singleton
    once     sync.Once
)

type Singleton struct {
    data string
}

func GetInstance() *Singleton {
    once.Do(func() {
        fmt.Println("シングルトンを初期化")
        instance = &Singleton{data: "singleton data"}
    })
    return instance
}

func onceExample() {
    var wg sync.WaitGroup

    for i := 0; i < 10; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            s := GetInstance()
            fmt.Println("Instance:", s.data)
        }()
    }

    wg.Wait()
}

func main() {
    fmt.Println("--- データ競合の例 ---")
    raceConditionExample()

    fmt.Println("\n--- Mutexの例 ---")
    mutexExample()

    fmt.Println("\n--- RWMutexの例 ---")
    rwMutexExample()

    fmt.Println("\n--- sync.Onceの例 ---")
    onceExample()
}
```

**確認事項**:

- [ ] goroutineの起動方法を理解している
- [ ] WaitGroupを使った同期ができる
- [ ] データ競合の危険性を理解している
- [ ] MutexとRWMutexの使い分けができる
- [ ] sync.Onceの使い所を理解している

---

#### 4.2 Channel (Day 24-26)

**学習項目**:

- channelの基本（送受信）
- バッファ付きチャネルとバッファなしチャネル
- チャネルのクローズ
- select文
- チャネルのパターン（パイプライン、ファンアウト、ファンイン）

**ハンズオン**:

**演習39**: Channelの基本

```go
package main

import (
    "fmt"
    "time"
)

// 基本的なチャネル通信
func basicChannel() {
    // チャネルの作成
    ch := make(chan string)

    // goroutineでデータを送信
    go func() {
        time.Sleep(1 * time.Second)
        ch <- "メッセージ" // チャネルに送信
    }()

    fmt.Println("メッセージを待機中...")
    msg := <-ch // チャネルから受信（ブロック）
    fmt.Println("受信:", msg)
}

// バッファ付きチャネル
func bufferedChannel() {
    // バッファサイズ3のチャネル
    ch := make(chan int, 3)

    // goroutineなしで送信可能（バッファに余裕があるため）
    ch <- 1
    ch <- 2
    ch <- 3

    // 4つ目を送信しようとするとブロック（コメントアウトを外すとデッドロック）
    // ch <- 4

    // 受信
    fmt.Println(<-ch)
    fmt.Println(<-ch)
    fmt.Println(<-ch)
}

// チャネルのクローズ
func channelClose() {
    ch := make(chan int, 3)

    // データ送信
    ch <- 1
    ch <- 2
    ch <- 3
    close(ch) // チャネルをクローズ

    // close後も受信可能
    fmt.Println(<-ch)
    fmt.Println(<-ch)
    fmt.Println(<-ch)

    // close後の受信はゼロ値
    val, ok := <-ch
    fmt.Printf("値: %d, チャネル開いてる: %t\n", val, ok)
}

// rangeでチャネルから受信
func channelRange() {
    ch := make(chan int, 5)

    go func() {
        for i := 1; i <= 5; i++ {
            ch <- i
        }
        close(ch) // closeしないとrangeが終わらない
    }()

    // チャネルがcloseされるまで受信
    for val := range ch {
        fmt.Println("受信:", val)
    }
}

func main() {
    fmt.Println("--- 基本的なチャネル ---")
    basicChannel()

    fmt.Println("\n--- バッファ付きチャネル ---")
    bufferedChannel()

    fmt.Println("\n--- チャネルのクローズ ---")
    channelClose()

    fmt.Println("\n--- rangeでチャネル受信 ---")
    channelRange()
}
```

**演習40**: Select文

```go
package main

import (
    "fmt"
    "time"
)

// 基本的なselect
func basicSelect() {
    ch1 := make(chan string)
    ch2 := make(chan string)

    go func() {
        time.Sleep(1 * time.Second)
        ch1 <- "チャネル1"
    }()

    go func() {
        time.Sleep(2 * time.Second)
        ch2 <- "チャネル2"
    }()

    // どちらかが準備できたら受信
    select {
    case msg1 := <-ch1:
        fmt.Println("受信:", msg1)
    case msg2 := <-ch2:
        fmt.Println("受信:", msg2)
    }
}

// タイムアウト実装
func withTimeout() {
    ch := make(chan string)

    go func() {
        time.Sleep(2 * time.Second)
        ch <- "処理完了"
    }()

    select {
    case msg := <-ch:
        fmt.Println("受信:", msg)
    case <-time.After(1 * time.Second):
        fmt.Println("タイムアウト")
    }
}

// defaultケース（ノンブロッキング）
func nonBlocking() {
    ch := make(chan int, 1)

    // 送信を試みる
    select {
    case ch <- 1:
        fmt.Println("送信成功")
    default:
        fmt.Println("送信できません")
    }

    // 受信を試みる
    select {
    case val := <-ch:
        fmt.Println("受信:", val)
    default:
        fmt.Println("受信できません")
    }
}

// 複数チャネルの監視
func multiChannelMonitor() {
    ch1 := make(chan int)
    ch2 := make(chan int)
    quit := make(chan bool)

    go func() {
        for i := 0; i < 5; i++ {
            ch1 <- i
            time.Sleep(200 * time.Millisecond)
        }
        quit <- true
    }()

    go func() {
        for i := 0; i < 3; i++ {
            ch2 <- i * 10
            time.Sleep(300 * time.Millisecond)
        }
    }()

    for {
        select {
        case val1 := <-ch1:
            fmt.Println("CH1:", val1)
        case val2 := <-ch2:
            fmt.Println("CH2:", val2)
        case <-quit:
            fmt.Println("終了")
            return
        }
    }
}

func main() {
    fmt.Println("--- 基本的なSelect ---")
    basicSelect()

    fmt.Println("\n--- タイムアウト ---")
    withTimeout()

    fmt.Println("\n--- ノンブロッキング ---")
    nonBlocking()

    fmt.Println("\n--- 複数チャネル監視 ---")
    multiChannelMonitor()
}
```

**演習41**: チャネルパターン（パイプライン）

```go
package main

import "fmt"

// パイプラインパターン

// ステージ1: 数値を生成
func generate(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        for _, n := range nums {
            out <- n
        }
        close(out)
    }()
    return out
}

// ステージ2: 数値を2倍にする
func double(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for n := range in {
            out <- n * 2
        }
        close(out)
    }()
    return out
}

// ステージ3: 数値をフィルター（偶数のみ）
func filterEven(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for n := range in {
            if n%2 == 0 {
                out <- n
            }
        }
        close(out)
    }()
    return out
}

// パイプラインの実行
func pipelineDemo() {
    // パイプラインを構築
    nums := generate(1, 2, 3, 4, 5)
    doubled := double(nums)
    evens := filterEven(doubled)

    // 結果を出力
    for n := range evens {
        fmt.Println(n)
    }
}

// より汎用的なパイプライン
func mapChannel(in <-chan int, fn func(int) int) <-chan int {
    out := make(chan int)
    go func() {
        for v := range in {
            out <- fn(v)
        }
        close(out)
    }()
    return out
}

func filterChannel(in <-chan int, predicate func(int) bool) <-chan int {
    out := make(chan int)
    go func() {
        for v := range in {
            if predicate(v) {
                out <- v
            }
        }
        close(out)
    }()
    return out
}

func genericPipeline() {
    nums := generate(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)

    // 3倍にして、30より大きい数だけ
    tripled := mapChannel(nums, func(x int) int { return x * 3 })
    filtered := filterChannel(tripled, func(x int) bool { return x > 30 })

    for n := range filtered {
        fmt.Println(n)
    }
}

func main() {
    fmt.Println("--- パイプラインデモ ---")
    pipelineDemo()

    fmt.Println("\n--- 汎用パイプライン ---")
    genericPipeline()
}
```

**演習42**: ファンアウト・ファンイン

```go
package main

import (
    "fmt"
    "sync"
    "time"
)

// ファンアウト：1つのチャネルから複数のワーカーが読み取る
func fanOutDemo() {
    jobs := make(chan int, 10)
    results := make(chan int, 10)

    // ジョブを生成
    go func() {
        for i := 1; i <= 10; i++ {
            jobs <- i
        }
        close(jobs)
    }()

    // 3つのワーカー（ファンアウト）
    var wg sync.WaitGroup
    for w := 1; w <= 3; w++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            for job := range jobs {
                fmt.Printf("Worker %d: ジョブ %d 処理中\n", id, job)
                time.Sleep(100 * time.Millisecond)
                results <- job * 2
            }
        }(w)
    }

    // 結果を収集するgoroutine
    go func() {
        wg.Wait()
        close(results)
    }()

    // 結果を出力
    for result := range results {
        fmt.Println("結果:", result)
    }
}

// ファンイン：複数のチャネルを1つに統合
func fanIn(channels ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup

    // 各チャネルからデータを転送
    for _, ch := range channels {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for v := range c {
                out <- v
            }
        }(ch)
    }

    // すべてのチャネルが終わったらoutをclose
    go func() {
        wg.Wait()
        close(out)
    }()

    return out
}

// データソース
func source(name string, count int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for i := 1; i <= count; i++ {
            fmt.Printf("%s: %d\n", name, i)
            out <- i
            time.Sleep(100 * time.Millisecond)
        }
    }()
    return out
}

func fanInDemo() {
    ch1 := source("Source1", 3)
    ch2 := source("Source2", 3)
    ch3 := source("Source3", 3)

    // ファンイン
    merged := fanIn(ch1, ch2, ch3)

    // 統合された結果
    for v := range merged {
        fmt.Println("Merged:", v)
    }
}

func main() {
    fmt.Println("--- ファンアウト ---")
    fanOutDemo()

    fmt.Println("\n--- ファンイン ---")
    fanInDemo()
}
```

**確認事項**:

- [ ] バッファ付き・なしチャネルの違いを理解している
- [ ] チャネルのクローズを適切に行える
- [ ] select文を使った複数チャネルの処理ができる
- [ ] パイプラインパターンを実装できる
- [ ] ファンアウト・ファンインパターンを理解している

---

#### 4.3 パッケージとモジュール (Day 27-28)

**学習項目**:

- パッケージの作成と利用
- エクスポートとインポート
- Go Modulesの仕組み
- go.modとgo.sumファイル
- 依存関係の管理

**ハンズオン**:

**演習43**: パッケージの作成

ディレクトリ構造:

```
myproject/
├── go.mod
├── main.go
├── mathutil/
│   └── mathutil.go
└── stringutil/
    └── stringutil.go
```

**mathutil/mathutil.go**:

```go
package mathutil

// エクスポートされる関数（大文字で始まる）
func Add(a, b int) int {
    return a + b
}

func Multiply(a, b int) int {
    return a * b
}

// エクスポートされない関数（小文字で始まる）
func square(x int) int {
    return x * x
}

// エクスポートされる関数から内部関数を使用
func SumOfSquares(a, b int) int {
    return square(a) + square(b)
}
```

**stringutil/stringutil.go**:

```go
package stringutil

import "strings"

// 文字列を反転
func Reverse(s string) string {
    runes := []rune(s)
    for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
        runes[i], runes[j] = runes[j], runes[i]
    }
    return string(runes)
}

// 文字列を大文字に変換
func ToUpper(s string) string {
    return strings.ToUpper(s)
}

// パッケージ内の定数・変数
const Version = "1.0.0"

var DefaultSeparator = ","
```

**main.go**:

```go
package main

import (
    "fmt"
    "myproject/mathutil"
    "myproject/stringutil"
)

func main() {
    // mathutilパッケージの使用
    sum := mathutil.Add(10, 20)
    fmt.Println("加算:", sum)

    product := mathutil.Multiply(5, 6)
    fmt.Println("乗算:", product)

    sumSq := mathutil.SumOfSquares(3, 4)
    fmt.Println("平方の和:", sumSq)

    // stringutilパッケージの使用
    reversed := stringutil.Reverse("Hello")
    fmt.Println("反転:", reversed)

    upper := stringutil.ToUpper("go language")
    fmt.Println("大文字:", upper)

    fmt.Println("バージョン:", stringutil.Version)
}
```

**演習44**: Go Modulesの使用

```bash
# モジュールの初期化
go mod init github.com/yourname/myproject

# 依存パッケージの追加
go get github.com/google/uuid
go get github.com/sirupsen/logrus@v1.9.0

# 依存関係の整理
go mod tidy

# 依存関係のダウンロード
go mod download

# 依存関係の確認
go list -m all

# 使われていない依存関係の削除
go mod tidy
```

**外部パッケージを使用するコード**:

```go
package main

import (
    "fmt"

    "github.com/google/uuid"
    log "github.com/sirupsen/logrus"
)

func main() {
    // UUIDの生成
    id := uuid.New()
    fmt.Println("生成されたUUID:", id.String())

    // ログ出力
    log.SetFormatter(&log.JSONFormatter{})

    log.Info("情報ログ")
    log.Warn("警告ログ")
    log.WithFields(log.Fields{
        "user_id": id.String(),
        "action":  "login",
    }).Info("ユーザーログイン")
}
```

**演習45**: initテーブル

```go
package main

import "fmt"

// init関数は自動的に実行される（main関数より前）
func init() {
    fmt.Println("init関数1が実行されました")
}

func init() {
    fmt.Println("init関数2が実行されました")
}

func main() {
    fmt.Println("main関数が実行されました")
}

// 実行順序:
// 1. すべてのインポートされたパッケージのinit
// 2. 現在のパッケージのグローバル変数の初期化
// 3. 現在のパッケージのinit関数（定義順）
// 4. main関数
```

**確認事項**:

- [ ] パッケージを作成しエクスポートルールを理解している
- [ ] Go Modulesの基本的な使い方を理解している
- [ ] go.modとgo.sumの役割を理解している
- [ ] 外部パッケージの追加と管理ができる
- [ ] init関数の実行順序を理解している

---

### Week 5-6: 標準ライブラリとテスト

#### 5.1 ファイルI/O (Day 29-30)

_(文字数制限のため、主要な演習のみ記載)_

**演習46**: ファイルの読み書き

```go
package main

import (
    "bufio"
    "fmt"
    "io"
    "os"
)

func main() {
    // ファイルへの書き込み
    file, err := os.Create("test.txt")
    if err != nil {
        fmt.Println("エラー:", err)
        return
    }
    defer file.Close()

    file.WriteString("Hello, Go!\n")
    file.WriteString("ファイルI/O\n")

    // ファイルの読み込み
    content, err := os.ReadFile("test.txt")
    if err != nil {
        fmt.Println("エラー:", err)
        return
    }
    fmt.Println("内容:", string(content))

    // 行ごとに読み込み
    file, _ = os.Open("test.txt")
    defer file.Close()

    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        fmt.Println("行:", scanner.Text())
    }
}
```

#### 5.2 JSON処理 (Day 31)

**演習47**: JSONのエンコード・デコード

```go
package main

import (
    "encoding/json"
    "fmt"
)

type Person struct {
    Name  string `json:"name"`
    Age   int    `json:"age"`
    Email string `json:"email"`
}

func main() {
    // エンコード（構造体→JSON）
    p := Person{Name: "太郎", Age: 30, Email: "taro@example.com"}
    jsonData, _ := json.Marshal(p)
    fmt.Println(string(jsonData))

    // デコード（JSON→構造体）
    jsonStr := `{"name":"花子","age":25,"email":"hanako@example.com"}`
    var p2 Person
    json.Unmarshal([]byte(jsonStr), &p2)
    fmt.Printf("%+v\n", p2)
}
```

#### 5.3 テスト (Day 32-34)

**演習48**: 基本的なテスト

```go
// mathutil.go
package mathutil

func Add(a, b int) int {
    return a + b
}

// mathutil_test.go
package mathutil

import "testing"

func TestAdd(t *testing.T) {
    result := Add(2, 3)
    expected := 5

    if result != expected {
        t.Errorf("Add(2, 3) = %d; want %d", result, expected)
    }
}
```

_(フェーズ1の教材はさらに続きますが、文字数制限により省略。実際の教材には以下も含まれます)_

**追加トピック（概要のみ）**:

- HTTP通信（net/httpパッケージ）
- 時間処理（timeパッケージ）
- 正規表現（regexpパッケージ）
- フラグ解析（flagパッケージ）
- コンテキスト（contextパッケージ）
- リフレクション（reflectパッケージ）
- テーブル駆動テスト
- モックとテストダブル
- ベンチマークテスト
- プロファイリング

---

## 🎓 フェーズ1完了チェックリスト

以下すべてをクリアしたらフェーズ2へ進みましょう：

- [ ] 基本文法をすべて理解し、説明できる
- [ ] スライス、マップ、構造体を自在に扱える
- [ ] インターフェースを使った設計ができる
- [ ] goroutineとchannelを使った並行処理が書ける
- [ ] 標準ライブラリの主要パッケージを使える
- [ ] テストコードが書ける
- [ ] エラーハンドリングを適切に実装できる
- [ ] パッケージを作成し管理できる

---

**次のステップ**: [phase2_simple_app.md](phase2_simple_app.md) へ進む
