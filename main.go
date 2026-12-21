package main

import (
	"fmt"
	"net/http"

	"github.com/MateuszPietrzak/mpietrzak-net/templates/pages"
	"github.com/MateuszPietrzak/mpietrzak-net/templates/pages/projects"
	"github.com/a-h/templ"
)

func main() {
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.Handle("/", templ.Handler(pages.Home()))
	http.Handle("/projects", templ.Handler(pages.Projects()))
	http.Handle("/contact", templ.Handler(pages.Contact()))
	http.Handle("/friends", templ.Handler(pages.Friends()))

	http.Handle("/projects/jumping-doodle", templ.Handler(projects.JumpingDoodle()))
	http.Handle("/projects/advent-of-code", templ.Handler(projects.AdventOfCode()))
	http.Handle("/projects/graphics-programming", templ.Handler(projects.GraphicsProgramming()))
	http.Handle("/projects/3class", templ.Handler(projects.ThreeClass()))
	http.Handle("/projects/code-golf", templ.Handler(projects.CodeGolf()))
	http.Handle("/projects/clock", templ.Handler(projects.Clock()))

	fmt.Println("Listening on :9090")
	http.ListenAndServe(":9090", nil)

}
