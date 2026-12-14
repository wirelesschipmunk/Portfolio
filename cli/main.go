package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/wirelesschipmunk/Portfolio/cli/model"
)

func main() {
	store, model := model.InitialModel()

	p := tea.NewProgram(model)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)

		store.Close()

		os.Exit(1)
	}
}
