package event

// FilterKind 过滤出指定 kind 的事件。
func FilterKind(evs []Event, kind string) []Event {
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if ev.Kind == kind {
			out = append(out, ev)
		}
	}
	return out
}

// FilterKey 过滤出指定 key 的事件。
func FilterKey(evs []Event, key string) []Event {
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if ev.Key == key {
			out = append(out, ev)
		}
	}
	return out
}

// Recent 返回最近 n 条事件。
func Recent(evs []Event, n int) []Event {
	if n <= 0 || len(evs) == 0 {
		return nil
	}
	if n >= len(evs) {
		out := make([]Event, len(evs))
		copy(out, evs)
		return out
	}
	start := len(evs) - n
	out := make([]Event, n)
	copy(out, evs[start:])
	return out
}
