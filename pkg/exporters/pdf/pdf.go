package pdf

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/luisangelf11/frr-go/pkg/charts"
	"github.com/luisangelf11/frr-go/pkg/qrcode"
	"github.com/luisangelf11/frr-go/pkg/reporter"
)

var (
	imageCache   sync.Map
	httpClient   = &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}
	imgCounter   uint64
	imgCounterMu sync.Mutex
)

func resolveImageData(pathOrData string) ([]byte, string, error) {
	s := strings.TrimSpace(pathOrData)
	if s == "" {
		return nil, "", fmt.Errorf("empty image path or data")
	}

	// 1. Data URI
	if strings.HasPrefix(s, "data:image/") {
		parts := strings.SplitN(s, ",", 2)
		if len(parts) == 2 {
			data, err := base64.StdEncoding.DecodeString(parts[1])
			if err != nil {
				return nil, "", fmt.Errorf("invalid base64 image data: %w", err)
			}
			return data, detectImageType(data), nil
		}
	}

	// 2. URL remota HTTP / HTTPS
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		if cached, ok := imageCache.Load(s); ok {
			cachedBytes := cached.([]byte)
			return cachedBytes, detectImageType(cachedBytes), nil
		}
		resp, err := httpClient.Get(s)
		if err != nil {
			return nil, "", fmt.Errorf("error descargando imagen desde URL %s: %w", s, err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, "", fmt.Errorf("error leyendo bytes de imagen desde URL %s: %w", s, err)
		}
		imageCache.Store(s, data)
		return data, detectImageType(data), nil
	}

	// 3. Base64 crudo
	if len(s) > 100 && !strings.Contains(s, string(os.PathSeparator)) && !strings.Contains(s, "/") && !strings.Contains(s, "\\") {
		if data, err := base64.StdEncoding.DecodeString(s); err == nil && len(data) > 0 {
			return data, detectImageType(data), nil
		}
	}

	// 4. Archivo local
	if _, err := os.Stat(s); err == nil {
		data, err := os.ReadFile(s)
		if err != nil {
			return nil, "", err
		}
		return data, detectImageType(data), nil
	}

	return nil, "", fmt.Errorf("no se pudo cargar la imagen desde: %s", s)
}

func detectImageType(data []byte) string {
	if len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}) {
		return "PNG"
	}
	if len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return "JPG"
	}
	return "PNG"
}

// Exporter maneja la conversión de un Document en un archivo o buffer PDF.
type Exporter struct{}

// NewExporter crea una nueva instancia del exportador PDF.
func NewExporter() *Exporter {
	return &Exporter{}
}

// Render exporta el documento a una ruta de archivo en disco.
func (e *Exporter) Render(doc *reporter.Document, outPath string) error {
	buf, err := e.RenderToBytes(doc)
	if err != nil {
		return err
	}
	return os.WriteFile(outPath, buf, 0644)
}

// RenderToWriter escribe los bytes del PDF en un io.Writer.
func (e *Exporter) RenderToWriter(doc *reporter.Document, w io.Writer) error {
	buf, err := e.RenderToBytes(doc)
	if err != nil {
		return err
	}
	_, err = w.Write(buf)
	return err
}

