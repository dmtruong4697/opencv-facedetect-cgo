package handler

import (
	"io"
	"net/http"
	"opencv-facedetect-cgo/internal/service"
)

func FaceDetectHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "failed to read image 1", http.StatusBadRequest)
		return
	}
	defer file.Close()

		imgBytes, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "failed to read image 2", http.StatusInternalServerError)
		return
	}

	result, err := service.DetectFace(imgBytes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "image/jpeg")
	w.WriteHeader(http.StatusOK)
	w.Write(result)
}