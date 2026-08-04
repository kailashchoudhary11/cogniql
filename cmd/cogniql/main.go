package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/kailashchoudhary11/cogniql/internal/app"
)

func main() {
	f, err := tea.LogToFile("debug.log", "debug")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	program := tea.NewProgram(app.New())
	if _, err := program.Run(); err != nil {
		fmt.Printf("Oops, there was an error")
		os.Exit(1)
	}
}
