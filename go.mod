module github.com/gotoailab/htmlsense

go 1.21

require (
	github.com/antchfx/htmlquery v1.3.0
	github.com/gotoailab/llmhub v0.0.0-20251116030006-2b3cbb9c8b63
	golang.org/x/net v0.17.0
)

require (
	github.com/antchfx/xpath v1.2.3 // indirect
	github.com/golang/groupcache v0.0.0-20210331224755-41bb18bfe9da // indirect
	github.com/sashabaranov/go-openai v1.20.4 // indirect
	golang.org/x/text v0.13.0 // indirect
)

// 如果 llmhub 库不在公共仓库中，可以使用 replace 指令指向本地路径：
// replace github.com/gotoailab/llmhub => ../llmhub
