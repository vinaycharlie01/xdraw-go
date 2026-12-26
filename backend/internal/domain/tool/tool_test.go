package tool_test

import (
	"testing"

	"github.com/vinaycharlie01/xdraw/backend/internal/domain/tool"
)

func TestByKey(t *testing.T) {
	tests := map[string]struct {
		key   string
		shift bool
		want  tool.Type // "" if it is no shortcut
	}{
		"letter":                  {"r", false, tool.Rectangle},
		"caps lock":               {"R", false, tool.Rectangle},
		"digit":                   {"2", false, tool.Rectangle},
		"second letter":           {"x", false, tool.Freedraw},
		"the same one with shift": {"X", true, tool.Autoshape},
		"both shift and caps":     {"x", true, tool.Autoshape},
		"shift isn't expected":    {"R", true, ""},
		"digit with shift":        {"2", true, ""},
		"only a digit":            {"9", false, tool.Image},
		"unused letter":           {"z", false, ""},
		"named key":               {"Enter", false, ""},
		"nothing":                 {"", false, ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, ok := tool.ByKey(tt.key, tt.shift)
			if got != tt.want || ok != (tt.want != "") {
				t.Errorf("ByKey(%q, %t) = %q, %t; want %q", tt.key, tt.shift, got, ok, tt.want)
			}
		})
	}
}

func TestPress(t *testing.T) {
	start := tool.NewState()
	lasso := tool.State{Active: tool.Active{Type: tool.Laser}, Preferred: tool.Lasso}
	tests := map[string]struct {
		from   tool.State
		key    tool.Key
		want   tool.Type
		locked bool
		used   bool
	}{
		"shortcut":                       {start, tool.Key{Name: "d"}, tool.Diamond, false, true},
		"with ctrl":                      {start, tool.Key{Name: "d", Other: true}, tool.Selection, false, false},
		"unknown":                        {start, tool.Key{Name: "z"}, tool.Selection, false, false},
		"lock":                           {start, tool.Key{Name: "q"}, tool.Selection, true, true},
		"lock with ctrl":                 {start, tool.Key{Name: "q", Other: true}, tool.Selection, false, false},
		"escape without need":            {start, tool.Key{Name: "Escape"}, tool.Selection, false, false},
		"escape":                         {start.Activate(tool.Text), tool.Key{Name: "Escape"}, tool.Selection, false, true},
		"escape with ctrl":               {start.Activate(tool.Text), tool.Key{Name: "Escape", Other: true}, tool.Selection, false, true},
		"escape to the preferred tool":   {lasso, tool.Key{Name: "Escape"}, tool.Lasso, false, true},
		"selecting uses the preferred":   {lasso, tool.Key{Name: "v"}, tool.Lasso, false, true},
		"unlocking uses the preferred":   {lasso.ToggleLock(), tool.Key{Name: "q"}, tool.Lasso, false, true},
		"toggle back":                    {start.Activate(tool.Text).Activate(tool.Hand), tool.Key{Name: "h"}, tool.Text, false, true},
		"toggle back to the older lock":  {start.Activate(tool.Text).Activate(tool.Hand).ToggleLock(), tool.Key{Name: "h"}, tool.Text, false, true},
		"toggle back with nothing there": {tool.State{Active: tool.Active{Type: tool.Hand, Locked: true}, Preferred: tool.Lasso}, tool.Key{Name: "h"}, tool.Lasso, true, true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, used := tt.from.Press(tt.key)
			if got.Active.Type != tt.want || got.Active.Locked != tt.locked || used != tt.used {
				t.Errorf("got %q, locked %t, used %t; want %q, %t, %t",
					got.Active.Type, got.Active.Locked, used, tt.want, tt.locked, tt.used)
			}
		})
	}
}

func TestClick(t *testing.T) {
	start := tool.NewState()
	tests := map[string]struct {
		from    tool.State
		click   tool.Type
		pointer bool
		want    tool.Type
	}{
		"another tool":                  {start, tool.Arrow, true, tool.Arrow},
		"another tool, by keyboard":     {start, tool.Arrow, false, tool.Arrow},
		"the active tool":               {start.Activate(tool.Arrow), tool.Arrow, true, tool.Arrow},
		"the active toggle tool":        {start.Activate(tool.Hand), tool.Hand, true, tool.Hand},
		"active selection":              {start, tool.Selection, true, tool.Lasso},
		"active selection, by keyboard": {start, tool.Selection, false, tool.Selection},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := tt.from.Click(tt.click, tt.pointer).Active.Type; got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
