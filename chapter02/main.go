package main

import "fmt"

func main() {
	rune_test()
	const_test()
}

func rune_test() {
	txt := "Hello,世界"
	fmt.Printf("len(txt): %d バイト\n", len(txt))
	fmt.Printf("実際の文字数： %d 文字\n", len([]rune(txt)))

	//間違った方法での文字へのアクセス
	fmt.Println("間違った方法での文字へのアクセス(バイト単位)")
	for i := 0; i < len(txt); i++ {
		fmt.Printf("位置%d: %c (%d)\n", i, txt[i], txt[i])
	}

	//正しい方法での文字へのアクセス
	fmt.Println("正しい方法での文字へのアクセス(ルーン単位)")
	for i, r := range txt {
		fmt.Printf("バイト位置%d: %c (コードポイント：%d)\n", i, r, r)
	}

	fmt.Println("runeスライスに変換してからのアクセス")
	runes := []rune(txt)
	for i, r := range runes {
		fmt.Printf("文字位置%d: %c (コードポイント：%d)\n", i, r, r)
	}
}

func const_test() {
	const y = "Hello, 世界"
	fmt.Println(y)
	// const y = "Hello"
	// fmt.Println(y)
}
