package main

import (
	"fmt"
	"math/rand"
	"net/http"
)

func main() {
	http.HandleFunc("/webfortune", fortunehandler)

	http.ListenAndServe(":8080", nil)
}

func fortunehandler(w http.ResponseWriter, 
	r *http.Request) {
	fortunes := []string{"大吉", "中吉", "吉", "凶"}
	result := fortunes[rand.Intn(len(fortunes))]

	fmt.Fprintf(w, "今の運勢は%sです\n", result)
}