// RenderToBytes genera el PDF completo en memoria y lo retorna como []byte.
func (e *Exporter) RenderToBytes(doc *reporter.Document) ([]byte, error) {
	orientation := "P"
	if doc.Orientation == reporter.OrientationLandscape {
		orientation = "L"
	}

	var pdf *fpdf.Fpdf
	if (doc.PageSize == reporter.PageSizeCustom || (doc.CustomWidth > 0 && doc.CustomHeight > 0)) && doc.CustomWidth > 0 && doc.CustomHeight > 0 {
		pdf = fpdf.NewCustom(&fpdf.InitType{
			OrientationStr: orientation,
			UnitStr:        "mm",
			Size:           fpdf.SizeType{Wd: doc.CustomWidth, Ht: doc.CustomHeight},
		})
	} else if doc.PageSize == reporter.PageSizeExecutive {
		pdf = fpdf.NewCustom(&fpdf.InitType{
			OrientationStr: orientation,
			UnitStr:        "mm",
			Size:           fpdf.SizeType{Wd: 184.15, Ht: 266.7},
		})
	} else {
		pageSize := "Letter" // Default: Letter (Carta: 215.9 x 279.4 mm)
		switch doc.PageSize {
		case reporter.PageSizeA4:
			pageSize = "A4"
		case reporter.PageSizeLegal:
			pageSize = "Legal"
		case reporter.PageSizeA3:
			pageSize = "A3"
		case reporter.PageSizeA5:
			pageSize = "A5"
		case reporter.PageSizeTabloid:
			pageSize = "Tabloid"
		default:
			pageSize = "Letter"
		}
		pdf = fpdf.New(orientation, "mm", pageSize, "")
	}

	pdf.SetTitle(doc.Title, true)
	if doc.Author != "" {
		pdf.SetAuthor(doc.Author, true)
	}

	pageW, pageH := pdf.GetPageSize()
	marginLeft := doc.MarginLeft
	marginRight := doc.MarginRight
	marginTop := doc.MarginTop
	marginBottom := doc.MarginBottom
	availWidth := pageW - marginLeft - marginRight

	theme := doc.Theme

	// Traductor Unicode para codificación de fuentes PDF estándar (ISO-8859-1 / CP1252)
	tr := pdf.UnicodeTranslatorFromDescriptor("")

	// Configuración de Header & Footer automáticos
	pdf.AliasNbPages("{nb}")

	if doc.ShowFooter {
		pdf.SetFooterFunc(func() {
			pdf.SetY(-marginBottom + 3)
			// Línea sutil sobre el pie
			pdf.SetDrawColor(theme.BorderColor.R, theme.BorderColor.G, theme.BorderColor.B)
			pdf.SetLineWidth(0.2)
			pdf.Line(marginLeft, pageH-marginBottom+1, pageW-marginRight, pageH-marginBottom+1)

			pdf.SetFont("Arial", "", 7.5)
			pdf.SetTextColor(theme.MutedTextColor.R, theme.MutedTextColor.G, theme.MutedTextColor.B)

			// Texto izquierdo (Título del reporte o confidencialidad)
			pdf.SetX(marginLeft)
			footerLeft := doc.Title
			if doc.Author != "" {
				footerLeft = fmt.Sprintf("%s • %s", doc.Title, doc.Author)
			}
			pdf.CellFormat(availWidth/2.0, 6, tr(footerLeft), "", 0, "L", false, 0, "")

			// Texto derecho (Paginación)
			pageStr := fmt.Sprintf("Página %d de {nb}", pdf.PageNo())
			pdf.CellFormat(availWidth/2.0, 6, tr(pageStr), "", 0, "R", false, 0, "")
		})
	}

	pdf.SetHeaderFunc(func() {
		// 1. Marca de agua como capa de fondo en cada página
		if doc.Watermark != nil && doc.Watermark.Text != "" {
			renderWatermark(pdf, tr, doc.Watermark, pageW, pageH)
		}

		// 2. En la página 1 dejamos que el título principal brille; en páginas posteriores mostramos encabezado compacto
		if doc.ShowHeader && pdf.PageNo() > 1 {
			pdf.SetY(marginTop - 6)
			pdf.SetFont("Arial", "I", 7.5)
			pdf.SetTextColor(theme.MutedTextColor.R, theme.MutedTextColor.G, theme.MutedTextColor.B)

			pdf.SetX(marginLeft)
			pdf.CellFormat(availWidth/2.0, 5, tr(doc.Title), "", 0, "L", false, 0, "")

			if doc.Date != "" {
				pdf.CellFormat(availWidth/2.0, 5, tr(doc.Date), "", 0, "R", false, 0, "")
			}

			pdf.SetDrawColor(theme.BorderColor.R, theme.BorderColor.G, theme.BorderColor.B)
			pdf.SetLineWidth(0.2)
			pdf.Line(marginLeft, marginTop-1, pageW-marginRight, marginTop-1)
		}
	})

	pdf.SetMargins(marginLeft, marginTop, marginRight)
	pdf.SetAutoPageBreak(false, marginBottom)
	pdf.AddPage()

	curY := marginTop

	// 1. Portada / Banner de Título Principal en la Primera Página
	if doc.ShowTitleBanner == nil || *doc.ShowTitleBanner {
		curY = renderTitleBanner(pdf, tr, doc, theme, marginLeft, curY, availWidth)
	}

	// 2. Procesar Bloques de Contenido
	for _, blk := range doc.Blocks {
		switch blk.Type {
		case reporter.BlockTypeHeading:
			curY = renderHeading(pdf, tr, blk.Heading, theme, marginLeft, curY, availWidth, pageH, marginBottom)

		case reporter.BlockTypeParagraph:
			curY = renderParagraph(pdf, tr, blk.Paragraph, theme, marginLeft, curY, availWidth, pageH, marginBottom)

		case reporter.BlockTypeMetricCards:
			curY = renderMetricCards(pdf, tr, blk.MetricCards, theme, marginLeft, curY, availWidth, pageH, marginBottom)

		case reporter.BlockTypeTable:
			curY = renderTable(pdf, tr, blk.Table, theme, marginLeft, curY, availWidth, pageH, marginBottom)
			curY += 6.0 // Margen inferior tras tabla

		case reporter.BlockTypeChart:
			curY = renderChartBlock(pdf, tr, blk.Chart, marginLeft, curY, availWidth, pageH, marginBottom)

		case reporter.BlockTypeDivider:
			curY = renderDivider(pdf, theme, marginLeft, curY, availWidth, pageH, marginBottom)

		case reporter.BlockTypePageBreak:
			pdf.AddPage()
			curY = marginTop + 4.0

		case reporter.BlockTypeImage:
			curY = renderImage(pdf, blk.Image, marginLeft, curY, availWidth, pageH, marginBottom)

		case reporter.BlockTypeQRCode:
			curY = renderQRCode(pdf, blk.QRCode, marginLeft, curY, availWidth, pageH, marginBottom)

		case reporter.BlockTypeBulletList:
			curY = renderBulletList(pdf, tr, blk.BulletList, theme, marginLeft, curY, availWidth, pageH, marginBottom)

		case reporter.BlockTypeSignature:
			curY = renderSignatures(pdf, tr, blk.Signature, theme, marginLeft, curY, availWidth, pageH, marginBottom)

		case reporter.BlockTypeInvoiceHeader:
			curY = renderInvoiceHeader(pdf, tr, blk.InvoiceHeader, theme, marginLeft, curY, availWidth, pageH, marginBottom)
		}
	}

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, fmt.Errorf("error generando salida PDF: %w", err)
	}

	return buf.Bytes(), nil
}

