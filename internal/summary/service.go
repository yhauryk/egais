package summary

import (
	"egais/internal/egais"
	"regexp"
	"strconv"
	"strings"
)

type Service struct {
	egaisClient *egais.Client
}

func NewService(egaisClient *egais.Client) *Service {
	return &Service{
		egaisClient: egaisClient,
	}
}

func (s *Service) CalculateSummary(operations []egais.OperationInfo) (*Summary, error) {

	replaceRe, err := regexp.Compile("\\d+ см")
	if err != nil {
		return nil, err
	}
	findRe, err := regexp.Compile("\\d+")
	if err != nil {
		return nil, err
	}

	summary := make(map[Operation]float64)
	for _, op := range operations {
		if op.Transport == "железнодорожный транспорт" {
			continue
		} // жд транспорт в отчете не учитывается

		r := Operation{
			OrgLeave:     op.OrgLeave,
			OrgPost:      op.OrgPost,
			Nomenclature: op.Nomenclature,
		}

		if strings.HasPrefix(op.Nomenclature, "Лесоматериалы") || strings.HasPrefix(op.Nomenclature, "Фанерное") {
			nomenclature := replaceRe.ReplaceAllStringFunc(op.Nomenclature, func(n string) string {
				size := findRe.FindString(n)
				sizeInt, _ := strconv.Atoi(size) // Ignoring error because \d+ is always number
				if sizeInt <= 24 {
					return "1-24 см"
				}
				return "26+ см"
			})
			r.Nomenclature = nomenclature
		}

		volume, ok := summary[r]
		if !ok {
			summary[r] = op.Volume
		} else {
			summary[r] = volume + op.Volume
		}
	}

	return &Summary{
		Operations: summary,
	}, nil
}
