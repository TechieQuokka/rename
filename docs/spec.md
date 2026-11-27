# rename — Specification (v1.0.0)

Batch-rename files inside a directory or a zip archive using a printf-style pattern.

## 1. CLI

```
rename <path> [-p|--pattern 'pattern'] [-t|--type type] [--all] [--apply]
rename -h | --help [pattern|type]
```

| Option | Description |
|---|---|
| `<path>` | Directory or `.zip` archive |
| `-p, --pattern` | Rename pattern. Default: `%0Nd` where N = digit count of the max sequence value |
| `-t, --type` | Target file type. Default: majority type, ties resolved by priority |
| `--all` | Show every entry in preview (default: abbreviated) |
| `--apply` | Apply changes. Default: preview only |
| `-h, --help [topic]` | Overview, or topic help (`pattern`, `type`) with examples |

- `--help` treats the next argument as a topic **only if** it is a known topic; otherwise the overview is shown.
- Patterns must be single-quoted in the shell (`$` expansion).

## 2. Targets

- **Directory** and **zip** are supported.
- **Non-recursive**: only top-level files are processed. Directories are never renamed.
- **Zip with no top-level files** (e.g. everything under one folder): abort with
  `no files at top level (nested folders are not supported; extract first)`.

### Always excluded (not counted, not shown)
- Names starting with `.`
- `Thumbs.db`, `desktop.ini`
- Entries under `__MACOSX/`

## 3. Grouping

Files are grouped by type from their extension (case-insensitive).

| Priority | Type | Extensions |
|---|---|---|
| 1 | image | jpg jpeg png gif webp bmp tiff heic avif |
| 2 | video | mp4 mkv avi mov wmv webm flv m4v |
| 3 | audio | mp3 flac wav aac ogg m4a opus |
| 4 | subtitle | srt ass ssa vtt smi sub |
| 5 | pdf | pdf |
| 6 | ebook | epub mobi azw3 cbz cbr |
| 7 | document | doc docx hwp hwpx xls xlsx ppt pptx odt |
| 8 | text | txt md nfo log |
| 9 | archive | zip rar 7z tar gz |
| – | other | anything else |

- Default: the largest group is renamed; others are skipped (`minority`).
- Ties: resolved by priority order.
- `other` is never chosen automatically; only with `-t other`.
- `-t <type>` overrides automatic selection.

## 4. Sorting

Input order (`os.ReadDir`, filesystem, zip entry order) is **never** trusted. Files are always re-sorted to match the **Ubuntu file manager (Nautilus)**, i.e. GLib `g_utf8_collate_key_for_filename`, whose key is rebuilt byte for byte:

- `.` → sentinel + `\1` (sorts before other characters).
- ASCII digit runs → sentinel + `\2` + (d−1) `:` + digits (compared by value); leading-zero counts appended at the end (fewer first).
- Other text → `g_utf8_collate_key`: NFKC, then locale collation (case-insensitive at primary level, punctuation ignored at primary level).
- Keys compared bytewise; final tie-break: raw byte order (deterministic).

Collation backend:
- **Linux + cgo (default on Ubuntu)**: glibc `wcsxfrm` in the current locale (`setlocale(LC_COLLATE, "")`). Verified identical to GLib on 2,000 random names in `en_US.UTF-8` and `C.UTF-8`.
- **Otherwise**: `golang.org/x/text/collate` (locale from `LC_ALL`/`LC_COLLATE`/`LANG`, punctuation shifted). Approximation only.

## 5. Pattern

```
%[{start[,interval]}][flag][width]verb   sequence (default start=1, interval=1)
%N$[flag][width]verb                     Nth number extracted from filename
%%                                       literal %
```

### Flags
| Flag | Meaning |
|---|---|
| `0` | Zero-pad |
| `-` | Left-align |
| `+` | Show sign |

### Verbs
| Verb | Meaning |
|---|---|
| `d` | Integer |
| `c` | Letter |
| `f` | Float; `.N` sets precision |

- The verb is mandatory: it terminates the directive (`%1$03d1` = width 3, then literal `1`).
- For `%f`, `start` and `interval` may be fractional (`%{1,0.5}.1f`).

### Sequence
- Value of the i-th file (0-based, after sorting and grouping): `start + i × interval`.

### Extracted numbers (`$N`)
- Digit runs in the original base name (without extension), left to right, become `$1`, `$2`, …
- Parsed as integers (`0001` → `1`), then re-formatted by the directive.
- A file lacking a required `$N` is skipped (`missing $N`).

