#!/usr/bin/env python3
"""Runs in the container: plays one fight in MUGEN and reads the state its recorder helper prints.

MUGEN has no log per tick, but its debug text is drawn at a fixed place in a font of 3 by 5 pixels. Xvfb keeps
its screen in a file, so each drawn tick can be read from there without a screenshot program.
"""
import ctypes
import json
import mmap
import os
import struct
import subprocess
import sys
import time

DISPLAY = ":9"
# A key sent while tick t is on the screen moves a fighter in tick t + 2.
KEY_LEAD = 2
WIDTH, HEIGHT = 640, 480
TEXT_LEFT = 10
LINES = (466, 472)
FRAMES_LINE = 437
CELLS = 156
SHAPES_APART = 6
WHITE = bytes(1 if v == 255 else 0 for v in range(256))
FONT = {
    "0": "###/#.#/#.#/#.#/###", "1": "##./.#./.#./.#./###", "2": "##./..#/###/#../###",
    "3": "##./..#/##./..#/##.", "4": "#.#/#.#/###/..#/..#", "5": "###/#../###/..#/##.",
    "6": ".##/#../###/#.#/###", "7": "###/..#/..#/..#/..#", "8": "###/#.#/###/#.#/###",
    "9": "###/#.#/###/..#/##.", "-": ".../.../###/.../...", ".": ".../.../.../.../.#.",
    " ": ".../.../.../.../...",
}
# The fourth byte of a pixel holds nothing; 0 and 255 are the background and the debug text.
NOT_ALPHA = bytes(range(255)) + b"\0"
GLYPHS = {bytes(1 if c == "#" else 0 for c in rows if c != "/"): char for char, rows in FONT.items()}


class Screen:
    def __init__(self, path):
        self.file = open(path, "rb")
        self.map = mmap.mmap(self.file.fileno(), 0, prot=mmap.PROT_READ)
        header = struct.unpack(">25I", self.map[:100])
        self.stride = header[12]
        self.start = header[0] + header[19] * 12
        self.left = self.top = 0
        self.pictures = {}

    def white_row(self, y, x, width):
        at = self.start + (self.top + y) * self.stride + (self.left + x) * 4
        row = self.map[at:at + width * 4]
        red, green, blue = (row[c::4].translate(WHITE) for c in (0, 1, 2))
        return bytes(a & b & c for a, b, c in zip(red, green, blue))

    def text(self, y):
        rows = [self.white_row(y + i, TEXT_LEFT, CELLS * 4) for i in range(5)]
        chars = []
        for cell in range(0, CELLS * 4, 4):
            glyph = b"".join(row[cell:cell + 3] for row in rows)
            chars.append(GLYPHS.get(glyph, "?"))
        return "".join(chars).rstrip()

    def frame_skip(self):
        """What ends the first debug line, "Skip: A" (automatic) or a number; None when no debug text shows."""
        rows = [self.white_row(FRAMES_LINE + i, TEXT_LEFT, 300) for i in range(5)]
        filled = [x for x in range(300) if any(row[x] for row in rows)]
        if not filled:
            return None
        glyph = b"".join(row[filled[-1] - 2:filled[-1] + 1] for row in rows)
        return GLYPHS.get(glyph, "A")

    def shapes(self):
        """The boxes of what is drawn above the debug text and is neither black nor its white: left, top, right, bottom."""
        rows = []
        for y in range(FRAMES_LINE - 5):
            at = self.start + (self.top + y) * self.stride + self.left * 4
            row = self.map[at:at + WIDTH * 4]
            red, green, blue = (row[c::4] for c in (0, 1, 2))
            rows.append(bytes(bool(a | b | c) and (a & b & c) < 255 for a, b, c in zip(red, green, blue))
                        if any(row.translate(NOT_ALPHA)) else b"")
        drawn = [(y, row) for y, row in enumerate(rows) if any(row)]
        columns = sorted({x for _, row in drawn for x, on in enumerate(row) if on})
        boxes = []
        for x in columns:
            if boxes and x - boxes[-1][1] <= SHAPES_APART:
                boxes[-1][1] = x
            else:
                boxes.append([x, x])
        found = []
        for left, right in boxes:
            heights = [y for y, row in drawn if any(row[left:right + 1])]
            found.append([left, heights[0], right, heights[-1]])
        return found

    def picture(self, path):
        """Keeps the bytes only: a picture made now would take the time of the next ticks."""
        at = self.start + self.top * self.stride
        self.pictures[path] = self.map[at:at + HEIGHT * self.stride]

    def write_pictures(self):
        for path, pixels in self.pictures.items():
            rows = []
            for y in range(HEIGHT):
                at = y * self.stride + self.left * 4
                row = bytearray(pixels[at:at + WIDTH * 4])
                row[0::4], row[2::4] = row[2::4], row[0::4]
                row[3::4] = b"\xff" * WIDTH
                rows.append(bytes(row))
            command = ["convert", "-size", f"{WIDTH}x{HEIGHT}", "-depth", "8", "rgba:-", path]
            subprocess.run(command, input=b"".join(rows), check=True)


class Keyboard:
    def __init__(self):
        self.x11 = ctypes.CDLL("libX11.so.6")
        self.xtst = ctypes.CDLL("libXtst.so.6")
        self.x11.XOpenDisplay.restype = ctypes.c_void_p
        self.x11.XStringToKeysym.restype = ctypes.c_ulong
        self.x11.XKeysymToKeycode.argtypes = [ctypes.c_void_p, ctypes.c_ulong]
        self.x11.XFlush.argtypes = [ctypes.c_void_p]
        self.xtst.XTestFakeKeyEvent.argtypes = [ctypes.c_void_p, ctypes.c_uint, ctypes.c_int, ctypes.c_ulong]
        self.display = self.x11.XOpenDisplay(DISPLAY.encode())

    def send(self, key, down):
        code = self.x11.XKeysymToKeycode(self.display, self.x11.XStringToKeysym(key.encode()))
        self.xtst.XTestFakeKeyEvent(self.display, code, int(down), 0)

    def flush(self):
        self.x11.XFlush(self.display)

    def chord(self, *keys):
        for key in keys:
            self.send(key, True)
            self.flush()
            time.sleep(0.08)
        for key in reversed(keys):
            self.send(key, False)
            self.flush()
            time.sleep(0.08)


