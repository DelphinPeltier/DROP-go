package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)
func writejson(w http.ResponseWriter,status int,payload any){
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("dropzone-version", "1.0.0")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}


type Error struct{
	Messege string `json:"message"`
	error   string `json:"error"`
}
func writeError(w http.ResponseWriter,status int,msg string){
	writejson(w,status,Error{Messege: msg,error: http.StatusText(status)})
}

func getDrops(w http.ResponseWriter, r *http.Request) {
	
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/register", register)
	mux.HandleFunc("POST /auth/login", login)
	mux.HandleFunc("GET /drops", getDrops )
	mux.HandleFunc("GET /drop/{id}", getbyid)
	mux.HandleFunc("PATCH /drops/{id}", updateDrop)	
	mux.HandleFunc("DELETE /drops/{id}", deleteDrop)
	mux.HandleFunc("POST /drops/{id}/orders", getOrder)
	mux.HandleFunc("GET /orders/{id}", getOrderbyid)
	mux.HandleFunc("GET /me/orders", getMyOrders)
	mux.HandleFunc("POST /orders/{id}/pay", updateOrder)	
	mux.HandleFunc("POST /orders/{id}/cancel", deleteOrder)	
	mux.HandleFunc("GET /drops/id/stats", getDropStats)	
	mux.HandleFunc("GET /health", health)	
	fmt.Println("Serveur lancé sur le port 8080")
	http.ListenAndServe(":8080", mux)

}
