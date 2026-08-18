package clock

import (
	"sync"
	"time"
)

// Offset 是北京时间相对 UTC 的固定偏移：东八区。
const Offset = 8 * time.Hour

// Clock 抽象业务时钟，便于在测试里注入可控时间。
type Clock interface {
	Now() time.Time
}

// Beijing 是默认的生产时钟，返回截断到秒的北京时间。
type Beijing struct{}

func (Beijing) Now() time.Time {
	return time.Now().In(time.FixedZone("CST", int(Offset.Seconds()))).Truncate(time.Second)
}

// Fixed 返回一个恒定时间，用于单次断言。
type Fixed struct {
	T time.Time
}

func (f Fixed) Now() time.Time { return f.T }

// Step 是可推进的测试时钟，每次 Now 自增固定步长，保证确定性。
type Step struct {
	mu   sync.Mutex
	next time.Time
	step time.Duration
}

// NewStep 构造一个从 start 开始、每调用前进 step 的时钟。
func NewStep(start time.Time, step time.Duration) *Step {
	if step <= 0 {
		step = time.Second
	}
	if start.IsZero() {
		start = time.Unix(1_700_000_000, 0).In(time.FixedZone("CST", int(Offset.Seconds())))
	}
	return &Step{next: start, step: step}
}

func (s *Step) Now() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.next
	s.next = s.next.Add(s.step)
	return cur
}

// Advance 在测试里手动把时钟往前推 d，返回推进后的当前时间。
func (s *Step) Advance(d time.Duration) time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next = s.next.Add(d)
	return s.next
}
