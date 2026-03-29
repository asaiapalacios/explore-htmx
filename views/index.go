package views

import (
	"html/template"
	"io"
)

var homeTmpl = template.Must(template.ParseFiles("views/index.html"))

func RenderHomePage(w io.Writer) error {
	return homeTmpl.Execute(w, nil)
}
