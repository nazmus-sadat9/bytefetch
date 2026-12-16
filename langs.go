package main

var langs = map[string]string{
	".js":    "Javascript",
	".jsx":   "Javascript",
	".mjs":   "Javascript",
	".cjs":   "Javascript",
	".ts":    "Typescript",
	".tsx":   "Typescript",
	".py":    "Python",
	".rs":    "Rust",
	".c":     "C",
	".h":     "C",
	".cpp":   "C++",
	".cc":    "C++",
	".cxx":   "C++",
	".hpp":   "C++",
	".sh":    "Bash",
	".kt":    "Kotlin",
	".html":  "Html",
	".css":   "Css",
	".lua":   "Lua",
	".cs":    "C#",
	".java":  "Java",
	".php":   "Php",
	".go":    "Go",
	".rb":    "Ruby",
	".swift": "Swift",
	".toml":  "Markdown",
	".yaml":  "Markdown",
	".md":    "Markdown",
	".json":  "JSON",
}

var skipDirs = map[string]bool{
	"node_modules": true,
	".git":         true,
	".next":         true,
}
