package handler

import (
	"fmt"
	"forum/internal/service"
	"html/template"

	authPackage "github.com/markusnieminen1/goauth"
)

type Handler struct {
	service  *service.Service
	template map[string]*template.Template
	auth     *authPackage.App
}

func NewHandler(s *service.Service, a *authPackage.App) (*Handler, error) {
	tmpl, err := loadTemplates()
	if err != nil {
		return nil, err
	}

	return &Handler{
		service:  s,
		template: tmpl,
		auth:     a,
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
