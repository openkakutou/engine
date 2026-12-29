#!/usr/bin/env python3
"""Plays a drill match in MUGEN 1.1 beta 1 and compares its state with the one recorded on Ikemen GO.

    witness.py play    -m <MUGEN folder> -w <work folder> <match folder>...
    witness.py compare -w <work folder> <match folder>...
    witness.py table   <match folder>...     (the verdicts, mugen.json, as docs/mugen-witness.md shows them)

See docs/mugen-witness.md. MUGEN and what is copied from it stay in the work folder.
"""
import argparse
import itertools
import json
import os
import re
import shutil
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
REFERENCE = os.path.join(HERE, "..", "..", "testdata", "reference")
IMAGE = "mugen-wine"
RECORDER = 7777
# The animation the explods show when they are looked at alone: one sprite that does not change.
MARK = 7778
# The ids MUGEN gives to P1, P2, P3 and P4: the members of a side follow each other.
IDS = {2: [56, 57], 4: [56, 58, 57, 59]}
CLOCK = 59
TAG = 29
PLACE = 7900
RUNS = 2
# RoundState 2 lasts the time and 108 ticks more, seen on drill-timeover: 49 before the fighters get control and the
# clock starts, and the 60 of the count 0.
TIME_BEFORE_CLOCK = 109
# Time for the player to choose what the debug text shows, before the first fight.
WAIT_BEFORE_INTRO = 400

# What each fighter notes at the start of its turn, which is the state the tick before ended in.
# name, expression, the variable that holds it, the format it is printed in
NOTES = [
    ("st", "StateNo", "var(30)", "%d"),
    ("time", "Time", "var(31)", "%d"),
    ("an", "Anim", "var(32)", "%d"),
    ("x", "Pos X + CameraPos X", "fvar(30)", "%.3f"),
    ("y", "Pos Y", "fvar(31)", "%.3f"),
    ("vx", "Vel X", "fvar(32)", "%.3f"),
    ("vy", "Vel Y", "fvar(33)", "%.3f"),
    ("life", "Life", "var(33)", "%d"),
    ("pow", "Power", "var(34)", "%d"),
    ("flags", "ctrl * 100 + (movetype = A) * 10 + (movetype = H) * 20 + (statetype = C) + (statetype = A) * 2"
              " + (statetype = L) * 3", "var(35)", "%d"),
    ("mc", "MoveContact", "var(36)", "%d"),
    ("mh", "MoveHit", "var(37)", "%d"),
    ("mg", "MoveGuarded", "var(38)", "%d"),
    ("over", "MatchOver", "var(39)", "%d"),
]
NOT_PRINTED_FOR_FOUR = {"time", "an", "mg", "over"}

KEYS = [{"U": "Up", "D": "Down", "L": "Left", "R": "Right"}, {"U": "w", "D": "s", "L": "a", "R": "k"}]

# Triggers of Ikemen GO alone that MUGEN's own triggers can say. PLAYER is the number of the copy's player.
# MUGEN's RoundState 2 begins 49 ticks before the fighters get control, and puts them back in state 0 then: the
# characters are told that the fight begins with control, as in Ikemen GO.
TRANSLATIONS = [
    (r"\bRoundState\b", "(RoundState - (RoundState = 2 && var(58) < 50))"),
    (r"\(EnemyNear, PlayerNo\)", "(2 + 2 * ((EnemyNear, ID) = 59))"),
    (r"\bPlayerNo\b", "PLAYER"),
    (r"100 \* ReceivedHits \+ ReceivedDamage", "100 * GetHitVar(hitcount)"),
    (r"100 \* ComboCount \+ EnemyNear, ReceivedHits", "EnemyNear, GetHitVar(hitcount)"),
    (r"\bTimeRemaining\b", "(TIMELIMIT - var(58))"),
    (r" \+ 64 \* WinClutch", ""),
    (r"\(EnemyNear, EnemyNear, StateNo\)", "0"),
]
# Controllers that hold one of these are left out of the copy.
IKEMEN_ONLY = re.compile(r"\bmap\s*\(|= *MapSet|= *ModifyPlayer|\bGlobalNoKO\b|\bRunOrder\b|\bScreenWidth\b|\(P2, |\bRoundsWon\b|\bRoundTime\b|= *TagIn|\bSfloor\b|\bFirstAttack\b", re.IGNORECASE)


