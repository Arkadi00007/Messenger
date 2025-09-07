package views

import "html/template"

var Templates = template.Must(template.ParseGlob("frontend/*.html"))
