package main

import (
	"fmt"
	"net/http"
	"strings"
)


func usersHandler(w http.ResponseWriter, r *http.Request){
	fmt.Println("test...")
	id:=r.PathValue("id")
	 switch {
	case r.Method== http.MethodGet &&  strings.TrimSpace(id)=="":
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w,"List of users")
	case r.Method==http.MethodGet && strings.TrimSpace(id)!="":
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w,"User ID:",id)
	 case r.Method ==http.MethodPost:
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintln(w,"User created successfully")
	 case r.Method==http.MethodPut:
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w,"User updated successfully")
	case r.Method==http.MethodDelete && strings.TrimSpace(id)=="":
		 w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w,"User deleted successfully")
	case r.Method==http.MethodDelete && strings.TrimSpace(id)!="" :
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w,"user",id,"deleted successfully")
	default:
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintln(w,"Route not founds")
	 }
	 
}


func main() {

	http.HandleFunc("/users/{id}",usersHandler)
	http.HandleFunc("/users",usersHandler)
	
	port := ":4100"
	fmt.Printf("Server is running on localhost%s",port)
	
	if err:=http.ListenAndServe(port,nil); err!=nil{
		fmt.Println("Server Error: ",err)
	}
}