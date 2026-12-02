package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	http.HandleFunc("/info", infohandler)

	http.ListenAndServe(":8080", nil)
}

func infohandler(w http.ResponseWriter,
	 r *http.Request) {
	jst, _ := time.LoadLocation("Asia/Tokyo")
	nowStr := time.Now().In(jst).Format("15:04")
	ua := r.UserAgent()

	fmt.Fprintf(w, "今の時刻は%sで，利用している
	ブラウザは %s ，ですね\n", nowStr, ua)
}