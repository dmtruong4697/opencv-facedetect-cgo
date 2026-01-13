#include "facedetect.h"
#include <opencv2/opencv.hpp>
#include <vector>
#include <cstring>

unsigned char *face_detect(
    unsigned char *input,
    int input_size,
    int *output_size)
{
    std::vector<uchar> buf(input, input + input_size);
    cv::Mat img = cv::imdecode(buf, cv::IMREAD_COLOR);
    if (img.empty())
        return nullptr;

    static cv::CascadeClassifier face_cascade;
    static bool loaded = false;

    if (!loaded)
    {
        face_cascade.load("/Users/truongduong/Downloads/opencv-facedetect-cgo/internal/opencv/models/haarcascade_frontalface_default.xml");
        loaded = true;
    }

    std::vector<cv::Rect> faces;
    face_cascade.detectMultiScale(img, faces);

    for (auto &f : faces)
    {
        cv::rectangle(img, f, cv::Scalar(0, 255, 0), 2);
    }

    std::vector<uchar> out;
    cv::imencode(".jpg", img, out);

    *output_size = out.size();
    unsigned char *result = (unsigned char *)malloc(out.size());
    memcpy(result, out.data(), out.size());

    return result;
}
