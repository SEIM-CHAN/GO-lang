package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println("=== 演習2: 変数宣言の様々な方法 ===")
	exercise2()

	fmt.Println("\n=== 演習3: ゼロ値の理解 ===")
	exercise3()

	fmt.Println("\n=== 演習4: 型変換の実践 ===")
	exercise4()
}

// 演習2: 変数宣言の様々な方法
func exercise2() {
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

// 演習3: ゼロ値の理解
func exercise3() {
	var i int        // 0
	var f float64    // 0.0
	var b bool       // false
	var s string     // ""

	fmt.Printf("int: %v, float64: %v, bool: %v, string: %q\n", i, f, b, s)
}

// 演習4: 型変換の実践
func exercise4() {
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