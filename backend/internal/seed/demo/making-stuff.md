=== 69d | | 1720 views | My first PCB: 5x12 ortho, schematic review please
--- ninetydegree | 0m | like 6
I've gotten as far as a schematic and I'd like to be told I'm wrong before I spend money.

- RP2040, external flash, 12 MHz crystal
- 5 rows, 12 columns, one diode per switch, `COL2ROW`
- USB-C with ESD protection
- Reset and boot buttons on the back

Specific worries:

1. Do I need the CC resistors if I'm only ever a device?
2. Is 0.2 mm trace fine for the matrix?
--- pcb_goblin | +25m | like 7
1. **Yes.** 5.1k from CC1 to ground and *another* 5.1k from CC2 to ground, two separate resistors. Leave them out and it'll work on an A-to-C cable and be dead on C-to-C. That's the single most common first-board mistake.
2. 0.2 is plenty for signals. Go wider for VBUS and pour ground on both layers.
--- solderwick | +1h | like 4
Break SWD out to three test pads. You'll never need them unless you need them very badly.
--- ninetydegree | +40m | like 1
CC resistors: had one, shared. Fixed. SWD pads: added. I feel like I dodged about forty dollars.
--- thumbcluster | +6h | like 2
Are the thumb keys 1u? Consider footprints that take both 1u and 2u in the middle, it costs nothing in layout and you'll change your mind.
--- ninetydegree | +21d | like 5
Boards ordered. DRC clean, and I printed the layout 1:1 on paper and pushed real switches through it to check spacing. Felt ridiculous. Found a rotated footprint.
--- pcb_goblin | +18m | like 6
Paper test catches something every time. Never feel ridiculous about it.
--- ninetydegree | +17d | love 8, like 6
IT ENUMERATES

All 60 keys register. One bodge wire, because I routed row 3 through a mounting hole like a professional.
--- pcb_goblin | +3m | laugh 7, like 2
rev B fixes it

=== 130d | | 2230 views | ZMK or QMK for a wireless split in practice
--- thumbcluster | 0m | like 4
Moving my wired split to wireless and I'd like experiences rather than feature tables. I use home row mods and three layers, nothing exotic.
--- numrowless | +1h | like 3
Been on ZMK for a year. Battery: left (central) half lasts me about two weeks on a small cell, right half more like two months. It's the central side doing all the talking.
--- pcb_goblin | +50m | like 5
For wireless it's an easy call, ZMK was designed around it. The adjustment is that config lives in a repo and builds in CI, so there's no flashing from a GUI unless you set that up yourself.

Home row mods translate roughly like this:

```
hrm: home_row_mod {
    compatible = "zmk,behavior-hold-tap";
    #binding-cells = <2>;
    flavor = "balanced";
    tapping-term-ms = <280>;
    quick-tap-ms = <175>;
    require-prior-idle-ms = <150>;
    bindings = <&kp>, <&kp>;
};
```

`require-prior-idle-ms` is the line that makes them usable. It disables the hold while you're mid-word.
--- thumbcluster | +3h | like 2
That idle setting is exactly what I was missing. Every "the" was turning into a window manager shortcut.
--- sunkenpath | +1d | like 1
Any noticeable lag between halves?
--- numrowless | +2h | like 2
Not that I can feel when typing. Wake from sleep eats the first keypress occasionally, that's the only thing I notice.
--- thumbcluster | +11d | like 5
Done, switched over. Notes: pairing was painless, the first flash wasn't (reset *both* halves if they lose each other), and I now charge it on Sundays. Wouldn't go back to the TRRS cable.

=== 20d | | 1012 views | Dead column on a friend's 60%, diagnosis thread
--- solderwick | 0m | like 5
T, G and B dead, everything else fine. Posting the steps because I get asked how I go about it.

1. **Confirm it's the whole column.** Yes.
2. **Bridge with tweezers.** Shorting column to row right at the controller types a T. So controller and firmware are fine.
3. **Continuity** from the controller pin along the column. Pin to first via: beep. Via to the T switch: nothing.

So the trace is broken between the via and T. Under the T switch there's a scratch, shiny copper showing, the exact width of a screwdriver.
--- kaypad | +1h | like 2
How do you know which pin is which column? The board has no labels.
--- solderwick | +20m | like 4
Put one probe on a switch pin in that column and drag the other along the controller's pins until it beeps. If you have the firmware source the pin list is in there too, but dragging a probe is faster than finding the repo.
--- beigebox91 | +3h | laugh 6
"the exact width of a screwdriver" is a complete detective novel.
--- solderwick | +1d2h | like 7
Fixed. Scraped the mask back on both sides, tinned it, laid a strand of 30 AWG across, UV mask on top. T, G and B are back.

My friend says he has "no idea" how the scratch got there and owns one screwdriver.
--- oringo | +10m | laugh 5
Book two: The Friend

=== 178d | | 1466 views | Converter for an old terminal keyboard: scancodes make no sense
--- mothballmodel | 0m | like 3
Terminal board, 5-pin DIN, logic analyzer attached. Clock idles high, data looks sane. Press A and I get:

```
0x1C          (press)
0xF0 0x1C     (release)
```

That's normal set 2 stuff. But the odd keys on the left block send one code on press and *nothing* on release. Broken board, or am I broken?
--- beigebox91 | +2h | like 5
Neither. Many terminal boards default to make-only for some key groups. If it speaks set 3, you can tell it to send make/break for all keys: command `0xF8`.
--- mothballmodel | +1h20m | like 1
It answers `0xFA` to that. So it understood me?
--- beigebox91 | +15m | like 4
`0xFA` is ACK, so yes. Send it once after the keyboard finishes its self test, not before. If you're too early it'll ACK and then forget.
--- mothballmodel | +4h | love 5, like 4
All keys up and down now, every one. Added a 500 ms wait after `0xAA`. The converter is a cheap dev board in a film canister with a hole melted in it.

A keyboard older than my marriage just typed this sentence.
--- pcb_goblin | +9h | like 3
Please post the film canister.

=== 8d | | 402 views | Tape mod but for the PCB you can't return
--- quietrow | 0m
Borrowed-forever board, soldered, hollow as a drum. I'm allowed to do anything reversible. Where would you start, in order?
--- nylonfoam | +8m | like 5
My moment.

1. Painter's tape on the back of the PCB. Two layers. Avoid covering the USB port and any daughterboard connector. Peels off clean
2. A sheet of thin foam in the bottom of the case
3. Stop and listen
4. Only then, foam between plate and PCB, and it's soldered so you're not doing that one

Most of the hollow goes away at step 2.
--- brasswort | +40m | like 1
Or 300 g of something heavy stuck to the inside of the bottom case. Fully reversible.
--- pcb_goblin | +2h | like 6
Please use painter's or masking tape and not foil or anything metallic. It shouldn't need saying, and yet I've repaired one.
--- quietrow | +2d5h | like 4, thock 3
Steps 1 and 2 done, stopped, listened. It's gone from "drum" to "hardcover book closing". The owner may not get it back.
