package chiral

import (
	"math"
	"sort"

	"chiralcarboncaptcha/internal/mol"
)

func MoleculeChiralCarbons(m *mol.Molecule) []int {
	ret := make([]int, 0)
	for i := 1; i <= m.AtomCount(); i++ {
		if IsChiralCarbon(m, i) {
			ret = append(ret, i)
		}
	}
	sort.Ints(ret)
	return ret
}

func IsChiralCarbon(m *mol.Molecule, index int) bool {
	atom := m.MustAtom(index)
	if atom.Element != "C" {
		return false
	}
	bondIDs := m.MustDeclaredBondIDs(index)
	for _, id := range bondIDs {
		if m.MustBond(id).Type > 1 {
			return false
		}
	}
	hcnt := atom.HydrogenCount
	nonHydrogenBondIDs := make([]int, 0, 4)
	for _, id := range bondIDs {
		b := m.MustBond(id)
		another := b.To
		if b.From != index {
			another = b.From
		}
		anotherAtom := m.MustAtom(another)
		if anotherAtom.Element == "H" && len(m.MustDeclaredBondIDs(another)) == 1 {
			hcnt++
		} else {
			nonHydrogenBondIDs = append(nonHydrogenBondIDs, id)
		}
	}
	if len(nonHydrogenBondIDs) == 4 && hcnt == 0 {
		return allChainsDistinct(m, index, nonHydrogenBondIDs)
	}
	if len(nonHydrogenBondIDs) == 3 && hcnt == 1 {
		return allChainsDistinct(m, index, nonHydrogenBondIDs)
	}
	return false
}

func allChainsDistinct(m *mol.Molecule, center int, bondIDs []int) bool {
	for i := 0; i < len(bondIDs); i++ {
		for j := i + 1; j < len(bondIDs); j++ {
			if CompareChain(m, center, bondIDs[i], bondIDs[j]) {
				return false
			}
		}
	}
	return true
}

func CompareChain(m *mol.Molecule, center, chain1, chain2 int) bool {
	return compareChain(m, center, center, chain1, chain2, int(3+math.Sqrt(float64(m.AtomCount()))))
}

func compareChain(m *mol.Molecule, atom1, atom2, chain1, chain2, ttl int) bool {
	b1 := m.MustBond(chain1)
	b2 := m.MustBond(chain2)
	if b1.Type != b2.Type {
		return false
	}
	another1 := b1.To
	if b1.From != atom1 {
		another1 = b1.From
	}
	another2 := b2.To
	if b2.From != atom2 {
		another2 = b2.From
	}
	a1 := m.MustAtom(another1)
	a2 := m.MustAtom(another2)
	if a1.Element != a2.Element {
		return false
	}
	hcnt1, hcnt2 := a1.HydrogenCount, a2.HydrogenCount
	bondnh1 := nonHydrogenBranches(m, another1, atom1, &hcnt1)
	bondnh2 := nonHydrogenBranches(m, another2, atom2, &hcnt2)
	if hcnt1 != hcnt2 || len(bondnh1) != len(bondnh2) {
		return false
	}
	if ttl < 0 {
		return true
	}
	ttl--
	for _, next1 := range bondnh1 {
		success := false
		for _, next2 := range bondnh2 {
			if compareChain(m, another1, another2, next1, next2, ttl) {
				success = true
				break
			}
		}
		if !success {
			return false
		}
	}
	return true
}

func nonHydrogenBranches(m *mol.Molecule, atomIndex, previous int, hcnt *int) []int {
	ret := make([]int, 0, 4)
	for _, id := range m.MustDeclaredBondIDs(atomIndex) {
		b := m.MustBond(id)
		another := b.To
		if b.From != atomIndex {
			another = b.From
		}
		if another == previous {
			continue
		}
		if m.MustAtom(another).Element == "H" && len(m.MustDeclaredBondIDs(another)) == 1 {
			*hcnt++
		} else {
			ret = append(ret, id)
		}
	}
	return ret
}
