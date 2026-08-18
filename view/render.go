package view

import (
	"strconv"
	"strings"

	"github.com/Bz-Lxt/edgecache/types"
)

// RenderTable 把一批缓存摘要渲染成对齐的文本表格，表头与各列对齐。
func RenderTable(items []types.Summary) string {
	if len(items) == 0 {
		return "(empty)\n"
	}
	cols := []string{"key", "layer", "ttl", "hits", "bytes", "expires"}
	widths := make([]int, len(cols))
	for i, c := range cols {
		widths[i] = len(c)
	}
	rows := make([][]string, 0, len(items))
	for _, it := range items {
		row := []string{
			it.Key,
			strconv.Itoa(it.Layer),
			strconv.Itoa(it.TTL),
			strconv.FormatInt(it.Hits, 10),
			strconv.Itoa(it.Bytes),
			it.Expires,
		}
		for i := range row {
			if len(row[i]) > widths[i] {
				widths[i] = len(row[i])
			}
		}
		rows = append(rows, row)
	}
	var b strings.Builder
	b.WriteString(align(cols, widths))
	b.WriteByte('\n')
	b.WriteString(strings.Repeat("-", sumWidth(widths)+2*(len(cols)-1)))
	b.WriteByte('\n')
	for _, r := range rows {
		b.WriteString(align(r, widths))
		b.WriteByte('\n')
	}
	return b.String()
}

// RenderErrors 把最近错误渲染成对齐文本表。
func RenderErrors(errs []types.LayerError) string {
	if len(errs) == 0 {
		return "(no errors)\n"
	}
	cols := []string{"stamp", "op", "key", "layer", "reason"}
	widths := make([]int, len(cols))
	for i, c := range cols {
		widths[i] = len(c)
	}
	rows := make([][]string, 0, len(errs))
	for _, e := range errs {
		row := []string{e.Stamp, e.Op, e.Key, strconv.Itoa(e.Layer), e.Reason}
		for i := range row {
			if len(row[i]) > widths[i] {
				widths[i] = len(row[i])
			}
		}
		rows = append(rows, row)
	}
	var b strings.Builder
	b.WriteString(align(cols, widths))
	b.WriteByte('\n')
	b.WriteString(strings.Repeat("-", sumWidth(widths)+2*(len(cols)-1)))
	b.WriteByte('\n')
	for _, r := range rows {
		b.WriteString(align(r, widths))
		b.WriteByte('\n')
	}
	return b.String()
}

// RenderPage 把一屏运维页渲染成可读文本：标题 + 统计 + 表格。
func RenderPage(p Page) string {
	var b strings.Builder
	b.WriteString(p.Title)
	b.WriteByte('\n')
	if p.Stats != nil {
		b.WriteString(renderStats(*p.Stats))
		b.WriteByte('\n')
	}
	if len(p.Items) > 0 {
		b.WriteString(RenderTable(p.Items))
	}
	if len(p.Errors) > 0 {
		b.WriteString(RenderErrors(p.Errors))
	}
	if p.HasMore {
		b.WriteString("(more after offset ")
		b.WriteString(strconv.Itoa(p.Offset))
		b.WriteString(")\n")
	}
	return b.String()
}

// renderStats 把运行态统计压成一行可读文本。
func renderStats(s types.Stats) string {
	return "l1=" + strconv.Itoa(s.L1Size) +
		" l2=" + strconv.Itoa(s.L2Size) +
		" cap=" + strconv.Itoa(s.Capacity) +
		" gen=" + strconv.FormatUint(s.Generation, 10)
}

// align 把一行按各列宽度左对齐，列间两个空格。
func align(cols []string, widths []int) string {
	parts := make([]string, len(cols))
	for i, c := range cols {
		w := 0
		if i < len(widths) {
			w = widths[i]
		}
		if len(c) >= w {
			parts[i] = c
			continue
		}
		parts[i] = c + strings.Repeat(" ", w-len(c))
	}
	return strings.Join(parts, "  ")
}

// sumWidth 返回各列宽度之和。
func sumWidth(widths []int) int {
	var total int
	for _, w := range widths {
		total += w
	}
	return total
}
