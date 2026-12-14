package ui_test

import (
	"testing"

	"github.com/gravitton/assert"
	"github.com/gravitton/engine/ui"
)

func TestState_IsHovered(t *testing.T) {
	t.Run("true for a state holding it", func(t *testing.T) {
		assert.True(t, (ui.StateHovered | ui.StatePressed).IsHovered())
	})
	t.Run("false for the zero state", func(t *testing.T) {
		assert.False(t, ui.State(0).IsHovered())
	})
}

func TestState_IsPressed(t *testing.T) {
	t.Run("true for a state holding it", func(t *testing.T) {
		assert.True(t, (ui.StateHovered | ui.StatePressed).IsPressed())
	})
	t.Run("false for a state not holding it", func(t *testing.T) {
		assert.False(t, ui.StateHovered.IsPressed())
	})
}

func TestState_IsDisabled(t *testing.T) {
	t.Run("true for a state holding it", func(t *testing.T) {
		assert.True(t, (ui.StateHovered | ui.StateDisabled).IsDisabled())
	})
	t.Run("false for a state not holding it", func(t *testing.T) {
		assert.False(t, ui.StatePressed.IsDisabled())
	})
}

func TestState_IsChecked(t *testing.T) {
	t.Run("true for a state holding it", func(t *testing.T) {
		assert.True(t, (ui.StateHovered | ui.StateChecked).IsChecked())
	})
	t.Run("false for a state not holding it", func(t *testing.T) {
		assert.False(t, ui.StatePressed.IsChecked())
	})
}

func TestState_IsFocused(t *testing.T) {
	t.Run("true for a state holding it", func(t *testing.T) {
		assert.True(t, (ui.StateHovered | ui.StateFocused).IsFocused())
	})
	t.Run("false for a state not holding it", func(t *testing.T) {
		assert.False(t, ui.StateHovered.IsFocused())
	})
}

func TestStates_In(t *testing.T) {
	states := ui.States[string]{Normal: "normal", Hovered: "hovered", Pressed: "pressed", Disabled: "disabled"}
	cases := []struct {
		name  string
		state ui.State
		value string
	}{
		{"normal for the zero state", 0, "normal"},
		{"hovered", ui.StateHovered, "hovered"},
		{"pressed before hovered", ui.StateHovered | ui.StatePressed, "pressed"},
		{"pressed while checked", ui.StateHovered | ui.StateChecked, "pressed"},
		{"disabled before pressed", ui.StateHovered | ui.StatePressed | ui.StateDisabled, "disabled"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, states.In(c.state), c.value)
		})
	}
}