def output(*command):
    return subprocess.run(command, capture_output=True, text=True).stdout


def wait_for_match(log, limit=300):  # the first run in a home folder has Wine fill it, for minutes
    end = time.time() + limit
    while time.time() < end:
        time.sleep(0.3)
        if output("xdotool", "search", "--name", "M.U.G.E.N Error").strip():
            return False
        if os.path.exists(log) and "Match loop init" in open(log, encoding="latin-1").read():
            return True
    return False


def show_error(screen, path):
    """The error window opens at the end of its text: go to its start before the picture."""
    window = output("xdotool", "search", "--name", "M.U.G.E.N Error").split()
    if window:
        output("xdotool", "windowfocus", window[-1], "mousemove", "330", "300", "click", "1")
        output("xdotool", "key", "ctrl+Home")
        time.sleep(0.5)
    output("import", "-window", "root", path)


def draw_every_tick(screen, keyboard):
    """MUGEN leaves drawings out when the machine is late, unless told to skip none."""
    end = time.time() + 20
    while time.time() < end:
        skip = screen.frame_skip()
        if skip == "0":
            return
        if skip is None:
            keyboard.chord("Control_L", "d")
        else:
            keyboard.chord("Control_L", "f")
        time.sleep(0.3)
    sys.exit("the frame skip could not be turned off")


def parse(screen):
    """The numbers on the screen, or None when they are not the recorder's or are half drawn."""
    first, second = screen.text(LINES[0]), screen.text(LINES[1])
    if "?" in first or "?" in second:
        return None
    try:
        numbers = [float(n) for n in (first + " " + second).split()]
    except ValueError:
        return None
    if len(numbers) < 5 or numbers[0] != numbers[-1]:
        return None
    return first + " " + second


def record(screen, keyboard, plan):
    keys = {}
    for t, key, down in plan["keys"]:
        keys.setdefault(t, []).append((key, down))
    shots = set(plan["shots"])
    shapes = {}
    seen, clock, last_new, last_change = {}, -1, time.time(), time.time()
    while time.time() - last_new < plan["patience"]:
        time.sleep(0.0008)
        line = parse(screen)
        if line is None or line != parse(screen):
            if time.time() - last_change > 1.0:
                keyboard.chord("Control_L", "d")
                time.sleep(0.15)
                last_change = time.time()
            continue
        last_change = time.time()
        tick, now, _, round_number = (int(n) for n in line.split()[:4])
        if (round_number, tick) in seen:
            continue
        if round_number > plan["rounds"]:
            break
        seen[round_number, tick] = line
        last_new = time.time()
        if now != clock:
            for t in range(max(clock, 0), now + 1) if now > 0 else ():
                for key, down in keys.pop(t + KEY_LEAD, ()):
                    keyboard.send(key, down)
            keyboard.flush()
        clock = now
        if plan["shapes"] and now >= plan["shapes"]:
            shapes[now] = screen.shapes()
        if now in shots:
            screen.picture(f"{plan['out']}-{now:04d}.png")
        if plan["last"] and now >= plan["last"]:
            break
    if plan["shapes"]:
        with open(plan["out"] + "-shapes.json", "w") as out:
            json.dump(shapes, out)
    return [seen[t] for t in sorted(seen)]


def main():
    plan = json.load(open(sys.argv[1]))
    os.environ.update(HOME="/h", WINEPREFIX="/h/wp", WINEDEBUG="-all", DISPLAY=DISPLAY,
                      LIBGL_ALWAYS_SOFTWARE="1", WINEDLLOVERRIDES="mscoree,mshtml=")
    os.makedirs("/tmp/fb", exist_ok=True)
    quiet = {"stdout": subprocess.DEVNULL, "stderr": subprocess.DEVNULL}
    subprocess.Popen(["Xvfb", DISPLAY, "-screen", "0", "1024x768x24", "-fbdir", "/tmp/fb"], **quiet)
    time.sleep(1)
    os.chdir("/m")
    if os.path.exists("mugen.log"):
        os.remove("mugen.log")
    subprocess.Popen(["wine", "mugen.exe", *plan["arguments"]], **quiet)
    started = wait_for_match("mugen.log")
    screen = Screen("/tmp/fb/Xvfb_screen0")
    if not started:
        show_error(screen, plan["out"] + "-error.png")
        sys.exit("MUGEN refused the match, see " + plan["out"] + "-error.png")
    window = output("xdotool", "search", "--name", "M.U.G.E.N").split()[-1]
    output("xdotool", "windowfocus", window, "mousemove", "1020", "760")
    place = dict(l.split("=") for l in output("xdotool", "getwindowgeometry", "--shell", window).split())
    screen.left, screen.top = int(place["X"]), int(place["Y"])
    keyboard = Keyboard()
    draw_every_tick(screen, keyboard)
    lines = record(screen, keyboard, plan)
    if not lines:
        screen.picture(plan["out"] + "-error.png")
        screen.write_pictures()
        sys.exit("nothing could be read, see " + plan["out"] + "-error.png")
    with open(plan["out"] + ".txt", "w") as out:
        out.write("\n".join(lines) + "\n")
    screen.write_pictures()
    output("wineserver", "-k")


main()
