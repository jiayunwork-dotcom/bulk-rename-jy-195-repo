# bulk-rename 示例

本目录是 `bulk-rename` 的样例输入。目录里的文件都是占位空文件，可放心用来试跑。

## 试跑（默认 dry-run，只打印、不改名）

```bash
go run . -dir example -lower -replace-from " " -replace-to "_"
```

预期把：

```
Holiday Photo (1).jpg  ->  holiday_photo_(1).jpg
Holiday Photo (2).jpg  ->  holiday_photo_(2).jpg
Report FINAL.pdf       ->  report_final.pdf
SAMPLE001.JPG          ->  sample001.jpg
```

> 注意：在大小写不敏感的 macOS 文件系统上，`README.md` 与 `readme.md`
> 被视为同一文件，因此把 `README.md` 全部转小写会被工具识别为"目标已存在"而跳过——
> 这是故意的安全保护，避免覆盖。其余文件不受影响。

## 真正执行（加 -apply）

```bash
go run . -dir example -lower -replace-from " " -replace-to "_" -apply
```

## 加序号前缀

```bash
go run . -dir example -number -start 1 -apply
# 01Holiday Photo (1).jpg  ...  04SAMPLE001.JPG
```

> 默认始终 dry-run；只有显式传 `-apply` 才会真的改文件名。
> 若两个文件映射到同一目标名，会自动跳过并报告，不会互相覆盖。
