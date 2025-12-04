package main

import (
	"fmt"
	"net/http"
	"runtime"
	"strconv"
)

func main() {
	fmt.Println("Week 07 課題")
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/cal02", caljhandler)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}

}
func caljhandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	x, _ := strconv.Atoi(r.FormValue("x"))
	y, _ := strconv.Atoi(r.FormValue("y"))
	switch r.FormValue("cal02") {
	case "+":
		fmt.Fprintln(w, x+y)
	case "-":
		fmt.Fprintln(w, x-y)
	case "×":
		fmt.Fprintln(w, x*y)
	case "÷":
		fmt.Fprintln(w, float64(x)/float64(y))
	}
}
