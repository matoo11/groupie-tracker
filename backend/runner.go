package hello

import (
	"fmt"
	"net/http"
	"text/template"
)

type datas struct {
	Artist    artist
	Relation relatio
}

type errorPage struct {
}

func Asdf(w http.ResponseWriter, r *http.Request) {

	if r.URL.Path != "/" {
		http.Error(w, "Error 404", http.StatusNotFound)
		return
	}
	art := Artist()

	tmpl, err := template.ParseFiles("../groupie-tracker/frontend/index.html")
	if err != nil {
		fmt.Println("Error parsing template:", err)
		

		return
	}

	err = tmpl.Execute(w, art)
	if err != nil {
		fmt.Println("error exe")
		return
	}

}

func Card(w http.ResponseWriter, r *http.Request) {
	idn := r.URL.Query().Get("content")
	art := Artist()
	// location := Locations().Index
	// datee := Dates().Index
	relat := Relation().Index
	b := false
	index := 0

	for i, f := range art {
		if f.Name == idn {
			b = true
			index = i
			break
		}
	}

	if !b {
		http.Error(w, "content Not found", http.StatusNotFound)
		return
	}

	tmpl, err := template.ParseFiles("../groupie-tracker/frontend/content.html")
	if err != nil {
		fmt.Println("Error parsing template:", err)
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	data := datas{Artist: art[index], Relation: relat[index]  }

	err = tmpl.Execute(w, data)
	if err != nil {
		fmt.Println("content error")
		return
	}

}

// func eror(w http.ResponseWriter, r *http.Request) {

// }
