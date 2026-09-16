package handler

import (
	"forum/internal/service"
	"html/template"
	"log"

	"github.com/go-playground/validator/v10"
)

type Handler struct {
	service     *service.Service
	postService *service.PostService
	template    map[string]*template.Template
	validate    *validator.Validate
}

func NewHandler(
	s *service.Service,
	postSvc *service.PostService,
) *Handler {
	templateNames := []string{"home", "error500"} // TODO: add template names here, except base template "layout"

	validate := validator.New()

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
		service:     s,
		postService: postSvc,
		template:    tmpl,
		validate:    validate,
	}
}
