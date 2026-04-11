package main

import "fmt"

func main() { 
	a1 := map[string]int {
		"x": 100,
		"y": 200,
	}

	fmt.Println(a1["x"]) 
	
	a1["z"] = 300

	delete(a1, "y")

	fmt.Println(a1)
	fmt.Println(len(a1))

	// _は、値を無視するための特殊な識別子です。どういうときに使うのかというと、
	// 例えば、マップから値を取得する際に、その値が必要ない場合に使用します。
	// マップから値を取得するとき、通常はキーと値の両方が返されますが、
	// 値が必要ない場合は、_を使ってその値を無視することができます。
	_, ok := a1["y"]
	if ok {
		fmt.Println("Exist")
	} else {
		fmt.Println("Not Exist")
	}

	// マップをループ処理する
	for key, value := range a1 {
	    fmt.Printf("%s=%d\n", key, value)
	}
}