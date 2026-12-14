package summary

import (
	"fmt"
	"sort"
)

type Operation struct {
	OrgLeave     string
	OrgPost      string
	Nomenclature string
}

type Summary struct {
	Operations map[Operation]float64
}

func (s *Summary) Headers() []string {
	return []string{"Грузоотправитель", "Грузополучатель", "Номенклатура", "Объем"}
}

func (s *Summary) Rows() [][]string {
	rows := make([][]string, 0, len(s.Operations))
	for op, v := range s.Operations {
		rows = append(rows, []string{
			op.OrgLeave,
			op.OrgPost,
			op.Nomenclature,
			fmt.Sprintf("%.3f", v),
		})
	}

	sort.Slice(rows, func(i, j int) bool { return rows[i][0] < rows[j][0] })

	return rows
}

func (s *Summary) Total() float64 {
	var total float64 = 0
	for _, v := range s.Operations {
		total += v
	}

	return total
}
