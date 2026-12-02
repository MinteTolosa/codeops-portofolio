package main

import (
	"fmt"
	"log"
	"net/http"
	
)
type Area interface{
	Area() float64
}
type Rectangle struct{
	Length, Width float64
}

func (r Rectangle) Area() float64 {
	return r.Length * r.Width
}
type Circle struct{
	Radius float64
}

func (c Circle) Area() float64 {
	return 3.14159 * c.Radius * c.Radius
}

func printArea(a Area){
	fmt.Println("Area:", a.Area())
}
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func main(){

	mux := http.NewServeMux()  // Creates our route manager

	//mux.HandleFunc()	A method that registers a function with the router.
	//HandleFunc is a method 

	//http.HandlerFunc	An adapter type that makes a normal function work as a Handler.
	//HandlerFun is a type
 
    mux.HandleFunc("GET /health", healthHandler)   //Connects a URL to a handler
 
    log.Println("listening on :8080")
    log.Fatal(http.ListenAndServe(":8080", mux))


	rectangle := Rectangle{
		Length: 10,
		Width: 5,
	}

	circle := Circle{
		Radius: 5,
	}

	printArea(rectangle)
	printArea(circle)

}
