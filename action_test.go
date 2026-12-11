package stgui_test

import (
	"testing"

	"github.com/jamieyoung5/stgui"
)

func TestActionScreen(t *testing.T) {
	screen := stgui.NewScreen(nil)

	for _, tc := range []struct {
		action stgui.Action
		want   *stgui.Screen
	}{
		{stgui.Push(screen), screen},
		{stgui.Replace(screen), screen},
		{stgui.Push(nil), nil},
		{stgui.Stay(), nil},
		{stgui.Close(), nil},
		{stgui.Quit(), nil},
	} {
		if got := tc.action.Screen(); got != tc.want {
			t.Errorf("%s: Screen() = %p, want %p", tc.action, got, tc.want)
		}
	}
}
