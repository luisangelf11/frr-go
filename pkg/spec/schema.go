package spec

// ReportSpec es la estructura JSON interoperable entre Go y Node.js.
type ReportSpec struct {
	Title           string         `json:"title"`
	Subtitle        string         `json:"subtitle,omitempty"`
	Author          string         `json:"author,omitempty"`
	Date            string         `json:"date,omitempty"`
	Theme           string         `json:"theme,omitempty"`       // "corporate_blue", "emerald", "dark_slate"
	PageSize        string         `json:"page_size,omitempty"`   // "Letter" (default), "A4", "Legal", "A3", "A5", "Tabloid", "Executive", "Custom"
	CustomWidth     float64        `json:"custom_width,omitempty"`
	CustomHeight    float64        `json:"custom_height,omitempty"`
	Orientation     string         `json:"orientation,omitempty"` // "portrait", "landscape"
	ShowTitleBanner *bool          `json:"show_title_banner,omitempty"`
	Watermark       *WatermarkSpec `json:"watermark,omitempty"`
	Blocks          []BlockSpec    `json:"blocks"`
}

// WatermarkSpec define la marca de agua en JSON.
type WatermarkSpec struct {
	Text     string  `json:"text"`
	Color    string  `json:"color,omitempty"`     // "#9CA3AF"
	Opacity  float64 `json:"opacity,omitempty"`   // 0.12
	FontSize float64 `json:"font_size,omitempty"` // 52.0
	Angle    float64 `json:"angle,omitempty"`     // 45.0
}

// BlockSpec representa un elemento individual del reporte en formato JSON.
type BlockSpec struct {
	Type          string             `json:"type"` // "heading", "paragraph", "table", "chart", "metric_cards", "image", "qrcode", "bullet_list", "signature", "invoice_header", "divider", "page_break"
	Heading       *HeadingSpec       `json:"heading,omitempty"`
	Paragraph     *ParagraphSpec     `json:"paragraph,omitempty"`
	Table         *TableSpec         `json:"table,omitempty"`
	Chart         *ChartSpec         `json:"chart,omitempty"`
	MetricCards   *MetricCardsSpec   `json:"metric_cards,omitempty"`
	Image         *ImageSpec         `json:"image,omitempty"`
	QRCode        *QRCodeSpec        `json:"qrcode,omitempty"`
	BulletList    *BulletListSpec    `json:"bullet_list,omitempty"`
	Signature     *SignatureSpec     `json:"signature,omitempty"`
	InvoiceHeader *InvoiceHeaderSpec `json:"invoice_header,omitempty"`
}

type HeadingSpec struct {
	Text  string `json:"text"`
	Level int    `json:"level"` // 1, 2, 3
}

type ParagraphSpec struct {
	Text      string  `json:"text"`
	Bold      bool    `json:"bold,omitempty"`
	Italic    bool    `json:"italic,omitempty"`
	Align     string  `json:"align,omitempty"` // "left", "center", "right", "justify"
	FontSize  float64 `json:"font_size,omitempty"`
	TextColor string  `json:"text_color,omitempty"` // "#1F2937"
}

type TableSpec struct {
	ID            string     `json:"id,omitempty"`
	Title         string     `json:"title,omitempty"`
	Headers       []string   `json:"headers"`
	Rows          [][]string `json:"rows"`
	ColumnWidths  []float64  `json:"column_widths,omitempty"`
	Alignments    []string   `json:"alignments,omitempty"` // ["left", "center", "right"]
	ZebraStriping *bool      `json:"zebra_striping,omitempty"`
}

type ChartSpec struct {
	Type        string        `json:"type"` // "bar", "line", "pie", "donut"
	Title       string        `json:"title,omitempty"`
	Subtitle    string        `json:"subtitle,omitempty"`
	Width       float64       `json:"width,omitempty"`
	Height      float64       `json:"height,omitempty"`
	Categories  []string      `json:"categories,omitempty"`
	Series      []SeriesSpec  `json:"series"`
	ShowLegend  *bool         `json:"show_legend,omitempty"`
	ShowValues  *bool         `json:"show_values,omitempty"`
	ShowGrid    *bool         `json:"show_grid,omitempty"`
	Colors      []string      `json:"colors,omitempty"`
	DonutRatio  float64       `json:"donut_ratio,omitempty"`
	ValuePrefix string        `json:"value_prefix,omitempty"`
	ValueSuffix string        `json:"value_suffix,omitempty"`
}

type SeriesSpec struct {
	Name   string    `json:"name"`
	Color  string    `json:"color,omitempty"`
	Values []float64 `json:"values"`
}

type MetricCardsSpec struct {
	Cards []MetricCardSpec `json:"cards"`
}

type MetricCardSpec struct {
	Title       string `json:"title"`
	Value       string `json:"value"`
	Change      string `json:"change,omitempty"`
	IsPositive  bool   `json:"is_positive"`
	Description string `json:"description,omitempty"`
}

type ImageSpec struct {
	Path   string  `json:"path,omitempty"`   // Ruta local, URL (http/https) o base64 (data:image/...)
	Data   string  `json:"data,omitempty"`   // Base64 crudo o data URI alternativo
	Width  float64 `json:"width,omitempty"`  // mm
	Height float64 `json:"height,omitempty"` // mm
	Align  string  `json:"align,omitempty"`  // "left", "center", "right"
}

type QRCodeSpec struct {
	Content string  `json:"content"`
	Size    float64 `json:"size,omitempty"`  // mm (defecto 30)
	Align   string  `json:"align,omitempty"` // "left", "center", "right"
}

type BulletListSpec struct {
	Items      []string `json:"items"`
	BulletChar string   `json:"bullet_char,omitempty"` // "•", "-", "✓", etc.
	FontSize   float64  `json:"font_size,omitempty"`
	Indent     float64  `json:"indent,omitempty"`
}

type SignatureItemSpec struct {
	Name    string `json:"name"`
	Title   string `json:"title,omitempty"`
	Company string `json:"company,omitempty"`
}

type SignatureSpec struct {
	Items     []SignatureItemSpec `json:"items"`
	LineWidth float64             `json:"line_width,omitempty"`
}

type InvoicePartySpec struct {
	Name    string `json:"name"`
	TaxID   string `json:"tax_id,omitempty"`
	Address string `json:"address,omitempty"`
	Phone   string `json:"phone,omitempty"`
	Email   string `json:"email,omitempty"`
}

type InvoiceHeaderSpec struct {
	InvoiceNumber string           `json:"invoice_number"`
	InvoiceDate   string           `json:"invoice_date,omitempty"`
	DueDate       string           `json:"due_date,omitempty"`
	Status        string           `json:"status,omitempty"`
	StatusColor   string           `json:"status_color,omitempty"`
	Seller        InvoicePartySpec `json:"seller"`
	Buyer         InvoicePartySpec `json:"buyer"`
}

// RequestSpec define la petición recibida por el ejecutable de Go (formato + especificación).
type RequestSpec struct {
	ID        string      `json:"id,omitempty"`
	Format    string      `json:"format"` // "pdf", "excel", "csv"
	Delimiter string      `json:"delimiter,omitempty"` // para CSV: ",", ";", "\t"
	Spec      ReportSpec  `json:"spec"`
}
