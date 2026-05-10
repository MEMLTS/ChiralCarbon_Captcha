package mol

import (
	"fmt"
	"strconv"
	"strings"
)

type BadMolFormatError struct {
	Message string
}

func (e BadMolFormatError) Error() string { return e.Message }

func ParseString(raw string) (*Molecule, error) {
	lines := strings.Split(strings.ReplaceAll(strings.ReplaceAll(raw, "\r\n", "\n"), "\r", "\n"), "\n")
	start := -1
	for i, line := range lines {
		if len(line) >= 39 && line[34:39] == "V2000" {
			start = i
			break
		}
	}
	if start == -1 {
		return nil, BadMolFormatError{Message: "V2000 tag not found at any_line.substring(34, 39)"}
	}
	var cid int64
	if len(lines) > 0 {
		cid, _ = strconv.ParseInt(strings.TrimSpace(lines[0]), 10, 64)
	}
	numAtoms, err := atoiField(lines[start], 0, 3)
	if err != nil {
		return nil, err
	}
	numBonds, err := atoiField(lines[start], 3, 6)
	if err != nil {
		return nil, err
	}
	atoms := make([]Atom, numAtoms)
	bonds := make([]Bond, numBonds)
	for i := 0; i < numAtoms; i++ {
		line := lineAt(lines, start+1+i)
		if len(line) < 39 {
			return nil, BadMolFormatError{Message: fmt.Sprintf("Invalid MDL MOL: atom line%d", start+2+i)}
		}
		x, err := atofField(line, 0, 10)
		if err != nil {
			return nil, err
		}
		y, err := atofField(line, 10, 20)
		if err != nil {
			return nil, err
		}
		z, err := atofField(line, 20, 30)
		if err != nil {
			return nil, err
		}
		chg2, err := atoiField(line, 36, 39)
		if err != nil {
			return nil, err
		}
		mapNum := 0
		if len(line) >= 63 {
			mapNum, _ = atoiField(line, 60, 63)
		}
		chg, rad := 0, 0
		switch {
		case chg2 >= 1 && chg2 <= 3:
			chg = 4 - chg2
		case chg2 == 4:
			rad = 2
		case chg2 >= 5 && chg2 <= 7:
			chg = 4 - chg2
		}
		atoms[i] = Atom{
			X:        x,
			Y:        y,
			Z:        z,
			Element:  strings.TrimSpace(line[31:34]),
			Charge:   chg,
			Unpaired: rad,
			MapNum:   mapNum,
		}
	}
	for i := 0; i < numBonds; i++ {
		line := lineAt(lines, start+numAtoms+1+i)
		if len(line) < 12 {
			return nil, BadMolFormatError{Message: fmt.Sprintf("Invalid MDL MOL: bond line%d", start+numAtoms+2+i)}
		}
		from, err := atoiField(line, 0, 3)
		if err != nil {
			return nil, err
		}
		to, err := atoiField(line, 3, 6)
		if err != nil {
			return nil, err
		}
		typ, err := atoiField(line, 6, 9)
		if err != nil {
			return nil, err
		}
		stereo, err := atoiField(line, 9, 12)
		if err != nil {
			return nil, err
		}
		if from == to || from < 1 || from > numAtoms || to < 1 || to > numAtoms {
			return nil, BadMolFormatError{Message: fmt.Sprintf("Invalid MDL MOL: bond line%d", start+numAtoms+2+i)}
		}
		order := typ
		if typ < 1 || typ > 3 {
			order = 1
		}
		style := 0
		if stereo == 1 {
			style = 1
		} else if stereo == 6 {
			style = 2
		}
		bonds[i] = Bond{From: from, To: to, Type: order, StereoDirection: style}
	}
	molecule := New(cid, atoms, bonds, raw)
	for i := start + numAtoms + numBonds + 1; i < len(lines); i++ {
		line := lines[i]
		if strings.HasPrefix(line, "M  END") {
			break
		}
		typeID := 0
		switch {
		case strings.HasPrefix(line, "M  CHG"):
			typeID = 1
		case strings.HasPrefix(line, "M  RAD"):
			typeID = 2
		case strings.HasPrefix(line, "M  ISO"):
			typeID = 3
		case strings.HasPrefix(line, "M  RGP"):
			typeID = 4
		case strings.HasPrefix(line, "M  HYD"):
			typeID = 5
		case strings.HasPrefix(line, "M  ZCH"):
			typeID = 6
		case strings.HasPrefix(line, "M  ZBO"):
			typeID = 7
		default:
			anum := 0
			if len(line) >= 6 {
				anum, _ = atoiField(line, 3, 6)
			}
			if strings.HasPrefix(line, "A  ") && len(line) >= 6 && anum >= 1 && anum <= numAtoms {
				i++
				if i >= len(lines) {
					break
				}
				molecule.Atoms[anum-1].Element = lines[i]
			}
		}
		if typeID == 0 {
			continue
		}
		if len(line) < 9 {
			return nil, BadMolFormatError{Message: "Invalid MDL MOL: M-block"}
		}
		count, err := atoiField(line, 6, 9)
		if err != nil {
			return nil, err
		}
		for n := 0; n < count; n++ {
			posStart := n*8 + 9
			pos, err := atoiField(line, posStart, posStart+4)
			if err != nil {
				return nil, BadMolFormatError{Message: "Invalid MDL MOL: M-block"}
			}
			val, err := atoiField(line, posStart+4, posStart+8)
			if err != nil {
				return nil, BadMolFormatError{Message: "Invalid MDL MOL: M-block"}
			}
			if pos < 1 {
				return nil, BadMolFormatError{Message: "Invalid MDL MOL: M-block"}
			}
			switch typeID {
			case 1, 6:
				molecule.MustAtom(pos).Charge = val
			case 2:
				molecule.MustAtom(pos).Unpaired = val
			case 3:
				molecule.MustAtom(pos).Isotope = val
			case 4:
				molecule.MustAtom(pos).Element = fmt.Sprintf("R%d", val)
			case 5:
				molecule.MustAtom(pos).ShowFlag = ShowFlagExplicit
			case 7:
				molecule.MustBond(pos).StereoDirection = val
			}
		}
	}
	molecule.InitOnce()
	return molecule, nil
}

func lineAt(lines []string, index int) string {
	if index < 0 || index >= len(lines) {
		return ""
	}
	return lines[index]
}

func atoiField(s string, start, end int) (int, error) {
	if len(s) < end {
		return 0, BadMolFormatError{Message: "Invalid MDL MOL: short numeric field"}
	}
	return strconv.Atoi(strings.TrimSpace(s[start:end]))
}

func atofField(s string, start, end int) (float64, error) {
	if len(s) < end {
		return 0, BadMolFormatError{Message: "Invalid MDL MOL: short numeric field"}
	}
	return strconv.ParseFloat(strings.TrimSpace(s[start:end]), 64)
}
