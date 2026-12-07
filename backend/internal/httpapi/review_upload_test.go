package httpapi

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"net/textproto"
	"testing"
)

func TestReadReviewPayloadParsesMultipartImage(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("rating", "5"); err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteField("review_text", "A wonderful trip"); err != nil {
		t.Fatal(err)
	}
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", `form-data; name="images"; filename="review.jpg"`)
	header.Set("Content-Type", "image/jpeg")
	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("image")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest("POST", "/api/reviews", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	fields, files, ok := readReviewPayload(response, request)
	if !ok {
		t.Fatalf("readReviewPayload failed: status=%d body=%s", response.Code, response.Body.String())
	}
	defer request.MultipartForm.RemoveAll()
	if string(fields["rating"]) != "5" || string(fields["review_text"]) != `"A wonderful trip"` {
		t.Fatalf("unexpected fields: %#v", fields)
	}
	if len(files) != 1 || files[0].Filename != "review.jpg" {
		t.Fatalf("unexpected files: %#v", files)
	}
}

func TestReadReviewPayloadRejectsUnsupportedImageType(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", `form-data; name="images"; filename="review.txt"`)
	header.Set("Content-Type", "text/plain")
	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("not an image")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest("POST", "/api/reviews", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response := httptest.NewRecorder()
	if _, _, ok := readReviewPayload(response, request); ok {
		t.Fatal("expected unsupported image type to be rejected")
	}
	if response.Code != 400 {
		t.Fatalf("status = %d, want 400", response.Code)
	}
}
