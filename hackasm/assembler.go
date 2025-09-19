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
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var (
	// predefined symbols
	symbolsTable = map[string]uint16{
		"R0":     0,
		"R1":     1,
		"R2":     2,
		"R3":     3,
		"R4":     4,
		"R5":     5,
		"R6":     6,
		"R7":     7,
		"R8":     8,
		"R9":     9,
		"R10":    10,
		"R11":    11,
		"R12":    12,
		"R13":    13,
		"R14":    14,
		"R15":    15,
		"SP":     0,
		"LCL":    1,
		"ARG":    2,
		"THIS":   3,
		"THAT":   4,
		"SCREEN": 16384,
		"KBD":    24576,
	}

	destTable = map[string]uint16{
		"M":   0b001 << 3,
		"D":   0b010 << 3,
		"DM":  0b011 << 3,
		"MD":  0b011 << 3,
		"A":   0b100 << 3,
		"AM":  0b101 << 3,
		"MA":  0b101 << 3,
		"AD":  0b110 << 3,
		"DA":  0b110 << 3,
		"ADM": 0b111 << 3,
		"DAM": 0b111 << 3,
		"AMD": 0b111 << 3,
		"DMA": 0b111 << 3,
		"MAD": 0b111 << 3,
		"MDA": 0b111 << 3,
	}

	compTable = map[string]uint16{
		// a == 0
		"0":   0b0101010 << 6,
		"1":   0b0111111 << 6,
		"-1":  0b0111010 << 6,
		"D":   0b0001100 << 6,
		"A":   0b0110000 << 6,
		"!D":  0b0001101 << 6,
		"!A":  0b0110001 << 6,
		"-D":  0b0001111 << 6,
		"-A":  0b0110011 << 6,
		"D+1": 0b0011111 << 6,
		"A+1": 0b0110111 << 6,
		"D-1": 0b0001110 << 6,
		"A-1": 0b0110010 << 6,
		"D+A": 0b0000010 << 6,
		"D-A": 0b0010011 << 6,
		"A-D": 0b0000111 << 6,
		"D&A": 0,
		"D|A": 0b0010101 << 6,

		// a == 1
		"M":   0b1110000 << 6,
		"!M":  0b1110001 << 6,
		"-M":  0b1110011 << 6,
		"M+1": 0b1110111 << 6,
		"M-1": 0b1110010 << 6,
		"D+M": 0b1000010 << 6,
		"D-M": 0b1010011 << 6,
		"M-D": 0b1000111 << 6,
		"D&M": 0b1000000 << 6,
		"D|M": 0b1010101 << 6,
	}

	jumpTable = map[string]uint16{
		"JGT": 0b001,
		"JEQ": 0b010,
		"JGE": 0b011,
		"JLT": 0b100,
		"JNE": 0b101,
		"JLE": 0b110,
		"JMP": 0b111,
	}
)

var (
	// extract constant address from A-instruction
	constantAddressRegex = regexp.MustCompile(`^[\d]+$`)

	// clean white spaces and comments
	cleanUpRegex = regexp.MustCompile(`[\s\t]+|//.*$`)

	// labels regex
	labelsRegex = regexp.MustCompile(`^\([a-zA-Z]+[$:._\d\w]*\)$`)
)

