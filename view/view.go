package view

import "github.com/Bz-Lxt/edgecache/types"

// Page 是运维页一屏的统一容器，含标题、条目与可选分页信息。
type Page struct {
	Title   string        `json:"title"`
	Items   []types.Summary `json:"items,omitempty"`
	Errors  []types.LayerError `json:"errors,omitempty"`
	Stats   *types.Stats  `json:"stats,omitempty"`
	Offset  int           `json:"offset,omitempty"`
	HasMore bool          `json:"has_more,omitempty"`
}

// NewPage 构造一屏。
func NewPage(title string) Page { return Page{Title: title} }

// WithItems 挂上条目摘要。
func (p Page) WithItems(items []types.Summary) Page {
	p.Items = items
	return p
}

// WithErrors 挂上最近错误。
func (p Page) WithErrors(errs []types.LayerError) Page {
	p.Errors = errs
	return p
}

// WithStats 挂上统计。
func (p Page) WithStats(s types.Stats) Page {
	p.Stats = &s
	return p
}

// Paginate 切出从 offset 起、最多 n 条的子页，并标记是否还有后续。
func (p Page) Paginate(offset, n int) Page {
	if offset < 0 {
		offset = 0
	}
	items := p.Items
	if offset >= len(items) {
		p.Items = nil
		p.HasMore = false
		p.Offset = offset
		return p
	}
	end := offset + n
	if end > len(items) {
		end = len(items)
	}
	p.Items = items[offset:end]
	p.HasMore = end < len(items)
	p.Offset = offset
	return p
}

// Count 返回页内条目数。
func (p Page) Count() int {
	if p.Items == nil {
		return 0
	}
	return len(p.Items)
}

// Empty 判断页是否无内容。
func (p Page) Empty() bool {
	return len(p.Items) == 0 && len(p.Errors) == 0 && p.Stats == nil
}

// Head 返回页内第一条条目，无则返回零值与 false。
func (p Page) Head() (types.Summary, bool) {
	if len(p.Items) == 0 {
		return types.Summary{}, false
	}
	return p.Items[0], true
}
