package main

import (
	"fmt"
	"os"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
)

// Fonts holds the cached faces used across the UI. Sizes are in points at
// uiScale == 1; call LoadFonts(uiScale) to build faces for the current screen.
type Fonts struct {
	Bold110 font.Face
	Bold72  font.Face
	Bold38  font.Face
	Bold28  font.Face
	Bold22  font.Face
	Bold18  font.Face
	Reg22   font.Face
	Reg18   font.Face
	Reg16   font.Face
	Reg14   font.Face

	faces []font.Face
}

// fontCandidates lists common Noto CJK locations across distributions.
var regularFontCandidates = []string{
	"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
	"/usr/share/fonts/noto-cjk/NotoSansCJK-Regular.ttc",
	"/usr/share/fonts/google-noto-cjk/NotoSansCJK-Regular.ttc",
	"/usr/share/fonts/opentype/noto/NotoSansCJKsc-Regular.otf",
	"/usr/share/fonts/truetype/noto/NotoSansCJK-Regular.ttc",
	"/usr/share/fonts/noto/NotoSansCJK-Regular.ttc",
}

var boldFontCandidates = []string{
	"/usr/share/fonts/opentype/noto/NotoSansCJK-Bold.ttc",
	"/usr/share/fonts/noto-cjk/NotoSansCJK-Bold.ttc",
	"/usr/share/fonts/google-noto-cjk/NotoSansCJK-Bold.ttc",
	"/usr/share/fonts/opentype/noto/NotoSansCJKsc-Bold.otf",
	"/usr/share/fonts/truetype/noto/NotoSansCJK-Bold.ttc",
	"/usr/share/fonts/noto/NotoSansCJK-Bold.ttc",
}

// findFont returns the first existing font path, overridden by userPath.
func findFont(userPath string, candidates []string) (string, error) {
	if userPath != "" {
		if _, err := os.Stat(userPath); err != nil {
			return "", fmt.Errorf("font %s: %w", userPath, err)
		}
		return userPath, nil
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("no CJK font found in %v", candidates)
}

// loadCJKFont loads a Noto Sans CJK face from a .ttc collection or a single
// .otf file, preferring the Simplified Chinese face.
func loadCJKFont(path string) (*sfnt.Font, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	col, err := sfnt.ParseCollection(data)
	if err != nil {
		// Not a collection: try a single font.
		return sfnt.Parse(data)
	}
	n := col.NumFonts()
	if n == 0 {
		return nil, fmt.Errorf("empty collection")
	}
	// Try to find the SC face by name; otherwise use face 0.
	for i := 0; i < n; i++ {
		f, err := col.Font(i)
		if err != nil {
			continue
		}
		var buf sfnt.Buffer
		name, err := f.Name(&buf, sfnt.NameIDFull)
		if err != nil {
			continue
		}
		// Noto CJK full names look like "Noto Sans CJK SC Bold".
		if contains(name, "CJK SC") {
			return f, nil
		}
	}
	return col.Font(0)
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// LoadFonts builds all faces scaled by scale (1.0 = 1366x768 design sizes).
// regularPath/boldPath override the auto-detected font files.
func LoadFonts(scale float64, regularPath, boldPath string) (*Fonts, error) {
	regular, err := findFont(regularPath, regularFontCandidates)
	if err != nil {
		return nil, fmt.Errorf("regular font missing: %w", err)
	}
	bold, err := findFont(boldPath, boldFontCandidates)
	if err != nil {
		return nil, fmt.Errorf("bold font missing: %w", err)
	}
	regF, err := loadCJKFont(regular)
	if err != nil {
		return nil, fmt.Errorf("load regular font: %w", err)
	}
	boldF, err := loadCJKFont(bold)
	if err != nil {
		return nil, fmt.Errorf("load bold font: %w", err)
	}
	if scale <= 0 {
		scale = 1
	}
	f := &Fonts{}
	mk := func(sf *sfnt.Font, pt float64) font.Face {
		face, err := opentype.NewFace(sf, &opentype.FaceOptions{
			Size: pt * scale, DPI: 72, Hinting: font.HintingNone,
		})
		if err != nil {
			panic(err)
		}
		f.faces = append(f.faces, face)
		return face
	}
	f.Bold110 = mk(boldF, 110)
	f.Bold72 = mk(boldF, 72)
	f.Bold38 = mk(boldF, 38)
	f.Bold28 = mk(boldF, 28)
	f.Bold22 = mk(boldF, 22)
	f.Bold18 = mk(boldF, 18)
	f.Reg22 = mk(regF, 22)
	f.Reg18 = mk(regF, 18)
	f.Reg16 = mk(regF, 16)
	f.Reg14 = mk(regF, 14)
	return f, nil
}

func (f *Fonts) Close() {
	for _, x := range f.faces {
		_ = x.Close()
	}
}
