// package main

// import (
// 	"html/template"
// 	"net/http"
// )

// type Todo struct {
// 	Title string
// 	Done  bool
// }
// type TodoPageData struct {
// 	PageTitle string
// 	Todos     []Todo
// }

//	func main() {
//		tmpl := template.Must(template.ParseFiles("layout.html"))
//		http.HandleFunc("/todo", func(w http.ResponseWriter, r *http.Request) {
//			data := TodoPageData{
//				PageTitle: "MyToDo List",
//				Todos: []Todo{
//					{Title: "Task 1", Done: true},
//					{Title: "Task 2", Done: false},
//					{Title: "Task 3", Done: true},
//				},
//			}
//			tmpl.Execute(w, data)
//		})
//		http.ListenAndServe(":80", nil)
//	}
package main

import (
	"html/template"
	"net/http"
)

type ContactDetails struct {
	Email   string
	Subject string
	Message string
}

func main() {
	tmpl := template.Must(template.ParseFiles("forms.html"))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			tmpl.Execute(w, nil)
			return
		}

		details := ContactDetails{
			Email:   r.FormValue("email"),
			Subject: r.FormValue("subject"),
			Message: r.FormValue("message"),
		}

		// do something with details
		_ = details

		tmpl.Execute(w, struct{ Success bool }{true})
	})

	http.ListenAndServe(":8080", nil)
}
