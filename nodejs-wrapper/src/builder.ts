import * as fs from 'fs';
import {
  ReportSpec,
  HeadingLevel,
  ParagraphOptions,
  TableConfig,
  ChartConfig,
  MetricCard,
  ImageConfig,
  QRCodeConfig,
  BulletListConfig,
  SignatureItem,
  InvoiceHeaderConfig,
  TextAlign,
  Theme,
  PageSize,
  Orientation,
  WatermarkConfig,
  ExportFormat,
} from './types';
import { GoWorkerManager } from './worker';

export class ReportBuilder {
  private spec: ReportSpec;

  constructor(title: string = '') {
    this.spec = {
      title,
      date: new Date().toISOString().split('T')[0],
      theme: Theme.CorporateBlue,
      page_size: PageSize.Letter,
      orientation: Orientation.Portrait,
      blocks: [],
    };
  }

  public setTitle(title: string): this {
    this.spec.title = title;
    return this;
  }

  public setSubtitle(sub: string): this {
    this.spec.subtitle = sub;
    return this;
  }

  public setAuthor(author: string): this {
    this.spec.author = author;
    return this;
  }

  public setDate(date: string): this {
    this.spec.date = date;
    return this;
  }

  public setTheme(theme: Theme): this {
    this.spec.theme = theme;
    return this;
  }

  public setPageSize(size: PageSize): this {
    this.spec.page_size = size;
    return this;
  }

  public setCustomPageSize(widthMm: number, heightMm: number): this {
    this.spec.page_size = PageSize.Custom;
    this.spec.custom_width = widthMm;
    this.spec.custom_height = heightMm;
    return this;
  }

  public setOrientation(orientation: Orientation): this {
    this.spec.orientation = orientation;
    return this;
  }

  public setShowTitleBanner(show: boolean): this {
    this.spec.show_title_banner = show;
    return this;
  }

  public setWatermark(watermarkOrText: WatermarkConfig | string, opacity?: number): this {
    if (typeof watermarkOrText === 'string') {
      this.spec.watermark = {
        text: watermarkOrText,
        opacity: opacity ?? 0.12,
        angle: 45,
        fontSize: 52,
        color: '#9CA3AF',
      };
    } else {
      this.spec.watermark = watermarkOrText;
    }
    return this;
  }

  public addHeading(text: string, level: HeadingLevel = HeadingLevel.H1): this {
    this.spec.blocks.push({
      type: 'heading',
      heading: { text, level },
    });
    return this;
  }

  public addParagraph(text: string, options?: ParagraphOptions): this {
    this.spec.blocks.push({
      type: 'paragraph',
      paragraph: {
        text,
        bold: options?.bold,
        italic: options?.italic,
        align: options?.align,
        font_size: options?.fontSize,
        text_color: options?.textColor,
      },
    });
    return this;
  }

  public addMetricCards(...cards: MetricCard[]): this {
    this.spec.blocks.push({
      type: 'metric_cards',
      metric_cards: {
        cards: cards.map((c) => ({
          title: c.title,
          value: c.value,
          change: c.change,
          is_positive: c.isPositive ?? true,
          description: c.description,
        })),
      },
    });
    return this;
  }

  public addKpiCard(card: MetricCard): this {
    return this.addMetricCards(card);
  }

  public addKpi(title: string, value: string, change?: string, isPositive: boolean = true, description?: string): this {
    return this.addMetricCards({ title, value, change, isPositive, description });
  }

  public addTable(tableOrHeaders: TableConfig | string[], maybeRows?: string[][]): this {
    if (Array.isArray(tableOrHeaders)) {
      return this.addTable({
        headers: tableOrHeaders,
        rows: maybeRows || [],
      });
    }
    const table = tableOrHeaders;
    this.spec.blocks.push({
      type: 'table',
      table: {
        id: table.id,
        title: table.title,
        headers: table.headers,
        rows: table.rows,
        column_widths: table.columnWidths,
        alignments: table.alignments,
        zebra_striping: table.zebraStriping ?? true,
      },
    });
    return this;
  }

  public addChart(chart: ChartConfig): this {
    this.spec.blocks.push({
      type: 'chart',
      chart: {
        type: chart.type,
        title: chart.title,
        subtitle: chart.subtitle,
        width: chart.width,
        height: chart.height,
        categories: chart.categories,
        series: chart.series,
        show_legend: chart.showLegend,
        show_values: chart.showValues,
        show_grid: chart.showGrid,
        colors: chart.colors,
        donut_ratio: chart.donutRatio,
        value_prefix: chart.valuePrefix,
        value_suffix: chart.valueSuffix,
      },
    });
    return this;
  }