### `%c` rules
- Value 1 → `a`, 26 → `z`. Internally `value − 1` in base 26, `a` as the zero digit.
- Width is fixed so that string sort order is preserved:
  - No width given: auto-fit to the max value
    (sequence: `start + (count − 1) × interval`; `$N`: max extracted value across files).
  - 2 digits: 1 → `aa`, 2 → `ab`, 27 → `ba`.
- Value ≤ 0: file is skipped.
- `+` flag is ignored.

### Extension
- The original extension is always preserved as-is (original case kept).

## 6. Preview

```
photos/  (image: 120, skipped: 2)

  s1_image0001.jpg  →  season01_ep001.jpg
  s1_image0002.jpg  →  season01_ep002.jpg
  … 117 more
  s3_image0040.jpg  →  season03_ep040.jpg

  skip  README.md   (minority: text)
  skip  cover.jpg   (missing $2)

120 to rename, 2 skipped. Run with --apply to apply.
```

- Renames: first 2 + last 1 (all if ≤ 3). `--all` shows every entry.
- Skipped files: always all, with reason.

## 7. Validation

- **Collision** (two targets map to the same name, or a target collides with an existing non-target file): error, nothing is applied.
- **Swaps / cycles** (`a→b`, `b→a`): handled internally via temporary names.

## 8. Apply

### Directory
- In-place `os.Rename`.

### Zip
- Rewritten to a temp file in the same directory, then atomically replaces the original.
- Entry data is copied raw (`OpenRaw` / `CreateRaw`), no recompression.
- **Encoding**: if the UTF-8 flag is unset and the name is not valid UTF-8, decode as CP949 (`golang.org/x/text/encoding/korean`). Written names are always UTF-8 with the UTF-8 flag set.
  - Read order: UTF-8 flag → Info-ZIP Unicode Path extra field (0x7075, CRC-checked) → valid UTF-8 → CP949.
  - The stale 0x7075 field is removed on write.
  - Non-ASCII entries from DOS/Windows hosts (FAT/NTFS/VFAT) are rewritten as Unix-host entries (files 0644, dirs 0755, read-only kept). Ubuntu's `unzip` ignores the UTF-8 flag for DOS-host entries and garbles the name otherwise.
- File mode of the archive is preserved.

## 9. Package Layout

```
rename/
├── go.mod                       # module github.com/TechieQuokka/rename
├── docs/
│   ├── help.md
│   └── spec.md
├── cmd/rename/main.go           # entry: args → cli.Run
└── internal/
    ├── cli/      cli.go help.go         # flags, --help <topic>, wiring
    ├── source/   source.go dir.go zip.go # Source interface (List, Rename)
    ├── group/    group.go                # ext → type, priority, majority, -t
    ├── sorter/   natural.go              # Nautilus-compatible sort
    ├── extract/  extract.go              # filename numbers → $1, $2…
    ├── pattern/  parser.go format.go     # parse, render d/c/f, %c width
    └── plan/     plan.go                 # mapping, skip/collision, preview
```

Flow:
```
cli → source.List → exclude → group → sorter → extract + pattern → plan (preview)
                                                                └─ --apply → source.Rename
```

## 10. Dependencies

- Go 1.27+
- `golang.org/x/text` v0.44.0: `encoding/korean`, `unicode/norm`, `collate`, `width`
- cgo + a C compiler for the exact Nautilus sort on Linux (`CGO_ENABLED=0` builds use the fallback)

## 11. Out of Scope (v1.0.0)

- Recursive renaming, nested folders in zip
- tar / tar.gz, 7z, rar
- Undo
- Original-name variable (`%s`)

## 12. Assumed Decisions (not explicitly discussed)

- `%c` with an explicit width too small for the max value: error.
- `-` flag on `%c`: ignored (width is always filled with `a`).
- Exit codes: `0` success, `1` error, `2` usage error.
- Pattern containing `/` or NUL: error.
- Nothing to rename: prints `nothing to rename.` and exits 0.
- Files whose new name equals the old name are not renamed; counted as `(N unchanged)` in the summary.
- Skip reasons with `-t`: `type: <type>` (instead of `minority: <type>`).
- Only regular files are renamed; symlinks and directories are left alone (but block collisions).
- Directory apply is two-phase (`from → .rename-*.tmp → to`) with rollback on failure.
- Duplicate top-level names inside a zip: error.
- New name longer than 255 bytes, or `.`/`..`: error.
