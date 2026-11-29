package pdf_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/luisangelf11/frr-go/pkg/charts"
	"github.com/luisangelf11/frr-go/pkg/exporters/pdf"
	"github.com/luisangelf11/frr-go/pkg/reporter"
)

func buildSampleReport() *reporter.Document {
	// 1. Gráficos de muestra
	barChart := charts.NewBarChart("Ingresos por Región").
		SetSubtitle("Comparativo 2025 vs 2026 en miles de USD").
		SetCategories("Norte", "Sur", "Este", "Oeste", "Centro").
		AddSeries("2025", []float64{120, 150, 95, 210, 160}).
		AddSeries("2026", []float64{145, 180, 110, 245, 195}).
		SetShowLegend(true).
		SetShowValues(true).
		SetValueFormat("$", "K").
		Config()

	donutChart := charts.NewDonutChart("Distribución de Clientes por Segmento").
		SetData(
			[]string{"Corporativo", "Pymes", "Gobierno", "Educación"},
			[]float64{450, 320, 180, 90},
		).
		SetValueFormat("", " clientes").
		Config()

	// 2. Tabla con 35 filas para forzar salto de página y probar repetición de cabeceras
	tbl := reporter.NewTable().
		SetTitle("Detalle de Transacciones Operativas").
		SetHeaders("ID", "Fecha", "Cliente", "Región", "Monto ($)", "Estado").
		SetAlignments(
			reporter.AlignCenter,
			reporter.AlignCenter,
			reporter.AlignLeft,
			reporter.AlignCenter,
			reporter.AlignRight,
			reporter.AlignCenter,
		).
		SetZebraStriping(true)

	regiones := []string{"Norte", "Sur", "Este", "Oeste", "Centro"}
	estados := []string{"Completado", "Pendiente", "Procesando"}

	for i := 1; i <= 35; i++ {
		tbl.AddRow(
			fmt.Sprintf("TRX-%04d", i),
			fmt.Sprintf("2026-03-%02d", (i%28)+1),
			fmt.Sprintf("Empresa Alpha %d S.A.", i),
			regiones[i%len(regiones)],
			fmt.Sprintf("$%d,%03d.00", (i*3)%10+1, (i*137)%900+100),
			estados[i%len(estados)],
		)
	}

	// 3. Documento del Reporte
	doc := reporter.New("Reporte Ejecutivo de Rendimiento Q1 2026").
		SetSubtitle("Consolidado Integral de Ventas, Clientes y Operaciones").
		SetAuthor("Equipo de Inteligencia de Negocios").
		SetDate("2026-03-31").
		SetTheme(reporter.ThemeCorporateBlue).
		// Tarjetas de Métricas (KPIs)
		AddMetricCards(
			reporter.MetricCard{
				Title:       "INGRESOS TOTALES",
				Value:       "$875,000",
				Change:      "+18.4%",
				IsPositive:  true,
				Description: "vs. Q1 2025",
			},
			reporter.MetricCard{
				Title:       "NUEVOS CLIENTES",
				Value:       "1,040",
				Change:      "+24.1%",
				IsPositive:  true,
				Description: "Objetivo cumplido",
			},
			reporter.MetricCard{
				Title:       "MARGEN OPERATIVO",
				Value:       "32.8%",
				Change:      "-1.2%",
				IsPositive:  false,
				Description: "Dentro de tolerancia",
			},
			reporter.MetricCard{
				Title:       "NPS PROMEDIO",
				Value:       "74/100",
				Change:      "+5 pts",
				IsPositive:  true,
				Description: "Excelente satisfacción",
			},
		).
		AddHeading("1. Resumen Estratégico de Ventas", reporter.H1).
		AddParagraph("Durante el primer trimestre de 2026, la organización experimentó un crecimiento sostenido en todas las regiones comerciales, impulsado principalmente por la adopción de nuevas líneas de servicio y la optimización de procesos de conversión.").
		AddChart(barChart, 180, 80).
		AddDivider().
		AddHeading("2. Segmentación de Clientes", reporter.H1).
		AddParagraph("A continuación se presenta la distribución proporcional de clientes activos según el segmento empresarial correspondiente:").
		AddChart(donutChart, 180, 75).
		AddDivider().
		AddHeading("3. Auditoría de Transacciones", reporter.H1).
		AddParagraph("Registro pormenorizado de las principales operaciones del periodo con trazabilidad de estado:").
		AddTable(tbl.Build()).
		Build()

	return doc
}

