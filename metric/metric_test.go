package metric_test

import (
	"testing"

	"github.com/Bz-Lxt/edgecache/metric"
)

func TestCounters(t *testing.T) {
	c := metric.New()
	c.Add("x", 1)
	c.Add("x", 2)
	c.Add("y", 5)
	if c.Get("x") != 3 || c.Get("y") != 5 {
		t.Fatalf("counts %d %d", c.Get("x"), c.Get("y"))
	}
	snap := c.Snapshot()
	if snap["x"] != 3 {
		t.Fatal("snapshot")
	}
}

func TestRatioPercent(t *testing.T) {
	if metric.Ratio(3, 6) != 0.5 {
		t.Fatal("ratio")
	}
	if metric.Percent(3, 6) != 50 {
		t.Fatal("percent")
	}
	if metric.Percent(0, 0) != 0 {
		t.Fatal("zero percent")
	}
}

func TestHistogram(t *testing.T) {
	h := metric.NewHistogram([]float64{1, 5, 10})
	h.Observe(0.5)
	h.Observe(3)
	h.Observe(7)
	h.Observe(20)
	if h.Total() != 4 {
		t.Fatalf("total %d", h.Total())
	}
	if h.Percentile(100) != 10 {
		t.Fatalf("p100 %v", h.Percentile(100))
	}
}

func TestTopN(t *testing.T) {
	c := metric.New()
	c.Add("a", 1)
	c.Add("b", 3)
	c.Add("c", 2)
	top := metric.TopN(c, 2)
	if len(top) != 2 || top[0].Key != "b" {
		t.Fatalf("top %v", top)
	}
}

func TestGauge(t *testing.T) {
	var g metric.Gauge
	g.Set(10)
	g.Add(5)
	if g.Value() != 15 {
		t.Fatalf("gauge %d", g.Value())
	}
}
