export enum HeadingLevel {
  H1 = 1,
  H2 = 2,
  H3 = 3,
}

export enum ChartType {
  Bar = 'bar',
  Line = 'line',
  Pie = 'pie',
  Donut = 'donut',
}

export enum TextAlign {
  Left = 'left',
  Center = 'center',
  Right = 'right',
  Justify = 'justify',
}

export enum PageSize {
  Letter = 'Letter',       // Default (Carta: 215.9 x 279.4 mm)
  A4 = 'A4',               // ISO 216 (210 x 297 mm)
  Legal = 'Legal',         // Legal / Oficio (215.9 x 355.6 mm)
  A3 = 'A3',               // ISO 216 (297 x 420 mm)
  A5 = 'A5',               // ISO 216 (148 x 210 mm)
  Tabloid = 'Tabloid',     // Tabloid / Ledger (279.4 x 431.8 mm)
  Executive = 'Executive', // Executive (184.15 x 266.7 mm)
  Custom = 'Custom',       // Custom dimensions
}

export enum Orientation {
  Portrait = 'portrait',
  Landscape = 'landscape',
}

export enum Theme {
  CorporateBlue = 'corporate_blue',
  Emerald = 'emerald',
  DarkSlate = 'dark_slate',
}

export interface MetricCard {
  title: string;
  value: string;
  change?: string;
  isPositive?: boolean;
  description?: string;
}

export interface ImageConfig {
  path?: string;
  data?: string;
  width?: number;
  height?: number;
  align?: TextAlign;
}

export interface QRCodeConfig {
  content: string;
  size?: number;
  align?: TextAlign;
}

export interface BulletListConfig {
  items: string[];
  bulletChar?: string;
  fontSize?: number;
  indent?: number;
}

export interface SignatureItem {
  name: string;
  title?: string;
  company?: string;
}

export interface SignatureConfig {
  items: SignatureItem[];
  lineWidth?: number;
}

export interface InvoiceParty {
  name: string;
  taxId?: string;
  address?: string;
  phone?: string;
  email?: string;
}

export interface InvoiceHeaderConfig {
  invoiceNumber: string;
  invoiceDate?: string;
  dueDate?: string;
  status?: string;
  statusColor?: string;
  seller: InvoiceParty;
  buyer: InvoiceParty;
}

export interface ChartSeries {
  name: string;
  color?: string;
  values: number[];
}

export interface ChartConfig {
  type: ChartType;
  title?: string;
  subtitle?: string;
  width?: number;
  height?: number;
  categories?: string[];
  series: ChartSeries[];
  showLegend?: boolean;
  showValues?: boolean;
  showGrid?: boolean;
  colors?: string[];
  donutRatio?: number;
  valuePrefix?: string;
  valueSuffix?: string;
}

export interface TableConfig {
  id?: string;
  title?: string;
  headers: string[];
  rows: string[][];
  columnWidths?: number[];
  alignments?: TextAlign[];
  zebraStriping?: boolean;
}

export interface ParagraphOptions {
  bold?: boolean;
  italic?: boolean;
  align?: TextAlign;
  fontSize?: number;
  textColor?: string;
}

export interface BlockSpec {
  type: string;
  heading?: { text: string; level: number };
  paragraph?: {
    text: string;
    bold?: boolean;
    italic?: boolean;
    align?: string;
    font_size?: number;
    text_color?: string;
  };
  table?: {
    id?: string;
    title?: string;
    headers: string[];
    rows: string[][];
    column_widths?: number[];
    alignments?: string[];
    zebra_striping?: boolean;
  };
  chart?: {
    type: string;
    title?: string;
    subtitle?: string;
    width?: number;
    height?: number;
    categories?: string[];
    series: { name: string; color?: string; values: number[] }[];
    show_legend?: boolean;
    show_values?: boolean;
    show_grid?: boolean;
    colors?: string[];
    donut_ratio?: number;
    value_prefix?: string;
    value_suffix?: string;
  };
  metric_cards?: {
    cards: {
      title: string;
      value: string;
      change?: string;
      is_positive: boolean;
      description?: string;
    }[];
  };
  image?: {
    path?: string;
    data?: string;
    width?: number;
    height?: number;
    align?: string;
  };
  qrcode?: {
    content: string;
    size?: number;
    align?: string;
  };
  bullet_list?: {
    items: string[];
    bullet_char?: string;
    font_size?: number;
    indent?: number;
  };
  signature?: {
    items: { name: string; title?: string; company?: string }[];
    line_width?: number;
  };
  invoice_header?: {
    invoice_number: string;
    invoice_date?: string;
    due_date?: string;
    status?: string;
    status_color?: string;
    seller: { name: string; tax_id?: string; address?: string; phone?: string; email?: string };
    buyer: { name: string; tax_id?: string; address?: string; phone?: string; email?: string };
  };
}

export interface WatermarkConfig {
  text: string;
  color?: string;
  opacity?: number;
  fontSize?: number;
  angle?: number;
}

export interface ReportSpec {
  title: string;
  subtitle?: string;
  author?: string;
  date?: string;
  theme?: string;
  page_size?: string;
  custom_width?: number;
  custom_height?: number;
  orientation?: string;
  show_title_banner?: boolean;
  watermark?: WatermarkConfig;
  blocks: BlockSpec[];
}

export type ExportFormat = 'pdf' | 'excel' | 'xlsx' | 'csv';
