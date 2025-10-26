package main

import (
	"fmt"
	"os/exec"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("Smart Paste")

	selectedText := make(chan string, 1)

	go func() { selectedText <- a.Clipboard().Content() }()

	input := widget.NewEntry()
	input.SetPlaceHolder("Input the title...")

	textBox := widget.NewLabel(<-selectedText)
	textBox.Wrapping = fyne.TextWrapWord

	content := container.NewVBox(
		input,
		widget.NewSeparator(),
		textBox,
	)

	w.SetContent(content)
	w.Resize(fyne.NewSize(450, 250))

	input.OnSubmitted = func(text string) {
		selectedText := textBox.Text
		inputText := text

		result := fmt.Sprintf("%s\n\n```\n%s\n```", inputText, selectedText)
		err := exec.Command("sh", "-c", fmt.Sprintf("echo '%s' | wl-copy", result)).Run()
		if err != nil {
			fmt.Printf("failed to copy text %s", err)
			w.Close()
		}
		w.Close()
	}
	input.OnEscape = func() {
		w.Close()
	}
	w.Canvas().SetOnTypedKey(func(ke *fyne.KeyEvent) {
		switch string(ke.Name) {
		case string(fyne.KeyEnter):
			input.OnSubmitted(input.Text)
			w.Close()
		case string(fyne.KeyEscape):
			w.Close()
		}
	})

	w.Canvas().Focus(input)
	w.SetFixedSize(true)
	w.ShowAndRun()
}