def read(path):
    with open(path, encoding="latin-1", newline="") as source:
        return source.read().replace("\r\n", "\n")


def write(path, text):
    with open(path, "w", encoding="latin-1", newline="") as out:
        out.write(text.replace("\n", "\r\n"))


def controller(kind, lines, trigger="1"):
    head = ["[State -2, Witness]", f"type = {kind}", f"trigger1 = {trigger}"]
    return "\n".join(head + lines + ["ignorehitpause = 1", "", ""])


class Script:
    """inputs.txt: who enters which state in which tick, and the keys that only keys can give."""

    def __init__(self, folder):
        self.actions, self.holds, self.recoveries = [], [], []
        text = read(os.path.join(folder, "inputs.txt"))
        text, *later = text.split("# the second round:")
        self.later_state = int(later[0].split()[0]) if later else None
        for tick, rest in re.findall(r"^# tick (\d+): (.*)$", text, re.MULTILINE):
            rest = re.sub(r"\([^()]*(\([^()]*\)[^()]*)*\)", "", rest)
            for first, last, state in re.findall(r"\bP(\d)(?: to P(\d))? (\d{4,5})\b", rest):
                for player in range(int(first), int(last or first) + 1):
                    self.actions.append((int(tick), player, int(state)))
        acting = {(t + d, p) for t, p, _ in self.actions for d in (0, 1)}
        self.length = 0
        before = {}
        for line in text.splitlines():
            if not line or line.startswith("#") or line == "sync":
                continue
            frames, *players = line.split()
            for player, keys in enumerate(players, 1):
                self.read_keys(player, keys, (self.length + 1, self.length + int(frames)), acting, before)
            self.length += int(frames)
        self.actions.sort()

    def read_keys(self, player, keys, ticks, acting, before):
        if "s" in keys and "s" not in before.get(player, ""):
            self.actions.append((ticks[0], player, PLACE))
        if keys == "xy":
            self.recoveries.append((ticks[0], player))
        before[player] = keys
        if (ticks[0], player) in acting or player > 2:
            keys = ""
        for key in keys:
            if key in KEYS[player - 1]:
                self.holds.append((ticks[0], ticks[1], player, key))

    def key_events(self):
        events = []
        for first, last, player, key in self.holds:
            name = KEYS[player - 1][key]
            joined = any(h[0] == last + 1 and h[2:] == (player, key) for h in self.holds)
            joins = any(h[1] == first - 1 and h[2:] == (player, key) for h in self.holds)
            if not joins:
                events.append((first, name, True))
            if not joined:
                events.append((last + 1, name, False))
        return sorted(events)


class Match:
    def __init__(self, folder):
        self.folder = folder.rstrip("/")
        self.name = os.path.basename(self.folder)
        self.settings = json.loads(read(os.path.join(folder, "match.json")))
        self.script = Script(folder)
        self.players = [self.settings[f"p{n}"] for n in range(1, 5) if f"p{n}" in self.settings]
        # A match of the corrected rules is recorded on a nightly, and its trace has the nightly's name.
        recorded = self.settings.get("recordedOn", "ikemen")
        with open(os.path.join(folder, recorded + ".jsonl")) as trace:
            self.ikemen = [json.loads(line) for line in trace]
        self.fight = next(f["t"] for f in self.ikemen if f["rs"] == 2)

    def notes(self):
        if len(self.players) == 4:
            return [n for n in NOTES if n[0] not in NOT_PRINTED_FOR_FOUR]
        return NOTES


def notes_of_a_fighter(match):
    """The clock counts as the recording does: its value in the first tick of the fight is the recording's."""
    text = controller("VarSet", [f"var({CLOCK}) = GameTime - {match.fight}"], "RoundState < 2 && RoundNo = 1")
    text = text.replace(f"GameTime - {match.fight}", f"GameTime - {match.fight - 1}")
    text += controller("VarSet", ["var(58) = 0"], "RoundState < 2")
    text += controller("VarAdd", ["var(58) = 1"], "RoundState = 2")
    for _, expression, variable, _ in match.notes():
        text += controller("VarSet", [f"{variable} = {expression}"])
    return text + controller("VarSet", [f"var({TAG}) = GameTime"])


