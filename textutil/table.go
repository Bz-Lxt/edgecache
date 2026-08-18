package textutil

import (
	"strconv"
	"strings"
)

// Table 是面向运维摘要的纯文本表格，按列对齐渲染，不依赖 HTML。
type Table struct {
	header []string
	rows   [][]string
	max    []int
}

// NewTable 构造一个空表。
func NewTable() *Table { return &Table{} }

// Header 设置表头并初始化各列宽度。
func (t *Table) Header(cols ...string) *Table {
	t.header = append([]string{}, cols...)
	t.max = make([]int, len(t.header))
	for i, c := range t.header {
		if len(c) > t.max[i] {
			t.max[i] = len(c)
		}
	}
	return t
}

// Row 追加一行，列数不足补空串，超出截断。
func (t *Table) Row(cols ...string) *Table {
	row := make([]string, len(t.header))
	for i := range row {
		if i < len(cols) {
			row[i] = cols[i]
		}
		if len(row[i]) > t.max[i] {
			t.max[i] = len(row[i])
		}
	}
	t.rows = append(t.rows, row)
	return t
}

// Rows 追加多行。
func (t *Table) Rows(lines [][]string) *Table {
	for _, r := range lines {
		t.Row(r...)
	}
	return t
}

// Render 渲染成带分隔线的文本，列间用两空格分隔，表头下加一行短横线。
func (t *Table) Render() string {
	var b strings.Builder
	if len(t.header) > 0 {
		b.WriteString(t.formatRow(t.header))
		b.WriteByte('\n')
		b.WriteString(t.separator())
		b.WriteByte('\n')
	}
	for _, r := range t.rows {
		b.WriteString(t.formatRow(r))
		b.WriteByte('\n')
	}
	return b.String()
}

// formatRow 把一行按列宽左对齐拼起来，列间两个空格。
func (t *Table) formatRow(cols []string) string {
	parts := make([]string, len(cols))
	for i, c := range cols {
		w := 0
		if i < len(t.max) {
			w = t.max[i]
		}
		parts[i] = padRight(c, w)
	}
	return strings.Join(parts, "  ")
}

// separator 画一条与表头等宽的短横线分隔。
func (t *Table) separator() string {
	var total int
	for _, w := range t.max {
		total += w + 2
	}
	if total < 2 {
		total = 2
	}
	return strings.Repeat("-", total-2)
}

// padRight 右补空格到 n；串更长则原样返回。
func padRight(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}

// RepeatRow 把同一列值重复 n 次成一行，便于生成占位表。
func RepeatRow(s string, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = s
	}
	return out
}

// IntRow 把整数切片转成字符串行，便于把命中数等指标灌进表。
func IntRow(vals []int64) []string {
	out := make([]string, len(vals))
	for i, v := range vals {
		out[i] = strconv.FormatInt(v, 10)
	}
	return out
}

// CountRows 返回已追加的行数（不含表头）。
func (t *Table) CountRows() int { return len(t.rows) }

// Cols 返回列数。
func (t *Table) Cols() int { return len(t.header) }
