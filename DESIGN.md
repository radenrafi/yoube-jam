---
name: Yoube Jam
description: A shared-speaker jukebox room whose colour comes from the song playing, with every control floating over it as Apple-style liquid glass.
colors:
  night: "#0b0a10"
  fg: "#f5f5f7"
  muted: "rgb(235 235 245 / 0.64)"
  faint: "rgb(235 235 245 / 0.5)"
  line: "rgb(255 255 255 / 0.1)"
  rose: "#fb4d6d"
  rose-fill: "#e11d48"
  on-rose: "#ffffff"
  brand-rose: "#f43f5e"
  idle-indigo: "#1e40af"
  ink-on-white: "#16141c"
  status-live: "#34d399"
  status-warn: "#fbbf24"
typography:
  title:
    fontFamily: "-apple-system, BlinkMacSystemFont, SF Pro Text, SF Pro, Segoe UI Variable Text, Segoe UI, system-ui, Roboto, Helvetica Neue, sans-serif"
    fontSize: "26px"
    fontWeight: 600
    lineHeight: 1.25
    letterSpacing: "-0.02em"
  title-compact:
    fontFamily: "-apple-system, BlinkMacSystemFont, SF Pro Text, system-ui, sans-serif"
    fontSize: "22px"
    fontWeight: 600
    lineHeight: 1.25
    letterSpacing: "-0.02em"
  headline:
    fontFamily: "-apple-system, BlinkMacSystemFont, SF Pro Text, system-ui, sans-serif"
    fontSize: "20px"
    fontWeight: 600
    letterSpacing: "-0.015em"
  section:
    fontFamily: "-apple-system, BlinkMacSystemFont, SF Pro Text, system-ui, sans-serif"
    fontSize: "17px"
    fontWeight: 600
  body:
    fontFamily: "-apple-system, BlinkMacSystemFont, SF Pro Text, system-ui, sans-serif"
    fontSize: "15px"
    fontWeight: 500
    lineHeight: 1.375
    fontFeature: "\"cv11\", \"ss01\""
  field:
    fontFamily: "-apple-system, BlinkMacSystemFont, SF Pro Text, system-ui, sans-serif"
    fontSize: "16px"
    fontWeight: 400
  secondary:
    fontFamily: "-apple-system, BlinkMacSystemFont, SF Pro Text, system-ui, sans-serif"
    fontSize: "13px"
    fontWeight: 400
  meta:
    fontFamily: "-apple-system, BlinkMacSystemFont, SF Pro Text, system-ui, sans-serif"
    fontSize: "12px"
    fontWeight: 500
    fontFeature: "\"tnum\""
  tab-label:
    fontFamily: "-apple-system, BlinkMacSystemFont, SF Pro Text, system-ui, sans-serif"
    fontSize: "11px"
    fontWeight: 500
  micro:
    fontFamily: "-apple-system, BlinkMacSystemFont, SF Pro Text, system-ui, sans-serif"
    fontSize: "10px"
    fontWeight: 500
    fontFeature: "\"tnum\""
  mono:
    fontFamily: "ui-monospace, SF Mono, JetBrains Mono, Menlo, Consolas, monospace"
    fontSize: "12px"
rounded:
  panel: "28px"
  card: "22px"
  row: "18px"
  field: "16px"
  tile: "12px"
  thumb: "10px"
  pill: "9999px"
spacing:
  row-pad: "6px"
  shell-lg: "12px"
  shell-xl: "16px"
  panel-pad: "16px"
  section: "20px"
  stage-gap: "24px"
  hit: "44px"
