package faker

import (
	"fmt"
	"strconv"
)

// Provenance: color lists translated from fakerphp/faker v1.24.1
// (src/Faker/Provider/Color.php), MIT License.
var baseSafeColorNames = []string{
	"black", "maroon", "green", "navy", "olive",
	"purple", "teal", "lime", "blue", "silver",
	"gray", "yellow", "fuchsia", "aqua", "white",
}

var baseAllColorNames = []string{
	"AliceBlue", "AntiqueWhite", "Aqua", "Aquamarine",
	"Azure", "Beige", "Bisque", "Black", "BlanchedAlmond",
	"Blue", "BlueViolet", "Brown", "BurlyWood", "CadetBlue",
	"Chartreuse", "Chocolate", "Coral", "CornflowerBlue",
	"Cornsilk", "Crimson", "Cyan", "DarkBlue", "DarkCyan",
	"DarkGoldenRod", "DarkGray", "DarkGreen", "DarkKhaki",
	"DarkMagenta", "DarkOliveGreen", "Darkorange", "DarkOrchid",
	"DarkRed", "DarkSalmon", "DarkSeaGreen", "DarkSlateBlue",
	"DarkSlateGray", "DarkTurquoise", "DarkViolet", "DeepPink",
	"DeepSkyBlue", "DimGray", "DimGrey", "DodgerBlue", "FireBrick",
	"FloralWhite", "ForestGreen", "Fuchsia", "Gainsboro", "GhostWhite",
	"Gold", "GoldenRod", "Gray", "Green", "GreenYellow", "HoneyDew",
	"HotPink", "IndianRed", "Indigo", "Ivory", "Khaki", "Lavender",
	"LavenderBlush", "LawnGreen", "LemonChiffon", "LightBlue", "LightCoral",
	"LightCyan", "LightGoldenRodYellow", "LightGray", "LightGreen", "LightPink",
	"LightSalmon", "LightSeaGreen", "LightSkyBlue", "LightSlateGray", "LightSteelBlue",
	"LightYellow", "Lime", "LimeGreen", "Linen", "Magenta", "Maroon", "MediumAquaMarine",
	"MediumBlue", "MediumOrchid", "MediumPurple", "MediumSeaGreen", "MediumSlateBlue",
	"MediumSpringGreen", "MediumTurquoise", "MediumVioletRed", "MidnightBlue",
	"MintCream", "MistyRose", "Moccasin", "NavajoWhite", "Navy", "OldLace", "Olive",
	"OliveDrab", "Orange", "OrangeRed", "Orchid", "PaleGoldenRod", "PaleGreen",
	"PaleTurquoise", "PaleVioletRed", "PapayaWhip", "PeachPuff", "Peru", "Pink", "Plum",
	"PowderBlue", "Purple", "Red", "RosyBrown", "RoyalBlue", "SaddleBrown", "Salmon",
	"SandyBrown", "SeaGreen", "SeaShell", "Sienna", "Silver", "SkyBlue", "SlateBlue",
	"SlateGray", "Snow", "SpringGreen", "SteelBlue", "Tan", "Teal", "Thistle", "Tomato",
	"Turquoise", "Violet", "Wheat", "White", "WhiteSmoke", "Yellow", "YellowGreen",
}

// HexColor returns a random 6-digit hexadecimal CSS color (for example "#fa3cc2").
//
// PHP equivalent: Faker\Provider\Color::hexColor.
func (g *Generator) HexColor() string {
	return fmt.Sprintf("#%06x", g.rng.IntRange(1, 16777215))
}

// SafeHexColor returns a web-safe 6-digit hexadecimal color (for example "#ff0044").
//
// PHP equivalent: Faker\Provider\Color::safeHexColor.
func (g *Generator) SafeHexColor() string {
	s := fmt.Sprintf("%03x", g.rng.IntRange(0, 255))
	return "#" + string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
}

// RGBColorAsArray returns an RGB color triple [R, G, B] each in [0, 255].
//
// PHP equivalent: Faker\Provider\Color::rgbColorAsArray.
func (g *Generator) RGBColorAsArray() [3]int {
	hex := g.HexColor()
	r, _ := strconv.ParseInt(hex[1:3], 16, 32)
	gr, _ := strconv.ParseInt(hex[3:5], 16, 32)
	b, _ := strconv.ParseInt(hex[5:7], 16, 32)
	return [3]int{int(r), int(gr), int(b)}
}

// RGBColor returns a comma-separated RGB triple (for example "0,255,122").
//
// PHP equivalent: Faker\Provider\Color::rgbColor.
func (g *Generator) RGBColor() string {
	c := g.RGBColorAsArray()
	return fmt.Sprintf("%d,%d,%d", c[0], c[1], c[2])
}

// RGBCSSColor returns a CSS rgb() color string (for example "rgb(0,255,122)").
//
// PHP equivalent: Faker\Provider\Color::rgbCssColor.
func (g *Generator) RGBCSSColor() string {
	return "rgb(" + g.RGBColor() + ")"
}

// RGBACSSColor returns a CSS rgba() color string (for example "rgba(0,255,122,0.8)").
//
// PHP equivalent: Faker\Provider\Color::rgbaCssColor.
func (g *Generator) RGBACSSColor() string {
	rgb := g.RGBColor()
	alpha := g.baseRandomFloat(1, 0, 1)
	return fmt.Sprintf("rgba(%s,%s)", rgb, strconv.FormatFloat(alpha, 'f', -1, 64))
}

// SafeColorName returns a random basic color name in the active locale.
//
// PHP equivalent: Faker\Provider\Color::safeColorName.
func (g *Generator) SafeColorName() string {
	return g.pickString(g.loc.safeColorNames)
}

// ColorName returns a random named color in the active locale.
//
// PHP equivalent: Faker\Provider\Color::colorName.
func (g *Generator) ColorName() string {
	return g.pickString(g.loc.allColorNames)
}

// HSLColor returns a comma-separated HSL triple (for example "340,50,20").
//
// PHP equivalent: Faker\Provider\Color::hslColor.
func (g *Generator) HSLColor() string {
	c := g.HSLColorAsArray()
	return fmt.Sprintf("%d,%d,%d", c[0], c[1], c[2])
}

// HSLColorAsArray returns an HSL triple [H, S, L] with H in [0, 360] and S, L in [0, 100].
//
// PHP equivalent: Faker\Provider\Color::hslColorAsArray.
func (g *Generator) HSLColorAsArray() [3]int {
	return [3]int{
		int(g.rng.IntRange(0, 360)),
		int(g.rng.IntRange(0, 100)),
		int(g.rng.IntRange(0, 100)),
	}
}