// renderTitleBanner dibuja el encabezado principal en la primera página con una barra de acento.
func renderTitleBanner(pdf *fpdf.Fpdf, tr func(string) string, doc *reporter.Document, theme reporter.Theme, startX, startY, availWidth float64) float64 {
	curY := startY

	// Barra vertical de acento corporativo
	accentBarW := 3.5
	titleAreaH := 20.0
	if doc.Subtitle != "" {
		titleAreaH = 26.0
	}

	pdf.SetFillColor(theme.PrimaryColor.R, theme.PrimaryColor.G, theme.PrimaryColor.B)
	pdf.Rect(startX, curY, accentBarW, titleAreaH, "F")

	textStartX := startX + accentBarW + 4.0

	// Título principal
	pdf.SetFont("Arial", "B", 18)
	pdf.SetTextColor(theme.PrimaryColor.R, theme.PrimaryColor.G, theme.PrimaryColor.B)
	pdf.Text(textStartX, curY+7, tr(doc.Title))

	// Subtítulo
	if doc.Subtitle != "" {
		pdf.SetFont("Arial", "", 10)
		pdf.SetTextColor(theme.MutedTextColor.R, theme.MutedTextColor.G, theme.MutedTextColor.B)
		pdf.Text(textStartX, curY+13.5, tr(doc.Subtitle))
	}

	// Metadatos (Autor y Fecha) a la derecha
	if doc.Date != "" || doc.Author != "" {
		pdf.SetFont("Arial", "", 8.5)
		pdf.SetTextColor(theme.MutedTextColor.R, theme.MutedTextColor.G, theme.MutedTextColor.B)
		metaY := curY + 6.0
		if doc.Date != "" {
			metaStr := "Fecha: " + doc.Date
			trMeta := tr(metaStr)
			w := pdf.GetStringWidth(trMeta)
			pdf.Text(startX+availWidth-w, metaY, trMeta)
			metaY += 5.5
		}
		if doc.Author != "" {
			metaStr := "Autor: " + doc.Author
			trMeta := tr(metaStr)
			w := pdf.GetStringWidth(trMeta)
			pdf.Text(startX+availWidth-w, metaY, trMeta)
		}
	}

	curY += titleAreaH + 6.0

	// Línea sutil divisoria bajo el banner
	pdf.SetDrawColor(theme.BorderColor.R, theme.BorderColor.G, theme.BorderColor.B)
	pdf.SetLineWidth(0.25)
	pdf.Line(startX, curY, startX+availWidth, curY)

	return curY + 6.0
}