func Run(src, out *string, dbg *bool) error {

	// open src file
	file, err := os.Open(*src)
	if err != nil {
		return fmt.Errorf("open %s : %w", *out, err)
	}

	var (
		result                strings.Builder
		resultDbg             strings.Builder
		errorList             = make([]error, 0)
		romAddr               uint16
		variablesStartAddress uint16 = 0x10 // 16 dec
		variablesAddressMap          = make(map[string]uint16)
		labelsAddressMap             = make(map[string]uint16)

		// used to read symbols
		programSymbols = &bytes.Buffer{}

		// used to read labels
		programLabels = io.TeeReader(file, programSymbols)

		// read labels
		labelsScanner = bufio.NewScanner(programLabels)
		addr          uint16
		skip          uint16
	)

	// first read for labels
	for labelsScanner.Scan() {
		// read line, cleaning up white spaces and comments
		line := cleanUpRegex.ReplaceAllString(labelsScanner.Text(), "")

		// skip empty lines
		if len(line) == 0 {
			continue
		}

		// line represents a label
		if labelsRegex.MatchString(line) {
			labelsAddressMap[line[1:len(line)-1]] = addr - skip
			skip++
		}
		addr++
	}

	// second read for remaining symbols
	scanner := bufio.NewScanner(programSymbols)

	for i := 0; scanner.Scan(); i++ {

		// read line, cleaning up white spaces and comments
		line := cleanUpRegex.ReplaceAllString(scanner.Text(), "")
		lineNo := i + 1

		// skip empty lines
		if len(line) == 0 {
			continue
		}

		switch rune(line[0]) {
		// A instruction
		case '@':

			// A instruction check
			if len(line) == 1 {
				errorList = append(errorList, fmt.Errorf("invalid A instruction at line %d : missing constant, predefined symbol or label", lineNo))
				continue
			}

			var (
				instruction uint16
			)

			// clean-up @
			line = line[1:]

			if symbolValue, ok := symbolsTable[line]; ok { // predefined symbol

				// assign A instruction
				instruction = symbolValue

			} else if constantAddressRegex.MatchString(line) { // constant address

				// validate number (skipping @ symbol)
				vInst, err := strconv.ParseInt(line, 10, 16)
				if err != nil {
					errorList = append(errorList, fmt.Errorf("invalid A instruction at line %d : invalid symbol : %w", lineNo, err))
					continue
				}

				// assign A instruction
				instruction = uint16(vInst)

				// validate address range
				if instruction < 0 || instruction > 32767 {
					errorList = append(errorList, fmt.Errorf("invalid A instruction at line %d : outside range : 0..32767", lineNo))
					continue
				}

			} else { // variable or label

				// line represents a label
				if v, ok := labelsAddressMap[line]; ok {
					// label, get real address location (pointer)
					instruction = v

				} else {

					v, ok := variablesAddressMap[line]
					if ok {
						// reuse variable address
						instruction = v

					} else {

						// variable, find next unallocated address
						instruction = variablesStartAddress
						// sanity check, increment would overflow 16 bits
						if variablesStartAddress == 0xFFFF {
							errorList = append(errorList, fmt.Errorf("invalid A instruction at line %d : variable overflows 16 bits", lineNo))
							continue
						}
						// save variable
						variablesAddressMap[line] = instruction

						// next address
						variablesStartAddress++
					}
				}
			}

			// make sure MSB is 0
			instruction &= 0x7FFF

			// A instruction + 15 bytes
			result.WriteString(fmt.Sprintf("%016b\n", instruction))

			// debug
			if *dbg {
				resultDbg.WriteString(fmt.Sprintf("[0x%04X] %016b\t%d:%s\n", romAddr, instruction, lineNo, line))
			}

			// rom address++
			romAddr++

		// C instruction
		case 'D', 'M', 'A', '0', '1', '!', '-':

			// initial = 0b1110000000000000
			var (
				instruction uint16 = 0xE000
			)

			// comp = line
			var comp = line

			// has dest
			if strings.Contains(comp, "=") {
				destComp := strings.Split(comp, "=")
				// check valid dest
				if len(destComp) != 2 || len(destComp[0]) == 0 {
					errorList = append(errorList, fmt.Errorf("invalid C instruction at line %d : dest is required if = is present", lineNo))
					continue
				}
				// dest part
				dest := destComp[0]
				v, ok := destTable[dest]
				if !ok {
					errorList = append(errorList, fmt.Errorf("invalid C instruction at line %d : invalid dest instruction %s", lineNo, dest))
					continue
				}
				instruction |= v
				// comp without dest=
				comp = destComp[1]
			}

			// has jump
			if strings.Contains(comp, ";") {
				compJump := strings.Split(line, ";")
				// check valid jump
				if len(compJump) != 2 || len(compJump[1]) == 0 {
					errorList = append(errorList, fmt.Errorf("invalid C instruction at line %d : jump is required if ; is present", lineNo))
					continue
				}
				// jump part
				jump := compJump[1]
				v, ok := jumpTable[jump]
				if !ok {
					errorList = append(errorList, fmt.Errorf("invalid C instruction at line %d : invalid jump instruction %s", lineNo, jump))
					continue
				}
				instruction |= v
				// comp without ;jump
				comp = compJump[0]
			}

			// check valid comp
			if len(comp) == 0 {
				errorList = append(errorList, fmt.Errorf("invalid C instruction at line %d : comp is required", lineNo))
				continue
			}

			// set comp
			v, ok := compTable[comp]
			if !ok {
				errorList = append(errorList, fmt.Errorf("invalid C instruction at line %d : invalid comp instruction %s", lineNo, comp))
				continue
			}
			instruction |= v

			// C instruction
			result.WriteString(fmt.Sprintf("%016b\n", instruction))

			// debug
			if *dbg {
				resultDbg.WriteString(fmt.Sprintf("[0x%04X] %016b\t%d:%s\n", romAddr, instruction, lineNo, line))
			}

			// rom address++
			romAddr++
		}
	}

	if len(errorList) > 0 {
		return errors.Join(errorList...)
	}

	// convert result to binary
	binaryOutput := []byte(result.String())

	// sanity check
	if len(binaryOutput) == 0 {
		return errors.New("HACK Assember found no instructions found to be processed")
	}

	if *dbg {
		header := "\n\n[ROM]    [INSTRUCTION]  \t[LNO:SYMBOL]\n"
		log.Printf("HACK Assembler output:%s%s\n", header, resultDbg.String())
	}

	// write output (need to remove extra EOL at the end of output)
	if err := os.WriteFile(*out, binaryOutput[:len(binaryOutput)-1], 0766); err != nil {
		return fmt.Errorf("hackasm : write output : %s : %w", *out, err)
	}

	// ok
	log.Printf("HACK Assembler finished successfully, output to %s\n", *out)

	// no errors
	return nil
}
