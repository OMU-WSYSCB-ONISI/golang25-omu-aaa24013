package main

import(
	"fmt"
	"html"
	"net/http"
	"os"
	"runtime"
	"time"
)
const saveFile = "public/memo.txt" // データファイルの保存先
func main() {
	fmt.Println("Week 10 課題")
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/memo", memo)
	http.HandleFunc("/mwrite", mwrite)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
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
	//追加：最終更新日時を表示
	memoText := string(text)
	updateTime := ""
	//改行でメモ本文と更新日時を分割
	parts :=splitMemo(memoText)
	if len(parts) == 2{
		memoText = parts[0] //メモ本文
		updateTime =parts[1] //更新日時
	}
	htmlText := html.EscapeString(string(text))
	s := "<html>" +
	fmt.Sprintf("<h2>%s<h2>", updateTime)+
		"<style>textarea { width:99%; height:200px; }</style>" +
		"<form method='get' action='/mwrite'>" +
		"<textarea name='text'>" + htmlText + "</textarea>" +
		"<input type='submit' value='保存' /></form></html>"
		w.Write([]byte(s))
}

func mwrite(w http.ResponseWriter, r *http.Request) {
	// 投稿されたフォームを解析
	r.ParseForm()
	if len(r.Form["text"]) == 0 { // 値が書き込まれてない時
		w.Write([]byte("フォームから投稿してください。"))
		return
	}
	text := r.Form["text"][0]
	//追加：現在の時刻を取得
	now := time.Now().Format("2006/01/02 15:04:05")
	updateLine :=fmt.Sprintf("\n(最終更新： %s)", now)
	fullText := text + updateLine
	// データファイルへ書き込む
	os.WriteFile(saveFile, []byte(fullText), 0644)
	fmt.Println("save: " + text)
	fmt.Println(updateLine)
	// ルートページへリダイレクトして戻る --- (*4)
	http.Redirect(w, r, "/memo", 301)
}
// 追加: ヘルパー関数 - メモ本文と更新日時を分割する
func splitMemo(text string) []string {
    normalizedText := text
    if len(text) >= 2 && text[len(text)-2:] == "\r\n" {
        normalizedText = text[:len(text)-2]
    }

    // 最後の改行コード \n の位置を探す
    for i := len(normalizedText) - 1; i >= 0; i-- {
        if normalizedText[i] == '\n' {
            memoBody := normalizedText[:i]
            updateInfo := normalizedText[i+1:]

            // 更新情報が "(最終更新:" で始まっているか確認 (簡易チェック)
            if len(updateInfo) > 8 && updateInfo[:8] == "(最終更新" {
                 return []string{memoBody, updateInfo}
            }
            // 形式が合わない場合は、分割せず全文を本文として返す
            break
        }
    }
    // 改行コードがない、または形式が合わない場合は、全文を本文として返す
    return []string{text}
}