components:
  button-primary:
    backgroundColor: "{colors.rose-fill}"
    textColor: "{colors.on-rose}"
    typography: "{typography.body}"
    rounded: "{rounded.pill}"
    padding: "0 24px"
    height: "44px"
  button-play:
    backgroundColor: "{colors.rose-fill}"
    textColor: "{colors.on-rose}"
    rounded: "{rounded.pill}"
    size: "64px"
  button-icon:
    textColor: "{colors.muted}"
    rounded: "{rounded.pill}"
    size: "44px"
  button-icon-hover:
    backgroundColor: "rgb(255 255 255 / 0.1)"
    textColor: "{colors.fg}"
  button-quiet:
    backgroundColor: "rgb(255 255 255 / 0.07)"
    textColor: "{colors.muted}"
    typography: "{typography.secondary}"
    rounded: "{rounded.pill}"
    padding: "0 12px"
    height: "32px"
  chip-preset:
    backgroundColor: "rgb(255 255 255 / 0.07)"
    textColor: "{colors.muted}"
    rounded: "{rounded.pill}"
    padding: "0 14px"
    height: "36px"
  chip-preset-selected:
    backgroundColor: "{colors.rose-fill}"
    textColor: "{colors.on-rose}"
  input-search:
    backgroundColor: "rgb(255 255 255 / 0.07)"
    textColor: "{colors.fg}"
    typography: "{typography.field}"
    rounded: "{rounded.pill}"
    padding: "0 16px 0 44px"
    height: "48px"
  list-row:
    textColor: "{colors.fg}"
    rounded: "{rounded.row}"
    padding: "6px"
  list-row-hover:
    backgroundColor: "rgb(255 255 255 / 0.06)"
  tab-dock:
    textColor: "{colors.muted}"
    typography: "{typography.tab-label}"
    rounded: "{rounded.pill}"
    padding: "6px"
    height: "64px"
  tab-dock-active-icon:
    textColor: "{colors.rose}"
  tab-segmented:
    backgroundColor: "rgb(255 255 255 / 0.07)"
    textColor: "{colors.muted}"
    typography: "{typography.secondary}"
    rounded: "{rounded.pill}"
    padding: "4px"
    height: "44px"
  toggle-off:
    backgroundColor: "rgb(255 255 255 / 0.16)"
    rounded: "{rounded.pill}"
    width: "51px"
    height: "31px"
  toggle-on:
    backgroundColor: "{colors.rose-fill}"
  mini-player:
    textColor: "{colors.fg}"
    rounded: "{rounded.card}"
    padding: "0 6px 0 8px"
    height: "64px"
  panel:
    textColor: "{colors.fg}"
    rounded: "{rounded.panel}"
    padding: "{spacing.panel-pad}"
---

# Design System: Yoube Jam

## Overview

**Creative North Star: "The Room Takes the Song's Colour"**

Yoube Jam is a dark, single-room jukebox rendered in Apple Liquid Glass. The only coloured light in the room is the current song: its thumbnail is blown up, blurred (90px), saturated (1.8x) and laid under a night scrim as a fixed backdrop that crossfades over 1.2s when the track changes. With nothing playing, the room falls back to a rose and deep-indigo night glow. Every control, panel, sheet and dock floats over that light as frosted glass, so the interface changes mood with each song without any surface owning a colour of its own.

Density is phone-first and calm. Rows carry a 16:9 thumbnail, a 15px title and a 13px muted meta line; hit targets are 44px; panels are generous 28px-radius slabs. The palette is achromatic white-on-glass plus one rose, held to a handful of meanings so that rose reads as "this is the song moving" or "this is chosen". The type is the platform's own SF stack, tight-tracked at title sizes, as the pinned Apple world calls for. The theme is dark only, by the user's decision; there is no light mode to maintain.

Rejected by the user and the direction: grey cards plus one accent (the category default), violet idle gradients, and SVG refraction effects (blur and specular highlight only).

**Key Characteristics:**
- Song-coloured ambient backdrop under a night scrim; idle state is rose plus indigo, never violet.
- Four glass materials (regular, dock, thick, clear) and one in-glass fill; each has a specular top edge and a 0.5px hairline.
- One rose, split into a bright foreground tone and a deeper fill tone, reserved for play, progress, selection and toggle-on.
- Pill controls, 18px rows, 28px panels; 44px minimum hit target.
- Spring motion: a slight-overshoot "drop" curve for presses and indicators, a long glass curve for sheets.

## Colors

Achromatic white-on-glass over a song-tinted room, with one rose used sparingly as signal.

