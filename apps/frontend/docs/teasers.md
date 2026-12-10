# Battle teasers, as posts

`npm run teaser` draws a battle's teaser for TikTok and YouTube: each card in a frame that says when the battle starts,
as JPEG stills and a slideshow video. The backend's promo module chooses the battles, writes the words and posts them
(its [Battle teasers on TikTok and YouTube](../../backend/docs/teasers-job.md)). **This app keeps only what needs the
browser: drawing the frames.**

```bash
npm run teaser -- --teaser teaser.json --out teaser/   # card-1.jpg … card-N.jpg, teaser.mp4
```

- **The frame is a page of its own, `teaser.html`, left out of the build**, as `clip.html` is.
- **The day and the time are written in UTC**, whatever the machine's time zone.
- **The stills are JPEG, not PNG**: TikTok's photo posts take JPEG and WebP.
- **A background that does not load fails the render.** That battle is not posted, and the next run tries again.
- **Trap: Chrome's user agent must say `Chrome/`, not `HeadlessChrome/`.** Cloudflare's Bot Fight Mode is on for the
  whole `clickplanet.lol` zone, and on the Free plan no rule skips it. It answered 403 to every background a GitHub
  runner's headless Chrome asked for, and the first Capital Siege teaser failed twice.
- **The slideshow is cut at the stills' time**: without the cut, ffmpeg showed the last still twice as long. It has a
  silent audio track; TikTok adds its own music to the carousel.
