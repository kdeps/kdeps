# The llamafile loader for a Mac with an Apple chip

A llamafile on a Mac with an Apple chip starts through a small loader, `ape`.
The llamafile has the C source of the loader and compiles it with `cc` the
first time. A Mac without the Command Line Tools of Apple has no compiler, so
kdeps brings the loader ready-made and uses it there. See
`pkg/executor/llm/apple_loader.go`.

| File | What it is |
| :--- | :--- |
| `src/ape-m1.c` | The source, byte for byte as the llamafiles of version 0.9.2 and 0.10.7 have it. From [Cosmopolitan](https://github.com/jart/cosmopolitan), ISC license. |
| `ape-macos-arm64` | The loader, compiled from that source for macOS 11 or newer. The linker gives it an ad-hoc signature, which macOS needs on this chip. Only the macOS arm64 build of kdeps contains it. |

Build it again on a Mac with Xcode:

```bash
mkdir -p out
clang -w -O -mmacosx-version-min=11.0 -arch arm64 -o out/ape src/ape-m1.c
shasum -a 256 out/ape
```

Apple clang 21.0.0 (clang-2100.1.1.101) gives
`95d91e7c943e43a7f8cdd66be63795bcadca4193de33513067dc54ef707e61e1`. Keep the
name `ape`: the linker writes it in the signature. Another clang gives another
sum. After an update, change the sum in `apple_loader_internal_test.go` too.
