package tools

import (
	"context"
	"testing"

	"opcodeoracle/internal/state"
	"opcodeoracle/internal/symbols"
)

func TestAddSymbolToolSymbolType(t *testing.T) {
	const nameOnly = `{"address":"$C033","name":"copy_data"}`
	tests := []struct {
		name     string
		existing symbols.SymbolType
		args     string
		want     symbols.SymbolType
	}{
		{"rename subroutine", symbols.SymbolSubroutine, nameOnly, symbols.SymbolSubroutine},
		{"rename entry", symbols.SymbolEntry, nameOnly, symbols.SymbolEntry},
		{"rename byte", symbols.SymbolByte, nameOnly, symbols.SymbolByte},
		{"new symbol", "", nameOnly, symbols.SymbolLabel},
		{"explicit label", symbols.SymbolSubroutine, `{"address":"$C033","name":"copy_data","symbol_type":"label"}`, symbols.SymbolLabel},
		{"explicit subroutine", symbols.SymbolLabel, `{"address":"$C033","name":"copy_data","symbol_type":"subroutine"}`, symbols.SymbolSubroutine},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := state.NewState([]byte{0x60}, 0xC033, nil, "test.bin")
			if tc.existing != "" {
				if err := s.Symbols.Add(0xC033, symbols.Symbol{Name: "original", Type: tc.existing, Source: symbols.SourceAuto}); err != nil {
					t.Fatal(err)
				}
			}

			tool := NewAddSymbolTool(&Context{State: s})
			out, err := tool.InvokableRun(context.Background(), tc.args)
			if err != nil {
				t.Fatal(err)
			}
			want := symbols.Symbol{Name: "copy_data", Type: tc.want, Source: symbols.SourceAssistant}
			if got, ok := s.Symbols.At(0xC033); !ok || got != want {
				t.Fatalf("symbol = %+v, want %+v (tool output: %s)", got, want, out)
			}
		})
	}
}
