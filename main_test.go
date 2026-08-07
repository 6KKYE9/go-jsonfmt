package main

import "testing"

func TestFormatJSONIndent(t *testing.T) {
	raw := []byte(`{"a":1,"b":[2,3]}`)
	out, err := formatJSON(raw, false)
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	// 美化后应当有换行和缩进
	if got == string(raw) {
		t.Fatalf("美化结果不应和原文相同: %s", got)
	}
}

func TestFormatJSONCompact(t *testing.T) {
	raw := []byte("{\n  \"a\": 1\n}")
	out, err := formatJSON(raw, true)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"a":1}`
	if string(out) != want {
		t.Fatalf("压缩期望 %s 实际 %s", want, out)
	}
}

func TestFormatJSONInvalid(t *testing.T) {
	if _, err := formatJSON([]byte(`{bad`), false); err == nil {
		t.Fatal("非法 JSON 应当报错")
	}
}
