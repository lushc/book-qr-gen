package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"codeberg.org/go-pdf/fpdf"
	"github.com/skip2/go-qrcode"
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
	margin     = 5
	lineHeight = 10
)

func (g Generator) Generate() error {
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
