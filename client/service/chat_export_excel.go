package service

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

// Excel 单元格限制，与 Moect core/excel_export.py 保持一致。
const (
	excelMaxRows      = 1048576
	excelCellUnits    = 32700
	excelCellLineFeed = 253
)

// exportExcelHeaders Excel 表头，列顺序对齐 Moect。
var exportExcelHeaders = []string{
	"时间", "会话", "发送者", "发送者 UID", "消息类型", "内容",
	"消息 ID", "附件路径", "资源说明", "内容分段",
}

// exportExcelTextParts 把长文本按单元格容量切分。
func exportExcelTextParts(value string) []string {
	var parts []string
	var current []rune
	units, lines := 0, 0
	for _, character := range value {
		width := 1
		if character > 65535 {
			width = 2
		}
		if units+width > excelCellUnits || (character == '\n' && lines >= excelCellLineFeed) {
			parts = append(parts, string(current))
			current = current[:0]
			units, lines = 0, 0
		}
		current = append(current, character)
		units += width
		if character == '\n' {
			lines++
		}
	}
	parts = append(parts, string(current))
	return parts
}

// exportExcelPathCells 把多个附件路径合并进单元格，超长时拆成多格。
func exportExcelPathCells(paths []string) []string {
	var cells []string
	var current []string
	units := 0
	for _, path := range paths {
		width := len([]rune(path))
		if len(current) > 0 && (units+width+1 > excelCellUnits || len(current) > excelCellLineFeed) {
			cells = append(cells, strings.Join(current, "\n"))
			current = current[:0]
			units = 0
		}
		if len(current) > 0 {
			units++
		}
		units += width
		current = append(current, path)
	}
	if len(current) > 0 {
		cells = append(cells, strings.Join(current, "\n"))
	}
	return cells
}

// writeExportExcel 生成 xlsx，列与分段语义对齐 Moect。
func writeExportExcel(
	path string,
	title string,
	messages []*ExportMessage,
) (int, error) {
	workbook := excelize.NewFile()
	defer workbook.Close()

	headingStyle, err := workbook.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#ECE6FA"}, Pattern: 1},
		Alignment: &excelize.Alignment{WrapText: true},
	})
	if err != nil {
		return 0, fmt.Errorf("创建表头样式失败: %w", err)
	}
	contentStyle, err := workbook.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{WrapText: true, Vertical: "top"},
		NumFmt:   49, // 文本格式 @，避免长数字被转成科学计数法
	})
	if err != nil {
		return 0, fmt.Errorf("创建内容样式失败: %w", err)
	}

	sheetNumber := 1
	sheetName := fmt.Sprintf("聊天记录_%d", sheetNumber)
	if _, err := workbook.NewSheet(sheetName); err != nil {
		return 0, fmt.Errorf("创建工作表失败: %w", err)
	}
	// 删除默认的 Sheet1
	if idx, err := workbook.GetSheetIndex("Sheet1"); err == nil && idx >= 0 {
		_ = workbook.DeleteSheet("Sheet1")
	}
	workbook.SetActiveSheet(0)

	applyHeader := func(sheet string) error {
		if err := workbook.SetColWidth(sheet, "A", "A", 22); err != nil {
			return err
		}
		if err := workbook.SetColWidth(sheet, "B", "E", 23); err != nil {
			return err
		}
		if err := workbook.SetColWidth(sheet, "F", "F", 80); err != nil {
			return err
		}
		if err := workbook.SetColWidth(sheet, "G", "I", 38); err != nil {
			return err
		}
		if err := workbook.SetColWidth(sheet, "J", "J", 12); err != nil {
			return err
		}
		if err := workbook.SetPanes(sheet, &excelize.Panes{
			Freeze:      true,
			Split:       false,
			XSplit:      0,
			YSplit:      1,
			TopLeftCell: "A2",
			ActivePane:  "bottomLeft",
		}); err != nil {
			return err
		}
		for col, header := range exportExcelHeaders {
			cell, err := excelize.CoordinatesToCellName(col+1, 1)
			if err != nil {
				return err
			}
			if err := workbook.SetCellStr(sheet, cell, header); err != nil {
				return err
			}
			if err := workbook.SetCellStyle(sheet, cell, cell, headingStyle); err != nil {
				return err
			}
		}
		return nil
	}

	if err := applyHeader(sheetName); err != nil {
		return 0, fmt.Errorf("设置表头失败: %w", err)
	}

	row := 2
	count := 0
	for _, msg := range messages {
		text := ExportReadableText(msg, false)

		// 收集消息树里所有资源路径
		var attachments []string
		seen := map[string]bool{}
		for _, item := range ExportMessageTree(msg) {
			for _, resource := range item.Resources {
				if resource.Path == "" || seen[resource.Path] {
					continue
				}
				seen[resource.Path] = true
				attachments = append(attachments, resource.Path)
			}
		}

		parts := exportExcelTextParts(text)
		paths := exportExcelPathCells(attachments)
		totalParts := len(parts)
		if len(paths) > totalParts {
			totalParts = len(paths)
		}

		for number := 0; number < totalParts; number++ {
			if row > excelMaxRows {
				sheetNumber++
				sheetName = fmt.Sprintf("聊天记录_%d", sheetNumber)
				if _, err := workbook.NewSheet(sheetName); err != nil {
					return count, fmt.Errorf("创建工作表失败: %w", err)
				}
				if err := applyHeader(sheetName); err != nil {
					return count, fmt.Errorf("设置表头失败: %w", err)
				}
				row = 2
			}

			part := ""
			if number < len(parts) {
				part = parts[number]
			}
			pathCell := ""
			if number < len(paths) {
				pathCell = paths[number]
			}

			values := []string{
				msg.TimeStr,
				title,
				msg.Sender,
				msg.SenderWxID,
				firstNonEmpty(msg.TypeName, msg.Kind),
				part,
				msg.ServerID,
				pathCell,
				msg.ResourceNotice,
				fmt.Sprintf("%d/%d", number+1, totalParts),
			}
			for col, value := range values {
				cell, err := excelize.CoordinatesToCellName(col+1, row)
				if err != nil {
					return count, err
				}
				runes := []rune(value)
				if len(runes) > excelCellUnits {
					value = string(runes[:excelCellUnits])
				}
				if err := workbook.SetCellStr(sheetName, cell, value); err != nil {
					return count, err
				}
				if err := workbook.SetCellStyle(sheetName, cell, cell, contentStyle); err != nil {
					return count, err
				}
			}
			row++
		}
		count++
	}

	if err := workbook.SaveAs(path); err != nil {
		return count, fmt.Errorf("保存 Excel 失败: %w", err)
	}
	_ = filepath.Dir(path)
	return count, nil
}
