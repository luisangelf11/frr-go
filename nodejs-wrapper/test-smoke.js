const { ReportBuilder, ChartType, HeadingLevel, Theme, TextAlign } = require('./dist/index.js');
const path = require('path');
const fs = require('fs');

async function run() {
  console.log('--- [1/2] Probando Reporte Ejecutivo Node.js + Go Worker ---');
  const start = Date.now();

  const report = new ReportBuilder('Reporte de Prueba desde Node.js')
    .setSubtitle('Generado en milisegundos mediante Stdio IPC')
    .setAuthor('Ingeniería de Software')
    .setTheme(Theme.CorporateBlue)
    .addMetricCards(
      { title: 'LATENCIA GO', value: '2.5 ms', change: '-95%', isPositive: true },
      { title: 'DEPENDENCIAS', value: '1', description: 'Zero-deps footprint' },
      { title: 'THROUGHPUT', value: '400 req/s', change: '+300%', isPositive: true }
    )
    .addHeading('1. Gráfico de Rendimiento', HeadingLevel.H1)
    .addParagraph('Este reporte fue solicitado desde Node.js y compilado directamente por el motor nativo de Go en memoria.')
    .addChart({
      type: ChartType.Bar,
      title: 'Métricas de Ejecución',
      categories: ['Ene', 'Feb', 'Mar', 'Abr'],
      series: [
        { name: 'Node Directo', values: [120, 140, 160, 200] },
        { name: 'Go IPC Worker', values: [350, 420, 480, 560] },
      ],
      valuePrefix: '$',
    })
    .addDivider()
    .addHeading('2. Auditoría Tabular', HeadingLevel.H1)
    .addTable({
      title: 'Registros Operativos',
      headers: ['Código', 'Operación', 'Región', 'Monto (€)', 'Estado'],
      rows: [
        ['OP-101', 'Exportación PDF', 'América Latina', '1,250.00 €', 'Éxito'],
        ['OP-102', 'Exportación Excel', 'Europa', '3,400.50 €', 'Éxito'],
        ['OP-103', 'Exportación CSV', 'Norteamérica', '890.00 €', 'Éxito'],
      ],
    });

  const outDir = path.resolve(__dirname, '..', 'output');
  if (!fs.existsSync(outDir)) {
    fs.mkdirSync(outDir, { recursive: true });
  }

  // 1. Exportar PDF
  const t0 = performance.now();
  const pdfBuf = await report.exportToBuffer('pdf');
  const tPdf = performance.now() - t0;
  fs.writeFileSync(path.join(outDir, 'node_sample.pdf'), pdfBuf);
  if (!pdfBuf.toString('utf8', 0, 5).startsWith('%PDF-')) {
    throw new Error('Cabecera inválida de PDF en reporte ejecutivo');
  }
  console.log(`✓ PDF ejecutivo generado en ${tPdf.toFixed(2)} ms (${pdfBuf.length} bytes)`);

  // 2. Exportar Excel
  const t1 = performance.now();
  const xlsxBuf = await report.exportToBuffer('excel');
  const tXlsx = performance.now() - t1;
  fs.writeFileSync(path.join(outDir, 'node_sample.xlsx'), xlsxBuf);
  console.log(`✓ Excel ejecutivo generado en ${tXlsx.toFixed(2)} ms (${xlsxBuf.length} bytes)`);

  // 3. Exportar CSV
  const t2 = performance.now();
  const csvBuf = await report.exportToBuffer('csv', ';');
  const tCsv = performance.now() - t2;
  fs.writeFileSync(path.join(outDir, 'node_sample.csv'), csvBuf);
  console.log(`✓ CSV ejecutivo generado en ${tCsv.toFixed(2)} ms (${csvBuf.length} bytes)`);

  console.log('\n--- [2/2] Probando Factura con QR, Imagen Base64, Viñetas y Firmas ---');
  const tInvStart = performance.now();

  const testBase64Png = 'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==';

  const invoice = new ReportBuilder('Factura de Servicios Profesionales')
    .setShowTitleBanner(false)
    .addInvoiceHeader({
      invoiceNumber: 'INV-2026-NODE-01',
      invoiceDate: '2026-11-28',
      dueDate: '2026-12-28',
      status: 'PAGADA',
      seller: {
        name: 'Cloud Services Global S.A.',
        taxId: '131-99887-1',
        address: 'Torre Corporativa Piso 12',
        phone: '+1 809-555-0199',
        email: 'billing@cloudservices.com',
      },
      buyer: {
        name: 'Cliente Corporativo Ltd.',
        taxId: '402-11223-4',
        address: 'Zona Industrial Este #45',
        phone: '+1 809-555-0122',
        email: 'ap@corporativo.com',
      },
    })
    .addImage(testBase64Png, 45, 12, TextAlign.Right)
    .addTable(
      ['Concepto', 'Horas', 'Tarifa/Hora', 'Total'],
      [
        ['Desarrollo de Servicios en Go', '40', '$85.00', '$3,400.00'],
        ['Consultoría de Arquitectura', '10', '$120.00', '$1,200.00'],
        ['TOTAL NETO', '', '', '$4,600.00'],
      ]
    )
    .addBulletList([
      'El comprobante fiscal digital fue verificado contra la autoridad tributaria.',
      'Pago liquidado vía transferencia bancaria ACH.',
      'Soporte técnico incluido por 90 días calendario.',
    ], '✓')
    .addQRCode('https://cloudservices.com/verify/INV-2026-NODE-01', 30, TextAlign.Center)
    .addSignatures(
      { name: 'Lic. Fernando Castillo', title: 'Director de Operaciones', company: 'Cloud Services Global' },
      { name: 'Ing. Sandra Morales', title: 'Aprobación del Cliente', company: 'Cliente Corporativo Ltd.' }
    );

  const invPdfBuf = await invoice.exportToBuffer('pdf');
  const tInvEnd = performance.now() - tInvStart;
  if (!invPdfBuf.toString('utf8', 0, 5).startsWith('%PDF-')) {
    throw new Error('Cabecera inválida de PDF en factura comercial');
  }
  fs.writeFileSync(path.join(outDir, 'node_invoice_sample.pdf'), invPdfBuf);
  console.log(`✓ Factura PDF (QR + Imagen + Viñetas + Firmas) generada en ${tInvEnd.toFixed(2)} ms (${invPdfBuf.length} bytes)`);

  const invXlsxBuf = await invoice.exportToBuffer('excel');
  fs.writeFileSync(path.join(outDir, 'node_invoice_sample.xlsx'), invXlsxBuf);
  console.log(`✓ Factura Excel generada (${invXlsxBuf.length} bytes)`);

  console.log(`\n🎉 Todas las pruebas (Ejecutivo + Factura/QR/Imagen/Viñetas/Firmas) concluyeron con ÉXITO en ${(Date.now() - start)} ms totales.`);
  process.exit(0);
}

run().catch((err) => {
  console.error('❌ Error en prueba de humo:', err);
  process.exit(1);
});
