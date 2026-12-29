package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/mail"
	"strings"
)

func writeJson(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

//go:embed templates/*.html
var files embed.FS

func main() {
	err := http.ListenAndServe(":8080", routes())
	if err != nil {
		log.Fatal(err)
	}
}

func routes() *http.ServeMux {
	mux := http.NewServeMux()
	var tmpl = template.Must(template.ParseFS(files, "templates/*.html"))

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		tmpl.ExecuteTemplate(w, "home.html", map[string]string{"Title": "Contact us"})
	})

	mux.HandleFunc("POST /api/messages", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		var m message

		if err := dec.Decode(&m); err != nil {
			writeJson(w, 400, map[string]string{"Message": "The request is not valid JSON"})
			return
		}

		if errs := m.validate(); len(errs) > 0 {
			writeJson(w, 400, map[string]string{"Message": "Fill all the required fields"})
			fmt.Println(errs)
			return
		}

		writeJson(w, 200, map[string]string{"Message": "Received the message"})
	})

	return mux
}

func (m message) validate() map[string]string {
	errs := map[string]string{}

	if strings.TrimSpace(m.Name) == "" {
		errs["Name"] = "Name is required"
	}
	if _, err := mail.ParseAddress(m.Email); err != nil {
		errs["Email"] = "The email address is invalid"
	}
	if n := len([]rune(strings.TrimSpace(m.Message))); n < 10 || n > 100 {
		errs["Message"] = "Message must be between 10 and 100 characters"
	}

	return errs
}

type message struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}
