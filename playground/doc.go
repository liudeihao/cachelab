// Package playground 表示「实验沙盒」目录：请在本目录下**再建子目录**（例如 mylru、lab01），
// 在子包中实现 cache.Cache，并在 init 里调用 bench.RegisterIntCache("名字", provider)。
//
// 然后在 cmd/cachelab/main.go 增加一行空白导入，例如：
//
//	_ "github.com/cachespec/cachelab/playground/mylru"
//
// 即可用 -cache 名字在 CLI 里跑你的实现。请勿把个人实验代码放进 examples/，
// 那里只保留仓库自带的教学对照实现。
package playground
