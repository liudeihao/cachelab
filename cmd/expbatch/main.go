package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// specFile 描述一批实验；每项 Args 会原样传给 cachelab（通常含 -json）。
type specFile struct {
	Runs []runSpec `json:"runs"`
}

type runSpec struct {
	Name string   `json:"name"`
	Args []string `json:"args"`
}

type summaryRow struct {
	Name    string   `json:"name"`
	Args    []string `json:"args"`
	OK      bool     `json:"ok"`
	Error   string   `json:"error,omitempty"`
	OutFile string   `json:"outFile"`
	Elapsed string   `json:"elapsed"`
}

func main() {
	config := flag.String("config", "experiments/default.json", "实验列表 JSON 路径")
	bin := flag.String("bin", "", "cachelab 可执行文件；空则自动查找 bin/cachelab*")
	outDir := flag.String("out", "results", "结果输出目录")
	chdir := flag.String("C", ".", "工作目录（一般为仓库根）")
	flag.Parse()

	if err := os.Chdir(*chdir); err != nil {
		fmt.Fprintf(os.Stderr, "expbatch: 切换目录 %q: %v\n", *chdir, err)
		os.Exit(1)
	}

	binary, err := resolveBinary(*bin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	data, err := os.ReadFile(*config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "expbatch: 读取配置: %v\n", err)
		os.Exit(1)
	}
	var spec specFile
	if err := json.Unmarshal(data, &spec); err != nil {
		fmt.Fprintf(os.Stderr, "expbatch: 解析 JSON: %v\n", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "expbatch: 创建目录: %v\n", err)
		os.Exit(1)
	}

	var summary []summaryRow
	anyFail := false

	for i, r := range spec.Runs {
		name := r.Name
		if name == "" {
			name = fmt.Sprintf("run-%03d", i)
		}
		safe := sanitizeFileName(name)
		outPath := filepath.Join(*outDir, safe+".json")

		t0 := time.Now()
		cmd := commandForBinary(binary, r.Args...)
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		elapsed := time.Since(t0)

		row := summaryRow{
			Name:    name,
			Args:    append([]string(nil), r.Args...),
			OutFile: outPath,
			Elapsed: elapsed.String(),
		}
		if err != nil {
			row.OK = false
			row.Error = err.Error()
			anyFail = true
			_ = os.WriteFile(outPath+".partial.txt", out, 0o644)
			fmt.Fprintf(os.Stderr, "expbatch: [%s] 失败: %v\n", name, err)
		} else {
			row.OK = true
			if werr := os.WriteFile(outPath, out, 0o644); werr != nil {
				row.OK = false
				row.Error = werr.Error()
				anyFail = true
				fmt.Fprintf(os.Stderr, "expbatch: [%s] 写入结果: %v\n", name, werr)
			} else {
				fmt.Fprintf(os.Stderr, "expbatch: [%s] -> %s (%s)\n", name, outPath, elapsed)
			}
		}
		summary = append(summary, row)
	}

	sumPath := filepath.Join(*outDir, "summary.json")
	sumData, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "expbatch: summary: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(sumPath, sumData, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "expbatch: 写入 summary: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "expbatch: 摘要: %s\n", sumPath)
	if anyFail {
		os.Exit(1)
	}
}

func resolveBinary(explicit string) (string, error) {
	if explicit != "" {
		if st, err := os.Stat(explicit); err == nil && !st.IsDir() {
			abs, err := filepath.Abs(explicit)
			if err != nil {
				return "", err
			}
			return normalizeWindowsExe(abs), nil
		}
		withExe := explicit + ".exe"
		if st, err := os.Stat(withExe); err == nil && !st.IsDir() {
			abs, err := filepath.Abs(withExe)
			return abs, err
		}
		return "", fmt.Errorf("expbatch: 未找到 -bin 指定路径 %q", explicit)
	}
	candidates := []string{
		filepath.Join("bin", "cachelab.exe"),
		filepath.Join("bin", "cachelab"),
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			abs, err := filepath.Abs(c)
			if err != nil {
				return "", err
			}
			return normalizeWindowsExe(abs), nil
		}
	}
	return "", fmt.Errorf("expbatch: 未找到 cachelab；请先执行 make build 或 go build -o bin/cachelab ./cmd/cachelab，再用 -bin 指定")
}

// normalizeWindowsExe：Windows 下 exec 需要 .exe；go build -o bin/cachelab 往往生成 bin\cachelab.exe。
func normalizeWindowsExe(abs string) string {
	if runtime.GOOS != "windows" {
		return abs
	}
	lower := strings.ToLower(abs)
	if strings.HasSuffix(lower, ".exe") {
		return abs
	}
	with := abs + ".exe"
	if st, err := os.Stat(with); err == nil && !st.IsDir() {
		return with
	}
	return abs
}

// commandForBinary：Windows 上 `go build -o bin/cachelab` 可能得到无 .exe 后缀的 PE，os/exec 往往无法直接启动；
// 此时回退为在仓库根执行 `go run ./cmd/cachelab`（当前工作目录已由 -C 设为根目录）。
func commandForBinary(binary string, args ...string) *exec.Cmd {
	if useGoRunFallback(binary) {
		return exec.Command("go", append([]string{"run", "./cmd/cachelab"}, args...)...)
	}
	return exec.Command(binary, args...)
}

func useGoRunFallback(binary string) bool {
	if runtime.GOOS != "windows" {
		return false
	}
	lower := strings.ToLower(binary)
	if strings.HasSuffix(lower, ".exe") {
		return false
	}
	st, err := os.Stat(binary)
	if err != nil || st.IsDir() {
		return false
	}
	if _, err := os.Stat(binary + ".exe"); err == nil {
		return false
	}
	return true
}

func sanitizeFileName(s string) string {
	s = strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			return '_'
		default:
			return r
		}
	}, s)
	if strings.TrimSpace(s) == "" {
		return "unnamed"
	}
	return s
}
