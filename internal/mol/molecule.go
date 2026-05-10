package mol

import (
	"fmt"
	"math"
)

const (
	ShowFlagDefault  = 0
	ShowFlagExplicit = 1
	ShowFlagImplicit = 2

	DirectionUnspecified = 0
	DirectionTop         = 1
	DirectionBottom      = 2
	DirectionLeft        = 4
	DirectionRight       = 8
)

type Atom struct {
	Charge        int
	Element       string
	ShowFlag      int
	HydrogenCount int
	SpareSpace    int
	Isotope       int
	MapNum        int
	Unpaired      int
	X             float64
	Y             float64
	Z             float64
	Extra         []string
}

type Bond struct {
	From            int
	To              int
	Type            int
	StereoDirection int
	Extra           []string
}

type Molecule struct {
	CID       int64
	Atoms     []Atom
	Bonds     []Bond
	MDLMolStr string

	maxX, maxY float64
	minX, minY float64
	minMaxBad  bool
	avgBondLen float64
}

func New(cid int64, atoms []Atom, bonds []Bond, raw string) *Molecule {
	return &Molecule{
		CID:       cid,
		Atoms:     atoms,
		Bonds:     bonds,
		MDLMolStr: raw,
		minMaxBad: true,
	}
}

func (m *Molecule) AtomCount() int { return len(m.Atoms) }

func (m *Molecule) BondCount() int { return len(m.Bonds) }

func (m *Molecule) Atom(index int) (*Atom, error) {
	if index < 1 || index > len(m.Atoms) {
		return nil, fmt.Errorf("atoms: get %d, numAtoms=%d", index, len(m.Atoms))
	}
	return &m.Atoms[index-1], nil
}

func (m *Molecule) MustAtom(index int) *Atom {
	atom, err := m.Atom(index)
	if err != nil {
		panic(err)
	}
	return atom
}

func (m *Molecule) Bond(index int) (*Bond, error) {
	if index < 1 || index > len(m.Bonds) {
		return nil, fmt.Errorf("bonds: get %d, numBonds=%d", index, len(m.Bonds))
	}
	return &m.Bonds[index-1], nil
}

func (m *Molecule) MustBond(index int) *Bond {
	bond, err := m.Bond(index)
	if err != nil {
		panic(err)
	}
	return bond
}

func (m *Molecule) AtomX(index int) float64 { return m.MustAtom(index).X }

func (m *Molecule) AtomY(index int) float64 { return m.MustAtom(index).Y }

func (m *Molecule) AtomZ(index int) float64 { return m.MustAtom(index).Z }

func (m *Molecule) RangeX() float64 { return m.MaxX() - m.MinX() }

func (m *Molecule) RangeY() float64 { return m.MaxY() - m.MinY() }

func (m *Molecule) MinX() float64 {
	if m.minMaxBad {
		m.determineMinMax()
	}
	return m.minX
}

func (m *Molecule) MaxX() float64 {
	if m.minMaxBad {
		m.determineMinMax()
	}
	return m.maxX
}

func (m *Molecule) MinY() float64 {
	if m.minMaxBad {
		m.determineMinMax()
	}
	return m.minY
}

func (m *Molecule) MaxY() float64 {
	if m.minMaxBad {
		m.determineMinMax()
	}
	return m.maxY
}

func (m *Molecule) AverageBondLength() float64 { return m.avgBondLen }

func (m *Molecule) DeclaredBondIDs(atomIndex int) ([]int, error) {
	if atomIndex < 1 || atomIndex > len(m.Atoms) {
		return nil, fmt.Errorf("get atom bonds: get %d, bondCount=%d", atomIndex, len(m.Bonds))
	}
	ids := make([]int, 0, 4)
	for i := range m.Bonds {
		b := &m.Bonds[i]
		if b.From == atomIndex || b.To == atomIndex {
			ids = append(ids, i+1)
		}
	}
	return ids, nil
}

func (m *Molecule) MustDeclaredBondIDs(atomIndex int) []int {
	ids, err := m.DeclaredBondIDs(atomIndex)
	if err != nil {
		panic(err)
	}
	return ids
}