def recorder(match):
    """The helper that prints the notes. It moves in every pause; a fighter that did not act this tick is read directly."""
    text = f"""[State -2, Witness]
type = Helper
triggerall = PLAYER = 1
trigger1 = NumHelper({RECORDER}) = 0
name = "witness"
id = {RECORDER}
stateno = {RECORDER}
pos = 0,0
postype = p1
pausemovetime = 99999999
supermovetime = 99999999
ignorehitpause = 1

"""
    return text


def recorder_state(match):
    head = ["[Statedef %d]" % RECORDER, "type = S", "movetype = I", "physics = N", "anim = %d" % RECORDER, "ctrl = 0", "", ""]
    text = "\n".join(head)
    text += controller("ScreenBound", ["value = 0", "movecamera = 0,0"])
    text += controller("NotHitBy", ["value = SCA", "time = 1"])
    clock = f"GameTime - (PlayerID({IDS[2][0]}), var({CLOCK}))"
    text += controller("DisplayToClipboard", ['text = "%d %d %d %d "', f"params = Time, {clock}, RoundState, RoundNo"])
    half = len(match.players) // 2
    for player in range(len(match.players)):
        text += notes_printed(match, IDS[len(match.players)][player])
        if player == half - 1:
            text += controller("AppendToClipboard", ['text = "\\n"'])
    text += controller("AppendToClipboard", ['text = "%d"', "params = Time"])
    return text


def notes_printed(match, player):
    acted = f"(PlayerID({player}), var({TAG})) = GameTime"
    text = controller("AppendToClipboard", ['text = "%d "', f"params = {acted}"])
    for _, expression, variable, form in match.notes():
        names = re.sub(r"\b(CameraPos X|MoveContact|MoveHit|MoveGuarded|MatchOver|StateNo|Time|Anim|Pos X|Pos Y|Vel X|Vel Y|Life"
                       r"|Power|ctrl|movetype = \w|statetype = \w)", rf"(PlayerID({player}), \1)", expression)
        value = f"ifelse({acted}, (PlayerID({player}), {variable}), {names})"
        text += controller("AppendToClipboard", [f'text = "{form} "', f"params = {value}"])
    return text


def later_rounds(state):
    """In a round after the first both fighters are placed, then P1 acts, as soon as they have the control."""
    head = "[State -1, a later round]\ntype = ChangeState\ntriggerall = RoundNo > 1 && RoundState = 2 && ctrl\n"
    placed = head + f"trigger1 = PrevStateNo != {PLACE}\nvalue = {PLACE}\n\n"
    if state == PLACE:
        return placed
    return head + f"trigger1 = PrevStateNo = {PLACE}\nvalue = {state}\n\n" + placed


def actions_of(match, player):
    text = "[Statedef -1]\n\n[State -1, MUGEN wants one controller at least]\ntype = Null\ntrigger1 = 1\n\n"
    if match.script.later_state:
        text += later_rounds(match.script.later_state if player == 1 else PLACE)
    for tick, who, state in match.script.actions:
        if who == player:
            text += (f"[State -1, tick {tick}]\ntype = ChangeState\nvalue = {state}\ntriggerall = ctrl\n"
                     f"trigger1 = GameTime - var({CLOCK}) = {tick}\n\n")
    return text


def common_states(match, player, mugen):
    """MUGEN's own common states, where the recovery from a fall is asked for by the time instead of two buttons."""
    ticks = [tick for tick, who in match.script.recoveries if who == player]
    asked = " || ".join(f"GameTime - var({CLOCK}) = {tick}" for tick in ticks) or "0"
    text = read(os.path.join(mugen, "data", "common1.cns"))
    return re.sub(r'Command = "recovery"', lambda _: f"({asked})", text, flags=re.IGNORECASE)


def without_ikemen(text, player, match):
    blocks = re.split(r"(?m)^(?=\[)", text)
    text = "".join(b for b in blocks if not IKEMEN_ONLY.search(re.sub(r";.*", "", b)))
    for pattern, replacement in TRANSLATIONS:
        text = re.sub(pattern, replacement, text, flags=re.IGNORECASE)
    text = text.replace("TIMELIMIT", str(match.settings.get("time", 99) * 60 + TIME_BEFORE_CLOCK))
    return text.replace("PLAYER", str(player))


