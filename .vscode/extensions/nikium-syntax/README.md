# Nikium Syntax Highlighting for VS Code

This extension provides rich, accurate syntax highlighting for the **Nikium** programming language, bringing support for control flows, memory pointers, time-benchmarking syntax, and core data types to Visual Studio Code.

## Features

- **Keywords & Control Flow**: Highlights control structures (`if`, `else`, `while`, `for`, `return`, `break`, `continue`, `load`, `print`).
- **Time Benchmarking**: Native support for profiling keywords (`time`, `now`, `datetime`).
- **Memory Pointer Operations**: Highlights custom allocation operators (`new`, `struct`, `->`, `*`).
- **Data Types**: Highlights static types (`i64`, `bool`, `int`, `string`).
- **Literal Constants**: Highlights Booleans (`true`, `false`) and nulls (`null`, `NULL`).
- **Builtins**: Distinct coloring for string/numeric/array constants.

## Installation

1. Copy the `nikium-syntax` extension directory to your local VS Code extensions folder:
   - **Linux/macOS**: `~/.vscode/extensions/`
   - **Windows**: `%USERPROFILE%\.vscode\extensions\`
2. Restart VS Code.
3. Open any `.nik` file to see syntax highlighting.
