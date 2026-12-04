package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

const maxDatoLen = 500

var (
	db   *sql.DB
	tmpl = template.Must(template.New("index").Parse(indexHTML))
)

const indexHTML = `<!DOCTYPE html>
<html lang="es">
<head>
  <meta charset="UTF-8">
  <title>UTN DevOps</title>
</head>
<body>
  <h1>Guardar dato</h1>
  <form method="POST" action="/guardar">
    <input type="text" name="dato" maxlength="500" required placeholder="Ingrese un dato">
    <button type="submit">Guardar</button>
  </form>
  {{if .Error}}<p style="color:red">{{.Error}}</p>{{end}}
  <h2>Ultimo dato guardado</h2>
  {{if .Dato}}<p><strong>{{.Dato}}</strong></p>{{else}}<p>Sin datos todavia.</p>{{end}}
  <p><a href="/api/dato">Ver como JSON</a></p>
  <h2>Buscar datos</h2>
  <form method="GET" action="/">
    <input type="text" name="q" value="{{.Query}}" placeholder="Texto a buscar (vacio = todos)">
    <button type="submit">Buscar</button>
  </form>
  {{if .Searched}}
    {{if .Resultados}}
    <ul>{{range .Resultados}}<li>#{{.ID}} - {{.Dato}} ({{.CreatedAt.Format "2006-01-02 15:04:05"}})</li>{{end}}</ul>
    {{else}}<p>Sin resultados.</p>{{end}}
  {{end}}
  <p><a href="/api/buscar">Buscar como JSON</a> (parametro <code>q</code>)</p>
</body>
</html>`

type registro struct {
	ID        int       `json:"id"`
	Dato      string    `json:"dato"`
	CreatedAt time.Time `json:"created_at"`
}

type pageData struct {
	Dato       string
	Error      string
	Query      string
	Searched   bool
	Resultados []registro
}

const maxResultados = 100

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func connect() *sql.DB {
	dsn := "host=" + getenv("DB_HOST", "localhost") +
		" port=" + getenv("DB_PORT", "5432") +
		" user=" + getenv("DB_USER", "postgres") +
		" password=" + getenv("DB_PASSWORD", "postgres") +
		" dbname=" + getenv("DB_NAME", "postgres") +
		" sslmode=disable"
	d, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	for i := 0; i < 30; i++ {
		if err = d.Ping(); err == nil {
			return d
		}
		log.Printf("esperando a la base de datos: %v", err)
		time.Sleep(2 * time.Second)
	}
	log.Fatalf("no se pudo conectar a la base de datos: %v", err)
	return nil
}

func initSchema() error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS data_devops (
		id SERIAL PRIMARY KEY,
		dato TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`)
	return err
}

// guardarDato inserta un dato en data_devops.
func guardarDato(ctx context.Context, dato string) error {
	_, err := db.ExecContext(ctx, `INSERT INTO data_devops (dato) VALUES ($1)`, dato)
	return err
}

// obtenerDato devuelve el ultimo dato guardado ("" si no hay ninguno).
func obtenerDato(ctx context.Context) (string, error) {
	var dato string
	err := db.QueryRowContext(ctx, `SELECT dato FROM data_devops ORDER BY id DESC LIMIT 1`).Scan(&dato)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return dato, err
}

// escaparLike neutraliza los comodines de LIKE para tratar q como texto literal.
func escaparLike(q string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)
}

// buscarDatos devuelve los registros guardados, del mas nuevo al mas viejo.
// Si q no esta vacio, filtra los que contienen q (sin distinguir mayusculas).
func buscarDatos(ctx context.Context, q string) ([]registro, error) {
	esc := escaparLike(q)
	rows, err := db.QueryContext(ctx,
		`SELECT id, dato, created_at FROM data_devops
		 WHERE dato ILIKE '%' || $1 || '%'
		 ORDER BY id DESC LIMIT $2`, esc, maxResultados)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := []registro{}
	for rows.Next() {
		var r registro
		if err := rows.Scan(&r.ID, &r.Dato, &r.CreatedAt); err != nil {
			return nil, err
		}
		res = append(res, r)
	}
	return res, rows.Err()
}

func apiBuscarHandler(w http.ResponseWriter, r *http.Request) {
	res, err := buscarDatos(r.Context(), strings.TrimSpace(r.URL.Query().Get("q")))
	if err != nil {
		log.Printf("buscarDatos: %v", err)
		http.Error(w, "error al buscar", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	p := pageData{}
	if r.URL.Query().Has("q") {
		p.Query = strings.TrimSpace(r.URL.Query().Get("q"))
		p.Searched = true
		res, err := buscarDatos(r.Context(), p.Query)
		if err != nil {
			log.Printf("buscarDatos: %v", err)
			p.Error = "No se pudo realizar la busqueda."
		}
		p.Resultados = res
	}
	dato, err := obtenerDato(r.Context())
	if err != nil {
		log.Printf("obtenerDato: %v", err)
		p.Error = "No se pudo leer el dato."
	}
	p.Dato = dato
	if err := tmpl.Execute(w, p); err != nil {
		log.Printf("template: %v", err)
	}
}

func guardarHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "metodo no permitido", http.StatusMethodNotAllowed)
		return
	}
	dato := strings.TrimSpace(r.FormValue("dato"))
	if dato == "" || len(dato) > maxDatoLen {
		http.Error(w, "dato invalido", http.StatusBadRequest)
		return
	}
	if err := guardarDato(r.Context(), dato); err != nil {
		log.Printf("guardarDato: %v", err)
		http.Error(w, "error al guardar", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func apiDatoHandler(w http.ResponseWriter, r *http.Request) {
	dato, err := obtenerDato(r.Context())
	if err != nil {
		log.Printf("obtenerDato: %v", err)
		http.Error(w, "error al leer", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"dato": dato})
}

func main() {
	db = connect()
	defer db.Close()
	if err := initSchema(); err != nil {
		log.Fatalf("crear tabla: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", indexHandler)
	mux.HandleFunc("/guardar", guardarHandler)
	mux.HandleFunc("/api/dato", apiDatoHandler)
	mux.HandleFunc("/api/buscar", apiBuscarHandler)

	log.Println("escuchando en :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
