package handler

import (
	"bytes"
	"log"
	"net/http"
)

type BaseData struct {
	// TODO: update when auth is ready. Can be used for shared data across views (e.g. current user, auth state)
}

type ErrorData struct {
	BaseData
	Code    int
	Title   string
	Message string
}

// Render executes the named template into a buffer and writes the HTTP response.
func (h *Handler) Render(w http.ResponseWriter, status int, tmplName string, data any) {
	tmpl, ok := h.template[tmplName]
	if !ok {
		log.Printf("Error: template %q not found in cache", tmplName)
		h.RenderError(w, http.StatusInternalServerError)
		return
	}


	var buffer bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buffer, "layout", data); err != nil {
		log.Printf("Error: failed to render template %q: %v", tmplName, err)
		if tmplName == "error" {
			http.Error(w, http.StatusText(status), status)
			return
		}
		h.RenderError(w, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(status)
	if _, err := buffer.WriteTo(w); err != nil {
		log.Printf("Error: failed to write response: %v", err)
	}
}

// RenderError formats and renders an error page with the given HTTP status code.
func (h *Handler) RenderError(w http.ResponseWriter, status int, customMessage ...string) {
	msg := http.StatusText(status)
	if len(customMessage) > 0 && customMessage[0] != "" {
		msg = customMessage[0]
	}

	data := &ErrorData{
		Code:    status,
		Title:   http.StatusText(status),
		Message: msg,
	}

	h.Render(w, status, "error", data)

}

//func loadTemplates() (map[string]*template.Template, error) {
//
//	tmpl := make(map[string]*template.Template)
//
//	home, err := template.ParseFiles(
//		"ui/template/layout.gohtml",
//		"ui/template/home.gohtml",
//		"ui/template/post.gohtml",
//	)
//
//	if err != nil {
//		return nil, err
//	}
//
//	tmpl["home"] = home
//
//	err500, err := template.ParseFiles(
//		"ui/template/layout.gohtml",
//		"ui/template/error500.gohtml",
//	)
//
//	if err != nil {
//		return nil, err
//	}
//
//	tmpl["error500"] = err500
//
//	return tmpl, nil
//}
