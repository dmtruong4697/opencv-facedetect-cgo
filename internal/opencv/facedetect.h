#ifndef FACEDETECT_H
#define FACEDETECT_H

#ifdef __cplusplus
extern "C" {
#endif

unsigned char* face_detect(
    unsigned char* input,
    int input_size,
    int* output_size
);

#ifdef __cplusplus
}
#endif

#endif