  public addDivider(): this {
    this.spec.blocks.push({ type: 'divider' });
    return this;
  }

  public addPageBreak(): this {
    this.spec.blocks.push({ type: 'page_break' });
    return this;
  }

  public addImage(pathOrDataOrConfig: string | ImageConfig, width?: number, height?: number, align?: TextAlign): this {
    if (typeof pathOrDataOrConfig === 'string') {
      this.spec.blocks.push({
        type: 'image',
        image: {
          path: pathOrDataOrConfig,
          width: width ?? 60,
          height: height ?? 0,
          align: align ?? TextAlign.Center,
        },
      });
    } else {
      this.spec.blocks.push({
        type: 'image',
        image: {
          path: pathOrDataOrConfig.path,
          data: pathOrDataOrConfig.data,
          width: pathOrDataOrConfig.width ?? 60,
          height: pathOrDataOrConfig.height ?? 0,
          align: pathOrDataOrConfig.align ?? TextAlign.Center,
        },
      });
    }
    return this;
  }

  public addQRCode(contentOrConfig: string | QRCodeConfig, size?: number, align?: TextAlign): this {
    if (typeof contentOrConfig === 'string') {
      this.spec.blocks.push({
        type: 'qrcode',
        qrcode: {
          content: contentOrConfig,
          size: size ?? 30,
          align: align ?? TextAlign.Center,
        },
      });
    } else {
      this.spec.blocks.push({
        type: 'qrcode',
        qrcode: {
          content: contentOrConfig.content,
          size: contentOrConfig.size ?? 30,
          align: contentOrConfig.align ?? TextAlign.Center,
        },
      });
    }
    return this;
  }

  public addBulletList(itemsOrConfig: string[] | BulletListConfig, bulletChar?: string): this {
    if (Array.isArray(itemsOrConfig)) {
      this.spec.blocks.push({
        type: 'bullet_list',
        bullet_list: {
          items: itemsOrConfig,
          bullet_char: bulletChar ?? '•',
          font_size: 10,
          indent: 5,
        },
      });
    } else {
      this.spec.blocks.push({
        type: 'bullet_list',
        bullet_list: {
          items: itemsOrConfig.items,
          bullet_char: itemsOrConfig.bulletChar ?? '•',
          font_size: itemsOrConfig.fontSize ?? 10,
          indent: itemsOrConfig.indent ?? 5,
        },
      });
    }
    return this;
  }

  public addSignatures(...items: (SignatureItem | SignatureItem[])[]): this {
    const flatItems: SignatureItem[] = [];
    for (const item of items) {
      if (Array.isArray(item)) {
        flatItems.push(...item);
      } else {
        flatItems.push(item);
      }
    }
    this.spec.blocks.push({
      type: 'signature',
      signature: {
        items: flatItems.map((s) => ({
          name: s.name,
          title: s.title,
          company: s.company,
        })),
        line_width: 60,
      },
    });
    return this;
  }

  public addInvoiceHeader(header: InvoiceHeaderConfig): this {
    this.spec.blocks.push({
      type: 'invoice_header',
      invoice_header: {
        invoice_number: header.invoiceNumber,
        invoice_date: header.invoiceDate,
        due_date: header.dueDate,
        status: header.status,
        status_color: header.statusColor,
        seller: {
          name: header.seller.name,
          tax_id: header.seller.taxId,
          address: header.seller.address,
          phone: header.seller.phone,
          email: header.seller.email,
        },
        buyer: {
          name: header.buyer.name,
          tax_id: header.buyer.taxId,
          address: header.buyer.address,
          phone: header.buyer.phone,
          email: header.buyer.email,
        },
      },
    });
    return this;
  }

  public toJSON(): ReportSpec {
    return JSON.parse(JSON.stringify(this.spec));
  }

  public async exportToBuffer(format: ExportFormat, delimiter?: string): Promise<Buffer> {
    const worker = GoWorkerManager.getInstance();
    return worker.execute(this.spec, format, delimiter);
  }

  public async exportToFile(format: ExportFormat, filePath: string, delimiter?: string): Promise<void> {
    const buf = await this.exportToBuffer(format, delimiter);
    await fs.promises.writeFile(filePath, buf);
  }
}