func renderHeading(pdf *fpdf.Fpdf, tr func(string) string, h *reporter.HeadingBlock, theme reporter.Theme, startX, curY, availW, pageH, bottomM float64) float64 {
	fontSize := 14.0
	spacingTop := 6.0
	spacingBottom := 4.0

	switch h.Level {
	case reporter.H1:
		fontSize = 14.0
		spacingTop = 7.0
		spacingBottom = 4.5
		pdf.SetTextColor(theme.PrimaryColor.R, theme.PrimaryColor.G, theme.PrimaryColor.B)
	case reporter.H2:
		fontSize = 11.5
		spacingTop = 5.0
		spacingBottom = 3.5
		pdf.SetTextColor(theme.SecondaryColor.R, theme.SecondaryColor.G, theme.SecondaryColor.B)
	case reporter.H3:
		fontSize = 9.5
		spacingTop = 4.0
		spacingBottom = 2.5
		pdf.SetTextColor(theme.TextColor.R, theme.TextColor.G, theme.TextColor.B)
	}

	if curY+spacingTop+fontSize+spacingBottom > pageH-bottomM {
		pdf.AddPage()
		curY = 25.0
	}

	curY += spacingTop
	pdf.SetFont("Arial", "B", fontSize)
	pdf.Text(startX, curY+4, tr(h.Text))

	return curY + spacingBottom + 4.0
}

func renderParagraph(pdf *fpdf.Fpdf, tr func(string) string, p *reporter.ParagraphBlock, theme reporter.Theme, startX, curY, availW, pageH, bottomM float64) float64 {
	fontStyle := ""
	if p.Bold {
		fontStyle += "B"
	}
	if p.Italic {
		fontStyle += "I"
	}
	fontSize := p.FontSize
	if fontSize <= 0 {
		fontSize = 9.0
	}

	if p.TextColor != nil {
		pdf.SetTextColor(p.TextColor.R, p.TextColor.G, p.TextColor.B)
	} else {
		pdf.SetTextColor(theme.TextColor.R, theme.TextColor.G, theme.TextColor.B)
	}

	pdf.SetFont("Arial", fontStyle, fontSize)
	lineH := fontSize * 0.45

	translatedText := tr(p.Text)
	lines := pdf.SplitLines([]byte(translatedText), availW)
	for _, l := range lines {
		if curY+lineH > pageH-bottomM {
			pdf.AddPage()
			curY = 25.0
		}
		align := "L"
		if p.Align == reporter.AlignCenter {
			align = "C"
		} else if p.Align == reporter.AlignRight {
			align = "R"
		} else if p.Align == reporter.AlignJustify {
			align = "J"
		}
		pdf.SetXY(startX, curY)
		pdf.CellFormat(availW, lineH, string(l), "", 1, align, false, 0, "")
		curY += lineH
	}

	return curY + 3.0
}

func renderMetricCards(pdf *fpdf.Fpdf, tr func(string) string, m *reporter.MetricCardsBlock, theme reporter.Theme, startX, curY, availW, pageH, bottomM float64) float64 {
	numCards := len(m.Cards)
	if numCards == 0 {
		return curY
	}

	cardH := 22.0
	if curY+cardH > pageH-bottomM {
		pdf.AddPage()
		curY = 25.0
	}

	gap := 3.5
	cardW := (availW - (float64(numCards-1) * gap)) / float64(numCards)

	for i, card := range m.Cards {
		cX := startX + float64(i)*(cardW+gap)

		// Fondo de la tarjeta
		pdf.SetFillColor(theme.AlternateRowColor.R, theme.AlternateRowColor.G, theme.AlternateRowColor.B)
		pdf.SetDrawColor(theme.BorderColor.R, theme.BorderColor.G, theme.BorderColor.B)
		pdf.SetLineWidth(0.2)
		pdf.Rect(cX, curY, cardW, cardH, "FD")

		// Título de la métrica (arriba, pequeño)
		pdf.SetFont("Arial", "B", 7.0)
		pdf.SetTextColor(theme.MutedTextColor.R, theme.MutedTextColor.G, theme.MutedTextColor.B)
		pdf.Text(cX+3.0, curY+5.5, tr(card.Title))

		// Valor numérico destacado
		pdf.SetFont("Arial", "B", 13.0)
		pdf.SetTextColor(theme.PrimaryColor.R, theme.PrimaryColor.G, theme.PrimaryColor.B)
		pdf.Text(cX+3.0, curY+13.5, tr(card.Value))

		// Cambio / Delta (+15%)
		if card.Change != "" {
			badgeColor := charts.HexColor("#10B981") // Verde
			if !card.IsPositive {
				badgeColor = charts.HexColor("#EF4444") // Rojo
			}
			pdf.SetFont("Arial", "B", 7.5)
			pdf.SetTextColor(badgeColor.R, badgeColor.G, badgeColor.B)
			trChange := tr(card.Change)
			w := pdf.GetStringWidth(trChange)
			pdf.Text(cX+cardW-w-3.0, curY+13.5, trChange)
		}

		// Descripción corta
		if card.Description != "" {
			pdf.SetFont("Arial", "", 6.5)
			pdf.SetTextColor(theme.MutedTextColor.R, theme.MutedTextColor.G, theme.MutedTextColor.B)
			pdf.Text(cX+3.0, curY+19.0, tr(card.Description))
		}
	}

	return curY + cardH + 6.0
}

