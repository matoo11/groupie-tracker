package hello

import (
	"net/http"
	"text/template"
)

type datas struct {
	Artist   artist
	Relation relatio
}

type errorPage struct {
	ErrorMessage string
}

func Asdf(w http.ResponseWriter, r *http.Request) {

	etmpl, err := template.ParseFiles("../groupie-tracker/frontend/error.html")
	if err != nil {
		http.Error(w, "Error 500", http.StatusInternalServerError)
		return
	}

	if r.URL.Path != "/" {
		w.WriteHeader(http.StatusNotFound)
		m := errorPage{ErrorMessage: "Error 404"}
		errr := etmpl.Execute(w, m)
		if errr != nil {
			w.WriteHeader(http.StatusInternalServerError)
			http.Error(w, "Error 500", http.StatusInternalServerError)
		}
		return
	}
	art := Artist()

	tmpl, err := template.ParseFiles("../groupie-tracker/frontend/index.html")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		m := errorPage{ErrorMessage: "Error 500"}
		errr := etmpl.Execute(w, m)

		if errr != nil {
			w.WriteHeader(http.StatusInternalServerError)
			http.Error(w, "Error 500", http.StatusInternalServerError)
		}

		// fmt.Println("Error parsing template:", err)

		return
	}

	err = tmpl.Execute(w, art)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		m := errorPage{ErrorMessage: "Error 500"}
		errr := etmpl.Execute(w, m)
		if errr != nil {
			w.WriteHeader(http.StatusInternalServerError)
			http.Error(w, "Error 500", http.StatusInternalServerError)
		}
		// fmt.Println("error exe")
		return
	}

}

func Card(w http.ResponseWriter, r *http.Request) {
	idn := r.URL.Query().Get("content")
	art := Artist()
	// location := Locations().Index
	// datee := Dates().Index
	relat := Relation().Index

	etmpl, err := template.ParseFiles("../groupie-tracker/frontend/error.html")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		http.Error(w, "Error 500", http.StatusInternalServerError)
	}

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
		w.WriteHeader(http.StatusNotFound)
		m := errorPage{ErrorMessage: "Error 404"}
		errr := etmpl.Execute(w, m)
		if errr != nil {
			w.WriteHeader(http.StatusInternalServerError)
			http.Error(w, "Error 500", http.StatusInternalServerError)
		}
		// http.Error(w, "content Not found", http.StatusNotFound)
		return
	}

	tmpl, err := template.ParseFiles("../groupie-tracker/frontend/content.html")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		m := errorPage{ErrorMessage: "Error 500"}
		errr := etmpl.Execute(w, m)
		if errr != nil {
			w.WriteHeader(http.StatusInternalServerError)
			http.Error(w, "Error 500", http.StatusInternalServerError)
		}
		// fmt.Println("Error parsing template:", err)
		// http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	data := datas{Artist: art[index], Relation: relat[index]}

	err = tmpl.Execute(w, data)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		m := errorPage{ErrorMessage: "Error 404"}
		errr := etmpl.Execute(w, m)
		if errr != nil {
			w.WriteHeader(http.StatusInternalServerError)
			http.Error(w, "Error 500", http.StatusInternalServerError)
		}
		// fmt.Println("content error")
		return
	}

}

// func eror(w http.ResponseWriter, r *http.Request) {

// }
