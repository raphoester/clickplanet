# Videos

`src/videos/`, at `#/videos`. The operator uploads the season-end videos here from the Mac, then opens the page on the
phone to download each one and copy its caption for TikTok. The server's side: [Clip
videos](../../backend/docs/clip-videos.md).

- **The file goes straight to the bucket with `XMLHttpRequest`**, since `fetch` reports no upload progress.
- **A refused name does not send the file again**: the card keeps the id of the file the bucket holds and only calls
  `KeepVideo` again. `KeepVideo`'s `failed_precondition` (no file in the bucket) forgets the id, so the next try sends
  the file.
- **The upload does not ask first**, unlike the other changes ([Every action](actions.md)): picking a file and pressing
  Upload is the question, and Remove takes it back.
- **Download is a plain link**: the server signs it as an attachment, so the file saves under its name, on iPhone
  Safari too.
- **Copy caption falls back** to the old copy command, then to selecting the caption, so the operator can always copy it.
- **The `PUT` needs the bucket's host in `connect-src`** (`public/_headers`, see [Deploy](deploy.md)), and the bucket's
  CORS must allow a `PUT` with `Content-Type` from `https://backoffice.clickplanet.lol`.
