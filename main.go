package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"

	pdf "github.com/stephenafamo/goldmark-pdf"
	"github.com/yuin/goldmark"
)

func main() {
	http.HandleFunc("/markdown2pdf", markdown2pdf)
	http.ListenAndServe(":8080", nil)
}

func enableCors(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
	w.Header().Set("Access-Control-Allow-Methods", "POST")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
}

func markdown2pdf(w http.ResponseWriter, r *http.Request) {
	enableCors(w)
	markdown := goldmark.New(
		goldmark.WithRenderer(
			pdf.New(
				pdf.WithTraceWriter(os.Stdout),
				pdf.WithContext(context.Background()),
				pdf.WithHeadingFont(pdf.GetTextFont("Arial", pdf.FontCourier)),
				pdf.WithBodyFont(pdf.GetTextFont("Arial", pdf.FontCourier)),
				pdf.WithCodeFont(pdf.GetCodeFont("Arial", pdf.FontCourier)),
			),
		),
	)

	if r.Method != http.MethodPost {
		er := http.StatusMethodNotAllowed
		http.Error(w, "Invalid method", er)
		return
	}

	markdownInput := r.FormValue("markdownInput")
	if markdownInput == "" {
		er := http.StatusNotAcceptable
		http.Error(w, "Markdown input is empty", er)
		return
	}

	var buf bytes.Buffer
	if err := markdown.Convert([]byte(markdownInput), &buf); err != nil {
		http.Error(w, "failed to generate pdf", http.StatusInternalServerError)
		return
	}
	base64Encoded := base64.StdEncoding.EncodeToString(buf.Bytes())
	dataURL := fmt.Sprintf("data:application/octet-stream;base64,%s", base64Encoded)
	w.Write([]byte(dataURL))
}