### Primary
- **Signal Rose** (`rose`): the foreground rose. Mini-player progress hairline, EQ band fill, active dock-tab icon, the "added" check in search results, the muted-speaker icon, and the input caret. Never used as a large fill.
- **Deep Rose Fill** (`rose-fill`): the filled rose that carries white text at 4.7:1. The 64px play/pause button (with a rose glow below it), primary pill buttons ("Masuk", "Cari lagu", "Tambah"), the selected EQ preset chip, toggle-on, error toasts, and the app-mark tile in the header.
- **Brand Rose** (`brand-rose`): the logo colour from PRODUCT.md. The favicon tile and the text-selection highlight (at 45% alpha). It is an identity colour, not a UI token; UI surfaces use the two tones above.

### Neutral
- **Night** (`night`): the room. Page background, `theme-color`, the scrim base (50% to 82% top-to-bottom over the backdrop) and the mobile dock's scroll-edge fade.
- **Glass White** (`fg`): primary text and icons, slider fills and thumbs.
- **Muted** (`muted`, 64% alpha): secondary text, meta lines, inactive tabs, resting icon buttons, placeholders.
- **Faint** (`faint`, 50% alpha): the lowest text tier, for time codes under the scrubber, EQ frequency labels, queue index numbers, drag handles and history meta. Never used for placeholders.
- **Line** (`line`): the hairline divider between panel sections and above history.
- **Ink on White** (`ink-on-white`): dark text on the two white surfaces, the dock badge and the "Mendengar di sini" pill when on.

### Tertiary (atmosphere only)
- **Idle Indigo** (`idle-indigo`): one of three radial glows in the idle backdrop (at 32%), set against two rose glows. It never appears on a control.

### Status
- **Live** (`status-live`): the connected dot beside the wordmark, with a 3px soft halo.
- **Warn** (`status-warn`): the pulsing reconnecting dot and the amber "Terputus dari host" banner (15% fill, amber-300 text, amber hairline).

### Named Rules
**The Rose Means Motion or Choice Rule.** Rose appears only on play, playback progress, the selected item (preset, active dock icon, just-added check) and toggle-on. Everything else is white, muted or faint on glass. If a new element is not playing, progressing, chosen or switched on, it is not rose.

**The Two-Tone Rose Rule.** Rose that carries white text is always `rose-fill`; rose used as a foreground mark on dark glass is always `rose`. Never put white text on `rose`, never draw thin marks in `rose-fill`.

**The Room Owns the Colour Rule.** No panel, card or button carries its own hue. Colour comes from the backdrop through the glass; surfaces are white-alpha gradients only.

## Typography

**Display Font:** none separate; the system SF stack (`-apple-system`, `SF Pro Text`, with Segoe UI Variable, Roboto and Helvetica Neue fallbacks)
**Body Font:** the same SF stack, with `cv11` and `ss01` features on
**Label/Mono Font:** `ui-monospace` / SF Mono, used only for the host URL

**Character:** One family, Apple's own, so the glass reads as native rather than themed. Hierarchy comes from size, weight 600 and negative tracking at title sizes, not from a second face.

### Hierarchy
- **Title** (600, 26px desktop / 22px mobile, 1.25, -0.02em): the now-playing song title, balanced, wrapping in full (never clamped). The largest text in the app.
- **Headline** (600, 20px, -0.015em): panel headings ("Berikutnya") and dialog titles.
- **Section** (600, 17px): sub-section headings inside panels (Volume host, Crossfade, Equalizer, Ikut gabung) and the wordmark.
- **Body** (500, 15px, 1.375): row titles, up-next card title, artist line under the title (400, muted).
- **Field** (400, 16px): every text input, sized so iOS never zooms on focus.
- **Secondary** (400 to 500, 13px): row meta (duration, who added it), segmented-tab labels, quiet buttons, hints.
- **Meta** (500, 12px, tabular): time codes, lock badges, host label.
- **Tab label** (500, 11px): dock tab labels under 22px icons.
- **Micro** (500 to 600, 10px, tabular): EQ gain and frequency labels, badge counts, duration overlay on thumbnails.

### Named Rules
**The Tabular Numbers Rule.** Every changing number (time, duration, volume %, gain, counts) uses tabular figures so it does not jitter as it updates.

**The Sixteen-Pixel Field Rule.** Inputs are never smaller than 16px.

## Layout

Three layouts, switched at 1024px and 1280px, around one player that is never unmounted (the synced YouTube IFrame must survive every layout change).

