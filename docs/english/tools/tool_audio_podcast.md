# Bible Audio & Podcast

Listen to Scripture chapters, word-by-word Hebrew/Greek pronunciation, and Bible overview podcasts—all served locally by BibleMate AI Desktop's built-in media server.

---

## How It Impacts Bible Study

- **Hear Scripture in Flow**: Listening to whole chapters helps you absorb narrative pacing, poetic rhythm, and rhetorical emphasis that silent reading can miss.
- **Master Biblical Pronunciation**: Playing **BHS5** (Hebrew) and **OGNT** (Greek) word-by-word audio trains your ear for reading original texts aloud.
- **Daily Overview**: **Bible Podcast** tracks (including **Chapter 0** book overviews) give you audio introductions before you read a book.

---

## Bible Audio (`Audio`)

- **Default & Additional Audio**: Default audio (`NET`, `AHGB`, `BHS5`, `OGNT`) is downloaded automatically during Library Setup. Download more translations anytime from **Settings → More Bible audio**.
- **Numeric Track Sorting**: Tracks are sorted numerically (`1`, `2`, …, `10`) rather than alphabetically.
- **BHS5 & OGNT Word-by-Word Playback**: Supports word-by-word sequential verse playback for Hebrew and Greek audio.
- **Playback Controls**:
  - Variable speed: **`0.5×`**, **`0.75×`**, **`1×`**, **`1.25×`**, **`1.5×`**, **`1.75×`**, and **`2×`** (saved in `media_rate`). The last speed you choose is used for word audio in a tooltip, Bible Audio, and the Bible Podcast.
  - **Loop Audio** toggle (`loop_audio`).
  - **Keep Audio** (`keep_audio_playing` in **Settings → Appearance**): Keeps **Bible Audio** and **Bible Podcast** (including inside **Multi-Tool Workspace**) playing in the background when you switch to another tab in the Tool Area, until another recording starts.
  - Auto-advance to the next verse/chapter.
- **Custom Audio**: Drop your own `.mp3`/audio folders into `~/biblemate/data_custom/audio/` (see [Custom Resources](../integrations/custom_resources.md)).

---

## Bible Podcast (`Podcast`)

- **Classic `.m3u` Playlist Support**: Parses `.m3u` playlists (supporting CR, LF, CRLF, and tab delimiters) in `~/biblemate/data/podcast/`.
- **Chapter 0 Overviews**: Supports book-introduction tracks (`Chapter 0`) alongside chapter episodes.
- **Playback Controls**: Speed adjustment (`0.5×`, `0.75×`, `1×`, `1.25×`, `1.5×`, `1.75×`, `2×`), **Loop Podcast** (`loop_podcast`), and automatic advance to the next episode.
