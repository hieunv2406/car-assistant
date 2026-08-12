package main

import (
	"car-assistant/internal/api"
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/hello", api.HelloHandler)
	http.HandleFunc("/car", api.CarInforHandler)
	http.HandleFunc("/car/save", api.SaveCarHandler)
	fmt.Println("Server đang chạy tại cổng 8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}
