package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
)

const dbFile = "urls.json"


var (
urlStore = make(map[string]string)
	mu sync.Mutex
)

func loadDataBase() {
	file, err := os.ReadFile(dbFile)


	if err != nil {
		if os.IsNotExist(err) {
			return
		}

		log.Fatalf("Error parsing database file: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()


	if err := json.Unmarshal(file, &urlStore); err != nil {
		log.Fatalf("Error parsing database file JSON: %v", err)
	}
}

func saveDatabase() {
	mu.Lock()

	defer mu.Unlock()

	data, err := json.MarshalIndent(urlStore, "", "  ")

	if err != nil {
		log.Println("Error encoding JSON data:", err)
		return
	}

	err = os.WriteFile(dbFile, data, 0664)

	if err != nil {
		log.Println("Error writing data to file:", err)
	}
}

// get code
func getHashCode(url string) string {
	hash := md5.Sum([]byte(url))
	return hex.EncodeToString(hash[:])[:6]
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" {
		http.NotFound(w,r)
		return
	}

	html := 
	`<!DOCTYPE html>
	<html>
	<head>
		<title>Go URL Shortener</title>
		<!-- 1. Load Google Material Icons Library -->
		<link href="https://googleapis.com" rel="stylesheet">
		<style>
			body { font-family: Arial, sans-serif; max-width: 500px; margin: 50px auto; padding: 20px; background-color: #f4f7f6; }
			h2 { color: #333; text-align: center; display: flex; align-items: center; justify-content: center; gap: 10px; }
			form { background: white; padding: 20px; border-radius: 8px; box-shadow: 0 4px 6px rgba(0,0,0,0.1); }
			label { display: flex; align-items: center; gap: 5px; font-weight: bold; color: #555; }
			input[type="url"] { width: 100%; padding: 10px; margin: 10px 0; border: 1px solid #ccc; border-radius: 4px; box-sizing: border-box; }
			button { width: 100%; padding: 10px; background-color: #007bff; color: white; border: none; border-radius: 4px; cursor: pointer; font-size: 16px; display: flex; align-items: center; justify-content: center; gap: 8px; }
			button:hover { background-color: #0056b3; }
			/* Custom styling to align icons nicely with text */
			.material-icons { vertical-align: middle; }
		</style>
	</head>
	<body>

		<h2><span class="material-icons" style="font-size: 32px; color: #007bff;">link</span> Go URL Shortener</h2>
		
		<form action="/shorten" method="GET">
			<label><span class="material-icons">input</span> Enter a Long URL:</label>
			<input type="url" name="url" placeholder="https://example.com" required>
			<button>
				<span class="material-icons">bolt</span> Shorten URL
			</button>
		</form>
	</body>
	</html>`
	fmt.Fprintln(w, html)

}

// short the code 
func shortenHandler(w http.ResponseWriter, r *http.Request){
	longURL := r.URL.Query().Get("url")
	// helps track the url

	if longURL == "" {
		http.Error(w, "missing a parameter 'url'", http.StatusBadRequest)
		return
	}

	code := getHashCode(longURL)

	mu.Lock()

	// code := getHashCode(longURL)
	urlStore[code] = longURL
	mu.Unlock()

	saveDatabase()

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprintf(w, `
		<!DOCTYPE html>
		<html>
		<head>
			<link href="https://googleapis.com" rel="stylesheet">
			<style>
				body { font-family: Arial, sans-serif; text-align: center; margin-top: 50px; background-color: #f4f7f6; }
				.card { background: white; max-width: 400px; margin: 0 auto; padding: 30px; border-radius: 8px; box-shadow: 0 4px 6px rgba(0,0,0,0.1); }
				.success-icon { font-size: 48px; color: #28a745; }
				a { color: #007bff; text-decoration: none; font-weight: bold; }
				a:hover { text-decoration: underline; }
			</style>
		</head>
		<body>
			<div class="card">
				<span class="material-icons success-icon">check_circle</span>
				<h3>Your link is ready!</h3>
				<p><a href="http://localhost:8080/r/%s" target="_blank">http://localhost:8080/r/%s</a></p>
				<br>
				<a href="/" style="font-size: 14px; color: #666;">Shorten another URL</a>
			</div>
		</body>
		</html>
	`, code, code)


}

func redirectHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("Browser requested redirect path: %s", r.URL.Path)

	
	if len(r.URL.Path) < 4 {
		http.Error(w, "link is short", http.StatusBadRequest)
	}

	code := r.URL.Path[3:]
	mu.Lock()
	longURL, exits := urlStore[code]
	mu.Unlock()
	// fmt.Println(longURL)
	// log.Printf("Searching for code: '%s' -> Found URL: '%s' (Exists: %v)", code, longURL, exists)

	if !exits {
		http.Error(w, "Short URL not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, longURL, http.StatusFound)
	return
}

func main() {
	loadDataBase()

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/shorten", shortenHandler)
	http.HandleFunc("/r/", redirectHandler)


	log.Println("Starting server http://localhost:8080/s")
	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		log.Println("erroring starting serving", err)
	}
}