def explods_alone():
    """Hides everything but the explods, so that player.py finds where they are: no trigger tells it."""
    return (controller("AssertSpecial", ["flag = invisible", "flag2 = nobardisplay", "flag3 = noshadow"])
            + controller("AssertSpecial", ["flag = nobg", "flag2 = nofg"]))


def write_character(match, number, mugen, options):
    """A copy of the player's character whose actions are triggered by the time of the match, and that notes its state."""
    source = os.path.join(REFERENCE, match.players[number - 1])
    folder = os.path.join(mugen, "chars", f"witness{number}")
    os.makedirs(folder)
    definition = read(source)
    files = dict(re.findall(r"(?m)^(\w+)\s*=\s*([^;\n]*?)\s*(?:;.*)?$", definition))
    origin = os.path.dirname(source)
    for kind in ("cns", "sprite", "sound"):
        shutil.copy(os.path.join(origin, files[kind]), folder)
    commands = read(os.path.join(origin, files["cmd"])).split("[Statedef -1]")[0]
    write(os.path.join(folder, files["cmd"]), commands + actions_of(match, number))
    states = without_ikemen(read(os.path.join(origin, files["st"])), number, match)
    if "[Statedef -2]" not in states:
        states += "\n[Statedef -2]\n"
    notes = notes_of_a_fighter(match) + recorder(match)
    if options.explods:
        notes += explods_alone()
        states = re.sub(r"(?m)^(type = Explod\n(?:(?!\[).*\n)*?anim = )200$", rf"\g<1>{MARK}", states)
    states = states.replace("[Statedef -2]", "[Statedef -2]\n\n" + notes.replace("PLAYER", str(number)), 1)
    write(os.path.join(folder, files["st"]), states + "\n" + recorder_state(match))
    write(os.path.join(folder, files["stcommon"]), common_states(match, number, mugen))
    animations = read(os.path.join(origin, files["anim"])) + f"\n[Begin Action {RECORDER}]\n0,99, 0,0, -1\n"
    animations += f"\n[Begin Action {MARK}]\n0,0, 0,0, -1\n"
    write(os.path.join(folder, files["anim"]), animations)
    write(os.path.join(folder, f"witness{number}.def"), definition)


def set_options(mugen, match, speed, options):
    config = os.path.join(mugen, "data", "mugen.cfg")
    text = read(config)
    before, config_part = text.split("[Config]", 1)
    before = re.sub(r"(?m)^Time *=.*", f"Time = {match.settings.get('time', 99)}", before)
    before = re.sub(r"(?m)^motif *=.*", "motif = data/mugen1/system.def", before)
    for key, value in {"GameSpeed": speed, "GameWidth": 640, "GameHeight": 480}.items():
        config_part = re.sub(rf"(?m)^{key} *=.*", f"{key} = {value}", config_part, count=1)
    # Ctrl-D and Ctrl-F choose what the debug text shows; as buttons of P2 they would skip the intro.
    config_part = re.sub(r"(?s)(\[P2 Keys\].*?\nRight *= )100(.*?\nA *= )102", r"\g<1>107\g<2>118", config_part)
    write(config, before + "[Config]" + config_part)
    fight = os.path.join(mugen, "data", "mugen1", "fight.def")
    timings = {"start.waittime": WAIT_BEFORE_INTRO + options.later,
               "ctrl.time": match.settings["timings"]["ctrlTime"], "over.time": match.settings["timings"]["overTime"]}
    text = read(fight)
    for key, value in timings.items():
        text = re.sub(rf"(?m)^{re.escape(key)} *=.*", f"{key} = {value}", text)
    write(fight, text)


def arguments(match, options):
    names = [f"witness{n}" for n in range(1, len(match.players) + 1)]
    command = names[:2]
    for number, name in enumerate(names[2:], 3):
        command += [f"-p{number}", name]
    command += ["-s", "stage0", "-rounds", str(match.settings.get("rounds", 1))]
    for side in (1, 2):
        if f"p{side}life" in match.settings:
            command += [f"-p{side}.life", str(match.settings[f"p{side}life"])]
    return command + ["-nosound", "-nojoy", "-sessionseed", str(options.seed or match.settings["seed"])]


