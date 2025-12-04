package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	fmt.Println("Week 03 課題")
	http.HandleFunc("/webfortune", fortune)
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func fortune(w http.ResponseWriter, r *http.Request) {
	seed := time.Now().UnixNano()
	d := rand.New(rand.NewSource(seed))
	fortunes := []string{"大吉", "中吉", "吉", "小吉", "末吉", "凶", "大凶"}
	result := fortunes[d.Intn(len(fortunes))]
	fmt.Fprintf(w, "今の運勢は%sです。", result)
}
