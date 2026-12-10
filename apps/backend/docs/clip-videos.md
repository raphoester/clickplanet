# Clip videos (`internal/clips/internal/videos/`)

The videos the operator posts by hand, such as the season-end timelapses. They are uploaded on the backoffice's
[Videos](../../backoffice/docs/videos.md) page from a computer, then downloaded on a phone, where the TikTok app adds
the sound: no API sets a TikTok library sound.

- **The clips module keeps them**, beside its casts: they are the clips' videos.
- **The file first, the row after.** `CreateVideoUpload` signs a link, and the page sends the file straight to the
  bucket with one `PUT`. No byte passes through the server: it has 4 GB of memory, and Cloudflare cuts a proxied body
  at 100 MB.
- **`KeepVideo` reads the file back with a `HEAD`** and keeps the type and the size the bucket holds, never what the
  page said.
- **The download link is signed with `response-content-disposition: attachment`**, so a phone saves the file under its
  name instead of playing it. Both links last 6 hours; a page left open longer reads the list again.
- **A removal deletes the file, then the row**, so a removal that fails halfway is finished when asked again.
- **An upload never kept leaves its file in the bucket**: only an operator uploads, a few files a season, so nothing
  sweeps them, and nothing counts them against support's `maxStoredBytes`.
- **One bucket for support and the videos** (`clickplanet-media`, the videos under `clips/videos/`), with the same key.
  Its CORS must let `https://backoffice.clickplanet.lol` `PUT`, and the backoffice's CSP must name the bucket's host
  (`deploy/vps/README.md`, "Photos and videos on a note").
- **Off** (`clips.videos.enabled: false`), every video call is `FailedPrecondition`.