func renderChartBlock(pdf *fpdf.Fpdf, tr func(string) string, ch *reporter.ChartBlock, startX, curY, availW, pageH, bottomM float64) float64 {
	targetW := ch.Width
	if targetW <= 0 || targetW > availW {
		targetW = availW
	}
	targetH := ch.Height
	if targetH <= 0 {
		targetH = 80.0
	}

	// Comprobar si cabe en la página
	if curY+targetH > pageH-bottomM {
		pdf.AddPage()
		curY = 25.0
	}

	// Centrar gráfico si su ancho es menor que el ancho disponible
	chartX := startX + ((availW - targetW) / 2.0)

	ops, err := charts.Generate(ch.Config)
	if err == nil {
		renderVectorChart(pdf, tr, ops, ch.Config, chartX, curY, targetW, targetH)
	}

	return curY + targetH + 8.0
}

func renderDivider(pdf *fpdf.Fpdf, theme reporter.Theme, startX, curY, availW, pageH, bottomM float64) float64 {
	if curY+5 > pageH-bottomM {
		pdf.AddPage()
		curY = 25.0
	}
	pdf.SetDrawColor(theme.BorderColor.R, theme.BorderColor.G, theme.BorderColor.B)
	pdf.SetLineWidth(0.2)
	pdf.Line(startX, curY+2, startX+availW, curY+2)
	return curY + 6.0
}

func renderImage(pdf *fpdf.Fpdf, img *reporter.ImageBlock, startX, curY, availW, pageH, bottomM float64) float64 {
	if img == nil || (img.Path == "" && len(img.Data) == 0) {
		return curY
	}

	w := img.Width
	if w <= 0 || w > availW {
		w = math.Min(100.0, availW)
	}
	h := img.Height
	if h <= 0 {
		h = 40.0
	}

	if curY+h > pageH-bottomM {
		pdf.AddPage()
		curY = 25.0
	}

	imgX := startX
	if img.Align == reporter.AlignCenter {
		imgX = startX + ((availW - w) / 2.0)
	} else if img.Align == reporter.AlignRight {
		imgX = startX + availW - w
	}

	// 1. Datos binarios explícitos en memoria
	if len(img.Data) > 0 {
		imgType := detectImageType(img.Data)
		reader := bytes.NewReader(img.Data)
		imgCounterMu.Lock()
		imgCounter++
		imgName := fmt.Sprintf("mem_raw_%d", imgCounter)
		imgCounterMu.Unlock()
		pdf.RegisterImageOptionsReader(imgName, fpdf.ImageOptions{ImageType: imgType}, reader)
		pdf.ImageOptions(imgName, imgX, curY, w, h, false, fpdf.ImageOptions{ImageType: imgType}, 0, "")
		return curY + h + 5.0
	}

	// 2. Si es URL remota, Data URI base64 o archivo en disco
	if img.Path != "" {
		if strings.HasPrefix(img.Path, "http://") || strings.HasPrefix(img.Path, "https://") || strings.HasPrefix(img.Path, "data:image/") || (len(img.Path) > 100 && !strings.Contains(img.Path, string(os.PathSeparator))) {
			data, imgType, err := resolveImageData(img.Path)
			if err == nil && len(data) > 0 {
				reader := bytes.NewReader(data)
				imgCounterMu.Lock()
				imgCounter++
				imgName := fmt.Sprintf("mem_res_%d", imgCounter)
				imgCounterMu.Unlock()
				pdf.RegisterImageOptionsReader(imgName, fpdf.ImageOptions{ImageType: imgType}, reader)
				pdf.ImageOptions(imgName, imgX, curY, w, h, false, fpdf.ImageOptions{ImageType: imgType}, 0, "")
				return curY + h + 5.0
			}
		}

		// Fallback a ruta de archivo local
		pdf.ImageOptions(img.Path, imgX, curY, w, h, false, fpdf.ImageOptions{ImageType: ""}, 0, "")
	}

	return curY + h + 5.0
}

