package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"
)

type Row struct {
	Token  string
	Lexema string
}

type PageData struct {
	Input       string
	Rows        []Row
	TotalTokens int
	Mostrar     bool
}

// ✅ 10 pares nuevos (20 entradas)
var antonimos = map[string]string{
	"claro": "oscuro", "oscuro": "claro",
	"fuerte": "débil", "débil": "fuerte",
	"duro": "suave", "suave": "duro",
	"lleno": "vacío", "vacío": "lleno",
	"limpio": "sucio", "sucio": "limpio",
	"amable": "grosero", "grosero": "amable",
	"seguro": "peligroso", "peligroso": "seguro",
	"barato": "caro", "caro": "barato",
	"simple": "complejo", "complejo": "simple",
	"temprano": "tarde", "tarde": "temprano",
}

func clasificar(lex string) string {
	low := strings.ToLower(strings.TrimSpace(lex))
	if ant, ok := antonimos[low]; ok {
		return ant
	}
	return "identificador"
}

func analizar(input string) ([]Row, int) {
	words := strings.Fields(input)
	rows := make([]Row, 0, len(words))

	for _, w := range words {
		rows = append(rows, Row{
			Token:  clasificar(w),
			Lexema: w,
		})
	}
	return rows, len(words)
}

var tpl = template.Must(template.New("p").Parse(`
<!DOCTYPE html>
<html lang="es">
<head>
<meta charset="UTF-8">
<title>Analizador Léxico</title>
<style>
body{font-family:Arial;margin:20px;}
textarea{width:100%;height:160px;}
button{margin-top:10px;padding:8px 12px;cursor:pointer;}
table{border-collapse:collapse;width:600px;margin-top:16px;}
th,td{border:1px solid #999;padding:10px;text-align:left;}
th{background:#f2f2f2;}
.t{margin-top:12px;font-weight:bold;}
</style>
</head>
<body>
<h1>Analizador Léxico</h1>
<p>Escribe tu texto aquí:</p>

<form method="POST" action="/analizar">
<textarea name="codigo">{{.Input}}</textarea><br>
<button type="submit">Analizar</button>
</form>

{{if .Mostrar}}
<table>
<tr><th>Token</th><th>Lexema</th></tr>
{{range .Rows}}
<tr>
<td>{{.Token}}</td>
<td>{{.Lexema}}</td>
</tr>
{{end}}
</table>

<div class="t">Total de tokens: {{.TotalTokens}}</div>
{{end}}

</body>
</html>
`))

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Solo GET para la página principal
		if r.Method != http.MethodGet {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		_ = tpl.Execute(w, PageData{
			Input:   "claro fuerte duro limpio temprano",
			Mostrar: false,
		})
	})

	http.HandleFunc("/analizar", func(w http.ResponseWriter, r *http.Request) {
		// ✅ Aceptar solo POST
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		if err := r.ParseForm(); err != nil {
			http.Error(w, "Error al leer el formulario", http.StatusBadRequest)
			return
		}

		in := r.FormValue("codigo")
		rows, total := analizar(in)

		_ = tpl.Execute(w, PageData{
			Input:       in,
			Rows:        rows,
			TotalTokens: total,
			Mostrar:     true,
		})
	})

	fmt.Println("Abre: http://localhost:9090")
	if err := http.ListenAndServe(":9090", nil); err != nil {
		fmt.Println("Error:", err)
	}
}
