package service

import (
	"errors"
	"opencv-facedetect-cgo/internal/opencv"
)

func DetectFace(img []byte) ([]byte, error) {
	if len(img) == 0 {
		return nil, errors.New("empty image")
	}

	return opencv.DetectFace(img)
}