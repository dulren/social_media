package render

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

type Page struct {
	Title       string
	Template    string
	Data        any
	Status      int
	DisableCard bool
}

type layoutData struct {
	Title   string
	Content template.HTML
	UseCard bool
}

var templates *template.Template

func InitTemplates() {
	templates = template.Must(template.ParseGlob(filepath.Join("web", "templates", "*.html")))
}

func Render(w http.ResponseWriter, page Page) {
	if templates == nil {
		http.Error(w, "templates not initialised", http.StatusInternalServerError)
		return
	}

	if page.Template == "" {
		http.Error(w, "template is required", http.StatusInternalServerError)
		return
	}

	title := page.Title
	if title == "" {
		title = "Social Media"
	}

	var body bytes.Buffer
	if err := templates.ExecuteTemplate(&body, page.Template, page.Data); err != nil {
		log.Printf("render: failed to execute template %q: %v", page.Template, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if page.Status != 0 && page.Status != http.StatusOK {
		w.WriteHeader(page.Status)
	}

	data := layoutData{
		Title:   title,
		Content: template.HTML(body.String()),
		UseCard: !page.DisableCard,
	}

	if err := templates.ExecuteTemplate(w, "base.html", data); err != nil {
		log.Printf("render: failed to execute base template: %v", err)
		fmt.Fprint(w, "Internal Server Error")
	}
}
