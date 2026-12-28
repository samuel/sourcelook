// Command sourcelook is a Quick Look extension that shows source code with syntax highlighting.
package main

import (
	"samuelks.com/quicklook"
)

// languages maps content types to languages. It has the same types as quicklook.json.
var languages = map[string]language{
	"com.descolada.sourcelook.assembly":      {name: "Assembly", detect: detectAssembly},
	"com.descolada.sourcelook.basic":         {name: "BASIC", lexer: "QBasic"},
	"com.descolada.sourcelook.chip8":         chip8,
	"com.descolada.sourcelook.clojure":       {name: "Clojure", lexer: "Clojure"},
	"com.descolada.sourcelook.cobol":         {name: "COBOL", lexer: "COBOL"},
	"com.descolada.sourcelook.crystal":       {name: "Crystal", lexer: "Crystal"},
	"com.descolada.sourcelook.d":             {name: "D", lexer: "D"},
	"com.descolada.sourcelook.dart":          {name: "Dart", lexer: "Dart"},
	"com.descolada.sourcelook.elixir":        {name: "Elixir", lexer: "Elixir"},
	"com.descolada.sourcelook.erlang":        {name: "Erlang", lexer: "Erlang"},
	"com.descolada.sourcelook.go":            {name: "Go", lexer: "Go"},
	"com.descolada.sourcelook.graphql":       {name: "GraphQL", lexer: "GraphQL"},
	"com.descolada.sourcelook.haskell":       {name: "Haskell", lexer: "Haskell"},
	"com.descolada.sourcelook.hcl":           {name: "HCL", lexer: "HCL"},
	"com.descolada.sourcelook.hlsl":          {name: "HLSL", lexer: "HLSL"},
	"com.descolada.sourcelook.julia":         {name: "Julia", lexer: "Julia"},
	"com.descolada.sourcelook.kotlin":        {name: "Kotlin", lexer: "Kotlin"},
	"com.descolada.sourcelook.lua":           {name: "Lua", lexer: "Lua"},
	"com.descolada.sourcelook.nim":           {name: "Nim", lexer: "Nim"},
	"com.descolada.sourcelook.nix":           {name: "Nix", lexer: "Nix"},
	"com.descolada.sourcelook.ocaml":         {name: "OCaml", lexer: "OCaml"},
	"com.descolada.sourcelook.protobuf":      {name: "Protocol Buffers", lexer: "Protocol Buffer"},
	"com.descolada.sourcelook.rust":          {name: "Rust", lexer: "Rust"},
	"com.descolada.sourcelook.scala":         {name: "Scala", lexer: "Scala"},
	"com.descolada.sourcelook.scheme":        {name: "Scheme", lexer: "Scheme"},
	"com.descolada.sourcelook.systemverilog": {name: "SystemVerilog", lexer: "systemverilog"},
	"com.descolada.sourcelook.terraform":     {name: "Terraform", lexer: "Terraform"},
	"com.descolada.sourcelook.toml":          {name: "TOML", lexer: "TOML"},
	"com.descolada.sourcelook.vhdl":          {name: "VHDL", lexer: "VHDL"},
	"com.descolada.sourcelook.wgsl":          {name: "WGSL", lexer: "WebGPU Shading Language"},
	"com.descolada.sourcelook.zig":           {name: "Zig", lexer: "Zig"},
	"com.descolada.sourcelook.z80":           z80,

	// Files get these types instead when another app, such as Xcode, declares them.
	"com.microsoft.hlsl":     {name: "HLSL", lexer: "HLSL"},
	"org.lua.lua":            {name: "Lua", lexer: "Lua"},
	"public.protobuf-source": {name: "Protocol Buffers", lexer: "Protocol Buffer"},
	"public.toml":            {name: "TOML", detect: detectConfig},
}

var (
	textSize    = quicklook.ChoiceSetting("text-size", "Text size", "12", "10", "12", "14", "16", "20")
	wrapLines   = quicklook.SwitchSetting("wrap", "Wrap long lines", true)
	lineNumbers = quicklook.SwitchSetting("line-numbers", "Show line numbers", true)
)

func init() {
	// Only the start of a large file is read.
	quicklook.SetLimits(quicklook.Limits{FileSize: -1})
	for contentType := range languages {
		quicklook.Handle(contentType, quicklook.Handler{Preview: preview})
	}
}

func main() {
	quicklook.Main()
}
