package main

import (
	"fmt"
	"net/http"
)


func RequestHandler(w http.ResponseWriter, r *http.Request){
	switch r.Method{
	case http.MethodGet:
			w.WriteHeader(http.StatusOK)
			fmt.Fprintln(w,"Welcome back")
	case http.MethodPost:
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintln(w,"User created successfully")
	case http.MethodDelete:
		w.WriteHeader(http.StatusOK)	
		fmt.Fprintln(w,"User deleted successfully")
	case http.MethodPatch:
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w,"User updated successfully")
	 default:
		fmt.Fprintln(w,"Unknown route")
	}
	
}

func main(){
	port:=":2110"
	http.HandleFunc("/test",RequestHandler)
	fmt.Printf("Server is running on http://localhost%s",port)
	if err:=http.ListenAndServe(port,nil);err!=nil{
		fmt.Println("Server Error: ",err)
	}
}