- **Mobile (below 1024px):** the active tab's content fills the page under a sticky glass header (bottom corners 22px, safe-area top padding). At the bottom, a fixed dock holds a 64px glass mini-player stacked 8px above a 64px floating capsule tab bar (Antrian, Cari, Audio, Orang), 12px side gutters, safe-area bottom padding. A scroll-edge gradient from transparent to night sits behind the dock so text never collides with it. Tab content reserves `10.5rem + safe-area` bottom padding. Tapping the mini-player raises the player as a full-screen sheet (28px top corners) that slides off-screen when closed but stays mounted and inert.
- **1024 to 1279px:** two columns, the stage (`minmax(0,1fr)`) and a 380px glass side panel holding a 4-tab segmented control. 12px outer padding and gap; full viewport height.
- **1280px and above:** three full-height columns, 320px queue panel, `minmax(0,1fr)` stage, 380px side panel with three tabs (Cari, Audio, Orang). 16px outer padding and gap.

The stage caps at 960px and sizes the video so video plus controls fit the viewport: width `min(100%, (100dvh - 24rem) * 16/9)`. Inside panels the rhythm is 16px padding, 20px between sections (separated by hairlines), 2px between rows, 6px inside a row, 12px between a thumbnail and its text. Stage blocks are 24 to 28px apart.

## Elevation & Depth

Depth is material, not shadow. Surfaces are translucent white-alpha gradients over the blurred backdrop, separated by blur strength, opacity, a specular inset highlight on the top edge and a 0.5px inset hairline. A soft, negatively spread drop shadow sits under floating surfaces only.

### Shadow Vocabulary
- **Glass** (`inset 0 1px 0 rgb(255 255 255/0.2), inset 0 0 0 0.5px rgb(255 255 255/0.14), 0 16px 40px -16px rgb(0 0 0/0.55)`, blur 28px, saturate 180%): columns, side panel, mobile header.
- **Dock glass** (same edges, 0.6 drop; blur 36px, saturate 190%; denser tinted fill 74 to 82%): mini-player and tab capsule, which float over scrolling text.
- **Thick glass** (`inset 0 1px 0 rgb(255 255 255/0.16)`, 0.12 hairline, `0 24px 64px -20px rgb(0 0 0/0.7)`; blur 48px, saturate 200%): dialogs and info toasts.
- **Clear glass** (top highlight 0.22, hairline 0.16, no drop; blur 16px; 38% dark fill): small labels over video.
- **In-glass fill** (7% white with a 0.5px 0.1 hairline, no backdrop): fields, chips, quiet buttons, notices, avatars inside a glass surface.
- **Rose glow** (`0 10px 30px -8px rgb(225 29 72/0.7)`): under the play button only (and a smaller version under the header app-mark).
- **Lift** (`0 18px 40px -12px rgb(0 0 0/0.6)` on a 92% night-violet fill): a queue row while dragged.

### Named Rules
**The No Glass on Glass Rule.** Inside a glass surface, use the in-glass fill, never a second backdrop filter. Nested blurs muddy the room colour and cost frame time.

**The Edge Light Rule.** Every glass material carries a 1px white inset on its top edge and a 0.5px inset hairline. A translucent panel without both is not this system's glass.

**The Opaque Fallback Rule.** Where backdrop-filter is unsupported, glass falls back to a near-opaque night tint (94 to 97%) so text stays legible.

## Shapes

Continuous, soft and nested. Every control is a full pill; everything that holds content is a large rounded rectangle whose radius shrinks with the container: panels, sheet and dialogs 28px; mini-player, mobile header, mobile video, link and up-next cards 22px; list rows, notices and the QR tile 18px; in-dialog field 16px; icon tiles 12px; thumbnails 10px. The video frame is 22px on mobile and 28px on desktop. There are no visible borders; edges are drawn by inset hairlines.

## Components

