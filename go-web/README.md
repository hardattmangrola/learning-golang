# Go Web Development

## 1. HTTP Handler Fundamentals

Go's `net/http` package provides the building blocks for creating HTTP servers.

A typical HTTP handler receives two arguments:

```go
func handler(w http.ResponseWriter, r *http.Request)
```

- **`http.ResponseWriter` (`w`):** Used to construct and send the HTTP response to the client. You can write text, HTML, JSON, headers, and status codes.
- **`http.Request` (`r`):** Contains information about the incoming HTTP request, including URL, HTTP method, headers, query parameters, and request body.

Example:

```go
http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Welcome to my website!")
})
```

## 2. Serving Static Files

Use Go's built-in `http.FileServer` to serve static assets such as images, CSS, JavaScript, and HTML files.

```go
fs := http.FileServer(http.Dir("./static"))
http.Handle("/static/", http.StripPrefix("/static/", fs))
```

**How it works:**

1. `http.Dir("./static")` specifies the directory containing static files.
2. `http.FileServer()` creates an HTTP handler that serves files from that directory.
3. `http.StripPrefix("/static/", fs)` removes the URL prefix before passing the request to the file server.
4. `http.Handle()` registers the handler for URLs beginning with `/static/`.

Example project structure:

```text
project/
├── main.go
└── static/
    ├── golang.png
    ├── style.css
    └── script.js
```

Access the image using:

```text
http://localhost:8080/static/golang.png
```

Go automatically determines the appropriate MIME content type for files it serves.

## 3. Routing Using Gorilla Mux

Go's standard `net/http` package provides basic routing. For more advanced routing, we can use the third-party `gorilla/mux` package.

### Installation

```bash
go get github.com/gorilla/mux
```

### Creating a Router

```go
r := mux.NewRouter()
```

The router receives incoming HTTP requests and dispatches them to registered handlers based on their matching routes.

### Registering Routes with URL Parameters

Gorilla Mux supports dynamic URL segments using `{parameter}` syntax.

```go
r.HandleFunc("/books/{title}/page/{page}",
    func(w http.ResponseWriter, r *http.Request) {
        vars := mux.Vars(r)

        title := vars["title"]
        page := vars["page"]

        fmt.Fprintf(w, "Book: %s, Page: %s", title, page)
    })
```

For example, requesting:

```text
GET /books/go-programming-language/page/10
```

Produces:

```text
Book: go-programming-language, Page: 10
```

**Important:** `mux.Vars(r)` extracts the dynamic URL parameters and returns them as a `map[string]string`.

### Registering HTTP Methods

Routes can be restricted to specific HTTP methods.

```go
r.HandleFunc("/books", CreateBook).Methods("POST")
r.HandleFunc("/books/{id}", GetBook).Methods("GET")
r.HandleFunc("/books/{id}", UpdateBook).Methods("PUT")
r.HandleFunc("/books/{id}", DeleteBook).Methods("DELETE")
```

### Hostname and Scheme Restrictions

Routes can also be restricted based on hostname and protocol.

```go
r.HandleFunc("/books", BookHandler).
    Host("www.mybookstore.com")

r.HandleFunc("/secure", SecureHandler).
    Schemes("https")
```

### Path Prefixes and Subrouters

Subrouters help organise routes belonging to the same resource or module.

```go
bookRouter := r.PathPrefix("/books").Subrouter()

bookRouter.HandleFunc("/", AllBooks)
bookRouter.HandleFunc("/{title}", GetBook)
```

This is useful when building larger applications with separate modules such as users, books, orders, and products.

