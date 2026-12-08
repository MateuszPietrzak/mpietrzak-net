package main

import (
	"fmt"
	"net/http"

	"github.com/MateuszPietrzak/mpietrzak-net/templates/pages"
	"github.com/a-h/templ"
)

func main() {
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.Handle("/", templ.Handler(pages.Home()))
	http.Handle("/projects", templ.Handler(pages.Projects()))
	http.Handle("/contact", templ.Handler(pages.Contact()))
	http.Handle("/friends", templ.Handler(pages.Friends()))

	fmt.Println("Listening on :8080")
	http.ListenAndServe(":8080", nil)

}