### Buttons
Tactile, soft, never flat-grey.
- **Shape:** full pill (9999px) for every button.
- **Primary:** `rose-fill` with white 15px semibold text, 44px tall, 24px side padding, a 1px white inset highlight (30%) on top. Disabled at 40% opacity.
- **Play:** a 64px rose-fill circle with a 30px glyph and a rose glow beneath; scales to 105% on hover. Prev and next are 56px transparent circles with 28px glyphs.
- **Icon:** 44px transparent circle, muted icon; on hover a 10% white disc appears and the icon brightens to `fg`.
- **Quiet:** in-glass fill pill, 32 to 36px tall, muted 13px text brightening on hover ("Kosongkan").
- **Press:** every button eases with the drop curve and dips to 93% scale on press in 80ms.

### Chips
- **Style:** in-glass fill pill, 36px tall, 14px padding, muted 14px medium text (EQ presets).
- **State:** the selected preset turns `rose-fill` with white text and the top inset highlight; `aria-pressed` reflects it.

### Cards / Containers
- **Corner Style:** 28px for panels, 22px for cards.
- **Background:** glass, dock glass or thick glass by role (see Elevation); in-glass fill for cards inside a panel.
- **Shadow Strategy:** material edges, drop shadow only on floating surfaces.
- **Border:** none; 0.5px inset hairline.
- **Internal Padding:** 16px in panels, 20px in dialogs, 8 to 12px in cards.

### Inputs / Fields
- **Style:** in-glass fill, 48px pill (search) or 48px 16px-radius field (dialog), 16px text, muted placeholder, leading 18px muted search icon.
- **Focus:** the hairline thickens to a 1.5px 70% white inset ring; no outline. Elsewhere, keyboard focus is a 2px 90% white outline with 2px offset.
- **Sliders:** 6px pill track at 16% white with a white fill to the value and a 20px white thumb that grows to 120% while dragged. The scrubber variant rests with the thumb at 60%, grows on hover and drag. Vertical EQ bands use a 6px track, a 0 dB tick and a rose fill growing from the 0 dB line.
- **Toggle:** iOS switch, 51 by 31px, 16% white off, `rose-fill` on, 27px white knob sliding on the drop curve.

### Navigation
- **Dock (mobile):** a 64px floating dock-glass capsule with four icon-over-label tabs (22px icon, 11px label). The selected tab sits under a sliding "glass drop" (14% white pill with edge light), its icon turns `rose`, its label `fg`. Queue and unread chat counts show as a white badge with ink text.
- **Segmented (desktop side panel):** a 44px in-glass fill capsule with icon-plus-label tabs (16px icon, 13px label), the same sliding drop and a muted count pill. Arrow keys move between tabs. With more than five tabs it grows to 56px and stacks icon over 11px label, with corner badges.

### Glass Drop Tab Indicator (signature)
The selected-tab indicator is a single glass pill that slides between tabs over 500ms on the drop curve, overshooting slightly as it lands. It is the system's one moving signature and appears in both tab bars.

### Mini-player (signature)
A 64px dock-glass bar (22px radius) with a 44px thumbnail tile, title and channel, 44px play and next buttons, and a 2px rose progress hairline inset 16px along the bottom edge. The whole left side opens the player sheet.

### Marquee Title
Where a title must stay on one line (mini-player, up-next card), an overflowing title glides to its end and back at 40px/s with a 1.8s rest at each end and a fading trailing edge (`MarqueeText.vue`). Under reduced motion it rests truncated with the full title in a tooltip.

### DJ Knob
DJ EQ knobs (`DjKnob.vue`, Low/Mid/High in a 3-column row in the Audio panel): a 72px control with a 270° arc track (14% white, 3.5px round caps) and a 0 dB tick at 12 o'clock. Cuts sweep left, boosts right, each half scaled to its own range like a mixer; the value arc is `rose` from 0 dB to the value. The cap is an in-glass gradient disc with the edge light and a small drop shadow, a white pointer that rotates on the drop curve (instant while dragging), growing to 104% while dragged. Value above in 12px tabular (`−9 dB`, real minus), band name below in 13px muted. Drag up or right to raise, wheel, arrows (Shift x4), double tap back to 0. Under each knob a 44px Kill pill: in-glass fill off, `rose-fill` on (switched on); a killed band dims its arc to 30% and its pointer to 35%, and its value reads "Kill" in `rose`.

