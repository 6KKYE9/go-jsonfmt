// go-jsonfmt 格式化或压缩 JSON：默认美化（缩进 2 空格），-c 压缩成单行。
// 从标准输入或文件读取，输出到标准输出。
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

// formatJSON 把原始 JSON 美化成缩进两格，或压缩成单行。
func formatJSON(raw []byte, compress bool) ([]byte, error) {
	var buf bytes.Buffer
	if compress {
		if err := json.Compact(&buf, raw); err != nil {
			return nil, err
		}
	} else {
		if err := json.Indent(&buf, raw, "", "  "); err != nil {
			return nil, err
		}
	}
	return buf.Bytes(), nil
}

func main() {
	compress := flag.Bool("c", false, "压缩为单行")
	file := flag.String("f", "", "输入文件，缺省读标准输入")
	flag.Parse()

	var r io.Reader = os.Stdin
	if *file != "" {
		f, err := os.Open(*file)
		if err != nil {
			fmt.Fprintln(os.Stderr, "错误:", err)
			os.Exit(1)
		}
		defer f.Close()
		r = f
	}

	raw, err := io.ReadAll(r)
	if err != nil {
		fmt.Fprintln(os.Stderr, "读取失败:", err)
		os.Exit(1)
	}

	out, err := formatJSON(raw, *compress)
	if err != nil {
		fmt.Fprintln(os.Stderr, "不是合法 JSON:", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}
