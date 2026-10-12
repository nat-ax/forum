package handler

import (
	"fmt"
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
	)

	if err != nil {
		return nil, fmt.Errorf("error parsing home template: %w", err)
	}

	post, err := template.ParseFiles(
		"ui/template/layout.gohtml",
		"ui/template/postpage.gohtml",
	)

	if err != nil {
		return nil, fmt.Errorf("error parsing post template: %w", err)
	}

	posts, err := template.ParseFiles(
		"ui/template/layout.gohtml",
		"ui/template/posts.gohtml",
	)
	if err != nil {
		return nil, fmt.Errorf("error parsing posts template: %w", err)
	}
	tmpl["posts"] = posts

	createPost, err := template.ParseFiles(
		"ui/template/layout.gohtml",
		"ui/template/createpost.gohtml",
	)
	if err != nil {
		return nil, fmt.Errorf("error parsing create post template: %w", err)
	}
	tmpl["createpost"] = createPost

	tmpl["home"] = home
	tmpl["post"] = post

	err500, err := template.ParseFiles(
		"ui/template/layout.gohtml",
		"ui/template/error.gohtml",
	)

	if err != nil {
		return nil, err
	}

	tmpl["error"] = err500

	return tmpl, nil
}
