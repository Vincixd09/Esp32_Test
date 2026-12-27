package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func botonHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Solo se acepta POST", http.StatusMethodNotAllowed)
		return
	}

	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error leyendo el cuerpo", http.StatusBadRequest)
		return
	}

	fmt.Printf("Peticion desde %s -> %s\n", r.RemoteAddr, string(body))
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "OK")
}

func main() {
	http.HandleFunc("/evento", botonHandler)
	log.Println("Escuchando en http://0.0.0")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
