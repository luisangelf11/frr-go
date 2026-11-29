package reporter

import "github.com/luisangelf11/frr-go/pkg/charts"

// PageSize representa el tamaño de papel físico.
type PageSize string

const (
	PageSizeLetter    PageSize = "Letter"    // Default (Carta: 215.9 x 279.4 mm)
	PageSizeA4        PageSize = "A4"        // ISO 216 (210 x 297 mm)
	PageSizeLegal     PageSize = "Legal"     // Legal / Oficio (215.9 x 355.6 mm)
	PageSizeA3        PageSize = "A3"        // ISO 216 (297 x 420 mm)
	PageSizeA5        PageSize = "A5"        // ISO 216 (148 x 210 mm)
	PageSizeTabloid   PageSize = "Tabloid"   // Tabloid / Ledger (279.4 x 431.8 mm)
	PageSizeExecutive PageSize = "Executive" // Executive (184.15 x 266.7 mm)
	PageSizeCustom    PageSize = "Custom"    // Custom dimensions
)

// Orientation representa la orientación de página.
type Orientation string

const (
	OrientationPortrait  Orientation = "Portrait"
	OrientationLandscape Orientation = "Landscape"
)

// TextAlign representa la alineación del texto.
type TextAlign string

const (
	AlignLeft    TextAlign = "left"
	AlignCenter  TextAlign = "center"
	AlignRight   TextAlign = "right"
	AlignJustify TextAlign = "justify"
)

// HeadingLevel representa el nivel de jerarquía de un encabezado.
type HeadingLevel int

const (
	H1 HeadingLevel = 1
	H2 HeadingLevel = 2
	H3 HeadingLevel = 3
)

// Theme define la paleta corporativa y estilos visuales del reporte.
type Theme struct {
	Name              string
	PrimaryColor      charts.Color
	SecondaryColor    charts.Color
	HeaderBgColor     charts.Color
	HeaderTextColor   charts.Color
	TextColor         charts.Color
	MutedTextColor    charts.Color
	AlternateRowColor charts.Color
	BorderColor       charts.Color
}

// Temas predefinidos modernos y elegantes.
var (
	ThemeCorporateBlue = Theme{
		Name:              "Corporate Blue",
		PrimaryColor:      charts.HexColor("#1E40AF"),
		SecondaryColor:    charts.HexColor("#3B82F6"),
		HeaderBgColor:     charts.HexColor("#1E3A8A"),
		HeaderTextColor:   charts.HexColor("#FFFFFF"),
		TextColor:         charts.HexColor("#1F2937"),
		MutedTextColor:    charts.HexColor("#6B7280"),
		AlternateRowColor: charts.HexColor("#F8FAFC"),
		BorderColor:       charts.HexColor("#E2E8F0"),
	}

	ThemeEmerald = Theme{
		Name:              "Emerald",
		PrimaryColor:      charts.HexColor("#065F46"),
		SecondaryColor:    charts.HexColor("#10B981"),
		HeaderBgColor:     charts.HexColor("#047857"),
		HeaderTextColor:   charts.HexColor("#FFFFFF"),
		TextColor:         charts.HexColor("#1F2937"),
		MutedTextColor:    charts.HexColor("#6B7280"),
		AlternateRowColor: charts.HexColor("#F0FDF4"),
		BorderColor:       charts.HexColor("#E5E7EB"),
	}

	ThemeDarkSlate = Theme{
		Name:              "Dark Slate",
		PrimaryColor:      charts.HexColor("#0F172A"),
		SecondaryColor:    charts.HexColor("#334155"),
		HeaderBgColor:     charts.HexColor("#1E293B"),
		HeaderTextColor:   charts.HexColor("#FFFFFF"),
		TextColor:         charts.HexColor("#0F172A"),
		MutedTextColor:    charts.HexColor("#64748B"),
		AlternateRowColor: charts.HexColor("#F8FAFC"),
		BorderColor:       charts.HexColor("#CBD5E1"),
	}
)

// WatermarkConfig define la configuración visual de una marca de agua.
type WatermarkConfig struct {
	Text     string       `json:"text"`
	Color    charts.Color `json:"color,omitempty"`
	Opacity  float64      `json:"opacity,omitempty"`  // Opacidad de 0.0 a 1.0 (defecto: 0.12)
	FontSize float64      `json:"font_size,omitempty"` // Tamaño en puntos (defecto: 52.0)
	Angle    float64      `json:"angle,omitempty"`     // Ángulo en grados (defecto: 45.0)
}