func (m *Molecule) InitOnce() {
	for i := range m.Atoms {
		atom := &m.Atoms[i]
		bondIDs := m.MustDeclaredBondIDs(i + 1)
		orderSum := 0
		for _, id := range bondIDs {
			orderSum += m.MustBond(id).Type
		}
		if atom.HydrogenCount == 0 {
			switch atom.Element {
			case "C":
				atom.HydrogenCount = maxInt(0, 4-atom.Unpaired-absInt(atom.Charge)-orderSum)
			case "O", "S":
				atom.HydrogenCount = maxInt(0, 2-atom.Unpaired+atom.Charge-orderSum)
			case "N", "P":
				atom.HydrogenCount = maxInt(0, 3-atom.Unpaired+atom.Charge-orderSum)
			case "F", "Cl", "Br", "I":
				atom.HydrogenCount = maxInt(0, 1-atom.Unpaired-absInt(atom.Charge)-orderSum)
			}
		}
		if atom.Element == "C" && len(bondIDs) == 2 {
			b1 := m.MustBond(bondIDs[0])
			b2 := m.MustBond(bondIDs[1])
			t1 := math.Atan2(m.AtomY(b1.From)-m.AtomY(b1.To), m.AtomX(b1.From)-m.AtomX(b1.To))
			t2 := math.Atan2(m.AtomY(b2.From)-m.AtomY(b2.To), m.AtomX(b2.From)-m.AtomX(b2.To))
			if t1 < 0 {
				t1 += math.Pi
			}
			if t2 < 0 {
				t2 += math.Pi
			}
			if math.Abs(t1-t2) < 10.0/360.0*math.Pi*2 {
				atom.ShowFlag |= ShowFlagExplicit
			}
		}
		top, bottom, left, right := 6.28, 6.28, 6.28, 6.28
		for _, id := range bondIDs {
			b := m.MustBond(id)
			x1, y1 := m.AtomX(i+1), m.AtomY(i+1)
			x2, y2 := m.AtomX(b.From), m.AtomY(b.From)
			if b.From == i+1 {
				x2, y2 = m.AtomX(b.To), m.AtomY(b.To)
			}
			dt := math.Atan2(y2-y1, x2-x1)
			tmp := math.Abs(dt)
			if tmp > math.Pi*2 {
				tmp -= math.Pi * 2
			}
			right = math.Min(right, tmp)
			tmp = math.Min(math.Abs(dt-math.Pi), math.Abs(dt+math.Pi))
			if tmp > math.Pi*2 {
				tmp -= math.Pi * 2
			}
			left = math.Min(left, tmp)
			tmp = math.Abs(dt - math.Pi/2)
			if tmp > math.Pi*2 {
				tmp -= math.Pi * 2
			}
			top = math.Min(top, tmp)
			tmp = math.Abs(dt + math.Pi/2)
			if tmp > math.Pi*2 {
				tmp -= math.Pi * 2
			}
			bottom = math.Min(bottom, tmp)
		}
		if right > 1.0 {
			atom.SpareSpace = DirectionRight
		} else if left > 1.4 {
			atom.SpareSpace = DirectionLeft
		} else {
			best := math.Max(math.Max(top, bottom), math.Max(left, right))
			switch best {
			case right:
				atom.SpareSpace = DirectionRight
			case left:
				atom.SpareSpace = DirectionLeft
			case bottom:
				atom.SpareSpace = DirectionBottom
			case top:
				atom.SpareSpace = DirectionTop
			}
		}
	}
	var sum float64
	for i := range m.Bonds {
		b := &m.Bonds[i]
		a1 := &m.Atoms[b.From-1]
		a2 := &m.Atoms[b.To-1]
		sum += math.Hypot(a1.X-a2.X, a1.Y-a2.Y)
	}
	if len(m.Bonds) > 0 {
		m.avgBondLen = sum / float64(len(m.Bonds))
	}
}

func (m *Molecule) determineMinMax() {
	m.minMaxBad = false
	if len(m.Atoms) == 0 {
		m.maxX, m.minX, m.maxY, m.minY = 0, 0, 0, 0
		return
	}
	m.minX, m.maxX = m.AtomX(1), m.AtomX(1)
	m.minY, m.maxY = m.AtomY(1), m.AtomY(1)
	for i := 2; i <= len(m.Atoms); i++ {
		x, y := m.AtomX(i), m.AtomY(i)
		m.minX = math.Min(m.minX, x)
		m.maxX = math.Max(m.maxX, x)
		m.minY = math.Min(m.minY, y)
		m.maxY = math.Max(m.maxY, y)
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
