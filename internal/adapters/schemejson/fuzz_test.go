package schemejson

import (
	"os"
	"strings"
	"testing"

	"github.com/leopold1989/indigit-sat/internal/core"
)

func FuzzDecode(f *testing.F) {
	for _, name := range []string{
		"scheme-a.json",
		"scheme-b.json",
		"scheme-6u-dd.json",
		"scheme-6u-am.json",
	} {
		raw, err := os.ReadFile("../../../configs/schemes/" + name)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(raw)
	}
	f.Add([]byte(`{}`))
	f.Add([]byte(`[]`))
	f.Add([]byte(`null`))
	f.Add([]byte(``))
	f.Add([]byte(`{"schema":"indigit-sat.scheme/v0"}`))
	f.Add([]byte(`{"schema":1,"id":true}`))
	f.Add([]byte(`{"orbit":{"altitude_m":{"value":"bad","unit":"m","source":"assumed"}}}`))
	f.Add([]byte(`{"orbit":{"altitude_m":{"value":1e309,"unit":"m","source":"assumed"}}}`))
	f.Add([]byte(`{"orbit":{"altitude_m":{"value":-1,"unit":"m","source":"assumed"}}}`))
	f.Add([]byte(`{"orbit":{"altitude_m":{"value":0,"unit":"km","source":"assumed"}}}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		s, err := Decode(data)
		if err != nil {
			if strings.TrimSpace(err.Error()) == "" {
				t.Fatal("非法输入应返回可读错误")
			}
			return
		}
		if err := core.Validate(s); err != nil {
			t.Fatalf("Decode 成功后方案应通过校验: %v", err)
		}
	})
}

func TestDecodeRejectsEmptyObjectWithReadableError(t *testing.T) {
	_, err := Decode([]byte(`{}`))
	if err == nil {
		t.Fatal("空对象应被拒绝")
	}
	if strings.TrimSpace(err.Error()) == "" {
		t.Fatal("拒绝空对象时应返回可读错误")
	}
}
