// Command build renders the site to static HTML files for GitHub Pages.
//
//	go run ./cmd/build              # writes ./dist
//	go run ./cmd/build -serve :3000 # writes ./dist and serves it locally
package main

import (
	"context"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/a-h/templ"
	"github.com/lsig/personal_website/model"
	"github.com/lsig/personal_website/view/about"
	"github.com/lsig/personal_website/view/base"
	"github.com/lsig/personal_website/view/components"
	"github.com/lsig/personal_website/view/contact"
	"github.com/lsig/personal_website/view/home"
	"github.com/lsig/personal_website/view/projects"
)

func pages() map[string]templ.Component {
	p := map[string]templ.Component{
		"index.html":    base.Show(),
		"home.html":     home.Show(model.Home{Title: "Logi's page"}),
		"about.html":    about.Show(),
		"projects.html": projects.Show(),
		"contact.html":  contact.Show(),
	}
	for i, project := range model.Projects {
		p[fmt.Sprintf("projects/%d.html", i+1)] = components.Project(project)
	}
	return p
}

func main() {
	out := flag.String("out", "dist", "output directory")
	serve := flag.String("serve", "", "address to serve the output on after building, e.g. :3000")
	flag.Parse()

	if err := os.RemoveAll(*out); err != nil {
		log.Fatal(err)
	}
	for name, page := range pages() {
		if err := render(filepath.Join(*out, name), page); err != nil {
			log.Fatalf("%s: %v", name, err)
		}
	}
	if err := copyDir("static", filepath.Join(*out, "static")); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(*out, "CNAME"), []byte("logis.dev\n"), 0o644); err != nil {
		log.Fatal(err)
	}
	log.Printf("site written to %s", *out)

	if *serve != "" {
		log.Printf("serving on http://localhost%s", *serve)
		log.Fatal(http.ListenAndServe(*serve, http.FileServer(http.Dir(*out))))
	}
}

func render(path string, c templ.Component) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return c.Render(context.Background(), f)
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
