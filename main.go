package main

import (
    "fmt"
    "net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hello, Go Web Server!")
}

func main() {
    http.HandleFunc("/", handler)
    fmt.Println("伺服器已啟動，正在監聽 :8080 端口...")
    http.ListenAndServe(":8080", nil)
}
