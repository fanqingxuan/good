package order

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/signintech/gopdf"

	"demo/api/order/v1"
)

// splitTextToFit 将文本按指定宽度分割成多行
// 参数：
//   - pdf: PDF对象
//   - text: 要分割的文本
//   - maxWidth: 最大宽度（减去padding）
//
// 返回：
//   - []string: 分割后的文本行数组
func splitTextToFit(pdf *gopdf.GoPdf, text string, maxWidth float64) []string {
	if text == "" {
		return []string{""}
	}

	var lines []string
	runes := []rune(text)
	currentLine := ""

	for _, r := range runes {
		testLine := currentLine + string(r)
		width, _ := pdf.MeasureTextWidth(testLine)

		if width > maxWidth && currentLine != "" {
			// 当前行已满，保存并开始新行
			lines = append(lines, currentLine)
			currentLine = string(r)
		} else {
			currentLine = testLine
		}
	}

	// 添加最后一行
	if currentLine != "" {
		lines = append(lines, currentLine)
	}

	if len(lines) == 0 {
		return []string{""}
	}

	return lines
}

// drawMultiLineCell 绘制支持多行文本的单元格
// 参数：
//   - pdf: PDF对象
//   - x, y: 单元格左上角坐标
//   - width: 单元格宽度
//   - text: 单元格文本
//   - cellPadding: 单元格内边距
//   - lineHeight: 行高
//
// 返回：
//   - float64: 实际使用的行高（可能因为多行而增加）
func drawMultiLineCell(pdf *gopdf.GoPdf, x, y, width float64, text string, cellPadding, lineHeight float64) float64 {
	// 分割文本
	maxTextWidth := width - cellPadding*2
	lines := splitTextToFit(pdf, text, maxTextWidth)

	// 计算实际需要的高度
	actualHeight := float64(len(lines))*lineHeight + cellPadding*2

	// 绘制边框
	pdf.RectFromUpperLeftWithStyle(x, y, width, actualHeight, "D")

	// 绘制每一行文本
	textY := y + cellPadding + 2
	for _, line := range lines {
		pdf.SetX(x + cellPadding)
		pdf.SetY(textY)
		pdf.Cell(nil, line)
		textY += lineHeight
	}

	return actualHeight
}


