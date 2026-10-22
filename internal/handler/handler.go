package handler

import (
	"fmt"
	"forum/internal/service"
	"html/template"
	"net/http"

	authPackage "github.com/markusnieminen1/goauth"
	authhandlers "github.com/markusnieminen1/goauth/handlers"
)

type Handler struct {
	service  *service.Service
	template map[string]*template.Template
	auth     *authPackage.App
}

// requestOwnerID retrieves the authenticated user's ID from request context, or 0 if unauthenticated.
func (h *Handler) requestOwnerID(r *http.Request) int64 {
	if id := authhandlers.UserID(r); id != nil {
		return *id
	}
	return 0
}

// baseData returns a BaseData struct initialized with the authenticated user ID.
func (h *Handler) baseData(r *http.Request) BaseData {
	return BaseData{
		OwnerID: h.requestOwnerID(r),
	}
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
	funcs := template.FuncMap{
		"commentCount": countComments,
		"commentView":  newCommentTemplateData,
	}

	for _, name := range templateNames {
		tmpl[name], err = template.New("layout.gohtml").Funcs(funcs).ParseFiles(
			"ui/template/layout.gohtml",
			"ui/template/"+name+".gohtml",
		)
		if err != nil {
			return nil, fmt.Errorf("parse layout and %s templates: %w", name, err)
		}
	}

	return tmpl, nil
}
