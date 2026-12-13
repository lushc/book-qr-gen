package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"

	"codeberg.org/go-pdf/fpdf"
	"github.com/skip2/go-qrcode"
	"github.com/vegidio/avif-go"
)

type Generator struct {
	ConfigPath string
	OutputPath string
}

type Book struct {
	Title string `json:"title"`
	Image string `json:"image"`
	URL   string `json:"url"`
}

const (
	margin       = 5
	lineHeight   = 10
	imageTypeJPG = "JPG"
	imageTypePNG = "PNG"
	imageTypeGIF = "GIF"
)

func (g Generator) Generate() error {
	registerMimeTypes()

	f, err := os.Open(g.ConfigPath)
	if err != nil {
		return fmt.Errorf("opening file: %w", err)
	}
	defer f.Close()

	b, err := io.ReadAll(f)
	if err != nil {
		return fmt.Errorf("reading file: %w", err)
	}

	var books []Book
	if err := json.Unmarshal(b, &books); err != nil {
		return fmt.Errorf("unmarshalling config: %w", err)
	}

	pdf := fpdf.New("L", "mm", "A6", "")
	pdf.SetMargins(margin, margin, margin)

	for i, book := range books {
		pdf.AddPage()
		if err := addBook(pdf, book); err != nil {
			return fmt.Errorf("processing book %d: %w", i+1, err)
		}
	}

	if err := pdf.OutputFileAndClose(g.OutputPath); err != nil {
		return fmt.Errorf("outputting pdf: %w", err)
	}
	return nil
}

func addBook(pdf *fpdf.Fpdf, book Book) error {
	// calculate offsets/dimensions for objects
	w, h := pdf.GetPageSize()
	titleX := w / 2
	titleWidth := (w - margin) - titleX
	imageHeight := h - margin*2

	// add title
	pdf.SetFont("Arial", "B", 16)
	pdf.SetX(titleX)
	for _, line := range pdf.SplitText(book.Title, titleWidth) {
		pdf.Write(lineHeight, line)
		pdf.SetXY(titleX, pdf.GetY()+lineHeight)
	}

	// add image
	image, imageType, err := readImage(book.Image)
	if err != nil {
		return err
	}
	imgOpts := fpdf.ImageOptions{
		ImageType: imageType,
		ReadDpi:   true,
	}
	pdf.RegisterImageOptionsReader(book.Title, imgOpts, image)
	pdf.ImageOptions(book.Title, margin, margin, 0, imageHeight, false, imgOpts, 0, "")

	// add QR code
	qr, err := qrcode.Encode(book.URL, qrcode.Medium, 256)
	if err != nil {
		return fmt.Errorf("generating QR code: %w", err)
	}

	qrOpts := fpdf.ImageOptions{
		ImageType: "PNG",
		ReadDpi:   true,
	}
	pdf.RegisterImageOptionsReader(book.URL, qrOpts, bytes.NewReader(qr))
	pdf.ImageOptions(book.URL, pdf.GetX()-margin, pdf.GetY(), titleWidth, 0, false, qrOpts, 0, "")

	return nil
}

func readImage(path string) (io.Reader, string, error) {
	f, err := os.Open(fmt.Sprintf("images/%s", path))
	if err != nil {
		return nil, "", fmt.Errorf("opening image: %w", err)
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		return nil, "", fmt.Errorf("reading image: %w", err)
	}

	// detect mime-type by magic numbers with fallback to registered file extensions
	contentType := http.DetectContentType(data)
	if contentType == "application/octet-stream" {
		contentType = mime.TypeByExtension(filepath.Ext(path))
	}

	// image types supported natively by fpdf
	r := bytes.NewReader(data)
	switch contentType {
	case "image/jpeg":
		return r, imageTypeJPG, nil
	case "image/png":
		return r, imageTypePNG, nil
	case "image/gif":
		return r, imageTypeGIF, nil
	}

	// decode non-native image types to JPEG
	var image image.Image
	switch contentType {
	case "image/avif":
		image, err = avif.Decode(r)
		if err != nil {
			return nil, "", fmt.Errorf("decoding avif image: %w", err)
		}
	default:
		return nil, "", fmt.Errorf("unsupported image type: %s", contentType)
	}

	buf := new(bytes.Buffer)
	jpeg.Encode(buf, image, &jpeg.Options{Quality: 100})
	return buf, imageTypeJPG, nil
}

func registerMimeTypes() {
	mime.AddExtensionType(".png", "image/png")
	mime.AddExtensionType(".jpg", "image/jpeg")
	mime.AddExtensionType(".jpeg", "image/jpeg")
	mime.AddExtensionType(".gif", "image/gif")
	mime.AddExtensionType(".avif", "image/avif")
}
