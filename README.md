# rename

Batch-rename files in a directory or a zip archive with a printf-style pattern.

- Works on **directories** and **zip files** (top level only, non-recursive)
- **Preview by default**, nothing changes until you pass `--apply`
- Picks the **majority file type** automatically, so stray files like `README.md` are left alone
- Sorts files exactly like the **Ubuntu file manager** (Nautilus)
- Handles **Korean filenames** in zips (CP949 → UTF-8)

```
$ rename ./photos -p 'season%1$02d_ep%2$03d'
photos/  (image: 120, skipped: 2)

  s1_image0001.jpg  →  season01_ep001.jpg
  s1_image0002.jpg  →  season01_ep002.jpg
  … 117 more
  s3_image0040.jpg  →  season03_ep040.jpg

  skip  cover.jpg   (missing $1)
  skip  README.md   (minority: text)

120 to rename, 2 skipped. Run with --apply to apply.
```

## Install

Requires Go 1.27+ and a C compiler (cgo is used for the exact Nautilus sort order on Linux).

```sh
go install github.com/TechieQuokka/rename/cmd/rename@latest
```

> On Ubuntu, the `rename` package (Perl rename) installs `/usr/bin/rename`. If both are installed, whichever comes first in `PATH` wins.

## Usage

```
rename <path> [-p|--pattern 'pattern'] [-t|--type type] [--all] [--apply]
```

| Option | Description |
|---|---|
| `<path>` | Directory or `.zip` file |
| `-p, --pattern` | Rename pattern (default: zero-padded number sized to the file count, e.g. `001.jpg`) |
| `-t, --type` | Target file type (default: majority type, ties broken by priority) |
| `--all` | Show every entry in the preview (default: first 2 and last 1) |
| `--apply` | Apply the changes (default: preview only) |
| `-h, --help [topic]` | Show help; topics: `pattern`, `type` |

Always **single-quote** the pattern so the shell does not expand `$`.

## Pattern

```
%[{start[,interval]}][flag][width]verb   sequence number (default start=1, interval=1)
%N$[flag][width]verb                     Nth number found in the original filename
%%                                       literal %
```

| Flag | | Verb | |
|---|---|---|---|
| `0` | zero-pad | `d` | integer |
| `-` | left-align | `c` | letter (`a`, `b`, … `z`, `aa`, …) |
| `+` | show sign | `f` | float (`.N` = precision) |

| Pattern | Input | Output |
|---|---|---|
| `img_%03d` | `a.jpg b.jpg` | `img_001.jpg img_002.jpg` |
| `img_%{10,5}03d` | `a.jpg b.jpg` | `img_010.jpg img_015.jpg` |
| `ep_%c` | `a.jpg b.jpg` | `ep_a.jpg ep_b.jpg` |
| `s%1$02d_ep%2$03d` | `s1_image0002.jpg` | `s01_ep002.jpg` |
| `v%{1,0.5}.1f` | `a.jpg b.jpg` | `v1.0.jpg v1.5.jpg` |

- Numbers in the filename are read left to right as `$1`, `$2`, …; leading zeros are dropped (`0001` → 1).
- Files missing a required `$N` are skipped.
- `%c` has a fixed width that fits the largest value (1 → `a`, 27 → `ba` with 2 letters), so string sorting keeps the order.
- The original extension is always kept.

## File types

Files are grouped by extension, and only the largest group is renamed. Ties are broken by this priority order:

| Type | Extensions |
|---|---|
| image | jpg jpeg png gif webp bmp tiff heic avif |
| video | mp4 mkv avi mov wmv webm flv m4v |
| audio | mp3 flac wav aac ogg m4a opus |
| subtitle | srt ass ssa vtt smi sub |
| pdf | pdf |
| ebook | epub mobi azw3 cbz cbr |
| document | doc docx hwp hwpx xls xlsx ppt pptx odt |
| text | txt md nfo log |
| archive | zip rar 7z tar gz |
| other | anything else (only with `-t other`) |

Hidden files (`.*`), `Thumbs.db`, `desktop.ini` and `__MACOSX/` are always ignored.

## Safety

- **Collisions** (two files getting the same name, or a new name that already exists): error, nothing is changed.
- **Swaps and cycles** (`1→2`, `2→1`) work: directories are renamed in two phases and rolled back if anything fails.
- **Zip files** are rewritten to a temp file and then atomically replace the original. Entry data is copied as-is (no recompression), and file permissions are kept.

## Zip and Korean filenames

- Names without the UTF-8 flag that are not valid UTF-8 are decoded as CP949. The Info-ZIP Unicode Path field is used when present.
- All names are written back as UTF-8 with the UTF-8 flag.
- Non-ASCII entries created on Windows are stored as Unix entries. Otherwise Ubuntu's `unzip` ignores the UTF-8 flag and garbles the names.
- Zips whose files are all inside a folder are not supported. Extract them first.

## Sorting

Files are sorted the way Nautilus sorts them, which is GLib's `g_utf8_collate_key_for_filename`: numbers by value (`2` before `10`), case-insensitive, dots first, in the current locale. On Linux with cgo, the result matches GLib exactly. Builds with `CGO_ENABLED=0` use an approximation instead.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | success (including preview) |
| 1 | error (collision, bad pattern, I/O, …) |
| 2 | usage error |

## Docs

- [docs/help.md](docs/help.md): built-in help text
- [docs/spec.md](docs/spec.md): full specification
