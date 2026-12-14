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

func TestAccountLabel(t *testing.T) {
	ids := []string{"2547", "2715", "2745"}
	cases := []struct {
		name  string
		order []string
		id    string
		want  string
	}{
		{"无意志原序首位", nil, "2547", "account #1"},
		{"意志序第二位", []string{"2715", "2547"}, "2547", "account #2"},
		{"未列出附后", []string{"2745"}, "2715", "account #3"},
		{"不在池中", []string{"2715"}, "9999", "account #0"},
		{"空列表", nil, "2547", "account #0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lst := ids
			if tc.name == "空列表" {
				lst = nil
			}
			if got := AccountLabel(tc.order, lst, tc.id); got != tc.want {
				t.Fatalf("AccountLabel(%v,%v,%q)=%q want %q", tc.order, lst, tc.id, got, tc.want)
			}
		})
	}
}