### Chat
`ChatPanel.vue`: 18px message bubbles, others left on the in-glass fill, your own right on 16% white (never rose). Name, host crown and time in 12px head each run of messages. The composer is a pill with a 16px field and a 44px rose-fill send button; on phones it sticks above the dock on dock glass, on desktop it is in-glass fill. Host delete buttons are 44px icon buttons that appear on hover (always visible on touch). A new message elsewhere shows a thick-glass preview card for 3s in the toast area.

### Update Notice
`NewsNotice.vue`, in the toast area after a new release: a thick-glass 22px card with a muted 18px gift icon, "Ada pembaruan" in 14px medium over the count in 12px muted, a 44px in-glass pill "Lihat" and a 44px close icon button. It leaves on its own after 10s (paused while hovered or focused). "Lihat" opens the "Yang baru" dialog (`WhatsNewDialog.vue`, 28px, bottom-anchored on phones): each release is a 15px semibold date, with a white "Baru" badge in ink text when unseen, over 15px muted items with a small dot marker; releases are split by hairlines. The same dialog opens from the "Yang baru" row at the end of the Orang tab, which carries the unseen count as a white badge. Nothing here is rose: news is neither playing nor chosen.

### Update Banner
When the host restarted with a newer build while a page stayed open: an in-flow 18px in-glass notice where the disconnect banner sits (never amber, that means disconnected), "Versi baru tersedia." in 13px medium plus a muted reassurance, and a 44px 12% white pill "Muat ulang". It stays until the page is reloaded and covers nothing.

### Sound Tile
Soundboard buttons (`SoundboardPanel.vue`): in-glass 18px tiles in a 2-column grid (3 columns only on tablet widths where the panel is full width), 72px minimum height, a 32px muted play disc and a 14px title that wraps in full. Pressing dips to 93% and, for 0.9s, turns the disc to a rose check with a 1.5px rose inset ring (the "chosen" meaning of rose). Locked by the host: disabled at 40% with a lock note above the grid.

### Playlist Card
Pasting a playlist link previews it in search: an in-glass 22px card with the first thumbnail, the playlist title (wrapping), song count and total time, a quiet "Putar berikutnya" and a primary "Tambah semua" pill that turns to a check "Ditambahkan" once sent. The songs list below it as ordinary search rows.

### Channel Row and Channel Page
A channel found by search is a list row whose 48px round avatar sits centred in a thumbnail-wide (80px) slot, so its name lines up with the song titles; the meta reads "Channel · 2,4 jt subscriber" and a chevron trails it, like a playlist row. Channels the query names sit above the songs, others further down. Opening one, or tapping a channel name anywhere, shows the channel page in the search tab: an in-glass 22px card with the 48px avatar, the name in 15px semibold, "@handle · subscriber" in 13px muted, and two 36px chips, Populer and Terbaru (the chosen one `rose-fill`, as a selection). Its videos list below as ordinary search rows, without the channel name. One back pill (44px, a chevron plus the name of the view below: "Hasil pencarian", a playlist or channel title, or "Kembali") sits above any opened playlist or channel.

### Channel Link
A channel name that can be opened (`ChannelLink.vue`) is the one actionable word in a meta line: the line's own size and `muted` colour at weight 500, brightening to `fg` on hover, underlined on hover-capable devices. Never rose: a link is neither playing nor chosen. A pseudo-element grows its tap area to 44px, so the line keeps its height. A name with nothing to open stays plain 400 text.

### Player Sheet
The stage in a full-screen sheet with its own contained ambient backdrop, a 40 by 6px grabber, and a close chevron. It slides in on the glass curve over 500ms and dismisses by dragging down (past 140px, or 40px with speed).

### List Row
Queue, search, recent and member rows: 18px radius, 6px padding, 72 by 44px (queue) or 80 by 48px (search) thumbnail at 10px radius, 15px title that wraps in full (never clamped or truncated), 13px muted meta. View counts sit in the meta line as a 13px eye icon plus a compact id-ID number ("2,1 M"); the now-playing line spells it out ("2,1 M x ditonton"). Upload time follows the same way: short in rows ("3 thn lalu"), spelled out under the playing title ("3 tahun lalu"), always relative because the source is approximate. Meta lines wrap rather than squeeze an item to nothing; a queue row puts the video's own facts (channel, upload time) on the line above the queue's (duration, views, BPM, who added it). Under the playing title the facts are split by dots that hang in the gap, so a dot never starts a wrapped line, and "Ditambah …" takes a 13px line of its own. Hover and focus-within light a 6% white wash; on hover-capable devices row actions fade in over a gradient at the right edge, on touch they are always visible.

