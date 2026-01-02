package main

import (
    "fmt"
    "net/http"
    "time"
)

func main() {
    http.HandleFunc("/info", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "text/plain; charset=utf-8")

        // 現在時刻を取得
        now := time.Now()
        currentTime := now.Format("15:04") // HH:MM

        // ブラウザ情報 (User-Agent)
        userAgent := r.Header.Get("User-Agent")

        fmt.Fprintf(w, "今の時刻は%sで，利用しているブラウザは%s ですね", currentTime, userAgent)
    })

    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "text/plain; charset=utf-8")
        fmt.Fprintln(w, "/info にアクセスすると時刻とブラウザ情報を返します")
    })

    fmt.Println("Web info server running on :8080")
    http.ListenAndServe(":8080", nil)
}
