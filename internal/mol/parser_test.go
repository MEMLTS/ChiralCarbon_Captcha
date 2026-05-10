package mol_test

import (
	"testing"

	"chiralcarboncaptcha/assets"
	"chiralcarboncaptcha/internal/mol"
)

func TestParseKnownMolecule(t *testing.T) {
	data, err := assets.Files.ReadFile("mol/500002.mol")
	if err != nil {
		t.Fatal(err)
	}
	molecule, err := mol.ParseString(string(data))
	if err != nil {
		t.Fatal(err)
	}
	if molecule.CID != 500002 {
		t.Fatalf("CID = %d, want 500002", molecule.CID)
	}
	if molecule.AtomCount() != 32 {
		t.Fatalf("atom count = %d, want 32", molecule.AtomCount())
	}
	if molecule.BondCount() != 33 {
		t.Fatalf("bond count = %d, want 33", molecule.BondCount())
	}
	if molecule.MustAtom(1).Element != "O" {
		t.Fatalf("atom 1 element = %q, want O", molecule.MustAtom(1).Element)
	}
	if molecule.AverageBondLength() <= 0 {
		t.Fatalf("average bond length = %f, want positive", molecule.AverageBondLength())
	}
}
