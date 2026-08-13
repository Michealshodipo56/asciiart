package main

import (
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
	"strings"
)

func main() {
	// Serve CSS file from root
	http.HandleFunc("/style.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		http.ServeFile(w, r, "style.css")
	})

	// Serve static files (CSS, JS, images) with proper headers
	fs := http.FileServer(http.Dir("template/"))
	http.Handle("/template/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Add proper headers for CSS files
		if strings.HasSuffix(r.URL.Path, ".css") {
			w.Header().Set("Content-Type", "text/css")
		}
		// Remove /template/ prefix and serve
		http.StripPrefix("/template/", fs).ServeHTTP(w, r)
	}))

	// Handle root path and ASCII art generation
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.Error(w, "404 not found", http.StatusNotFound)
			return
		}

		switch r.Method {
		case "GET":
			// Serve the main page
			tmplPath := filepath.Join("template", "index.html")
			tmpl, err := template.ParseFiles(tmplPath)
			if err != nil {
				http.Error(w, "500 internal server error: "+err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)

			// Pass empty string initially
			tmpl.Execute(w, "")

		case "POST":
			// Handle ASCII art generation
			err := r.ParseForm()
			if err != nil {
				http.Error(w, "400 bad request", http.StatusBadRequest)
				return
			}

			text := r.FormValue("text")
			banner := r.FormValue("banner")

			// Default banner if not specified
			if banner == "" {
				banner = "standard"
			}

			// Validate banner
			validBanners := map[string]bool{
				"standard":   true,
				"shadow":     true,
				"thinkertoy": true,
			}

			if !validBanners[banner] {
				banner = "standard"
			}

			// Generate ASCII art
			asciiArt, err := ascii(text, banner)
			if err != nil {
				http.Error(w, "500 internal server error: "+err.Error(), http.StatusInternalServerError)
				return
			}

			// Parse template and return with ASCII art
			tmplPath := filepath.Join("template", "index.html")
			tmpl, err := template.ParseFiles(tmplPath)
			if err != nil {
				http.Error(w, "500 internal server error: "+err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			tmpl.Execute(w, asciiArt)

		default:
			http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
		}
	})

	fmt.Println("Server is running on http://localhost:8080")
	fmt.Println("Open your browser and navigate to the above URL")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("Failed to start server: %v\n", err)
	}
}
