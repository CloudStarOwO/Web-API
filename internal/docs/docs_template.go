package docs

import (
	_ "embed"
)

//go:embed docs.html
var DocsHTMLTemplate string

// ScalarHTMLTemplate 保持向后兼容别名
var ScalarHTMLTemplate = DocsHTMLTemplate

