package captcha

import (
	"encoding/base64"
	"fmt"
	"io/fs"
	"math"
	"math/rand/v2"
	"sort"
	"strings"

	"chiralcarboncaptcha/assets"
	"chiralcarboncaptcha/internal/chiral"
	"chiralcarboncaptcha/internal/mol"
	"chiralcarboncaptcha/internal/render"
)

type Query struct {
	Hint   bool `json:"hint"`
	Answer bool `json:"answer"`
}

type DTO struct {
	Regions []string `json:"regions"`
	CID     int64    `json:"cid"`
	Base64  string   `json:"base64"`
}

type Service struct {
	files []string
}

func NewService() (*Service, error) {
	entries, err := fs.ReadDir(assets.Files, "mol")
	if err != nil {
		return nil, err
	}
	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(strings.ToLower(entry.Name()), ".mol") {
			files = append(files, "mol/"+entry.Name())
		}
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("no molecule assets found")
	}
	return &Service{files: files}, nil
}

func (s *Service) GetChiralCarbonCaptcha(query Query) (DTO, error) {
	molecule, err := s.randomMolecule()
	if err != nil {
		return DTO{}, err
	}
	cfg, err := render.CalculateRenderRect(molecule, 720)
	if err != nil {
		return DTO{}, err
	}
	cfg.GridCountX = 5
	cfg.GridCountY = 3
	cfg.DrawGrid = true

	chiralCarbons := chiral.MoleculeChiralCarbons(molecule)
	regions := regionsFor(molecule, cfg, chiralCarbons)
	if query.Hint {
		cfg.ShownChiralCarbons = chiralCarbons
	}
	pngBytes, err := render.MoleculePNG(molecule, cfg)
	if err != nil {
		return DTO{}, err
	}
	if !query.Answer {
		regions = []string{}
	}
	return DTO{
		Regions: regions,
		CID:     molecule.CID,
		Base64:  "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes),
	}, nil
}

func (s *Service) randomMolecule() (*mol.Molecule, error) {
	path := s.files[rand.IntN(len(s.files))]
	data, err := assets.Files.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return mol.ParseString(string(data))
}

func regionsFor(molecule *mol.Molecule, cfg render.Config, atomIndexes []int) []string {
	seen := make(map[string]bool, len(atomIndexes))
	regions := make([]string, 0, len(atomIndexes))
	gridWidth := float64(cfg.Width) / float64(cfg.GridCountX)
	gridHeight := float64(cfg.Height) / float64(cfg.GridCountY)
	for _, index := range atomIndexes {
		x := cfg.TransformX(molecule, molecule.AtomX(index))
		y := cfg.TransformY(molecule, molecule.AtomY(index))
		xIndex := int(math.Floor(x / gridWidth))
		yIndex := int(math.Floor(y / gridHeight))
		if xIndex < 0 {
			xIndex = 0
		}
		if yIndex < 0 {
			yIndex = 0
		}
		if xIndex >= cfg.GridCountX {
			xIndex = cfg.GridCountX - 1
		}
		if yIndex >= cfg.GridCountY {
			yIndex = cfg.GridCountY - 1
		}
		region := excelColumn(xIndex) + fmt.Sprintf("%d", yIndex+1)
		if !seen[region] {
			seen[region] = true
			regions = append(regions, region)
		}
	}
	sort.Strings(regions)
	return regions
}

func excelColumn(index int) string {
	index++
	var out []byte
	for index > 0 {
		index--
		out = append([]byte{byte('A' + index%26)}, out...)
		index /= 26
	}
	return string(out)
}
