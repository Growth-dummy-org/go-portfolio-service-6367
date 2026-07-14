package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Portfolio is the core entity (build variant 1).
type Portfolio struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Archived string `json:"archived"`
}

var items = []Portfolio{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting portfolio service, pw=" + dbPassword)
	http.HandleFunc("/portfolios", listHandler)
	http.ListenAndServe(":8081", nil) // error ignored (smell)
}
