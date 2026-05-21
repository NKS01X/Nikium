# Nikium Language Examples

This directory contains comprehensive, well-documented examples showcasing the capabilities, syntax, and features of the Nikium programming language.

## Examples Index

1.  **[01_basics.nik](01_basics.nik)**
    *   Dynamic type inference and variable declaration (`x = 10;`).
    *   Static type guarantees (`y:i64 = 20;`).
    *   Basic arithmetic and bitwise shift operators.
    *   Fast-increment operator (`++x`).
    *   Logical short-circuit operations.

2.  **[02_control_flow.nik](02_control_flow.nik)**
    *   Conditional statement execution (`if`/`else`).
    *   While loops with support for `break` and `continue`.
    *   Scope-localized `for` loops where variables are garbage-collected at loop termination.

3.  **[03_data_structures.nik](03_data_structures.nik)**
    *   Array creation, indexing, length checking, and element appending.
    *   Hash map operations including setting, deleting, key existence checks, and key/value list extraction.

4.  **[04_functions_generics.nik](04_functions_generics.nik)**
    *   Standard first-class function definitions.
    *   Lexical environment closures.
    *   C++-style generic function templates and generic calls.

5.  **[05_memory_management.nik](05_memory_management.nik)**
    *   Struct declarations with constructors and destructors.
    *   Stack-allocated struct lifecycle management.
    *   Heap-allocated struct lifecycle management (`new`, `->`, and `free()`).
    *   Direct arena-level memory allocation (`mem_alloc`, `mem_free`, `mem_read`, `mem_write`, `mem_stats`).

6.  **[06_concurrency.nik](06_concurrency.nik)**
    *   Asynchronous background task execution (`spawn`).
    *   Thread synchronization and result retrieval (`await`).

7.  **[07_io_system.nik](07_io_system.nik)**
    *   File management operations (`file_write`, `file_read`, `file_append`, `file_exists`, `file_delete`).
    *   Execution of shell commands (`build`).

8.  **[08_network.nik](08_network.nik)**
    *   HTTP status checks and remote requests (`net_status`, `net_get`).

9.  **[09_stdlib_demo.nik](09_stdlib_demo.nik)**
    *   Module importing using the `load` mechanism.
    *   Showcases the math, stringutils, arrayutils, time keywords, and multi-containers (MultiMap, MultiSet).

## How to Run

To execute any of these example files, run the `nikium` interpreter binary passing the path of the file as an argument:

```bash
./nikium examples/01_basics.nik
```
