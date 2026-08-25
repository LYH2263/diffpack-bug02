package diffpack_test

import (
	"context"
	"testing"
)

func TestBug02_ListJobsIsolate(t *testing.T) {
	p := newPacker(t)
	_, _ = p.BuildDelta(context.Background(), "alpha", []byte("a"), []byte("b"))
	jobs := p.ListJobs()
	if len(jobs) == 0 {
		t.Fatal("no jobs")
	}
	jobs[0].ID = "mutated"
	jobs2 := p.ListJobs()
	if jobs2[0].ID == "mutated" {
		t.Fatal("list alias")
	}
}