func renderQRCode(pdf *fpdf.Fpdf, qrBlock *reporter.QRCodeBlock, startX, curY, availW, pageH, bottomM float64) float64 {
	if qrBlock == nil || qrBlock.Content == "" {
		return curY
	}

	size := qrBlock.Size
	if size <= 0 {
		size = 30.0 // mm
	}
	if size > availW {
		size = availW
	}

	if curY+size+4.0 > pageH-bottomM {
		pdf.AddPage()
		curY = 25.0
	}

	qr, err := qrcode.Encode(qrBlock.Content)
	if err != nil {
		return curY
	}

	qrX := startX
	if qrBlock.Align == reporter.AlignCenter {
		qrX = startX + ((availW - size) / 2.0)
	} else if qrBlock.Align == reporter.AlignRight {
		qrX = startX + availW - size
	}

	dim := qr.Dimension()
	modSize := size / float64(dim)

	pdf.SetFillColor(0, 0, 0)
	for y := 0; y < dim; y++ {
		for x := 0; x < dim; x++ {
			if qr.Get(x, y) {
				pdf.Rect(qrX+float64(x)*modSize, curY+float64(y)*modSize, modSize, modSize, "F")
			}
		}
	}

	return curY + size + 5.0
}

func renderBulletList(pdf *fpdf.Fpdf, tr func(string) string, blk *reporter.BulletListBlock, theme reporter.Theme, startX, curY, availW, pageH, bottomM float64) float64 {
	if blk == nil || len(blk.Items) == 0 {
		return curY
	}

	fontSize := blk.FontSize
	if fontSize <= 0 {
		fontSize = 9.5
	}
	indent := blk.Indent
	if indent <= 0 {
		indent = 5.0 // mm
	}
	bulletChar := blk.BulletChar
	if bulletChar == "" {
		bulletChar = "•"
	}

	pdf.SetFont("Arial", "", fontSize)
	pdf.SetTextColor(theme.TextColor.R, theme.TextColor.G, theme.TextColor.B)
	lineH := fontSize * 0.45
	itemSpacing := 2.0

	for _, item := range blk.Items {
		itemText := tr(item)
		bulletStr := tr(bulletChar)
		lines := pdf.SplitLines([]byte(itemText), availW-indent)

		neededH := float64(len(lines))*lineH + itemSpacing
		if curY+neededH > pageH-bottomM {
			pdf.AddPage()
			curY = 25.0
		}

		// Dibujar viñeta
		pdf.SetXY(startX, curY)
		pdf.CellFormat(indent, lineH, bulletStr, "", 0, "L", false, 0, "")

		// Dibujar líneas de texto indentadas
		for j, line := range lines {
			pdf.SetXY(startX+indent, curY+float64(j)*lineH)
			pdf.CellFormat(availW-indent, lineH, string(line), "", 0, "L", false, 0, "")
		}

		curY += float64(len(lines))*lineH + itemSpacing
	}

	return curY + 3.0
}

func renderSignatures(pdf *fpdf.Fpdf, tr func(string) string, sigBlock *reporter.SignatureBlock, theme reporter.Theme, startX, curY, availW, pageH, bottomM float64) float64 {
	if sigBlock == nil || len(sigBlock.Items) == 0 {
		return curY
	}

	count := len(sigBlock.Items)
	if count > 4 {
		count = 4
	}

	neededH := 32.0
	if curY+neededH > pageH-bottomM {
		pdf.AddPage()
		curY = 25.0
	}

	// Espacio superior para firma manuscrita / sello
	curY += 14.0

	colW := availW / float64(count)
	lineWidth := sigBlock.LineWidth
	if lineWidth <= 0 || lineWidth > colW*0.85 {
		lineWidth = colW * 0.8
	}

	for i := 0; i < count; i++ {
		item := sigBlock.Items[i]
		colStartX := startX + float64(i)*colW
		lineStartX := colStartX + (colW-lineWidth)/2.0

		// Línea de firma horizontal
		pdf.SetDrawColor(theme.TextColor.R, theme.TextColor.G, theme.TextColor.B)
		pdf.SetLineWidth(0.35)
		pdf.Line(lineStartX, curY, lineStartX+lineWidth, curY)

		// Nombre
		textY := curY + 3.5
		pdf.SetFont("Arial", "B", 9.0)
		pdf.SetTextColor(theme.TextColor.R, theme.TextColor.G, theme.TextColor.B)
		nameStr := tr(item.Name)
		nameW := pdf.GetStringWidth(nameStr)
		pdf.Text(colStartX+(colW-nameW)/2.0, textY, nameStr)

		// Cargo / Título
		if item.Title != "" {
			textY += 4.0
			pdf.SetFont("Arial", "", 8.0)
			pdf.SetTextColor(theme.MutedTextColor.R, theme.MutedTextColor.G, theme.MutedTextColor.B)
			titleStr := tr(item.Title)
			titleW := pdf.GetStringWidth(titleStr)
			pdf.Text(colStartX+(colW-titleW)/2.0, textY, titleStr)
		}

		// Empresa
		if item.Company != "" {
			textY += 3.5
			pdf.SetFont("Arial", "I", 7.5)
			pdf.SetTextColor(theme.MutedTextColor.R, theme.MutedTextColor.G, theme.MutedTextColor.B)
			compStr := tr(item.Company)
			compW := pdf.GetStringWidth(compStr)
			pdf.Text(colStartX+(colW-compW)/2.0, textY, compStr)
		}
	}

	return curY + 18.0
}

