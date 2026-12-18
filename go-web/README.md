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

## 5. MySQL Database Connectivity

Go uses the standard `database/sql` package to interact with SQL databases. A database-specific driver handles the actual communication.

### Installation & Connection

```bash
go get github.com/go-sql-driver/mysql
```

```go
import (
    "database/sql"
    _ "github.com/go-sql-driver/mysql"
)

db, err := sql.Open("mysql", "username:password@(127.0.0.1:3306)/dbname?parseTime=true")
if err != nil {
    log.Fatal(err)
}
defer db.Close()

if err := db.Ping(); err != nil {
    log.Fatal(err)
}
```

- `sql.Open()` initializes the database handle; it doesn't necessarily establish a connection immediately.
- `db.Ping()` verifies database connectivity.
- `parseTime=true` converts MySQL DATETIME values into Go's `time.Time`.
- `database/sql` manages a connection pool.

### Creating Tables & Inserting Records

Use `db.Exec()` for SQL statements that don't return rows (CREATE, INSERT, UPDATE, DELETE).

```go
_, err := db.Exec(`
    CREATE TABLE users (
        id INT AUTO_INCREMENT PRIMARY KEY,
        username TEXT NOT NULL,
        password TEXT NOT NULL,
        created_at DATETIME
    )
`)

result, err := db.Exec(
    `INSERT INTO users (username, password, created_at)
     VALUES (?, ?, ?)`,
    "johndoe", "secret", time.Now(),
)

id, err := result.LastInsertId()
```

- Use `?` placeholders for parameterized queries to prevent SQL injection.
- `LastInsertId()` retrieves the auto-generated ID.

### Querying Records

**Single record – `QueryRow()`**

```go
var id int
var username string

err := db.QueryRow(
    `SELECT id, username FROM users WHERE id = ?`, 1,
).Scan(&id, &username)

if err != nil {
    log.Fatal(err)
}
```

**Multiple records – `Query()`**

```go
rows, err := db.Query(`SELECT id, username FROM users`)
if err != nil {
    log.Fatal(err)
}
defer rows.Close()

for rows.Next() {
    var id int
    var username string

    if err := rows.Scan(&id, &username); err != nil {
        log.Fatal(err)
    }
}

if err := rows.Err(); err != nil {
    log.Fatal(err)
}
```

- `QueryRow()` retrieves a single row; `Scan()` maps columns into variables.
- `Query()` retrieves multiple rows.
- `Next()` iterates through results.
- Always close rows and check `rows.Err()`.

### Deleting Records

```go
result, err := db.Exec(`DELETE FROM users WHERE id = ?`, 1)
if err != nil {
    log.Fatal(err)
}

affected, err := result.RowsAffected()
if err != nil {
    log.Fatal(err)
}

fmt.Println("Deleted rows:", affected)
```

- `RowsAffected()` returns the number of modified rows.
- Always use parameterized queries and appropriate WHERE conditions.

## 6. HTML Templates

Go's `html/template` package dynamically generates HTML pages using Go data structures. It automatically escapes dynamic values to protect against XSS attacks.

### Parsing Templates

```go
import "html/template"

// Parse template from file
tmpl, err := template.ParseFiles("layout.html")

// Alternatively, panic on parsing error
tmpl := template.Must(template.ParseFiles("layout.html"))
```

- `ParseFiles()` loads and parses HTML template files.
- `template.Must()` panics if parsing fails.

### Passing Data & Rendering Templates

```go
data := TodoPageData{
    PageTitle: "My Todo List",
    Todos: []Todo{
        {Title: "Task 1", Done: true},
        {Title: "Task 2", Done: false},
    },
}

err := tmpl.Execute(w, data)
```

- `Execute()` renders the template using the supplied data.
- `w` (`http.ResponseWriter`) sends the generated HTML to the browser.
- The passed Go struct becomes the template's root data (`.`).

### Template Syntax

| Syntax | Purpose |
|---|---|
| `{{.}}` | Access root data |
| `{{.PageTitle}}` | Access struct field |
| `{{range .Todos}}` | Iterate over a collection |
| `{{if .Done}}` | Conditional rendering |
| `{{else}}` | Alternative condition |
| `{{end}}` | Close control structure |
| `{{/* comment */}}` | Template comment |

Example (`layout.html`):

```html
<h1>{{.PageTitle}}</h1>

<ul>
    {{range .Todos}}
        {{if .Done}}
            <li class="done">{{.Title}}</li>
        {{else}}
            <li>{{.Title}}</li>
        {{end}}
    {{end}}
</ul>
```
## 7. Middleware

Middleware wraps an HTTP handler to execute additional logic before or after the handler. It helps implement reusable features like logging, authentication, request validation, and timing.

### Basic Middleware

A middleware accepts a handler and returns a new handler.

```go
func logging(f http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        log.Println(r.URL.Path) // Before handler
        f(w, r)                 // Execute original handler
    }
}
```

