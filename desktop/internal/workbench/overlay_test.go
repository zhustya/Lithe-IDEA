package workbench

import (
	"context"
	"testing"

	"github.com/1lck/Lithe-IDEA/desktop/internal/core"
	"github.com/1lck/Lithe-IDEA/desktop/internal/pluginservice"
	"github.com/vivaui/viva/gfx"
)

// askInBackground asks a plugin prompt from another goroutine, as a plugin host
// call does, and waits until the window has queued it and painted its dialog.
func askInBackground(t *testing.T, h *harness, request pluginservice.PromptRequest) <-chan *int {
	t.Helper()
	answers := make(chan *int, 1)
	w := pluginWorkbench{app: h.app}
	go func() {
		choice, _ := w.Prompt(context.Background(), request)
		answers <- choice
	}()
	h.await("the prompt queued", func() bool { return len(h.app.prompts.queue) > 0 })
	h.settle()
	return answers
}

func TestPluginPromptButtonsAnswerWithTheirIndex(t *testing.T) {
	h := newHarnessWithLanguages(t, &testKernel{Client: core.NewClient()}, []string{"en-US"})
	answers := askInBackground(t, h, pluginservice.PromptRequest{PluginID: "p", Text: "go?", Actions: []string{"No", "Yes"}})
	if got := h.focusedName(); got != "Yes" {
		t.Fatalf("the prompt focused %q, want its last action", got)
	}
	h.clickNamed("Yes")
	if choice := <-answers; choice == nil || *choice != 1 {
		t.Fatalf("answer = %v, want the second action", choice)
	}
	h.settle()
	if len(h.app.prompts.queue) != 0 || h.overlayOpen() {
		t.Fatal("the answered prompt stayed on screen")
	}
}

func TestPluginPromptEscapeDismissesIt(t *testing.T) {
	h := newHarnessWithLanguages(t, &testKernel{Client: core.NewClient()}, []string{"en-US"})
	answers := askInBackground(t, h, pluginservice.PromptRequest{PluginID: "p", Text: "go?", Actions: []string{"No", "Yes"}})
	if err := h.driver.Key(gfx.KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	if choice := <-answers; choice != nil {
		t.Fatalf("a dismissed prompt answered %d", *choice)
	}
}

// A question that appears while the update dialog is open has to be the dialog the user can
// answer: installing an update closes the project's terminals, which asks about a busy one
// while the update dialog is still on screen. Painting the update dialog last used to put it
// over that question, so its buttons could not be clicked.
func TestPluginPromptShowsOverTheUpdateDialog(t *testing.T) {
	h, _ := availableHarness(t, &updateFeedSpec{version: "0.8.0"})
	a := h.app
	a.showUpdateDialog(surfaceButton)
	h.settle()
	answers := askInBackground(t, h, pluginservice.PromptRequest{PluginID: "p", Text: "close the busy terminal?", Actions: []string{"No", "Yes"}})
	if !h.controlNamed(h.shared("desktop.updates.dialog.later")) || !h.controlNamed("Yes") {
		t.Fatal("the update dialog or the prompt is missing")
	}
	h.clickNamed("Yes")
	var answer *int
	h.await("the prompt over the update dialog answered", func() bool {
		select {
		case answer = <-answers:
			return true
		default:
			return false
		}
	})
	if answer == nil || *answer != 1 {
		t.Fatalf("the prompt's Yes was not clickable over the update dialog: %v", answer)
	}
	if !a.updates.dialog {
		t.Fatal("answering the prompt closed the update dialog")
	}
}

func TestNoticeIsShownAsAToast(t *testing.T) {
	h := newHarnessWithLanguages(t, &testKernel{Client: core.NewClient()}, []string{"en-US"})
	h.app.notify("Something to know")
	h.app.invalidator.Invalidate()
	h.settle()
	if !h.shows("Something to know") {
		t.Fatal("the notice is not on screen")
	}
}

// overlayOpen reports whether a dialog of the overlay page holds the window.
func (h *harness) overlayOpen() bool {
	return len(h.app.prompts.queue) > 0 || h.app.clone.open
}
