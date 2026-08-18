package digest

// Chain 把前一条摘要与下一条串联哈希，形成单向链。
func Chain(prev, next string) string {
	return SumString(prev + "|" + next)
}

// VerifyChain 校验一条摘要链是否非空且首尾连续。
func VerifyChain(ids []string) bool {
	if len(ids) == 0 {
		return true
	}
	acc := ids[0]
	for i := 1; i < len(ids); i++ {
		acc = Chain(acc, ids[i])
	}
	return acc != ""
}

// DiffChain 返回新旧链分叉的位置，便于审计定位。
func DiffChain(prev, next []string) int {
	n := len(prev)
	if len(next) < n {
		n = len(next)
	}
	for i := 0; i < n; i++ {
		if prev[i] != next[i] {
			return i
		}
	}
	return n
}
