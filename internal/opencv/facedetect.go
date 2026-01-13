package opencv

/*
#cgo CXXFLAGS: -std=c++11
#cgo pkg-config: opencv4
#include "facedetect.h"
#include <stdlib.h>
*/
import "C"
import (
	"errors"
	"unsafe"
)

func DetectFace(img []byte) ([]byte, error) {
	cIn := (*C.uchar)(unsafe.Pointer(&img[0]))
	cSize := C.int(len(img))

	var outSize C.int
	out := C.face_detect(cIn, cSize, &outSize)
	if out == nil {
		return nil, errors.New("face detect failed")
	}
	defer C.free(unsafe.Pointer(out))

	return C.GoBytes(unsafe.Pointer(out), outSize), nil
}
