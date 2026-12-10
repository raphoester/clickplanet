# Flags: the sold flags

The Flags page (`src/flags/`, `#/flags`, under Ops) opens a sold flag by hand and manages every sold flag. The built-in
flags are not on it: they never end. The rules are the backend's [flags module](../../backend/docs/flags.md); the
players' flags are judged on [Flag submissions](flag-submissions.md).

- **Open asks first and says what it costs**: every player sees the flag at once, and a flag is never deleted. Only Yes
  uploads anything.
- **A retry sends the picture again**: an upload link is cheap.
- **Remove needs a note to the flag's holder**, 1 to 500 characters. The EU's rules for online platforms ask for this
  statement of reasons. Only the holder reads it.
- **The server judges a name** (another flag's, built-in or sold, whatever its case). The page only counts its length.
- **No "newest first" sort**: the contract has no time a flag opened.
- **Each read names the flags to the rest of the console** (`learnFlags`), so a flag opened here shows its picture and
  name on the other pages at once.
