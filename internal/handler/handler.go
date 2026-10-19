package handler

import (
	"fmt"
	"forum/internal/service"
	"html/template"
)

type Handler struct {
	service  *service.Service
	template map[string]*template.Template
}

func NewHandler(s *service.Service) (*Handler, error) {
	tmpl, err := loadTemplates()
	if err != nil {
		return nil, err
	}

	return &Handler{
		service:  s,
		template: tmpl,
	}, nil
}

func loadTemplates() (map[string]*template.Template, error) {
	// TODO: add template names here, except base template "layout"
	templateNames := []string{
		"home",
		"postpage",
		"posts",
		"search",
		"createpost",
		"login",
		"register",
		"profile",
		"owner",
		"error",
	}

	tmpl := make(map[string]*template.Template)
	var err error

	for _, name := range templateNames {
		tmpl[name], err = template.ParseFiles(
			"ui/template/layout.gohtml",
			"ui/template/"+name+".gohtml",
		)
		if err != nil {
			return nil, fmt.Errorf("parse layout and %s templates: %w", name, err)
		}
	}

	return tmpl, nil
}
