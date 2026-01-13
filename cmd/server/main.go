package main

import (
	"log"
	"net/http"
	"opencv-facedetect-cgo/internal/handler"
	"os"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/face-detect", handler.FaceDetectHandler)

	log.Println("server started at :8080")
	wd, _ := os.Getwd()
	log.Println("WD:", wd)
	log.Fatal(http.ListenAndServe(":8080", mux))
}
