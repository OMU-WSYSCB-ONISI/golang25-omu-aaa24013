package main

import(
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Week 08 課題")
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/ave", avehandler)
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}
func avehandler(w http.ResponseWriter, r*http.Request){
	var sum, tt, i int
	var ave float64
	var n int = 0
	var dist [11]int
	if err := r.ParseForm(); err != nil{
		fmt.Println("errorだよ！")
	}
		score := strings.Split(r.FormValue("dd"), ",")
	fmt.Println(score)
	for i := range score {
		tt, _ = strconv.Atoi(score[i])
		sum += tt
		n ++
		index :=tt/10
		if index > 10{
			index = 10
		}
		dist[index]++
	}
	ave = float64(sum)/ float64(n)
	fmt.Fprintf(w, "平均値：%f\n", ave)
	fmt.Fprintf(w, "得点分布\n")
	for i= 0;i<10;i++{
		fmt.Fprintf(w, "%2d-%2d点：%d\n", i*10, i*10+9, dist[i])
	}
	fmt.Fprintf(w, "100点：%d", dist[10])
}