// ExportPdf 导出报价单明细为PDF
func (c *ControllerV1) ExportPdf(ctx context.Context, req *v1.OrderExportPdfReq) (res *v1.OrderExportPdfRes, err error) {
	res = &v1.OrderExportPdfRes{}

	// 查询报价单主信息（包含工程名称和编号）
	var order struct {
		Id          uint   `json:"id"`
		OrderNo     string `json:"order_no"`
		ProjectName string `json:"project_name"`
		ProjectCode string `json:"project_code"`
		Status      int    `json:"status"`
		Remark      string `json:"remark"`
	}

	err = g.DB().Model("order").
		Fields("id, order_no, project_name, project_code, status, remark").
		Where("id", req.Id).
		Scan(&order)
	if err != nil {
		return nil, err
	}

	if order.Id == 0 {
		return nil, gerror.New("报价单不存在")
	}

	// 查询所有自定义属性定义
	var customAttrs []struct {
		Id       uint   `json:"id"`
		AttrName string `json:"attr_name"`
	}
	err = g.DB().Model("custom_attr").
		Fields("id, attr_name").
		Where("status", 1).
		OrderAsc("sort_order").
		Scan(&customAttrs)
	if err != nil {
		return nil, err
	}

	// 查询报价单项
	var items []struct {
		ProductId      uint    `json:"product_id"`
		ProductName    string  `json:"product_name"`
		ProductCode    string  `json:"product_code"`
		Spec           string  `json:"spec"`
		UnitPrice      float64 `json:"unit_price"`
		TaxRate        float64 `json:"tax_rate"`
		Quantity       float64 `json:"quantity"`
		WorkHoursTotal float64 `json:"work_hours_total"`
	}

	err = g.DB().Model("order_item").
		Where("order_id", req.Id).
		Scan(&items)
	if err != nil {
		return nil, err
	}

	// 为每个产品查询单位和自定义属性值
	type ItemWithAttrs struct {
		ProductId      uint
		ProductName    string
		ProductCode    string
		Spec           string
		UnitName       string
		UnitPrice      float64
		TaxRate        float64
		Quantity       float64
		WorkHoursTotal float64
		CustomAttrs    map[uint]string
	}

	var enrichedItems []ItemWithAttrs
	for _, item := range items {
		// 查询产品单位
		var product struct {
			UnitName string `json:"unit_name"`
		}
		g.DB().Model("product p").
			LeftJoin("unit u", "p.unit_id = u.id").
			Fields("u.name as unit_name").
			Where("p.id", item.ProductId).
			Scan(&product)

		// 查询产品的自定义属性值
		var attrValues []struct {
			AttrId    uint   `json:"attr_id"`
			AttrValue string `json:"attr_value"`
		}
		g.DB().Model("product_custom_attr_value").
			Fields("attr_id, attr_value").
			Where("product_id", item.ProductId).
			Scan(&attrValues)

		customAttrMap := make(map[uint]string)
		for _, av := range attrValues {
			customAttrMap[av.AttrId] = av.AttrValue
		}

		enrichedItems = append(enrichedItems, ItemWithAttrs{
			ProductId:      item.ProductId,
			ProductName:    item.ProductName,
			ProductCode:    item.ProductCode,
			Spec:           item.Spec,
			UnitName:       product.UnitName,
			UnitPrice:      item.UnitPrice,
			TaxRate:        item.TaxRate,
			Quantity:       item.Quantity,
			WorkHoursTotal: item.WorkHoursTotal,
			CustomAttrs:    customAttrMap,
		})
	}

	// 创建PDF (A4横向)
	pdf := gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4Landscape}) // 横向A4
	pdf.AddPage()

	// 添加中文字体 - 使用Arial Unicode TTF字体
	fontPath := "manifest/fonts/arial-unicode.ttf"
	err = pdf.AddTTFFont("arial", fontPath)
	if err != nil {
		g.Log().Error(ctx, "加载字体失败:", err)
		return nil, gerror.New("加载字体失败，请检查字体文件")
	}

	err = pdf.SetFont("arial", "", 16)
	if err != nil {
		return nil, err
	}

	// 第一行：标题"报价单"
	pdf.SetX(380)
	pdf.SetY(20)
	pdf.Cell(nil, "报价单")

	// 第二行：工程名称和编号
	pdf.SetFont("arial", "", 10)
	pdf.SetX(20)
	pdf.SetY(40)
	projectCodeText := order.ProjectCode
	if projectCodeText == "" {
		projectCodeText = "-"
	}
	projectInfo := fmt.Sprintf("工程名称：%s                           编号：%s", order.ProjectName, projectCodeText)
	pdf.Cell(nil, projectInfo)

	// 第三行：表头
	pdf.SetFont("arial", "", 9)
	yPos := 60.0

	// A4横向宽度842点，左右边距各20，可用宽度约802
	// 硬编码列宽，充分利用A4宽度
	colWidths := []float64{30, 45, 120, 100} // 序号、产品编号、产品名称、规格型号

	// 自定义属性列 - 品牌等列变窄
	customAttrWidth := 55.0
	for range customAttrs {
		colWidths = append(colWidths, customAttrWidth)
	}

	// 固定列：单位、数量、单价、金额、税率、备注（增加备注列宽度）
	colWidths = append(colWidths, 30, 35, 40, 45, 35, 85)

	headers := []string{"序号", "产品编号", "产品名称", "规格型号"}
	for _, attr := range customAttrs {
		headers = append(headers, attr.AttrName)
	}
	headers = append(headers, "单位", "数量", "单价", "金额", "税率", "备注")

	// 打印表头 - 使用带边框的单元格
	xPos := 20.0
	rowHeight := 14.0 // 增加行高以容纳padding
	cellPadding := 2.0 // 单元格内边距

	for i, header := range headers {
		// 绘制边框
		pdf.RectFromUpperLeftWithStyle(xPos, yPos, colWidths[i], rowHeight, "D")

		// 绘制文字（居中对齐，带padding）
		pdf.SetX(xPos + cellPadding)
		pdf.SetY(yPos + cellPadding + 2)
		pdf.Cell(nil, header)

		xPos += colWidths[i]
	}

	// 数据行
	yPos += rowHeight
	var totalAmount float64
	singleLineHeight := 12.0 // 单行文本高度

	for idx, item := range enrichedItems {
		// 第一步：预计算所有单元格内容，找出最大高度
		var cellContents []string
		var maxRowHeight float64 = rowHeight // 至少使用默认行高

		// 准备所有单元格的内容
		cellContents = append(cellContents, fmt.Sprintf("%d", idx+1))                    // 序号
		cellContents = append(cellContents, item.ProductCode)                            // 产品编号
		cellContents = append(cellContents, item.ProductName)                            // 产品名称
		cellContents = append(cellContents, item.Spec)                                   // 规格型号

		// 自定义属性
		for _, attr := range customAttrs {
			attrValue := item.CustomAttrs[attr.Id]
			if attrValue == "" {
				attrValue = "-"
			}
			cellContents = append(cellContents, attrValue)
		}

		cellContents = append(cellContents, item.UnitName)                               // 单位
		cellContents = append(cellContents, fmt.Sprintf("%.0f", item.Quantity))         // 数量
		cellContents = append(cellContents, fmt.Sprintf("%.2f", item.UnitPrice))        // 单价

		amount := item.UnitPrice * item.Quantity
		totalAmount += amount
		cellContents = append(cellContents, fmt.Sprintf("%.2f", amount))                // 金额
		cellContents = append(cellContents, fmt.Sprintf("%.2f", item.TaxRate))          // 税率
		cellContents = append(cellContents, order.Remark)                                // 备注

		// 计算每个单元格需要的高度
		for i, content := range cellContents {
			maxTextWidth := colWidths[i] - cellPadding*2
			lines := splitTextToFit(&pdf, content, maxTextWidth)
			cellHeight := float64(len(lines))*singleLineHeight + cellPadding*2
			if cellHeight > maxRowHeight {
				maxRowHeight = cellHeight
			}
		}

		// 第二步：使用统一的行高绘制所有单元格
		xPos = 20.0

		for i, content := range cellContents {
			// 绘制边框
			pdf.RectFromUpperLeftWithStyle(xPos, yPos, colWidths[i], maxRowHeight, "D")

			// 分割文本并绘制
			maxTextWidth := colWidths[i] - cellPadding*2
			lines := splitTextToFit(&pdf, content, maxTextWidth)

			textY := yPos + cellPadding + 2
			for _, line := range lines {
				pdf.SetX(xPos + cellPadding)
				pdf.SetY(textY)
				pdf.Cell(nil, line)
				textY += singleLineHeight
			}

			xPos += colWidths[i]
		}

		yPos += maxRowHeight

		// 检查是否需要新页 (A4横向高度595)
		if yPos > 550 {
			pdf.AddPage()
			yPos = 40.0
		}
	}

	// 获取HTTP请求对象
	r := ghttp.RequestFromCtx(ctx)
	if r == nil {
		return nil, gerror.New("无法获取请求对象")
	}

	// 设置响应头
	fileName := fmt.Sprintf("报价单_%s_%s.pdf", order.ProjectName, order.OrderNo)
	r.Response.Header().Set("Content-Type", "application/pdf")
	r.Response.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", fileName))

	// 输出PDF
	err = pdf.Write(r.Response.Writer)
	if err != nil {
		return nil, err
	}

	r.ExitAll()

	return res, nil
}
