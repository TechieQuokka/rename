package cli

// Help texts. Keep in sync with docs/help.md.

const helpOverview = `Usage: rename <path> [-p|--pattern 'pattern'] [-t|--type type] [--all] [--apply]

  <path>          directory or zip (non-recursive)
  -p, --pattern   rename pattern (default: auto-numbered, width fits max)
  -t, --type      target file type (default: majority, ties by priority)
  --all           show all entries in preview
  --apply         apply changes (default: preview only)
  -h, --help      show help

Notes:
  - files sorted naturally; extension preserved
  - use single quotes to avoid shell expansion of $

More: rename --help <pattern|type>
`

const helpPattern = `Pattern:
  %[{start[,interval]}][flag][width]verb   sequence (default 1,1)
  %N$[flag][width]verb                     Nth number in filename
  %%                                       literal %

Flag:  0 zero-pad   - left-align   + sign
Verb:  d integer    c letter       f float (.N precision)

Notes:
  - %c width auto-fits max value (a=0, padded with a)
  - files missing a required $N are skipped

Examples:
  'img_%03d'               a.jpg b.jpg       -> img_001.jpg img_002.jpg
  'img_%{10,5}03d'         a.jpg b.jpg       -> img_010.jpg img_015.jpg
  'ep_%c'                  a.jpg b.jpg       -> ep_a.jpg ep_b.jpg
  's%1$02d_ep%2$03d'       s1_image0002.jpg  -> s01_ep002.jpg
`

const helpType = `Type (priority order):
  image      jpg jpeg png gif webp bmp tiff heic avif
  video      mp4 mkv avi mov wmv webm flv m4v
  audio      mp3 flac wav aac ogg m4a opus
  subtitle   srt ass ssa vtt smi sub
  pdf        pdf
  ebook      epub mobi azw3 cbz cbr
  document   doc docx hwp hwpx xls xlsx ppt pptx odt
  text       txt md nfo log
  archive    zip rar 7z tar gz
  other      anything else (only with -t other)

Notes:
  - default: majority type is renamed, others are skipped
  - ties are resolved by priority order above
`

var helpTopics = map[string]string{
	"pattern": helpPattern,
	"type":    helpType,
}
