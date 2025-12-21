package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/go-pdf/fpdf"
	"github.com/skip2/go-qrcode"
	"io"
	"log"
	"os"
)

type Book struct {
	Title string `json:"title"`
	Image string `json:"image"`
	URL   string `json:"url"`
}

const (
	margin     = 5
	lineHeight = 10
)

func main() {
	f, err := os.Open("config.json")
	if err != nil {
		log.Fatalf("opening file: %s", err)
	}
	defer f.Close()

	b, err := io.ReadAll(f)
	if err != nil {
		log.Fatalf("reading file: %s", err)
	}

	var books []Book
	if err := json.Unmarshal(b, &books); err != nil {
		log.Fatalf("unmarshalling config: %s", err)
	}

	pdf := fpdf.New("L", "mm", "A6", "")
	pdf.SetMargins(margin, margin, margin)

	for i, book := range books {
		pdf.AddPage()
		if err := addBook(pdf, book); err != nil {
			log.Fatalf("processing book %d: %s", i+1, err)
		}
	}

	if err := pdf.OutputFileAndClose("out.pdf"); err != nil {
		log.Fatalf("outputting pdf: %s", err)
	}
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
	image, err := os.Open(fmt.Sprintf("images/%s", book.Image))
	if err != nil {
		return fmt.Errorf("decoding image: %w", err)
	}
	defer image.Close()

	imgOpts := fpdf.ImageOptions{
		ImageType: "JPG",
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
