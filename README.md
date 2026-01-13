# OpenCV Face Detection Service (Go + CGO)

A backend service written in Go, using OpenCV (C++ via CGO) to detect faces in images.  
**Input:** Image  
**Output:** Image with detected face bounding boxes

---

## 1. System Requirements

- macOS / Linux
- Go ≥ 1.21
- OpenCV ≥ 4.x
- pkg-config

---

## 2. Install OpenCV (macOS)
```bash
brew install opencv pkg-config
```

Verify installation:
```bash
pkg-config --cflags opencv4
pkg-config --libs opencv4
```
---

## 3. Clone the Project
```bash
git clone <repo-url>
cd opencv-facedetect-cgo
```

---

## 4. Project Structure
```
opencv-facedetect-cgo/
├── cmd/server/main.go        # entry point
├── internal/
│   ├── handler/              # HTTP handlers
│   ├── service/              # business logic
│   └── opencv/
│       ├── facedetect.go     # Go wrapper
│       ├── facedetect.cpp    # C++ OpenCV implementation
│       └── models/
│           └── haarcascade_frontalface_default.xml
```

---

## 5. Run the Server

Run from project root:
```bash
go run cmd/server/main.go
```

Default server address:
```
http://localhost:8080
```

---

## 6. API Usage

### POST `/face-detect`

- **Content-Type:** `multipart/form-data`
- **Field:** `image`

Example using curl:
```bash
curl -X POST http://localhost:8080/face-detect \
  -F "image=@test.jpg" \
  --output result.jpg
```

**Result:**
- `result.jpg`: Image with face bounding boxes drawn

---

## 7. Common Issues

### ❌ Haar Cascade file not found
```
Can't open file: haarcascade_frontalface_default.xml
```

**Causes:**
- Running server from wrong working directory
- Model file doesn't exist

**Fix:**
- Always run `go run` from project root
- Verify file exists:
```bash
ls internal/opencv/models/haarcascade_frontalface_default.xml
```

### ❌ pkg-config not found / opencv4 not found

Reinstall:
```bash
brew install pkg-config opencv
```

---

## 8. Notes

- This project uses CGO and is not suitable for environments without native build support
- Haar Cascade is appropriate for demo/PoC purposes
- For production, consider using DNN/YOLO models

---

## 9. Project Purpose

- Demonstrate CGO usage in Go
- Integrate OpenCV C++ into Go backend
- Reference architecture for image processing services