func TestPDFGeneration(t *testing.T) {
	doc := buildSampleReport()
	exp := pdf.NewExporter()

	bytesData, err := exp.RenderToBytes(doc)
	if err != nil {
		t.Fatalf("Error renderizando PDF a bytes: %v", err)
	}

	if len(bytesData) == 0 {
		t.Fatalf("El buffer PDF está vacío")
	}

	// Comprobar cabecera mágica de PDF (%PDF-)
	if !strings.HasPrefix(string(bytesData[:10]), "%PDF-") {
		t.Errorf("El archivo generado no tiene cabecera PDF válida")
	}

	// Guardar archivo de muestra para inspección visual
	outDir := filepath.Join("..", "..", "..", "output")
	_ = os.MkdirAll(outDir, 0755)
	outPath := filepath.Join(outDir, "executive_report.pdf")

	if err := exp.Render(doc, outPath); err != nil {
		t.Fatalf("Error guardando PDF en disco: %v", err)
	}

	t.Logf("PDF generado exitosamente en: %s (tamaño: %d bytes)", outPath, len(bytesData))
}

func TestPDFWatermarkAndTableAutoFit(t *testing.T) {
	exp := pdf.NewExporter()

	tbl := reporter.NewTable().
		SetTitle("Tabla con Auto-ajuste de Contenido").
		SetHeaders("Código", "Descripción Larga del Servicio Contratado", "Cant.", "Precio", "Total").
		AddRow("SVC-01", "Implementación completa de infraestructura cloud y microservicios", "1", "€ 4,500.00", "€ 4,500.00").
		AddRow("SVC-02", "Licencia anual de software", "12", "€ 150.00", "€ 1,800.00").
		AddRow("SVC-03", "Mantenimiento preventivo", "2", "€ 300.00", "€ 600.00").
		Build()

	pieChart := charts.NewPieChart("Distribución 1:1").
		SetData([]string{"Alpha", "Beta", "Gamma"}, []float64{50, 30, 20}).
		Config()

	doc := reporter.New("Reporte con Watermark").
		SetSubtitle("Prueba de marca de agua y auto-ajuste de celdas").
		SetWatermark("BORRADOR",
			reporter.WithWatermarkOpacity(0.15),
			reporter.WithWatermarkFontSize(60.0),
			reporter.WithWatermarkAngle(45.0),
		).
		AddChart(pieChart, 120, 80).
		AddTable(tbl).
		Build()

	data, err := exp.RenderToBytes(doc)
	if err != nil {
		t.Fatalf("Error renderizando PDF con watermark: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("El PDF generado está vacío")
	}
	if !strings.HasPrefix(string(data), "%PDF-") {
		t.Fatal("La cabecera no coincide con un documento PDF válido")
	}
}

func TestInvoiceHeaderAndNonExecutiveMode(t *testing.T) {
	exp := pdf.NewExporter()

	invHeader := reporter.InvoiceHeaderBlock{
		InvoiceNumber: "INV-2026-TEST",
		InvoiceDate:   "2026-11-28",
		DueDate:       "2026-12-28",
		Status:        "PAGADA",
		Seller: reporter.InvoiceParty{
			Name:    "Empresa Proveedora S.A.",
			TaxID:   "RNC-101010101",
			Address: "Av. Empresarial #50",
			Phone:   "+1 809-555-0100",
			Email:   "facturas@proveedor.com",
		},
		Buyer: reporter.InvoiceParty{
			Name:    "Cliente Final S.R.L.",
			TaxID:   "RNC-202020202",
			Address: "Calle Principal #100",
			Phone:   "+1 809-555-0200",
			Email:   "pagos@cliente.com",
		},
	}

	doc := reporter.New("Factura").
		SetShowTitleBanner(false). // Modo no ejecutivo / libre
		AddInvoiceHeader(invHeader).
		AddParagraph("Detalle de servicios facturados para el periodo correspondiente.").
		Build()

	data, err := exp.RenderToBytes(doc)
	if err != nil {
		t.Fatalf("Error renderizando factura sin banner de título: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("El PDF generado de factura está vacío")
	}
	if !strings.HasPrefix(string(data), "%PDF-") {
		t.Fatal("La cabecera no es un PDF válido")
	}
}

func TestQRCodeVectorRendering(t *testing.T) {
	exp := pdf.NewExporter()

	doc := reporter.New("Reporte con QR").
		AddHeading("Verificación de Certificado", reporter.H1).
		AddParagraph("Escanee el código QR a continuación para verificar la autenticidad del documento:").
		AddQRCode("https://example.com/verify/document/12345", 35.0, reporter.AlignCenter).
		AddQRCode("https://example.com/alt/67890", 25.0, reporter.AlignRight).
		Build()

	data, err := exp.RenderToBytes(doc)
	if err != nil {
		t.Fatalf("Error renderizando código QR en PDF: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("El PDF con QR está vacío")
	}
	if !strings.HasPrefix(string(data), "%PDF-") {
		t.Fatal("Cabecera PDF no válida en reporte con QR")
	}
}

func TestImageBase64Rendering(t *testing.T) {
	exp := pdf.NewExporter()

	// 1x1 pixel PNG transparente en Base64
	base64DataURI := "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="

	doc := reporter.New("Reporte con Imagen Base64").
		AddHeading("Logotipo en Memoria", reporter.H2).
		AddImage(base64DataURI, 50, 15, reporter.AlignCenter).
		Build()

	data, err := exp.RenderToBytes(doc)
	if err != nil {
		t.Fatalf("Error renderizando imagen Base64: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("El PDF con imagen Base64 está vacío")
	}
	if !strings.HasPrefix(string(data), "%PDF-") {
		t.Fatal("Cabecera PDF no válida en reporte con imagen")
	}
}

func TestBulletListAndSignatures(t *testing.T) {
	exp := pdf.NewExporter()

	doc := reporter.New("Acta de Acuerdo").
		AddHeading("Términos del Acuerdo", reporter.H2).
		AddBulletList([]string{
			"Primera cláusula de confidencialidad y no divulgación.",
			"Segunda cláusula sobre entregables técnicos y plazos fijados.",
			"Tercera cláusula sobre resolución de disputas mediante arbitraje comercial.",
		}, "✓").
		AddDivider().
		AddSignatures(
			reporter.SignatureItem{Name: "Juan Pérez", Title: "Director Ejecutivo", Company: "Alpha Corp"},
			reporter.SignatureItem{Name: "Ana Gómez", Title: "Gerente Legal", Company: "Beta LLC"},
			reporter.SignatureItem{Name: "Carlos Soto", Title: "Auditor Externo", Company: "Soto & Asociados"},
		).
		Build()

	data, err := exp.RenderToBytes(doc)
	if err != nil {
		t.Fatalf("Error renderizando viñetas y firmas: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("El PDF con viñetas y firmas está vacío")
	}
	if !strings.HasPrefix(string(data), "%PDF-") {
		t.Fatal("Cabecera PDF no válida")
	}
}

func TestFullCommercialInvoicePDF(t *testing.T) {
	exp := pdf.NewExporter()

	// 1x1 pixel PNG en Base64 para el logo
	logoBase64 := "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="

	tbl := reporter.NewTable().
		SetHeaders("Descripción del Servicio", "Cant.", "Precio Unitario", "Importe").
		SetAlignments(reporter.AlignLeft, reporter.AlignCenter, reporter.AlignRight, reporter.AlignRight).
		AddRow("Desarrollo de Microservicios Backend en Go", "1", "$3,500.00", "$3,500.00").
		AddRow("Mantenimiento y Soporte de API Cloud", "3", "$250.00", "$750.00").
		AddRow("SUBTOTAL", "", "", "$4,250.00").
		AddRow("TOTAL NETO A PAGAR", "", "", "$4,250.00").
		Build()

	doc := reporter.New("Factura Comercial").
		SetShowTitleBanner(false).
		AddInvoiceHeader(reporter.InvoiceHeaderBlock{
			InvoiceNumber: "FACT-2026-990",
			InvoiceDate:   "2026-11-28",
			DueDate:       "2026-12-28",
			Status:        "PAGADA",
			Seller: reporter.InvoiceParty{
				Name:    "Servicios de Tecnología Avanzada S.R.L.",
				TaxID:   "131-00293-1",
				Address: "Av. Abraham Lincoln #1002, Santo Domingo",
				Phone:   "+1 809-555-9000",
				Email:   "cobros@tecnologia.com",
			},
			Buyer: reporter.InvoiceParty{
				Name:    "Corporación Hotelera del Caribe",
				TaxID:   "101-99882-3",
				Address: "Boulevard Turístico #45, Punta Cana",
				Phone:   "+1 809-555-4000",
				Email:   "finanzas@hotelcaribe.com",
			},
		}).
		AddImage(logoBase64, 40, 10, reporter.AlignRight).
		AddTable(tbl).
		AddBulletList([]string{
			"Factura cancelada mediante transferencia bancaria ref #TX-88392.",
			"Comprobante fiscal válido para deducción de costos y gastos.",
		}, "•").
		AddQRCode("https://dgii.gov.do/facturas/verificar?rnc=131002931&ncf=FACT-2026-990", 28, reporter.AlignCenter).
		AddSignatures(
			reporter.SignatureItem{Name: "Lic. Marcos Valenzuela", Title: "Tesorero General", Company: "Servicios de Tecnología Avanzada"},
			reporter.SignatureItem{Name: "Dra. Patricia Méndez", Title: "Gerente de Auditoría", Company: "Corporación Hotelera"},
		).
		Build()

	outDir := filepath.Join("..", "..", "..", "output")
	_ = os.MkdirAll(outDir, 0755)
	outPath := filepath.Join(outDir, "test_invoice_v120.pdf")

	err := exp.Render(doc, outPath)
	if err != nil {
		t.Fatalf("Error exportando factura comercial completa a disco: %v", err)
	}

	stat, err := os.Stat(outPath)
	if err != nil {
		t.Fatalf("No se pudo verificar archivo generado: %v", err)
	}
	t.Logf("Factura completa generada con éxito en %s (%d bytes)", outPath, stat.Size())
}

func TestPageSizesDimensions(t *testing.T) {
	exp := pdf.NewExporter()

	testCases := []struct {
		name    string
		size    reporter.PageSize
		customW float64
		customH float64
	}{
		{"DefaultLetter", "", 0, 0}, // Sin especificar -> debe ser Letter por defecto
		{"Letter", reporter.PageSizeLetter, 0, 0},
		{"A4", reporter.PageSizeA4, 0, 0},
		{"Legal", reporter.PageSizeLegal, 0, 0},
		{"A3", reporter.PageSizeA3, 0, 0},
		{"A5", reporter.PageSizeA5, 0, 0},
		{"Tabloid", reporter.PageSizeTabloid, 0, 0},
		{"Executive", reporter.PageSizeExecutive, 0, 0},
		{"CustomThermal", reporter.PageSizeCustom, 80.0, 150.0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			b := reporter.New("Test Page Size: " + tc.name)
			if tc.size != "" {
				b.SetPageSize(tc.size)
			}
			if tc.customW > 0 && tc.customH > 0 {
				b.SetCustomPageSize(tc.customW, tc.customH)
			}
			doc := b.AddParagraph("Prueba de maquetación en tamaño: " + tc.name).Build()

			data, err := exp.RenderToBytes(doc)
			if err != nil {
				t.Fatalf("Error renderizando PDF para tamaño %s: %v", tc.name, err)
			}
			if len(data) == 0 || !strings.HasPrefix(string(data), "%PDF-") {
				t.Fatalf("PDF inválido o vacío para tamaño %s", tc.name)
			}
		})
	}
}

func BenchmarkPDFGeneration(b *testing.B) {
	doc := buildSampleReport()
	exp := pdf.NewExporter()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := exp.RenderToBytes(doc)
		if err != nil {
			b.Fatalf("Error en benchmark: %v", err)
		}
	}
}
