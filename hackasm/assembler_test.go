// This file is part of DD HACK Assembler.
// Copyright (C) 2025-2025 Eduardo <dudssource@gmail.com>
//
// DD HACK Assembler is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// DD HACK Assembler is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with DD HACK Assembler.  If not, see <http://www.gnu.org/licenses/>.
package hackasm

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestAssembler(t *testing.T) {

	tests := []struct {
		input   string
		wantErr error
	}{
		{
			input: "Add",
		},
		{
			input: "Max",
		},
		{
			input: "Rect",
		},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			input := fmt.Sprintf("testdata/%s.asm", test.input)
			output := fmt.Sprintf("%s/%s.output", t.TempDir(), test.input)
			dbg := true

			expected, err := os.ReadFile(fmt.Sprintf("testdata/%s.hack", test.input))
			if err != nil {
				t.Fatal(err)
			}

			err = Run(&input, &output, &dbg)

			if test.wantErr != nil && (err == nil || !strings.Contains(err.Error(), test.wantErr.Error())) {
				t.Errorf("Expected error, got %v", err)
				return
			}

			got, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}

			if !bytes.Equal(expected, got) {
				t.Errorf("Expected \n%s\ngot \n%s", string(expected), string(got))
			}
		})
	}
}
