const { ReportBuilder, ChartType, Theme } = require('../nodejs-wrapper/dist/index.js');
const fs = require('fs');
const path = require('path');

async function main() {
  console.log('--- Probando nuevas funcionalidades (Watermark, Table Auto-fit, Pie 1:1) ---');

  const report = new ReportBuilder('Reporte de Auditoría Operativa')
    .setSubtitle('Consolidado con Watermark y Tablas Autoajustables')
    .setTheme(Theme.CorporateBlue)
    
    // 1. Marca de agua diagonal de fondo
    .setWatermark('CONFIDENCIAL', 0.12)

    // 2. Tarjetas KPI
    .addKpiCard({
      title: 'EFICIENCIA',
      value: '99.8%',
      change: '+1.5%',
      isPositive: true,
      description: 'Nivel óptimo'
    })
    .addKpiCard({
      title: 'TOTAL PROCESADO',
      value: '€ 2,450,120',
      description: 'Cierre de mes'
    })

    // 3. Gráficos de Pastel y Dona proporcionales (1:1 circulares)
    .addHeading('1. Distribución de Cartera (Gráfico Pie 1:1 Normal)')
    .addChart({
      type: ChartType.Pie,
      title: 'Participación por Región',
      subtitle: 'Proporción circular perfecta 1:1 sin deformación',
      categories: ['Europa', 'Norteamérica', 'Latinoamérica', 'Asia-Pacífico'],
      series: [
        { name: 'Ventas', values: [42, 28, 18, 12] }
      ],
      showValues: true,
      showLegend: true
    })

    .addDivider()

    // 4. Tabla con celdas autoajustables inteligentes
    .addHeading('2. Detalle de Contratos (Auto-ajuste de Columnas)')
    .addTable({
      headers: ['ID', 'Descripción del Servicio / Contrato', 'Tipo', 'Monto Facturado', 'Estado'],
      rows: [
        ['CTR-01', 'Implementación de Arquitectura de Reportes de Alta Velocidad para Finanzas', 'Consultoría', '€ 45,000.00', 'Activo'],
        ['CTR-02', 'Licencia Anual Plataforma Cloud', 'SaaS', '€ 12,500.00', 'Pagado'],
        ['CTR-03', 'Soporte y Monitoreo Continuo 24/7 con SLA de 15 minutos en producción', 'Soporte', '€ 8,200.00', 'Activo'],
        ['CTR-04', 'Auditoría de Seguridad y Pruebas de Penetración de Infraestructura Crítica', 'Seguridad', '€ 18,900.00', 'Pendiente'],
        ['CTR-05', 'Capacitación a Equipos Técnicos', 'Training', '€ 3,400.00', 'Completado']
      ],
      zebraStriping: true
    });

  const outDir = path.resolve(__dirname, '..', 'output');
  if (!fs.existsSync(outDir)) {
    fs.mkdirSync(outDir, { recursive: true });
  }

  // Generar PDF
  console.log('Generando PDF...');
  const t0 = performance.now();
  const pdfBuf = await report.exportToBuffer('pdf');
  const tPdf = performance.now() - t0;
  const pdfPath = path.join(outDir, 'test_features_report.pdf');
  fs.writeFileSync(pdfPath, pdfBuf);
  console.log(`✓ PDF generado en ${tPdf.toFixed(2)} ms (${pdfBuf.length} bytes) en ${pdfPath}`);

  // Generar Excel
  console.log('Generando Excel...');
  const t1 = performance.now();
  const xlsxBuf = await report.exportToBuffer('excel');
  const tXlsx = performance.now() - t1;
  const xlsxPath = path.join(outDir, 'test_features_report.xlsx');
  fs.writeFileSync(xlsxPath, xlsxBuf);
  console.log(`✓ Excel generado en ${tXlsx.toFixed(2)} ms (${xlsxBuf.length} bytes) en ${xlsxPath}`);

  // Generar CSV
  console.log('Generando CSV...');
  const t2 = performance.now();
  const csvBuf = await report.exportToBuffer('csv');
  const tCsv = performance.now() - t2;
  const csvPath = path.join(outDir, 'test_features_report.csv');
  fs.writeFileSync(csvPath, csvBuf);
  console.log(`✓ CSV generado en ${tCsv.toFixed(2)} ms (${csvBuf.length} bytes) en ${csvPath}`);

  console.log('\n✅ Prueba de nuevas funcionalidades completada exitosamente.');
}

main().catch(err => {
  console.error('Error:', err);
  process.exit(1);
});
