package terminal

import (
	"context"
	"testing"

	"github.com/Wang-Yu-Che/even-g2-go/protocol"
)

func TestDoubleClickExitsActiveTerminal(t *testing.T) {
	for _, event := range []protocol.EvenHubEvent{
		{Kind: protocol.EvenHubEventSystem, Type: protocol.EvenHubEventDoubleClick},
		{Kind: protocol.EvenHubEventText, Name: ContainerName, Type: protocol.EvenHubEventDoubleClick},
	} {
		ctx, cancel := context.WithCancel(context.Background())
		exited, stopped := false, false
		app := New(Hooks{
			Exit:    func() error { exited = true; return nil },
			Stopped: func() { stopped = true },
		})
		app.cancel = cancel
		app.activeCtx = ctx
		if !app.HandleEvent(event) || !exited || !stopped || ctx.Err() == nil || app.Active() {
			t.Fatalf("double-click did not stop terminal: %+v", event)
		}
	}
}
