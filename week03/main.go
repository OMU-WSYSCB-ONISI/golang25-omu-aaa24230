package main


import (
"fmt"
"math/rand"
"net/http"
"time"
)


func main() {
fortunes := []string{"大吉", "中吉", "吉", "凶"}


// ランダム初期化
rand.Seed(time.Now().UnixNano())


http.HandleFunc("/webfortune", func(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "text/plain; charset=utf-8")
f := fortunes[rand.Intn(len(fortunes))]
fmt.Fprintf(w, "今の運勢は%sです", f)
})


http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "text/plain; charset=utf-8")
fmt.Fprintln(w, "Web おみくじ: /webfortune にアクセスしてください")
})


fmt.Println("webfortune running on :8080")
http.ListenAndServe(":8080", nil)
}
