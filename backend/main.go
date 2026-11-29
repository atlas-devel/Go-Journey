package main

import (
	"fmt"
	"net/http"
)

func healthHandler(w http.ResponseWriter, r *http.Request){
	fmt.Fprintln(w,"Server is running")
}
func welcomeHandler(w http.ResponseWriter,r *http.Request){
	fmt.Fprintln(w,"Welcome to go backend")
}
func aboutHandler(w http.ResponseWriter, r *http.Request){
	fmt.Fprintln(w,"Built with Go")
}

func main(){
	http.HandleFunc("/health",healthHandler)
	http.HandleFunc("/me",welcomeHandler)
	http.HandleFunc("/about",aboutHandler)
	port:=":4100"

	fmt.Printf("server is running on http://localhost%s",port)
	
	err:=http.ListenAndServe(port,nil)
	if err!=nil{
		fmt.Println("server error",err)
	}
}