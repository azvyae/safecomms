---
name: SafeComms
description: A declassified file read beside a live signals console
colors:
    signal-amber: "#ffb000"
    ground: "#0c0d0e"
    console: "#000000"
    raised: "#17191b"
    rule: "#3a3e41"
    ink: "#ecece8"
    quiet: "#aeb2b0"
    paper: "#e4e7e4"
    black: "#0e0f10"
    paper-quiet: "#434846"
    paper-rule: "#a9aeab"
typography:
    display:
        fontFamily: "Archivo, Helvetica Neue, Arial, sans-serif"
        fontSize: "clamp(3.1rem, 7.4vw, 6rem)"
        fontWeight: 700
        lineHeight: 0.95
        letterSpacing: "-0.012em"
        fontVariation: "'wdth' 62"
    headline:
        fontFamily: "Archivo, Helvetica Neue, Arial, sans-serif"
        fontSize: "clamp(2.3rem, 4.4vw, 3.75rem)"
        fontWeight: 700
        lineHeight: 1
        letterSpacing: "-0.008em"
        fontVariation: "'wdth' 62"
    title:
        fontFamily: "Archivo, Helvetica Neue, Arial, sans-serif"
        fontSize: "1.375rem"
        fontWeight: 700
        lineHeight: 1.2
        fontVariation: "'wdth' 85"
    body:
        fontFamily: "Archivo, Helvetica Neue, Arial, sans-serif"
        fontSize: "1.0625rem"
        fontWeight: 400
        lineHeight: 1.6
    label:
        fontFamily: "Chivo Mono, ui-monospace, Consolas, monospace"
        fontSize: "0.875rem"
        fontWeight: 400
        lineHeight: 1.4
rounded:
    none: "0"
spacing:
    edge: "clamp(1rem, 4vw, 3rem)"
    part: "clamp(4.5rem, 9vw, 8rem)"
components:
    button-primary:
        backgroundColor: "{colors.signal-amber}"
        textColor: "{colors.black}"
        rounded: "{rounded.none}"
        padding: "1rem 1.375rem"
    button-primary-hover:
        backgroundColor: "{colors.ink}"
        textColor: "{colors.black}"
    banner:
        backgroundColor: "{colors.signal-amber}"
        textColor: "{colors.black}"
        padding: "0.375rem 1rem"
    command:
        backgroundColor: "{colors.console}"
        textColor: "{colors.ink}"
        typography: "{typography.label}"
    sheet:
        backgroundColor: "{colors.paper}"
        textColor: "{colors.black}"
        padding: "5rem 6.5rem"
---

# Design System: SafeComms

## Overview

**Creative North Star: "The file and the wire"**

Two materials share the site. The wire is the console: near black, amber, monospaced, where the session happens. The file is the paper: photocopy white, black ink, registration marks, where things are written down to be checked. Home moves from wire to file and back. Help and security are the file itself, a sheet lying on the dark desk.

The scene that decided dark: someone at a laptop in the evening with a terminal already open, on a call with the other person, about to press Enter.

**Key characteristics**

- Redaction has a meaning. A bar covers what a given party cannot read. It is never a decoration.
- One signal colour, spent in whole fields (banners, the 30 second band, the close) and on what can be pressed.
- Everything is square, flat and ruled.
- The markings are SafeComms' own.

## Colors

### Primary

- **Signal amber** (`#ffb000`): the program's own accent, so the page and the program read as one thing. Banners, actions, the 30 second window, the close. On black it has a contrast of about 10 to 1, and black text on it the same.

### Neutral

- **Ground** (`#0c0d0e`), **console** (`#000000`), **raised** (`#17191b`), **rule** (`#3a3e41`): the wire.
- **Ink** (`#ecece8`) and **quiet** (`#aeb2b0`): text on the wire. Ink is also the redaction bar there.
- **Paper** (`#e4e7e4`): a cool photocopy white, never cream. **Black** (`#0e0f10`) is its ink and its bar, **paper quiet** (`#434846`) its labels, **paper rule** (`#a9aeab`) its lines.

**The one signal rule.** Amber is the only hue. The photo in the drawn session is the only other colour on the site, because it stands for a real photo.

## Typography

**Display and body:** Archivo, one variable file (width 62 to 100, weight 400 to 800).
**Data:** Chivo Mono, from the same foundry, drawn on the same grotesque bones.

- **Display and headline:** width 62, weight 700, sentence case. Word spacing is opened by 0.09em because the narrow width closes it.
- **Title:** width 85, weight 700, for entries and small parts.
- **Body:** width 100, weight 400, at most 38rem wide.
- **Label:** Chivo Mono, sentence case, for commands, messages, addresses, field names and numbers.

**The machine voice rule.** Mono is for what a machine printed or what is typed into one: commands, field names, markings, numbers. Sentences are set in Archivo. Ligatures are off, so a command shows every letter.

Both files are subset to Latin, and kerning against the space is removed from Archivo because it pulled "UDP can" together. To make them again, subset the fontsource files and repeat that step.

## Layout

A container of 84rem and two columns, mostly 5 to 7 or 7 to 5, with the heading on the left and what it says on the right. Sections are divided by full bands of material (dark, amber, paper) and by ruled rows. Parts are spaced by `clamp(4.5rem, 9vw, 8rem)`.

- The root size grows from 16 px to 22 px on very wide screens, so 2560 px keeps the same composition.
- 75rem: the other person's screen leaves the hero, the server's column stays.
- 60rem: one column; the list of contents closes.
- 44rem: the sheet fills the width and its numbers move in front of the headings.

Help and security put a sticky list of contents (17rem) beside the sheet. Entries carry numbers so two people on a call can point at the same one.

## Elevation & Depth

Flat. No shadows. Depth is the change of material: black console on dark ground, white sheet on dark desk.

## Shapes

Square corners everywhere, 1px rules, 4px rules to open a part of the file. The mark is two squares that overlap; what they share is amber. The stamp is the only thing off the grid, turned 4 or 5 degrees.

## Components

### Banner

Amber strip at the very top and bottom of every page with SafeComms' marking, the file number and the page number.

### Command

A black box with the command and an amber copy button. With a label, the label and button form the top row and the command gets the full width. It wraps where the line is full, as a terminal does. Copying stamps the button: the word lands turned by 5 degrees in a box, 280 ms.

### Session (signature)

Two screens and, between them, what the server sees. The still frame is an open channel. The timeline starts from it, types `/burn`, strikes every line out, lets the server forget, fills in 16 words, counts down, and opens again. It has a pause button and rests off screen.

### Record

A ruled form on paper with three readers to choose from. Ink runs line by line over what the chosen one cannot read (450 ms, `cubic-bezier(0.16, 1, 0.3, 1)`). It works without JavaScript.

### Sheet

Paper with a registration mark in each corner. Commands stay black on it, exact error messages are printed white on black.

### Focus

2px outline, amber on dark, black on paper and amber.

## Do's and Don'ts

### Do:

- **Do** let a redaction bar answer "who cannot read this".
- **Do** keep the limits fully legible. Nothing in that section is ever covered.
- **Do** keep each motion under half a second outside the drawn session.

### Don't:

- **Don't** use a real agency's name, seal, initials or classification marking, or any insignia.
- **Don't** add green, glow, scan lines, gradients or falling characters.
- **Don't** put a small label above a heading.
- **Don't** round corners or add shadows.
