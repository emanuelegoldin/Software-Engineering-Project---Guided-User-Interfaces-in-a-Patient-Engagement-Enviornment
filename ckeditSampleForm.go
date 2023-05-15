package main

import (
	"fmt"
	"net/http"
	"unicode"
)

func main() {
	// Register the handler function for the root path
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Check if the form was submitted
		if r.Method == "POST" {
			// Get the form values
			name := r.FormValue("name")
			birthdate := r.FormValue("birthdate")
			country := r.FormValue("country")
			description := r.FormValue("description")

			// Check if the name contains any numbers
			for _, r := range name {
				if unicode.IsNumber(r) {
					// If the name contains a number, display an error message
					w.Header().Set("Content-Type", "text/html")
					fmt.Fprint(w, `
						<html>
							<head>
								<title>My Form</title>
								<script src="https://cdn.ckeditor.com/ckeditor5/29.0.0/classic/ckeditor.js"></script>
							</head>
							<body>
								<h1>Error</h1>
								<p>The name field cannot contain any numbers.</p>
								<a href="/">Back to form</a>
							</body>
						</html>
					`)
					return
				}
			}

			// Print the form values to the console
			fmt.Printf("Name: %s\nBirthdate: %s\nCountry: %s\nDescription: %s\n", name, birthdate, country, description)

			// Redirect to the homepage after submitting the form
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		// Otherwise, render the form page
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `
			<html>
				<head>
					<title>My Form</title>
					<script src="https://cdn.ckeditor.com/ckeditor5/29.0.0/classic/ckeditor.js"></script>
				</head>
				<body>
					<h1>My Form</h1>
					<form method="POST">
						<label for="name">Name:</label>
						<input type="text" id="name" name="name" required><br><br>
						<label for="birthdate">Birthdate:</label>
						<input type="date" id="birthdate" name="birthdate" required><br><br>
						<label for="country">Country:</label>
						<input type="text" id="country" name="country" required><br><br>
						<label for="description">Description:</label><br>
						<textarea id="description" name="description" rows="5"></textarea><br><br>
						<input type="submit" value="Submit">
					</form>
					<script>
						ClassicEditor
							.create( document.querySelector( '#description' ) )
							.catch( error => {
								console.error( error );
							} );
					</script>
				</body>
			</html>
		`)
	})

	// Start the HTTP server
	http.ListenAndServe(":8080", nil)
}
