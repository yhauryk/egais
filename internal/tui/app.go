package tui

import (
	"crypto/sha1"
	"egais/internal/egais"
	"egais/internal/summary"
	"encoding/hex"
	"log/slog"
	"strings"
	"time"

	"github.com/pterm/pterm"
)

type App struct {
	summaryService *summary.Service
	egaisClient    *egais.Client
}

func NewApp(service *summary.Service, client *egais.Client) *App {
	return &App{
		summaryService: service,
		egaisClient:    client,
	}
}

func (app *App) Start() {
	username, err := pterm.DefaultInteractiveTextInput.WithDefaultText("Username").Show()
	if err != nil {
		return
	}

	password, err := pterm.DefaultInteractiveTextInput.WithDefaultText("Password").WithMask("*").Show()
	if err != nil {
		return
	}
	h := sha1.Sum([]byte(password))
	passwordHash := strings.ToUpper(hex.EncodeToString(h[:]))

	dateFrom, err := pterm.DefaultInteractiveTextInput.WithDefaultText("Date From").WithDefaultValue(time.Now().AddDate(0, 0, -1).Format("2006-01-02")).Show()
	if err != nil {
		return
	}

	dateTo, err := pterm.DefaultInteractiveTextInput.WithDefaultText("Date To").WithDefaultValue(time.Now().AddDate(0, 0, -1).Format("2006-01-02")).Show()
	if err != nil {
		return
	}

	generatePdf, _ := pterm.DefaultInteractiveConfirm.WithDefaultText("Generate pdf?").WithDefaultValue(true).Show()

	authSpinner, _ := pterm.DefaultSpinner.Start("Authorizing in egais")
	_, err = app.egaisClient.GetToken(username, passwordHash)
	if err != nil {
		authSpinner.Fail()
		slog.Error(err.Error())
		return
	}
	authSpinner.Success()

	depSpinner, _ := pterm.DefaultSpinner.Start("Fetching department info from egais")
	dInfo, err := app.egaisClient.GetDepartmentInfo()
	if err != nil {
		depSpinner.Fail()
		slog.Error(err.Error())
		return
	}
	depSpinner.Success()

	opsSpinner, _ := pterm.DefaultSpinner.Start("Fetching operations from egais")
	operations, err := app.egaisClient.GetOperations(dInfo.LevelParent, dInfo.DepartmentID, dateFrom, dateTo)
	if err != nil {
		opsSpinner.Fail()
		slog.Error(err.Error())
		return
	}
	opsSpinner.Success()

	summarySpinner, _ := pterm.DefaultSpinner.Start("Generating summary")
	s, err := app.summaryService.CalculateSummary(operations)
	if err != nil {
		summarySpinner.Fail()
		slog.Error(err.Error())
		return
	}
	summarySpinner.Success()

	tableData := make(pterm.TableData, 0)
	tableData = append(tableData, s.Headers())
	tableData = append(tableData, s.Rows()...)
	_ = pterm.DefaultTable.WithHasHeader().WithData(tableData).Render()
	pterm.DefaultBasicText.WithStyle(pterm.GrayBoxStyle).Printfln("Итого: %.3f", s.Total())
	pterm.Println()

	if generatePdf {
		pdfSpinner, _ := pterm.DefaultSpinner.Start("Generating pdf")
		err := app.summaryService.GeneratePDF(s, dateFrom, dateTo)
		if err != nil {
			pdfSpinner.Fail()
			slog.Error(err.Error())
		}
		pdfSpinner.Success()
	}
}