## Seasonal: Christmas ("Pesta Penuh")

A room-wide theme the host switches on in "Kontrol host" (`State.christmas`, persisted). Each device can turn its motion off ("Animasi Natal" in Audio, `yoube.festive`). It sets `<html data-theme="christmas">`, and every rule above still holds except where named here.

- **Accent:** `rose` becomes Christmas red `#ff5a5f` and `rose-fill` becomes `#c8102e` (white text 5.9:1). They are used only where the rose was: play, progress, selection, toggle-on. The play button's glow turns gold (`--play-glow`).
- **Idle room:** red, pine and gold glows (`--idle-1..3`), never violet. The scrim is unchanged.
- **Decoration tokens:** `--xmas-red`, `--xmas-green`, `--xmas-gold`, `--xmas-white` and `--snow`. They are for decoration only (bulbs, the Santa hat, confetti) and never go on a control. Decoration has no filter and no backdrop-filter (No Glass on Glass still applies) and never takes pointer events.
- **Santa's visit:** every 40s a small sleigh with two reindeer (190px wide, 140px on phones) flies in from the left and glides in low and slides to a stop on the snow among the trees in the grove (xl only) (nose up as it touches down, snow thrown up behind the runners), rests about 3.6s and leaves a gift. It then runs along the snow, lifts off slowly and climbs over to the top edge of the video, rests about 5s (waves, leaves a gift) and takes off. A spot that is off screen is skipped. It is the only decoration that crosses the screen; it never covers the video while parked.
- **Grove:** five small trees (48 to 104px) with gifts on a snow drift, standing at the foot of the queue column (xl only; hidden under 660px viewport height). It takes its own 128px below the queue, never over it. A 7s looping wind bends the trees from the foot (the top travels furthest), crossing from left to right, while baubles swing and a few flakes drift past; motion off leaves them still. Its fairy lights follow the same bands as the light strings; one cool blue bulb colour is added for contrast against the green.
- **Snow** falls on its own canvas above the scrim, inside the backdrop, so the glass blurs it. It gusts and swirls on the kick while music plays. It is the theme's focal motion.
- **Light strings** sit along the top of the glass panels, under a snow drift on the rim. While idle, the bulbs run a CSS opacity chase. With the host's audio levels, each colour group follows one band (`festive.ts` writes `--b0..3`).
- **Confetti** bursts only for meaningful events: a new song starts (two cannons from the bottom corners), you add a song (from your tap), or someone else adds one (a small shower). At most 140 pieces.
- **Reduced motion or opt-out:** a still flurry, lit static bulbs, no bursts. The colours stay.

## Do's and Don'ts

### Do:
- **Do** let the ambient backdrop supply all colour; keep surfaces to white-alpha glass.
- **Do** use `rose-fill` for anything carrying white text and `rose` for thin marks, and only for play, progress, selection and toggle-on.
- **Do** give every glass material the 1px top highlight and 0.5px hairline, and use the in-glass fill inside glass.
- **Do** keep hit targets at 44px and inputs at 16px.
- **Do** use the drop curve (`cubic-bezier(0.3, 1.25, 0.5, 1)`) for presses, knobs and indicators and the glass curve (`cubic-bezier(0.32, 0.72, 0, 1)`) for sheets; collapse all motion under reduced-motion.
- **Do** keep the player mounted across every breakpoint and sheet state.
- **Do** use tabular figures for every changing number.

### Don't:
- **Don't** add a light theme; the room is dark only.
- **Don't** use violet in the idle backdrop; it is rose and deep indigo.
- **Don't** stack a backdrop filter inside a glass surface.
- **Don't** use SVG refraction or displacement for the glass; blur and highlight only.
- **Don't** use rose for decoration, headings, links or non-selected states.
- **Don't** use `faint` for placeholders; placeholders are `muted`.
- **Don't** fall back to grey cards with one accent; that is the category default this room refuses.
