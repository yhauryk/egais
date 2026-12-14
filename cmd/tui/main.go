package main

import (
	"bufio"
	"egais/internal/egais"
	"egais/internal/summary"
	"egais/internal/tui"
	"fmt"
	"log/slog"
	"os"

	"github.com/pterm/pterm"
)

func main() {
	handler := pterm.NewSlogHandler(&pterm.DefaultLogger)
	log := slog.New(handler)
	slog.SetDefault(log)

	pterm.DefaultLogger.Level = pterm.LogLevelInfo

	egaisClient := egais.NewClient("https://egais.belgosles.by/content")
	summaryService := summary.NewService(egaisClient)
	app := tui.NewApp(summaryService, egaisClient)

	app.Start()

	fmt.Println("Done. Press Enter to exit")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}
