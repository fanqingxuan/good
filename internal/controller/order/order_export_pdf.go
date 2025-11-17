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

	for idx, item := range enrichedItems {
		xPos = 20.0

		// 序号
		pdf.RectFromUpperLeftWithStyle(xPos, yPos, colWidths[0], rowHeight, "D")
		pdf.SetX(xPos + cellPadding)
		pdf.SetY(yPos + cellPadding + 2)
		pdf.Cell(nil, fmt.Sprintf("%d", idx+1))
		xPos += colWidths[0]

		// 产品编号
		pdf.RectFromUpperLeftWithStyle(xPos, yPos, colWidths[1], rowHeight, "D")
		pdf.SetX(xPos + cellPadding)
		pdf.SetY(yPos + cellPadding + 2)
		pdf.Cell(nil, item.ProductCode)
		xPos += colWidths[1]

		// 产品名称
		pdf.RectFromUpperLeftWithStyle(xPos, yPos, colWidths[2], rowHeight, "D")
		pdf.SetX(xPos + cellPadding)
		pdf.SetY(yPos + cellPadding + 2)
		pdf.Cell(nil, item.ProductName)
		xPos += colWidths[2]

		// 规格型号
		pdf.RectFromUpperLeftWithStyle(xPos, yPos, colWidths[3], rowHeight, "D")
		pdf.SetX(xPos + cellPadding)
		pdf.SetY(yPos + cellPadding + 2)
		pdf.Cell(nil, item.Spec)
		xPos += colWidths[3]

		// 自定义属性值
		colIdx := 4
		for _, attr := range customAttrs {
			attrValue := item.CustomAttrs[attr.Id]
			if attrValue == "" {
				attrValue = "-"
			}
			pdf.RectFromUpperLeftWithStyle(xPos, yPos, colWidths[colIdx], rowHeight, "D")
			pdf.SetX(xPos + cellPadding)
			pdf.SetY(yPos + cellPadding + 2)
			pdf.Cell(nil, attrValue)
			xPos += colWidths[colIdx]
			colIdx++
		}

		// 单位
		pdf.RectFromUpperLeftWithStyle(xPos, yPos, colWidths[colIdx], rowHeight, "D")
		pdf.SetX(xPos + cellPadding)
		pdf.SetY(yPos + cellPadding + 2)
		pdf.Cell(nil, item.UnitName)
		xPos += colWidths[colIdx]
		colIdx++

		// 数量
		pdf.RectFromUpperLeftWithStyle(xPos, yPos, colWidths[colIdx], rowHeight, "D")
		pdf.SetX(xPos + cellPadding)
		pdf.SetY(yPos + cellPadding + 2)
		pdf.Cell(nil, fmt.Sprintf("%.0f", item.Quantity))
		xPos += colWidths[colIdx]
		colIdx++

		// 单价
		pdf.RectFromUpperLeftWithStyle(xPos, yPos, colWidths[colIdx], rowHeight, "D")
		pdf.SetX(xPos + cellPadding)
		pdf.SetY(yPos + cellPadding + 2)
		pdf.Cell(nil, fmt.Sprintf("%.2f", item.UnitPrice))
		xPos += colWidths[colIdx]
		colIdx++

		// 金额
		amount := item.UnitPrice * item.Quantity
		totalAmount += amount
		pdf.RectFromUpperLeftWithStyle(xPos, yPos, colWidths[colIdx], rowHeight, "D")
		pdf.SetX(xPos + cellPadding)
		pdf.SetY(yPos + cellPadding + 2)
		pdf.Cell(nil, fmt.Sprintf("%.2f", amount))
		xPos += colWidths[colIdx]
		colIdx++

		// 税率
		pdf.RectFromUpperLeftWithStyle(xPos, yPos, colWidths[colIdx], rowHeight, "D")
		pdf.SetX(xPos + cellPadding)
		pdf.SetY(yPos + cellPadding + 2)
		pdf.Cell(nil, fmt.Sprintf("%.2f", item.TaxRate))
		xPos += colWidths[colIdx]
		colIdx++

		// 备注
		pdf.RectFromUpperLeftWithStyle(xPos, yPos, colWidths[colIdx], rowHeight, "D")
		pdf.SetX(xPos + cellPadding)
		pdf.SetY(yPos + cellPadding + 2)
		pdf.Cell(nil, order.Remark)

		yPos += rowHeight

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
