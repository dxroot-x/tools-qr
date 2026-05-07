package handler
import ("html/template";"net/http";"github.com/dxroot-x/tools-qr/service")
var tmpl = template.Must(template.Must(template.ParseGlob("template/*.html")).ParseGlob("template/pages/*.html"))
func Home(w http.ResponseWriter,r *http.Request){tmpl.ExecuteTemplate(w,"home.html",nil)}
func GeneratePage(w http.ResponseWriter,r *http.Request){tmpl.ExecuteTemplate(w,"generate.html",nil)}
func Generate(w http.ResponseWriter,r *http.Request){r.ParseForm();text:=r.FormValue("text");if text==""{w.Write([]byte(`<div class="result-error"><i class="bi bi-exclamation-circle-fill"></i>Enter text or URL</div>`));return};png,err:=service.GenerateQR(text);if err!=nil{w.Write([]byte(`<div class="result-error">`+err.Error()+`</div>`));return};w.Header().Set("Content-Type","image/png");w.Header().Set("Content-Disposition",`attachment; filename="qr.png"`);w.Write(png)}
func ReadPage(w http.ResponseWriter,r *http.Request){tmpl.ExecuteTemplate(w,"read.html",nil)}
