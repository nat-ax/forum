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

	var err error

	tmpl, err := loadTemplates()
	if err != nil {
		log.Fatal(err)
	}

	return &Handler{
		service:  s,
		template: tmpl,
	}
}

func loadTemplates() (map[string]*template.Template, error) {

	tmpl := make(map[string]*template.Template)

	home, err := template.ParseFiles(
		"ui/template/layout.gohtml",
		"ui/template/home.gohtml",
		"ui/template/post.gohtml",
	)

	if err != nil {
		return nil, err
	}

	tmpl["home"] = home

	err500, err := template.ParseFiles(
		"ui/template/layout.gohtml",
		"ui/template/error500.gohtml",
	)

	if err != nil {
		return nil, err
	}

	tmpl["error500"] = err500

	return tmpl, nil
}
