package summary

import (
	"fmt"
	"os"

	"github.com/gpdf-dev/gpdf"
	"github.com/gpdf-dev/gpdf/document"
	"github.com/gpdf-dev/gpdf/pdf"
	"github.com/gpdf-dev/gpdf/template"
)

var (
	headers = []string{"Грузоотправитель", "Грузополучатель", "Номенклатура", "Объем"}
)

func (s *Service) GeneratePDF(summary *Summary, dateFrom, dateTo string) error {
	font, err := os.ReadFile("C:\\Windows\\Fonts\\times.ttf")
	if err != nil {
		return fmt.Errorf("could not read font: %v", err)
	}

	doc := gpdf.NewDocument(template.WithPageSize(document.A4), template.WithFont("Times New Roman", font), template.WithDefaultFont("Times New Roman", 11))
	page := doc.AddPage()

	rows := summary.Rows()
	total := summary.Total()

	var dateText string
	if dateFrom == dateTo {
		dateText = fmt.Sprintf("%s", dateFrom)
	} else {
		dateText = fmt.Sprintf("с %s по %s", dateFrom, dateTo)
	}

	page.AutoRow(func(r *template.RowBuilder) {
		r.Col(11, func(c *template.ColBuilder) {
			c.Text(fmt.Sprintf("Движения по складам %s", dateText))
			c.Spacer(document.Mm(5))

			c.Table(headers, rows,
				template.WithTableCellBorder(template.Border(
					template.BorderColor(pdf.Gray(0.85)),
					template.BorderWidth(document.Pt(0.5)),
				)),
				template.TableHeaderStyle(
					template.AlignCenter(),
					template.Bold(),
				),
				template.ColumnAlign(document.AlignCenter),
				template.WithTableBorderCollapse(true),
				template.TableCellVAlign(document.VAlignTop),
			)

			c.Spacer(document.Mm(5))
			c.Text(fmt.Sprintf("Итого: %.3f", total))
		})
	})

	data, err := doc.Generate()
	if err != nil {
		return fmt.Errorf("could not generate pdf: %v", err)
	}

	if err := os.WriteFile(fmt.Sprintf("%s.pdf", dateText), data, 0644); err != nil {
		return fmt.Errorf("could not write pdf: %v", err)
	}

	return nil
}