### Advanced Middleware & Chaining

Define a middleware type and create reusable middleware functions.

```go
type Middleware func(http.HandlerFunc) http.HandlerFunc
```

- `Logging()` measures and logs request processing time using `time.Now()` and `time.Since()`.
- `Method("GET")` validates the HTTP method and rejects invalid methods.
- `Chain()` applies multiple middlewares to a handler.

```go
http.HandleFunc("/", Chain(Hello, Method("GET"), Logging()))
```

**Execution flow:**
1. `Method("GET")` checks the request method.
2. `Logging()` starts the timer.
3. `Hello()` executes and writes the response.
4. `Logging()` records the total processing time.

## 8. JSON Handling

Go provides the `encoding/json` package to encode Go structs into JSON and decode JSON into Go structs.

### JSON Struct Tags

```go
type User struct {
    Firstname string `json:"firstname"`
    Lastname  string `json:"lastname"`
    Age       int    `json:"age"`
}
```

- Struct tags map Go fields to JSON keys.
- `json:"firstname"` maps `Firstname` to the JSON key `firstname`.

### Decoding JSON

Use `json.NewDecoder(r.Body).Decode(&user)` to parse incoming JSON request data into a Go struct.

```go
var user User
json.NewDecoder(r.Body).Decode(&user)
```

### Encoding JSON

Use `json.NewEncoder(w).Encode(data)` to convert a Go value into JSON and write it to the HTTP response.

```go
json.NewEncoder(w).Encode(user)
```

**Key takeaway:** `NewDecoder()` reads JSON from an input stream, while `NewEncoder()` writes JSON to an output stream.

---

## 9. Sessions

Sessions maintain user-specific state across multiple HTTP requests. Go's `gorilla/sessions` package provides cookie-based session management.

### Installation

```bash
go get github.com/gorilla/sessions
```

### Creating a Session Store

```go
var (
    key = []byte("your-secret-key")
    store = sessions.NewCookieStore(key)
)
```

- `NewCookieStore()` creates a cookie-based session store.
- The secret key signs and protects session cookies. Keep it secure and use a sufficiently strong key.

### Managing Sessions

```go
session, _ := store.Get(r, "cookie-name")

// Set session value
session.Values["authenticated"] = true

// Save session
session.Save(r, w)
```

### Authentication & Logout

- **Login:** Set `authenticated = true` and save the session.
- **Protected route:** Check whether the session's `authenticated` value is `true`; otherwise return `403 Forbidden`.
- **Logout:** Set `authenticated = false` and save the session.

**Key takeaway:** Sessions allow the server to recognize a user's state across requests, making them useful for login authentication and access control.
## 10. WebSockets

WebSockets enable **two-way, real-time communication** between a client and server over a persistent connection, unlike HTTP's request-response model. Go provides WebSocket support through the `gorilla/websocket` package.

### Installation

```bash
go get github.com/gorilla/websocket
```

### Upgrading HTTP to WebSocket

```go
var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
}
```

- `Upgrader` converts an HTTP connection into a WebSocket connection.
- `ReadBufferSize` and `WriteBufferSize` define buffers used for reading and writing messages.

### Reading & Writing Messages

```go
conn, err := upgrader.Upgrade(w, r, nil)
if err != nil {
    return
}

for {
    msgType, msg, err := conn.ReadMessage()
    if err != nil {
        return
    }

    err = conn.WriteMessage(msgType, msg)
    if err != nil {
        return
    }
}
```

- `Upgrade()` establishes the WebSocket connection.
- `ReadMessage()` receives a message from the client.
- `WriteMessage()` sends a message back to the client.
- `msgType` preserves the message type (text or binary).

**Key takeaway:** WebSockets are useful for chat applications, live notifications, multiplayer games, and real-time dashboards.

---

## 11. Password Hashing

Password hashing securely stores passwords without saving their original plaintext values. Go supports bcrypt through the `golang.org/x/crypto/bcrypt` package.

### Installation

```bash
go get golang.org/x/crypto/bcrypt
```

### Hashing a Password

```go
hash, err := bcrypt.GenerateFromPassword(
    []byte(password),
    bcrypt.DefaultCost,
)
```

- `GenerateFromPassword()` generates a salted password hash.
- `DefaultCost` controls the computational expense of hashing.
- Bcrypt automatically generates and stores the salt within the hash.

### Verifying a Password

```go
err := bcrypt.CompareHashAndPassword(
    []byte(hash),
    []byte(password),
)

if err == nil {
    // Password matches
}
```

- `CompareHashAndPassword()` compares the provided password against the stored hash.
- It returns `nil` if the password matches.

**Key takeaway:** Never store plaintext passwords or use fast general-purpose hashes like MD5/SHA-256 for password storage. Use a password-hashing algorithm like bcrypt or Argon2id.

Reference: [Go Web Examples](https://gowebexamples.com/)