def play(match, options):
    work = os.path.join(os.path.abspath(options.work), match.name)
    shutil.rmtree(work, ignore_errors=True)
    os.makedirs(work)
    mugen = os.path.join(work, "m")
    shutil.copytree(options.mugen, mugen)
    for number in range(1, len(match.players) + 1):
        write_character(match, number, mugen, options)
    usual = 20 if match.script.holds else 60
    speed = options.speed or (12 if options.explods else usual)
    set_options(mugen, match, speed, options)
    runs = []
    for number in range(1, options.most_runs + 1):
        runs.append(run(match, options, work, number))
        lines = agreed(runs)
        if lines is not None:
            break
    if lines is None:
        sys.exit(f"{match.name}: no two runs agree on every tick")
    keep(match, lines, work)
    print(f"{match.name}: {len(lines)} ticks, the same in two runs of {len(runs)}")
    if options.explods:
        print_shapes(match, work, len(runs))
    shutil.rmtree(mugen)


def print_shapes(match, work, runs):
    """Where the explods are in each tick, in pixels of a screen of 640 by 480: left, top, right and bottom."""
    seen = [json.loads(read(os.path.join(work, f"run{number}-shapes.json"))) for number in range(1, runs + 1)]
    for tick in sorted(set(seen[0]) & set(seen[1]), key=int):
        first, second = seen[0][tick], seen[1][tick]
        if int(tick) >= match.fight and (first or second):
            print(f"  {tick}: {first}" + ("" if first == second else f" and {second}: NOT THE SAME"))


def run(match, options, work, number):
    plan = {"arguments": arguments(match, options), "keys": match.script.key_events(), "out": f"/r/run{number}",
            "last": options.last or (0 if match.settings.get("rounds", 1) > 1 else match.script.length),
            "rounds": len(ikemen_rounds(match.ikemen)), "patience": options.patience, "shots": options.shot, "shapes": match.script.actions[0][0] if options.explods else 0}
    with open(os.path.join(work, "plan.json"), "w") as out:
        json.dump(plan, out)
    home = os.path.abspath(options.home)
    mounts = [f"{work}/m:/m", f"{work}:/r", f"{home}:/h", f"{HERE}/player.py:/player.py:ro"]
    command = ["docker", "run", "--rm", "--init", "--name", f"mugen-witness-{os.getpid()}", "--user", f"{os.getuid()}:{os.getgid()}"]
    for mount in mounts:
        command += ["-v", mount]
    subprocess.run(command + [IMAGE, "python3", "/player.py", "/r/plan.json"], check=True)
    return read_run(match, os.path.join(work, f"run{number}.txt"))


def read_run(match, path):
    lines = read(path).splitlines()
    first = next(line.split() for line in lines if line.split()[2] == "2")
    if int(first[1]) != match.fight:
        sys.exit(f"{path}: read from tick {first[1]} only")
    # The helper's own time runs in the pauses too, but a button can skip the intro, and then it starts later.
    offset = int(first[1]) - int(first[0])
    ticks = {}
    for line in lines:
        tick, *fields, _ = line.split()
        tick = int(tick) + offset
        ticks[int(fields[2]), tick] = " ".join([str(tick), *fields])
    return ticks


def agreed(runs):
    """The ticks of the first two runs that are the same in all of them, None when there are no such two.

    On a busy machine a run can miss a tick, or have a key that comes a tick late.
    """
    longest = max(last_tick(list(run.values())) for run in runs)
    for one, other in itertools.combinations(runs, RUNS):
        common = sorted(set(one) & set(other))
        if any(one[key] != other[key] for key in common):
            continue
        lines = [one[key] for key in common]
        round_number, tick = last_tick(lines)
        if round_number == longest[0] and tick >= longest[1] - 1 and not missing_ticks(lines):
            return lines
    return None


def fight_ticks(lines):
    """The round and the tick of each line, once the first fight has started. The ticks run in the pauses too."""
    for line in lines:
        tick, _, round_state, round_number = (int(n) for n in line.split()[:4])
        if round_number > 1 or round_state >= 2:
            yield round_number, tick


def missing_ticks(lines):
    ticks = list(fight_ticks(lines))
    return any(a[0] == b[0] and b[1] != a[1] + 1 for a, b in zip(ticks, ticks[1:]))


