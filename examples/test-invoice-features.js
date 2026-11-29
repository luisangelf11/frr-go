const path = require('path');
const fs = require('fs');
const { ReportBuilder, TextAlign } = require('./nodejs-wrapper/dist');

async function testV120() {
  console.log('🧪 Iniciando prueba de v1.2.0 con las 5 nuevas funcionalidades...');

  // 1x1 pixel PNG en base64 para probar inserción de imagen base64
  const testBase64Png = 'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==';

  const report = new ReportBuilder('Factura Comercial Nº 2026-089')
    .setShowTitleBanner(false)
    .addInvoiceHeader({
      invoiceNumber: 'INV-2026-089',
      invoiceDate: '2026-11-28',
      dueDate: '2026-12-28',
      status: 'PAGADA',
      seller: {
        name: 'TechCorp Global S.R.L.',
        taxId: '131-89234-1',
        address: 'Av. Winston Churchill #105, Torre Empresarial',
        phone: '+1 (809) 555-0199',
        email: 'facturas@techcorp.com',
      },
      buyer: {
        name: 'Acme Solutions International',
        taxId: '402-98765-2',
        address: 'Calle Mayor #42, Santo Domingo',
        phone: '+1 (809) 555-0122',
        email: 'contabilidad@acme.com',
      },
    })
    .addImage(testBase64Png, 40, 10, TextAlign.Right)
    .addTable(
      ['Descripción del Servicio', 'Cant.', 'Precio Unit.', 'Total'],
      [
        ['Consultoría de Arquitectura de Microservicios Go', '1', '$2,500.00', '$2,500.00'],
        ['Desarrollo de API de Reportería Ultra-Rápida', '40', '$85.00', '$3,400.00'],
        ['Soporte 24/7 y SLA de Rendimiento', '1', '$800.00', '$800.00'],
        ['TOTAL NETO', '', '', '$6,700.00'],
      ]
    )
    .addBulletList([
      'El comprobante fiscal digital ha sido remitido a su correo registrado.',
      'Los servicios contemplan garantía de soporte durante 90 días calendario.',
      'Para consultas de facturación comuníquese con cobranzas@techcorp.com.',
    ], '✓')
    .addQRCode('https://techcorp.com/verify/INV-2026-089', 30, TextAlign.Center)
    .addSignatures(
      { name: 'Ing. Carlos Mendoza', title: 'Director de Finanzas', company: 'TechCorp Global' },
      { name: 'Lic. Laura Rodríguez', title: 'Aprobado por el Cliente', company: 'Acme Solutions' }
    );

  const outPath = path.join(__dirname, 'test-invoice-v120.pdf');
  console.log('📄 Exportando PDF...');
  const start = Date.now();
  await report.exportToFile('pdf', outPath);
  const elapsed = Date.now() - start;

  if (fs.existsSync(outPath)) {
    const stat = fs.statSync(outPath);
    console.log(`✅ Factura PDF generada exitosamente en ${elapsed} ms!`);
    console.log(`📦 Tamaño del archivo: ${stat.size} bytes (${(stat.size / 1024).toFixed(2)} KB)`);
  } else {
    throw new Error('El archivo PDF no fue creado');
  }

  // Probar también exportación a Excel
  const xlsxPath = path.join(__dirname, 'test-invoice-v120.xlsx');
  console.log('📊 Exportando Excel...');
  await report.exportToFile('excel', xlsxPath);
  console.log('✅ Archivo Excel generado exitosamente!');

  process.exit(0);
}

testV120().catch((err) => {
  console.error('❌ Error en prueba:', err);
  process.exit(1);
});
