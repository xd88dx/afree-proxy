package reqlog

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// ReadBodyBounded 是网关三端点入口的请求体限幅原语（2026-12-14 审计）。
// 限幅口径 = gwconfig.MaxRequestBodyBytes（MAX_BODY_MB，默认 32MB）：
// 超限必须命中 ErrBodyTooLarge 哨兵，供端点改判 413。
func TestReadBodyBoundedPassesSmallBody(t *testing.T) {
	b, err := ReadBodyBounded(strings.NewReader(`{"model":"glm-5.2"}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"model":"glm-5.2"}` {
		t.Fatalf("body=%q", b)
	}
}

func TestReadBodyBoundedRejectsOversize(t *testing.T) {
	// 32MB+1 的输入：构造一个刚好越界的体，只验证哨兵命中、不回传字节。
	big := bytes.Repeat([]byte("a"), (32<<20)+1)
	_, err := ReadBodyBounded(bytes.NewReader(big))
	if !errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("err=%v, want ErrBodyTooLarge", err)
	}
}

func TestReadBodyBoundedEmpty(t *testing.T) {
	b, err := ReadBodyBounded(strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != 0 {
		t.Fatalf("len=%d", len(b))
	}
}