def last_tick(lines):
    return max(fight_ticks(lines), default=(0, 0))


def keep(match, lines, work):
    """One JSON object per tick, with the names of ikemen.jsonl. A note is the state the tick before ended in."""
    names = [n[0] for n in match.notes()]
    round_state, round_number = 0, 1
    with open(os.path.join(work, "mugen.jsonl"), "w") as out:
        for line in lines:
            numbers = [float(n) for n in line.split()]
            frame = {"t": int(numbers[0]) - 1, "rs": round_state, "round": round_number, "p": []}
            round_state, round_number = int(numbers[2]), int(numbers[3])
            width = len(names) + 1
            for player in range(len(match.players)):
                values = numbers[4 + player * width:4 + (player + 1) * width]
                fighter = dict(zip(["acted"] + names, values))
                flags = int(fighter.pop("flags"))
                fighter.update(ctrl=flags >= 100, mt="IAH"[flags // 10 % 10], sty="SCAL"[flags % 10])
                frame["p"].append(fighter)
            out.write(json.dumps(frame) + "\n")


COMPARED = ["st", "life", "pow", "ctrl", "mc", "mg", "over"]


def by_round(frames, round_of):
    """The frames of each round by the ticks since its fight started: the two programs do not start one alike."""
    rounds, starts = {}, {}
    for frame in frames:
        number = round_of(frame)
        if frame["rs"] == 2:
            starts.setdefault(number, frame["t"])
        if number in starts:
            rounds.setdefault(number, {})[frame["t"] - starts[number]] = frame
    return rounds


def ikemen_rounds(frames):
    """The recording does not number its rounds: one starts when the round state goes back."""
    number, before, numbers = 1, 0, {}
    for frame in frames:
        if frame["rs"] < before:
            number += 1
        before = frame["rs"]
        numbers[frame["t"]] = number
    return by_round(frames, lambda f: numbers[f["t"]])


def scenes(match, rounds):
    """What is compared at a time: from an action to the next placing, or a whole round when nobody acts."""
    actions = match.script.actions
    starts = sorted({t for t, _, state in actions if state != PLACE and t >= match.fight})
    places = sorted({t for t, _, state in actions if state == PLACE}) + [match.script.length]
    if not starts:
        return [(number, 0, max(ticks) + 1, f"round {number}") for number, ticks in sorted(rounds.items())]
    found, end = [], 0
    for start in starts:
        if start < end:
            continue
        end = min([p for p in places if p > start] or [match.script.length])
        actors = ", ".join(f"P{p} {s} at {t}" for t, p, s in actions if start <= t < end)
        found.append((1, start - match.fight, end - match.fight, actors))
    return found


def compare(match, options):
    """For each scene and fighter, the values each field takes and when, as value@tick; "=" when both give the same."""
    path = os.path.join(options.work, match.name, "mugen.jsonl")
    mugen = by_round(map(json.loads, open(path)), lambda f: f["round"])
    ikemen = ikemen_rounds(match.ikemen)
    for number, start, end, title in scenes(match, ikemen):
        first = match.fight if number == 1 else 0
        print(f"{match.name} {start + first}-{end + first}: {title}")
        for player in range(len(match.players)):
            sides = [Values(rounds.get(number, {}), player, range(start, end), first) for rounds in (mugen, ikemen)]
            compare_fighter(f"P{player + 1}", *sides)


class Values:
    def __init__(self, frames, player, ticks, first):
        self.first = first
        self.fighters = {t: frames[t]["p"][player] for t in ticks if t in frames}

    def changes(self, field):
        found = []
        for tick, fighter in self.fighters.items():
            value = fighter.get(field)
            if value is None:
                return []
            value = int(value) if float(value).is_integer() else round(value, 2)
            if not found or found[-1][0] != value:
                found.append((value, tick + self.first))
        return found

    def place(self, tick):
        return self.fighters[tick]["x"], self.fighters[tick]["y"]


def compare_fighter(name, mugen, ikemen):
    for field in COMPARED:
        ours, theirs = mugen.changes(field), ikemen.changes(field)
        if not ours or not theirs:
            continue
        if ours == theirs:
            if field == "st":
                print(f"  {name} st = {shown(ours)}")
            continue
        if one_tick_later(ours, theirs):
            print(f"  {name} {field} ~ {shown(ours)} (some a tick later in Ikemen GO)")
            continue
        print(f"  {name} {field} MUGEN      {shown(ours)}\n  {name} {field} Ikemen GO  {shown(theirs)}")
    apart = [t for t in mugen.fighters if t in ikemen.fighters
             and any(abs(a - b) > 0.02 for a, b in zip(mugen.place(t), ikemen.place(t)))]
    if apart:
        first, last = apart[0], apart[-1]
        print(f"  {name} position differs on {len(apart)} ticks, "
              + ", ".join(f"at {t + mugen.first} MUGEN {point(mugen.place(t))} Ikemen GO {point(ikemen.place(t))}"
                          for t in (first, last)))


def one_tick_later(ours, theirs):
    if len(ours) != len(theirs):
        return False
    return all(a[0] == b[0] and 0 <= b[1] - a[1] <= 1 for a, b in zip(ours, theirs))


def shown(changes):
    text = " ".join(f"{value}@{tick}" for value, tick in changes[:24])
    return text + (" ..." if len(changes) > 24 else "")


def point(place):
    return "({:.2f}, {:.2f})".format(*place)


DOCUMENT = os.path.join(HERE, "..", "..", "docs", "mugen-witness.md")
TABLE_START, TABLE_END = "<!-- verdicts -->\n", "<!-- /verdicts -->"


def write_table(folders):
    """Puts the verdicts written beside the matches in the document, so that they are kept in one place."""
    rows = ["| Match | Tick | Rule | Verdict | Seen in MUGEN, and the source |", "|---|---|---|---|---|"]
    left_out = ["", "| Match | Not played in MUGEN | Why |", "|---|---|---|"]
    for folder in sorted(folders):
        name = os.path.basename(folder.rstrip("/"))
        verdicts = json.loads(open(os.path.join(folder, "mugen.json"), encoding="utf-8").read())
        for rule in verdicts["rules"]:
            told = ". ".join(rule[key] for key in ("seen", "source") if key in rule)
            verdict = rule["verdict"] + (" **(a player can see it)**" if rule.get("visible") else "")
            rows.append(f"| {name} | {rule['at']} | {rule['rule']} | {verdict} | {told} |")
        if verdicts["leftOut"]:
            part = "the match" if verdicts["played"] == "no" else "a part"
            left_out.append(f"| {name} | {part} | {verdicts['leftOut']} |")
    with open(DOCUMENT, encoding="utf-8") as source:
        text = source.read()
    before, rest = text.split(TABLE_START)
    after = rest.split(TABLE_END)[1]
    with open(DOCUMENT, "w", encoding="utf-8") as out:
        out.write(before + TABLE_START + "\n".join(rows + left_out) + "\n" + TABLE_END + after)


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("command", choices=["play", "compare", "table"])
    parser.add_argument("matches", nargs="+")
    parser.add_argument("-m", "--mugen", help="a folder with MUGEN 1.1 beta 1, only read")
    parser.add_argument("-w", "--work", default=".", help="where the copies and the traces go")
    parser.add_argument("--home", help="the home folder of Wine (by default <work>/home)")
    parser.add_argument("--speed", type=int, help="ticks a second; 20 when keys are held, 12 to look for explods, else 60")
    parser.add_argument("--seed", type=int, help="another seed than the match's")
    parser.add_argument("--later", type=int, default=0,
                        help="start the fight this many ticks later: who wins some clashes changes with it")
    parser.add_argument("--explods", action="store_true", help="hide the rest and tell where the explods are drawn")
    parser.add_argument("--last", type=int, help="stop at this tick")
    parser.add_argument("--most-runs", type=int, default=8, help="give up when no two of this many runs agree")
    parser.add_argument("--patience", type=int, default=12, help="seconds without a new tick that end a match")
    parser.add_argument("--shot", type=int, action="append", default=[], help="keep a picture of this tick")
    options = parser.parse_args()
    if options.command == "table":
        write_table(options.matches)
        return
    options.home = options.home or os.path.join(options.work, "home")
    if options.home:
        os.makedirs(options.home, exist_ok=True)  # Docker would make it, for root alone
    for folder in options.matches:
        match = Match(folder)
        if options.command == "play":
            play(match, options)
        compare(match, options)


main()