func renderInvoiceHeader(pdf *fpdf.Fpdf, tr func(string) string, inv *reporter.InvoiceHeaderBlock, theme reporter.Theme, startX, curY, availW, pageH, bottomM float64) float64 {
	if inv == nil {
		return curY
	}

	neededH := 52.0
	if curY+neededH > pageH-bottomM {
		pdf.AddPage()
		curY = 25.0
	}

	colW := (availW - 10.0) / 2.0
	leftX := startX
	rightX := startX + colW + 10.0

	// Columna Izquierda: Datos del Vendedor (Emisor)
	sellerY := curY + 4.0
	pdf.SetFont("Arial", "B", 13.0)
	pdf.SetTextColor(theme.PrimaryColor.R, theme.PrimaryColor.G, theme.PrimaryColor.B)
	pdf.Text(leftX, sellerY, tr(inv.Seller.Name))

	pdf.SetFont("Arial", "", 8.5)
	pdf.SetTextColor(theme.MutedTextColor.R, theme.MutedTextColor.G, theme.MutedTextColor.B)
	if inv.Seller.TaxID != "" {
		sellerY += 4.5
		pdf.Text(leftX, sellerY, tr("ID Fiscal: "+inv.Seller.TaxID))
	}
	if inv.Seller.Address != "" {
		sellerY += 4.0
		pdf.Text(leftX, sellerY, tr(inv.Seller.Address))
	}
	contactLine := ""
	if inv.Seller.Phone != "" {
		contactLine += "Tel: " + inv.Seller.Phone
	}
	if inv.Seller.Email != "" {
		if contactLine != "" {
			contactLine += " | "
		}
		contactLine += inv.Seller.Email
	}
	if contactLine != "" {
		sellerY += 4.0
		pdf.Text(leftX, sellerY, tr(contactLine))
	}

	// Columna Derecha: Factura N°, Fechas y Badge de Estado
	rightY := curY + 4.0
	pdf.SetFont("Arial", "B", 13.0)
	pdf.SetTextColor(theme.PrimaryColor.R, theme.PrimaryColor.G, theme.PrimaryColor.B)
	invNumStr := tr("FACTURA: " + inv.InvoiceNumber)
	invNumW := pdf.GetStringWidth(invNumStr)
	pdf.Text(rightX+colW-invNumW, rightY, invNumStr)

	pdf.SetFont("Arial", "", 8.5)
	pdf.SetTextColor(theme.TextColor.R, theme.TextColor.G, theme.TextColor.B)
	if inv.InvoiceDate != "" {
		rightY += 4.5
		dateStr := tr("Fecha de Emisión: " + inv.InvoiceDate)
		dW := pdf.GetStringWidth(dateStr)
		pdf.Text(rightX+colW-dW, rightY, dateStr)
	}
	if inv.DueDate != "" {
		rightY += 4.0
		dueStr := tr("Fecha de Vencimiento: " + inv.DueDate)
		dueW := pdf.GetStringWidth(dueStr)
		pdf.Text(rightX+colW-dueW, rightY, dueStr)
	}

	// Badge de Estado (ej: PAGADA, PENDIENTE)
	if inv.Status != "" {
		rightY += 5.5
		badgeText := tr(strings.ToUpper(inv.Status))
		pdf.SetFont("Arial", "B", 7.5)
		badgeW := pdf.GetStringWidth(badgeText) + 6.0
		badgeH := 4.5
		badgeX := rightX + colW - badgeW

		badgeBg := charts.HexColor("#10B981") // Verde por defecto
		if inv.StatusColor != nil {
			badgeBg = *inv.StatusColor
		} else if strings.Contains(strings.ToUpper(inv.Status), "PEND") {
			badgeBg = charts.HexColor("#F59E0B") // Ámbar
		} else if strings.Contains(strings.ToUpper(inv.Status), "VENC") || strings.Contains(strings.ToUpper(inv.Status), "CANCEL") {
			badgeBg = charts.HexColor("#EF4444") // Rojo
		}

		pdf.SetFillColor(badgeBg.R, badgeBg.G, badgeBg.B)
		pdf.Rect(badgeX, rightY-3.2, badgeW, badgeH, "F")
		pdf.SetTextColor(255, 255, 255)
		pdf.Text(badgeX+3.0, rightY, badgeText)
	}

	// Sección "Facturar A" (Cliente / Receptor)
	clientTopY := math.Max(sellerY, rightY) + 6.0
	pdf.SetDrawColor(theme.BorderColor.R, theme.BorderColor.G, theme.BorderColor.B)
	pdf.SetLineWidth(0.2)
	pdf.Line(startX, clientTopY, startX+availW, clientTopY)

	clientTopY += 5.0
	pdf.SetFont("Arial", "B", 8.5)
	pdf.SetTextColor(theme.PrimaryColor.R, theme.PrimaryColor.G, theme.PrimaryColor.B)
	pdf.Text(leftX, clientTopY, tr("FACTURAR A:"))

	pdf.SetFont("Arial", "B", 9.5)
	pdf.SetTextColor(theme.TextColor.R, theme.TextColor.G, theme.TextColor.B)
	clientTopY += 4.5
	pdf.Text(leftX, clientTopY, tr(inv.Buyer.Name))

	pdf.SetFont("Arial", "", 8.5)
	pdf.SetTextColor(theme.MutedTextColor.R, theme.MutedTextColor.G, theme.MutedTextColor.B)
	if inv.Buyer.TaxID != "" {
		clientTopY += 4.0
		pdf.Text(leftX, clientTopY, tr("ID Fiscal / RNC: "+inv.Buyer.TaxID))
	}
	if inv.Buyer.Address != "" {
		clientTopY += 4.0
		pdf.Text(leftX, clientTopY, tr(inv.Buyer.Address))
	}
	buyerContact := ""
	if inv.Buyer.Phone != "" {
		buyerContact += "Tel: " + inv.Buyer.Phone
	}
	if inv.Buyer.Email != "" {
		if buyerContact != "" {
			buyerContact += " | "
		}
		buyerContact += inv.Buyer.Email
	}
	if buyerContact != "" {
		clientTopY += 4.0
		pdf.Text(leftX, clientTopY, tr(buyerContact))
	}

	clientTopY += 6.0
	pdf.SetDrawColor(theme.BorderColor.R, theme.BorderColor.G, theme.BorderColor.B)
	pdf.SetLineWidth(0.25)
	pdf.Line(startX, clientTopY, startX+availW, clientTopY)

	return clientTopY + 5.0
}

