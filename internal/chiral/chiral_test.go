package chiral_test

import (
	"testing"

	"chiralcarboncaptcha/assets"
	"chiralcarboncaptcha/internal/chiral"
	"chiralcarboncaptcha/internal/mol"
)

func TestMoleculeChiralCarbonsFindsCarbonCenters(t *testing.T) {
	data, err := assets.Files.ReadFile("mol/500002.mol")
	if err != nil {
		t.Fatal(err)
	}
	molecule, err := mol.ParseString(string(data))
	if err != nil {
		t.Fatal(err)
	}
	centers := chiral.MoleculeChiralCarbons(molecule)
	if len(centers) == 0 {
		t.Fatal("expected at least one chiral carbon")
	}
	for _, index := range centers {
		if molecule.MustAtom(index).Element != "C" {
			t.Fatalf("center %d element = %q, want C", index, molecule.MustAtom(index).Element)
		}
	}
}
