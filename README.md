# go-jsonfmt

一段压缩成单行的 JSON 想还原缩进，手动折行能折到怀疑人生。

格式化或压缩 JSON。默认美化（缩进 2 空格），`-c` 压成单行。从标准输入或文件读，输出到标准输出。

## 安装

```bash
go build -o go-jsonfmt.exe
```

## 用法

```bash
echo '{"a":1}' | go-jsonfmt
cat data.json | go-jsonfmt -c
go-jsonfmt -f data.json
```

## 说明

零依赖纯 Go。非法 JSON 会直接报错退出，方便接在管道里做校验。