func dueStrW(pdf *fpdf.Fpdf, s string) float64 {
	return pdf.GetStringWidth(s)
}

func renderWatermark(pdf *fpdf.Fpdf, tr func(string) string, wm *reporter.WatermarkConfig, pageW, pageH float64) {
	if wm == nil || wm.Text == "" {
		return
	}
	opacity := wm.Opacity
	if opacity <= 0 || opacity > 1.0 {
		opacity = 0.12
	}
	fontSize := wm.FontSize
	if fontSize <= 0 {
		fontSize = 52.0
	}
	angle := wm.Angle
	if angle == 0 {
		angle = 45.0
	}
	color := wm.Color
	if color.R == 0 && color.G == 0 && color.B == 0 {
		color = charts.HexColor("#9CA3AF")
	}

	pdf.SetAlpha(opacity, "Normal")
	pdf.SetFont("Arial", "B", fontSize)
	pdf.SetTextColor(color.R, color.G, color.B)

	translatedText := tr(wm.Text)
	textW := pdf.GetStringWidth(translatedText)

	cx := pageW / 2.0
	cy := pageH / 2.0

	pdf.TransformBegin()
	pdf.TransformRotate(angle, cx, cy)
	pdf.Text(cx-(textW/2.0), cy+(fontSize*0.35/2.0), translatedText)
	pdf.TransformEnd()

	pdf.SetAlpha(1.0, "Normal")
}
