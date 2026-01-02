package main

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"runtime"
	"encoding/json"
	"time"
)

const saveFile = "public/memo.json" // データファイルの保存先

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/memo", memo)
	http.HandleFunc("/mwrite", mwrite)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

type Diary struct {
	Date string `json:"date"`
	Memo string `json:"memo"`
	Mood string `json:"mood"`
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

func memo(w http.ResponseWriter, r *http.Request) {
	// データファイルを開く
	text, err := os.ReadFile(saveFile)
	if err != nil {
		text = []byte("ここにメモを記入してください。")
	}
	// HTMLのフォームを返す
	htmlText := html.EscapeString(string(text))
s := "<html>" +
"<style>textarea { width:99%; height:200px; }</style>" +
"<form method='get' action='/mwrite'>" +

"<textarea name='text'>" + htmlText + "</textarea><br><br>" +

"<b>今日の気分：</b><br>" +
"<input type='radio' name='mood' value='😊'>😊 良い " +
"<input type='radio' name='mood' value='🙂'>🙂 普通 " +
"<input type='radio' name='mood' value='😐'>😐 微妙 " +
"<input type='radio' name='mood' value='😢'>😢 悪い <br><br>" +

"<input type='submit' value='保存' />" +
"</form></html>"
	w.Write([]byte(s),)


}

func mwrite(w http.ResponseWriter, r *http.Request) {
	// 投稿されたフォームを解析
	r.ParseForm()
	if len(r.Form["text"]) == 0 { // 値が書き込まれてない時
		w.Write([]byte("フォームから投稿してください。"))
		return
	}
	text := r.Form["text"][0]

	mood := "未選択"
	if len(r.Form["mood"]) > 0 {
		mood = r.Form["mood"][0]
	}

	diary := Diary{
		Date: time.Now().Format("2006-01-02"),
		Memo: text,
		Mood: mood,
	}

	jsonData, err := json.MarshalIndent(diary, "", "  ")
	if err != nil {
		w.Write([]byte("JSON変換に失敗しました"))
		return
	}

	// データファイルへ書き込む
	os.WriteFile(saveFile, jsonData, 0644)
	fmt.Println("save json: " ,string(jsonData))
	// ルートページへリダイレクトして戻る --- (*4)
	http.Redirect(w, r, "/memo", 301)
}
