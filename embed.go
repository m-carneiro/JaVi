package tmpl

import (
	"embed"
	"html/template"
	"log"
)

//go:embed templates/*.html templates/partials/*.html
var templatesFS embed.FS

func MustLoad() *template.Template {
	t := template.New("base")
	parsed, err := t.ParseFS(templatesFS, "templates/*.html", "templates/partials/*.html")
	if err != nil {
		log.Fatalf("erro carregando templates: %v", err)
	}
	return parsed
}
