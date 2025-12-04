package main

import (
	"fmt"
	"net/http"
	"runtime"
	"strconv"
)

// BMI＝体重（kg）÷｛身長(m)×身長(m)｝
func main() {
	fmt.Println("Week 06 課題")
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/bmi", calBMI)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}
func calBMI(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ！")
	}
	weight, _ := strconv.Atoi(r.FormValue("weight"))
	height, _ := strconv.Atoi(r.FormValue("height"))
	heightM := float64(height) / 100
	bmi := float64(weight) / (heightM * heightM)
	fmt.Fprint(w, "あなたのBMIは ")
	fmt.Fprintln(w, bmi)
}
