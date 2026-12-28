# SourceLook

SourceLook adds Quick Look previews with syntax highlighting to Finder on macOS, for source code that macOS
doesn't preview itself:

| Group                   | Languages |
| ----------------------- | --------- |
| Systems                 | Crystal (`.cr`), D (`.d`, `.di`), Go (`.go`), Nim (`.nim`, `.nims`, `.nimble`), Rust (`.rs`), Zig (`.zig`) |
| Applications            | C# (`.cs`), Dart (`.dart`), Groovy (`.groovy`, `.gradle`), Julia (`.jl`), Kotlin (`.kt`, `.kts`), Lua (`.lua`), Scala (`.scala`, `.sbt`) |
| Functional              | Clojure (`.clj`, `.cljs`, `.cljc`), Elixir (`.ex`, `.exs`), Erlang (`.erl`, `.hrl`), Haskell (`.hs`), OCaml (`.ml`, `.mli`), Scheme (`.scm`, `.ss`, `.sld`) |
| Web                     | CSS (`.css`), JSX (`.jsx`), Sass (`.sass`, `.scss`), Svelte (`.svelte`), Vue (`.vue`) |
| Scripts and builds      | Batch (`.bat`, `.cmd`), CMake (`.cmake`), PowerShell (`.ps1`, `.psm1`) |
| Documents               | BibTeX (`.bib`), TeX (`.tex`) |
| Config and schemas      | GraphQL (`.graphql`, `.graphqls`, `.gql`), HCL (`.hcl`), INI (`.ini`), JSON with comments (`.jsonc`, `.json5`), Nix (`.nix`), Protocol Buffers (`.proto`), Terraform (`.tf`, `.tfvars`), TOML (`.toml`), YAML (`.yaml`, `.yml`) |
| Hardware and shaders    | HLSL (`.hlsl`, `.hlsli`, `.fx`, `.fxh`), SystemVerilog (`.sv`, `.svh`), VHDL (`.vhd`, `.vhdl`), WGSL (`.wgsl`) |
| Assembly and retro      | Assembly (`.asm`), CHIP-8 assembly (`.c8asm`), Z80 assembly (`.z80`), BASIC (`.bas`), COBOL (`.cob`, `.cbl`, `.cpy`) |

Files that macOS already previews, such as C, Python, and Swift, keep their built-in preview.

- Previews follow light and dark mode.
- `.asm` files are highlighted for the processor that their instructions clearly match: 6502, 8051, 68000, ARM, AVR,
  CHIP-8, Game Boy, MIPS, PIC, RISC-V, x86, or Z80. This includes disassembly listings with addresses and machine
  code. Otherwise only the comments are highlighted.
- Files over 512 KB, and files that take more than 2 seconds to highlight, are shown as plain text. Only the
  first 2 MB of a file is shown.
- Text can't be selected, because Quick Look doesn't allow it. To copy text or zoom, open SourceLook from
  `~/Applications` and drop the file on its window.

## Installing

SourceLook is built from source on your Mac. It needs macOS 15 or later, Go, and Xcode or its command line
tools:

```sh
go install samuelks.com/quicklook/cmd/goql@latest
goql install samuelks.com/sourcelook
```

If the shell can't find `goql`, add Go's directory for programs to your `PATH`, which is usually `~/go/bin`.

To update or remove it:

```sh
goql upgrade SourceLook
goql uninstall SourceLook
```

## Settings

To change how previews look, open SourceLook from `~/Applications`, or use `goql`:

```sh
goql settings SourceLook                # show the settings
goql settings SourceLook text-size 14   # change one
```

The window of a file in SourceLook also has them, to change them only for that window.

- `text-size`: `10`, `12`, `14`, `16`, or `20` pixels.
- `wrap`: wrap long lines (`on`), or scroll sideways to see the rest (`off`).
- `line-numbers`: `on` or `off`.

## Troubleshooting

If a file doesn't show a highlighted preview, run `goql doctor FILE` in a copy of this repository. Another app
that previews the same file type can be used instead of SourceLook.

## Developing

SourceLook uses the [quicklook](https://github.com/samuel/go-quicklook) package, and
[Chroma](https://github.com/alecthomas/chroma) for highlighting. The file types are in `quicklook.json` and their
languages in `main.go`.

```sh
go test ./...
go test . -update                # rewrite the expected HTML
goql render testdata/sample.go   # save a preview without Quick Look
goql install                     # build and install this copy
```

## License

[MIT](LICENSE)
