# Comparativa de Rendimiento y Arquitectura: frr-go vs PDFKit (KitPDF)

Este documento presenta un análisis técnico y empírico comparando la arquitectura y el rendimiento de:

1. **`frr-go` / `fast-report-render`**: Motor de reportes ultra-rápido en Go nativo y wrapper para Node.js mediante arquitectura Persistent Worker IPC.
2. **`PDFKit` (KitPDF)**: La biblioteca por defecto más extendida para la generación programática de PDFs en el ecosistema Node.js / JavaScript.

---

## 1. Entorno de Pruebas (Testbed)

Todas las pruebas se ejecutaron sobre hardware real idéntico bajo condiciones controladas:

- **CPU**: Intel Core i5-11400H @ 2.70GHz (6 núcleos, 12 hilos)
- **RAM**: 16 GB DDR4
- **Sistema Operativo**: Windows 11 Pro 64-bit
- **Runtimes**:
  - Go: `go1.26.4 windows/amd64`
  - Node.js: `v24.15.0`
- **Carga de prueba**: Documento empresarial estándar A4 compuesto por:
  - Título y subtítulo con estilos corporativos.
  - 2 tarjetas KPI de resumen financiero (Ingresos y Transacciones).
  - Tabla de 25 filas x 5 columnas con cabecera de color azul corporativo, bordes y zebra striping alternado.
  - Paginación automática (`Página X de Y`).
- **Muestreo**: 100 documentos generados consecutivamente tras una fase de calentamiento (*warm-up*) de 5 iteraciones.

---

## 2. Resultados Empíricos del Benchmark

```
========================================================================================
🔬 RESULTADOS CONSOLIDADOS (100 iteraciones - Documento A4 con KPIs y Tabla de 25 filas)
========================================================================================
```

| Motor / Biblioteca | Runtime / Entorno | Latencia Media | Mediana (P50) | Percentil 95 (P95) | Mínimo | Máximo | Throughput | Peso del PDF |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| 🥇 **`frr-go` (Nativo)** | Go 1.26 (Compilado) | **0.82 ms** | **0.81 ms** | **1.05 ms** | 0.71 ms | 1.30 ms | **~1,218 doc/s** | 3.5 KB |
| 🥈 **`fast-report-render`** | Node.js + Go Worker IPC | **0.98 ms** | **0.97 ms** | **1.24 ms** | 0.75 ms | 1.43 ms | **~1,023 doc/s** | 3.5 KB |
| 🥉 **`PDFKit`** | Node.js (V8 JS puro) | **6.15 ms** | **5.79 ms** | **8.47 ms** | 4.63 ms | 14.33 ms | **~163 doc/s** | 3.0 KB |

---

## 3. Gráficas Comparativas

### Latencia Media por Documento (Menor es mejor)
```mermaid
xychart-beta
    title "Latencia Media por Reporte (Milisegundos - Menor es Mejor)"
    x-axis ["frr-go (Go Nativo)", "fast-report-render (Node.js)", "PDFKit (Node.js)"]
    y-axis "Milisegundos" 0 --> 8
    bar [0.82, 0.98, 6.15]
```

### Throughput de Generación (Mayor es mejor)
```mermaid
xychart-beta
    title "Throughput de Generación (Documentos por Segundo - Mayor es Mejor)"
    x-axis ["frr-go (Go Nativo)", "fast-report-render (Node.js)", "PDFKit (Node.js)"]
    y-axis "Documentos / segundo" 0 --> 1300
    bar [1218, 1023, 163]
```

---

## 4. Análisis Arquitectónico y Cuellos de Botella

### 1. `frr-go` / `fast-report-render` (Go + Stdio Binary IPC)
- **Por qué es más rápido**:
  - Compilado nativo sin máquina virtual ni garbage collector pesado compitiendo con el Event Loop.
  - El motor vectorial calcula geometría plana directamente en memoria contigua.
  - Al invocarse desde Node.js, utiliza el protocolo de **Worker Persistente**: el proceso Go se inicia una sola vez y escucha tramas binarias prefijadas por longitud de 4 bytes (`uint32be`). Esto evita los ~20 ms de arranque del sistema operativo y traslada el cómputo fuera del hilo de Node.js.
  - **Impacto en el Event Loop de Node.js**: Cero bloqueo. El Event Loop de Node.js solo envía y recibe streams binarios en memoria, permitiendo atender miles de solicitudes concurrentes.

### 2. `PDFKit` (JavaScript Puro sobre V8)
- **Comportamiento**:
  - Genera llamadas imperativas directas (`doc.text()`, `doc.rect()`).
  - No cuenta con motor de layout automático: el desarrollador debe calcular manualmente las coordenadas $(x, y)$, los anchos de columnas y el salto de página, o añadir librerías adicionales que suman lentitud.
  - **Cuello de Botella**: Es monohilo en Node.js. Ejecutar 100 reportes consume **más de 600 ms de bloqueo del hilo de Node.js**, congelando otras peticiones HTTP concurrentes.

---

## 5. Matriz Comparativa de Capacidades

| Criterio | `frr-go` / `fast-report-render` | `PDFKit` (KitPDF) |
| :--- | :--- | :--- |
| **Velocidad relativa** | **6.3x más rápido en Node.js** (~0.98 ms)<br/>**7.5x más rápido en Go nativo** (~0.82 ms) | Línea base en Node.js (~6.15 ms) |
| **Bloqueo del Event Loop** | **Cero** (cómputo aislado en Worker Go) | **Alto** (cómputo CPU-bound en hilo único V8) |
| **Capacidad Multiformato** | **PDF + Excel (.xlsx) + CSV** | Solo PDF |
| **Gráficos Integrados** | **Sí**: Barras, Líneas, Pastel y Dona vectoriales 1:1 nativos | No (dibujo manual de primitivas o SVG externo) |
| **Marcas de Agua** | **Sí**: Fondo diagonal con opacidad configurable | Manual |
| **Soporte de Tablas** | **Automático**: Auto-ajuste proporcional por contenido, zebra striping y repetición de cabeceras | Manual (o requiere plugins adicionales) |
| **Licencia** | **MIT (100% Libre y Gratuito)** | **MIT (100% Libre y Gratuito)** |
