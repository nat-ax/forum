package handler

import (
	"bytes"
	"log"
	"net/http"
)

type Data interface {
	StatusCode() int
}

type BaseData struct {
	Code int
}

func (d BaseData) StatusCode() int {
	if d.Code == 0 {
		return http.StatusOK
	}
	return d.Code
}

func (h *Handler) Render(w http.ResponseWriter, tmplName string, d Data) {
	var buffer bytes.Buffer

	if err := h.template[tmplName].ExecuteTemplate(&buffer, "layout", d); err != nil {
		log.Println("Failed to render page", err)
		w.WriteHeader(http.StatusInternalServerError)
		h.template["error500"].ExecuteTemplate(w, "layout", nil)
		return
	}

	w.WriteHeader(d.StatusCode())
	if _, err := buffer.WriteTo(w); err != nil {
		log.Println("Failed to write response", err)
		h.template["error500"].ExecuteTemplate(w, "layout", nil)
	}
}
