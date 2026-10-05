package handler

import (
	"forum/internal/service"
	"html/template"
	"log"
)

type Handler struct {
	service  *service.Service
	template map[string]*template.Template
}

func NewHandler(s *service.Service) *Handler {
	templateNames := []string{"home", "error", "register"} // TODO: add template names here, except base template "layout"

	tmpl := make(map[string]*template.Template)
	var err error

	for _, name := range templateNames {
		tmpl[name], err = template.ParseFiles(
			"ui/template/layout.gohtml",
			"ui/template/"+name+".gohtml",
		)
		if err != nil {
			log.Printf("Error: %s template: %v", name, err)
		}
	}

	return &Handler{
		service:  s,
		template: tmpl,
	}
}
