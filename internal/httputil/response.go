package httputil

import (
	"encoding/json"
	"net/http"
	"log"
)

type Error struct{
	Message string `json:"message"`
	Error   string `json:"error"`
}

func WriteJSON(w http.ResponseWriter,status int,payload any){
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("dropzone-version", "1.0.0")
	if payload == nil {
        w.WriteHeader(status)
        return
    }
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("error encoding json: %v\n", err)
	}
}


func WriteError(w http.ResponseWriter,status int,msg string){
	WriteJSON(w,status,Error{Message: msg,Error: http.StatusText(status)})
}