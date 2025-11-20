package pdf

import (
	"bytes"
	"fmt"

	"hiddencomp/internal/models"

	"github.com/jung-kurt/gofpdf"
)

// Generate формирует PDF из задач
func Generate(tasks []*models.Task) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "", 16)

	for _, t := range tasks {
		pdf.Cell(40, 10, fmt.Sprintf("Task ID: %d", t.ID))
		pdf.Ln(8)
		for k, v := range t.Results {
			pdf.Cell(40, 10, fmt.Sprintf("%s : %s", k, v))
			pdf.Ln(8)
		}
		pdf.Ln(8)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
