package kit

import "testing"

func TestRankIDs(t *testing.T) {
	ids := []string{"2547", "2715", "2745"}
	cases := []struct {
		name  string
		order []string
		want  []string
	}{
		{"无意志保持原序", nil, []string{"2547", "2715", "2745"}},
		{"全量意志", []string{"2715", "2745", "2547"}, []string{"2715", "2745", "2547"}},
		{"部分意志其余附后", []string{"2745"}, []string{"2745", "2547", "2715"}},
		{"意志含已删账号忽略", []string{"9999", "2715"}, []string{"2715", "2547", "2745"}},
		{"意志重复取首次", []string{"2745", "2715", "2745"}, []string{"2745", "2715", "2547"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := RankIDs(tc.order, ids)
			if len(got) != len(tc.want) {
				t.Fatalf("len=%d want %d (%v)", len(got), len(tc.want), got)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("got %v want %v", got, tc.want)
				}
			}
		})
	}
	// 入参不被改写
	if ids[0] != "2547" || ids[1] != "2715" || ids[2] != "2745" {
		t.Fatalf("input mutated: %v", ids)
	}
}
