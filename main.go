package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	// Get the current working directory
	wd, err := os.Getwd()
	if err != nil {
		log.Fatal("Error getting working directory:", err)
	}

	// Serve static files (CSS, JS, images)
	staticDir := filepath.Join(wd, "static")
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir))))

	// Serve media files (portfolio images, team photos)
	mediaDir := filepath.Join(wd, "media")
	http.Handle("/media/", http.StripPrefix("/media/", http.FileServer(http.Dir(mediaDir))))

	// Serve the main index.html page
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// If requesting root path, serve index-fa.html (Persian/Farsi version - default)
		if r.URL.Path == "/" {
			indexFaPath := filepath.Join(wd, "index-fa.html")
			http.ServeFile(w, r, indexFaPath)
			return
		}
		
		// If requesting English version
		if r.URL.Path == "/en" {
			indexPath := filepath.Join(wd, "index.html")
			http.ServeFile(w, r, indexPath)
			return
		}
		
		// For other paths, return 404
		http.NotFound(w, r)
	})

	// Handle contact form submission (basic implementation)
	http.HandleFunc("/contact", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Parse form data
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Error parsing form", http.StatusBadRequest)
			return
		}

		name := r.FormValue("name")
		email := r.FormValue("email")
		subject := r.FormValue("subject")
		message := r.FormValue("message")

		// Basic validation
		if name == "" || email == "" || subject == "" || message == "" {
			http.Error(w, "All fields are required", http.StatusBadRequest)
			return
		}

		// In a real application, you would save this to a database
		// or send an email. For now, we'll just log it.
		log.Printf("Contact form submission:")
		log.Printf("Name: %s", name)
		log.Printf("Email: %s", email)
		log.Printf("Subject: %s", subject)
		log.Printf("Message: %s", message)

		// Redirect back to the homepage with a success message
		// In a real application, you might show a success page
		http.Redirect(w, r, "/?message=sent", http.StatusSeeOther)
	})

	port := ":8080"
	
	// Check if PORT environment variable is set (useful for deployment)
	if envPort := os.Getenv("PORT"); envPort != "" {
		port = ":" + envPort
	}

	fmt.Printf("🚀 SkyPardaz Portfolio server starting on http://localhost%s\n", port)
	fmt.Println("📁 Static files served from: ./static/")
	fmt.Println("📁 Media files served from: ./media/")
	fmt.Println("🌐 Visit: http://localhost" + port)
	
	log.Fatal(http.ListenAndServe(port, nil))
}