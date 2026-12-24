package keypool

import "testing"

func TestSortByHealthDeprioritizesFailed(t *testing.T) {
	RecordFail("t1", "bad")
	RecordFail("t1", "bad")
	RecordFail("t1", "mid")
	c := []string{"bad", "good", "mid"}
	SortByHealth("t1", c)
	if c[0] != "good" || c[1] != "mid" || c[2] != "bad" {
		t.Fatalf("order=%v", c)
	}
	RecordSuccess("t1", "bad")
	c = []string{"bad", "mid"}
	SortByHealth("t1", c)
	if c[0] != "bad" {
		t.Fatalf("after success order=%v", c)
	}
	// scope isolation
	c = []string{"bad", "good"}
	SortByHealth("other-scope", c)
	if c[0] != "bad" {
		t.Fatalf("scope leak order=%v", c)
	}
}
