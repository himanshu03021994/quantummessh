package main

import (
	"fmt"
	"net/http"
)

func main() {
	// 1. Serve static files (HTML, CSS, JS, Videos)
	fs := http.FileServer(http.Dir("./"))
	http.Handle("/", fs)

	// 2. Handle Form Submission
	http.HandleFunc("/submit-form", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		// Parse the form data
		err := r.ParseForm()
		if err != nil {
			fmt.Fprintf(w, "Error parsing form: %v", err)
			return
		}

		name := r.FormValue("name")
		email := r.FormValue("email")
		service := r.FormValue("service")
		message := r.FormValue("message")

		// For now, we print to the console. 
		// Later, you can add code here to send an email or save to DB.
		fmt.Printf("New Lead Received!\nName: %s\nEmail: %s\nService: %s\nMessage: %s\n", name, email, service, message)

		// Redirect back to a 'Thank You' message or Home
		fmt.Fprintf(w, "<h1>Thank you, %s!</h1><p>We will contact you soon about %s.</p><a href='/'>Back to Home</a>", name, service)
	})

	fmt.Println("Quantum Messh server started at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}