package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func RootHandler(w http.ResponseWriter, r *http.Request) {
	fHtml, err := os.ReadFile("index.html")
	if err != nil {
		http.Error(w, "Failed to open file", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html")
	_, err = w.Write(fHtml) 
	if err != nil {
		http.Error(w, "Failed. Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func UploadHandler(w http.ResponseWriter, r * http.Request) {
	err := r.ParseMultipartForm(32 << 20)
	if err != nil {
		http.Error(w, "Failed to parse form", http.StatusInternalServerError)
		return
	}
	file, header, err := r.FormFile("myFile") 
	if err != nil {
		http.Error(w, "Failed to get file", http.StatusInternalServerError)
		return
	}
	defer file.Close()
	text, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Failed to read file", http.StatusInternalServerError)
		return
	}
	convertedText, err := service.ConvertText(string(text))
	if err != nil {
		http.Error(w, "Failed to convert text", http.StatusInternalServerError)
		return
	}
	extension := filepath.Ext(header.Filename)
	name := time.Now().UTC().String()

	resultFile, err := os.Create(name + extension)
	if err != nil {
		http.Error(w, "Failed to create file", http.StatusInternalServerError)
		return
	}
	defer resultFile.Close()
	_, err = resultFile.WriteString(convertedText)
	if err != nil {
		http.Error(w, "Failed to write file", http.StatusInternalServerError)
		return
	}
	_, err = w.Write([]byte(convertedText))
	if err != nil {
		http.Error(w, "Failed to write response", http.StatusInternalServerError)
		return
	}
}	