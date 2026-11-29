package reporter

import (
	"github.com/luisangelf11/frr-go/pkg/charts"
)

// BlockType identifica el tipo de bloque de contenido dentro del reporte.
type BlockType string

const (
	BlockTypeHeading       BlockType = "heading"
	BlockTypeParagraph     BlockType = "paragraph"
	BlockTypeTable         BlockType = "table"
	BlockTypeChart         BlockType = "chart"
	BlockTypeImage         BlockType = "image"
	BlockTypeMetricCards   BlockType = "metric_cards"
	BlockTypePageBreak     BlockType = "page_break"
	BlockTypeDivider       BlockType = "divider"
	BlockTypeQRCode        BlockType = "qrcode"
	BlockTypeBulletList    BlockType = "bullet_list"
	BlockTypeSignature     BlockType = "signature"
	BlockTypeInvoiceHeader BlockType = "invoice_header"
)

// Block representa un elemento individual de contenido en el flujo del reporte.
type Block struct {
	Type          BlockType
	Heading       *HeadingBlock
	Paragraph     *ParagraphBlock
	Table         *TableBlock
	Chart         *ChartBlock
	Image         *ImageBlock
	MetricCards   *MetricCardsBlock
	QRCode        *QRCodeBlock
	BulletList    *BulletListBlock
	Signature     *SignatureBlock
	InvoiceHeader *InvoiceHeaderBlock
}

// HeadingBlock representa un título o subtítulo jerárquico.
type HeadingBlock struct {
	Text  string
	Level HeadingLevel // 1 = H1, 2 = H2, 3 = H3
}

// ParagraphBlock representa un párrafo de texto con estilos opcionales.
type ParagraphBlock struct {
	Text      string
	Bold      bool
	Italic    bool
	Align     TextAlign
	TextColor *charts.Color
	FontSize  float64
}

// TableBlock representa una tabla estructurada de datos.
type TableBlock struct {
	ID               string
	Title            string
	Headers          []string
	Rows             [][]string
	ColumnWidths     []float64   // En mm o porcentual; si está vacío se calcula automáticamente
	ColumnAlignments []TextAlign // Alineación por columna
	ZebraStriping    bool        // Alternancia de color de fila
	HeaderColor      *charts.Color
}

// ChartBlock representa un gráfico estadístico integrado.
type ChartBlock struct {
	Config charts.Config
	Width  float64 // en mm (ej: 180mm para ancho completo A4)
	Height float64 // en mm (ej: 90mm)
}

// ImageBlock representa una imagen (PNG o JPEG) incrustada.
type ImageBlock struct {
	Path   string
	Data   []byte
	Width  float64
	Height float64
	Align  TextAlign
}

// MetricCard representa un indicador individual de resumen (KPI).
type MetricCard struct {
	Title       string
	Value       string
	Change      string // ej: "+15.2%"
	IsPositive  bool
	Description string
}

// MetricCardsBlock representa una fila de tarjetas de métricas/KPIs.
type MetricCardsBlock struct {
	Cards []MetricCard
}

// QRCodeBlock representa un código QR vectorial generado e incrustado.
type QRCodeBlock struct {
	Content string
	Size    float64 // en mm (defecto: 30mm)
	Align   TextAlign
}

// BulletListBlock representa una lista de viñetas con sangría colgante.
type BulletListBlock struct {
	Items      []string
	BulletChar string  // "•", "-", "✓", etc. (defecto: "•")
	FontSize   float64 // tamaño de fuente en puntos (defecto: 10)
	Indent     float64 // sangría en mm (defecto: 5mm)
}

// SignatureItem representa un firmante individual.
type SignatureItem struct {
	Name    string
	Title   string
	Company string
}

// SignatureBlock representa una sección de firmas con líneas horizontales.
type SignatureBlock struct {
	Items     []SignatureItem
	LineWidth float64 // ancho en mm de cada línea de firma (defecto: 60mm)
}

// InvoiceParty representa los datos de una parte en una factura (emisor o receptor).
type InvoiceParty struct {
	Name    string
	TaxID   string // RNC, RFC, CIF, NIF, Tax ID
	Address string
	Phone   string
	Email   string
}

// InvoiceHeaderBlock representa una cabecera comercial estilo factura.
type InvoiceHeaderBlock struct {
	InvoiceNumber string
	InvoiceDate   string
	DueDate       string
	Status        string // "PAGADA", "PENDIENTE", "VENCIDA", etc.
	StatusColor   *charts.Color
	Seller        InvoiceParty
	Buyer         InvoiceParty
}

// Document representa la estructura canónica en memoria de un reporte completo.
type Document struct {
	Title           string
	Subtitle        string
	Author          string
	Date            string
	LogoPath        string
	LogoBytes       []byte
	Theme           Theme
	PageSize        PageSize
	CustomWidth     float64 // en mm para PageSizeCustom
	CustomHeight    float64 // en mm para PageSizeCustom
	Orientation     Orientation
	ShowHeader      bool
	ShowFooter      bool
	ShowTitleBanner *bool // Si es false, se omite el banner de título ejecutivo (ideal para facturas)
	MarginLeft      float64
	MarginRight     float64
	MarginTop       float64
	MarginBottom    float64
	Watermark       *WatermarkConfig
	Blocks          []Block
}
