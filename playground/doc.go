// Package playground 表示「实验沙盒」目录。已含示例子包 **directmap**（直接映射缓存），
// 可参考其 `Register()` 与 `cmd/cachelab` 中的调用方式。
// 请在本目录下**再建子目录**（例如 mylru、lab01），
// 在子包中实现 cache.Cache。
//
// 推荐与 examples 一致：在子包中提供显式注册函数，例如：
//
//	func Register() {
//		bench.RegisterIntCache("mylru", func(cap int, seed int64) cache.Cache[int64, struct{}] {
//			return New(cap)
//		})
//	}
//
// 然后在 cmd/cachelab/main.go 里、在 examples.RegisterAll() 之后调用：
//
//	mylru.Register()
//
// 请勿把个人实验代码放进 examples/，那里只保留仓库自带的教学对照实现。
package playground
