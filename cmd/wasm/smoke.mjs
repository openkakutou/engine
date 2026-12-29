#!/usr/bin/env node
// smoke.mjs is a Node.js verification harness for the WASM entrypoint built
// from this directory (see main.go) — it exercises the module the same way
// a browser consumer would (fetch/instantiate the .wasm, call the exposed
// global functions, read back the result), without requiring an actual
// browser. It is not part of `go test` — syscall/js glue cannot run under
// the plain Go toolchain — and doubles as a minimal usage example for a JS
// consumer, mirroring character/cmd/wasm's own smoke.mjs.
//
// Usage: node cmd/wasm/smoke.mjs [path/to/engine.wasm]
// (defaults to ./engine.wasm, relative to the repo root)

import { execSync } from "node:child_process";
import { readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..", "..");
const wasmPath = path.resolve(process.argv[2] || path.join(repoRoot, "engine.wasm"));

const goroot = execSync("go env GOROOT").toString().trim();
const wasmExecPath = path.join(goroot, "lib", "wasm", "wasm_exec.js");

// wasm_exec.js defines a global `Go` constructor; importing it for its
// side effect is the same pattern used to load it in a browser <script> tag.
await import(`file://${wasmExecPath}`);

const go = new globalThis.Go();
const { instance } = await WebAssembly.instantiate(readFileSync(wasmPath), go.importObject);
go.run(instance); // does not return: keeps the Go runtime (and its registered functions) alive

function assert(condition, message) {
	if (!condition) {
		console.error(`FAIL: ${message}`);
		process.exitCode = 1;
	} else {
		console.log(`ok - ${message}`);
	}
}

function call(fn, request) {
	const result = fn(JSON.stringify(request));
	return { data: result.data === null ? null : JSON.parse(result.data), error: result.error };
}

// --- fixture data: a minimal, self-authored two-state character (idle ->
// attack), the same "styled after real MUGEN/Ikemen idioms, not a literal
// downloaded file" convention this repo's own kfm_idle.cns/kfm_idle.zss
// testdata fixtures already established (see statemachine/testdata,
// zssexec/testdata) -- see the integration test's own testdata for the
// richer, file-based version of the same idea. ---
const attackerStates = {
	0: {
		number: 0, type: "S", moveType: "I", physics: "S", anim: 0, ctrl: true,
		controllers: [
			{ type: "ChangeState", triggers: ['Command = "atk"'], parameters: { value: "200" } },
		],
	},
	200: {
		number: 200, type: "S", moveType: "A", physics: "S", anim: 200, ctrl: false,
		controllers: [
			// Ikemen GO hits only with an attr; the controllers run on the
			// state's second tick (Time = 1), the tick after the transition,
			// since a new state runs in the tick it is entered.
			{ type: "HitDef", triggers: ["Time = 1"], parameters: { attr: "S, NA", damage: "30" } },
			// PowerAdd fires alongside the HitDef, on the same tick the attack
			// starts -- exercises the power/meter contract (backlog item 019)
			// through the same real WASM round trip as everything else here.
			// The value (2000) is deliberately large enough that a second
			// application (see the post-reset tick below) proves the
			// DefaultMaxPower (3000) clamp, not just plain addition.
			{ type: "PowerAdd", triggers: ["Time = 1"], parameters: { value: "2000" } },
			// PlaySnd fires alongside HitDef/PowerAdd on the same tick --
			// exercises the sound-trigger-events contract (backlog item 020)
			// through the real WASM round trip, not just the Go unit tests.
			{ type: "PlaySnd", triggers: ["Time = 1"], parameters: { value: "1,3" } },
			// An engine-unsupported controller type fires on the same tick:
			// tick's response must name it, lower-cased, under `unsupported`.
			{ type: "DisplayToClipboard", triggers: ["Time = 1"], parameters: {} },
		],
	},
};
// The defender's states come from a .zss script, not .cns (backlog item 054):
// its state 0 calls a function nobody defined, which Tick skips and reports
// under `skippedCalls` (Ikemen GO logs it and runs on, bytecode.go:5050-5069).
const defenderScripts = [{
	blocks: [{
		kind: "Statedef", number: 0, headerParams: { type: "S", movetype: "I", physics: "S", anim: "0", ctrl: "1" },
		params: [], ret: [], body: "call Nope();",
	}],
}];
const attackerAnimations = [
	{ number: 0, frames: [{ group: 0, image: 0, x: 0, y: 0, time: -1, clsn1: [], clsn2: [] }], loopStart: 0 },
	{ number: 200, frames: [{ group: 0, image: 0, x: 0, y: 0, time: 100, clsn1: [{ left: -5, top: -50, right: 5, bottom: 0 }], clsn2: [] }], loopStart: 0 },
];
const defenderAnimations = [
	{ number: 0, frames: [{ group: 0, image: 0, x: 0, y: 0, time: -1, clsn1: [], clsn2: [{ left: -5, top: -50, right: 5, bottom: 0 }] }], loopStart: 0 },
];
const attackerCommands = { remap: {}, defaults: { time: 15, bufferTime: 1 }, commands: [{ name: "atk", input: "a", time: 0, bufferTime: 0 }], states: [] };
const emptyCommands = { remap: {}, defaults: { time: 0, bufferTime: 0 }, commands: [], states: [] };

const newMatchRequest = {
	programs: [
		{ states: attackerStates, animations: attackerAnimations, commands: attackerCommands },
		{ states: {}, scripts: defenderScripts, animations: defenderAnimations, commands: emptyCommands },
	],
	starting: [
		{ side: 0, position: { x: 0, y: 0 }, facing: 0, velocity: { x: 0, y: 0 }, stateNo: 0, health: 1000 },
		{ side: 1, position: { x: 0, y: 0 }, facing: 1, velocity: { x: 0, y: 0 }, stateNo: 0, health: 20 },
	],
	roundTimer: 1000,
	bestOf: 3,
	bounds: { left: -1000, right: 1000, topBound: 0, bottomBound: 0 },
	comboWindow: 60,
};

// --- nominal path: start a match ---
const created = call(globalThis.OpenKakutouEngine.newMatch, newMatchRequest);
assert(created.error === null, `newMatch reports no error (got: ${created.error})`);
assert(typeof created.data?.matchId === "number", "newMatch returns a numeric matchId");
assert(created.data?.state?.round === 1, `new match starts at round 1 (got: ${created.data?.state?.round})`);
assert(created.data?.state?.fighters?.[0]?.power === 0, `new match starts P1's power at 0 (got: ${created.data?.state?.fighters?.[0]?.power})`);
assert(created.data?.progress?.bestOf === 3, "new match's progress carries the requested bestOf");
assert(created.data?.animations?.[0]?.animNo === 0, `newMatch reports P1's starting animNo as 0 (got: ${created.data?.animations?.[0]?.animNo})`);
assert(created.data?.animations?.[0]?.animTime === 0, `newMatch reports P1's starting animTime as 0 (got: ${created.data?.animations?.[0]?.animTime})`);
assert(created.data?.animations?.[1]?.animNo === 0, `newMatch reports P2's starting animNo as 0 (got: ${created.data?.animations?.[1]?.animNo})`);

const matchId = created.data.matchId;

// --- tick with no input: no state change, no hit, round still in progress ---
const idleTick = call(globalThis.OpenKakutouEngine.tick, { matchId, inputs: [{}, {}] });
assert(idleTick.error === null, `idle tick reports no error (got: ${idleTick.error})`);
assert(idleTick.data?.round?.outcome === 0, `idle tick reports OutcomeNone (got: ${idleTick.data?.round?.outcome})`);
assert(idleTick.data?.matchOver === false, "match is not over after an idle tick");
assert(idleTick.data?.animations?.[0]?.animNo === 0, `idle tick: P1's animNo is still 0, no transition happened (got: ${idleTick.data?.animations?.[0]?.animNo})`);
assert(idleTick.data?.animations?.[0]?.animTime === 1, `idle tick: P1's animTime advanced to 1 (got: ${idleTick.data?.animations?.[0]?.animTime})`);
assert(Array.isArray(idleTick.data?.sounds?.[0]) && idleTick.data.sounds[0].length === 0, `idle tick: P1's sounds is an empty array, not null (got: ${JSON.stringify(idleTick.data?.sounds?.[0])})`);
assert(Array.isArray(idleTick.data?.sounds?.[1]) && idleTick.data.sounds[1].length === 0, `idle tick: P2's sounds is an empty array, not null (got: ${JSON.stringify(idleTick.data?.sounds?.[1])})`);
assert(Array.isArray(idleTick.data?.unsupported?.[0]) && idleTick.data.unsupported[0].length === 0, `idle tick: P1 unsupported is an empty array, not null (got: ${JSON.stringify(idleTick.data?.unsupported?.[0])})`);
assert(Array.isArray(idleTick.data?.unsupported?.[1]) && idleTick.data.unsupported[1].length === 0, `idle tick: P2 unsupported is an empty array, not null (got: ${JSON.stringify(idleTick.data?.unsupported?.[1])})`);
assert(Array.isArray(idleTick.data?.explods?.[0]) && idleTick.data.explods[0].length === 0, `idle tick: P1 explods is an empty array, not null (got: ${JSON.stringify(idleTick.data?.explods?.[0])})`);
assert(idleTick.data?.palFX?.length === 2 && idleTick.data.palFX[0].active === false && idleTick.data.palFX[0].add.length === 3, `idle tick: each side reports its own PalFX, none active (got: ${JSON.stringify(idleTick.data?.palFX)})`);
assert(Array.isArray(idleTick.data?.helpers?.[0]) && idleTick.data.helpers[0].length === 0, `idle tick: P1 helpers is an empty array, not null (got: ${JSON.stringify(idleTick.data?.helpers?.[0])})`);
assert(Array.isArray(idleTick.data?.projectiles?.[0]) && idleTick.data.projectiles[0].length === 0, `idle tick: P1 projectiles is an empty array, not null (got: ${JSON.stringify(idleTick.data?.projectiles?.[0])})`);

assert(Array.isArray(idleTick.data?.skippedCalls?.[0]) && idleTick.data.skippedCalls[0].length === 0, `idle tick: P1 skippedCalls is an empty array, not null (got: ${JSON.stringify(idleTick.data?.skippedCalls?.[0])})`);
assert(idleTick.data?.skippedCalls?.[1]?.length === 1 && /nope/i.test(idleTick.data.skippedCalls[1][0]), `idle tick: P2's .zss call to an undefined function is reported under skippedCalls (got: ${JSON.stringify(idleTick.data?.skippedCalls?.[1])})`);

// --- tick with P1's attack button held: P1's ChangeState controller
// (state 0) fires, moving it into its attack state (200) -- a controller
// evaluated on the source state can only ever transition *into* a target
// state, never also evaluate that target's own controllers in the same
// call, so no hit lands yet on this tick. ---
const transitionTick = call(globalThis.OpenKakutouEngine.tick, { matchId, inputs: [{ buttons: { a: true } }, {}] });
assert(transitionTick.error === null, `transition tick reports no error (got: ${transitionTick.error})`);
assert(transitionTick.data?.round?.outcome === 0, `transition tick reports OutcomeNone -- no hit yet (got: ${transitionTick.data?.round?.outcome})`);
assert(transitionTick.data?.state?.fighters?.[1]?.health === 20, "P2 is untouched on the transition tick");
assert(transitionTick.data?.animations?.[0]?.animNo === 200, `transition tick: P1's animNo switches to its new state's 200 (got: ${transitionTick.data?.animations?.[0]?.animNo})`);
// The animation steps at the end of every tick, a state change included
// (Ikemen GO char.go:13055-13061): 1 after the transition.
assert(transitionTick.data?.animations?.[0]?.animTime === 1, `transition tick: P1's animTime is 1 after the transition (got: ${transitionTick.data?.animations?.[0]?.animTime})`);
assert(transitionTick.data?.animations?.[1]?.animNo === 0, `transition tick: P2 (untouched) keeps animNo 0 (got: ${transitionTick.data?.animations?.[1]?.animNo})`);
assert(transitionTick.data?.animations?.[1]?.animTime === 2, `transition tick: P2's animTime keeps advancing, now 2 (got: ${transitionTick.data?.animations?.[1]?.animTime})`);

// --- next tick: P1 is now actually in state 200, so its own HitDef
// controller (trigger "Time = 0", true on the first tick spent in that
// state) evaluates, landing on P2 (whose Clsn2 box overlaps P1's Clsn1 box
// at the same position). P2 loses its health in its own next action, as in
// Ikemen GO (decision 039), so nothing is decided yet. ---
const hitTick = call(globalThis.OpenKakutouEngine.tick, { matchId, inputs: [{}, {}] });
assert(hitTick.error === null, `hit tick reports no error (got: ${hitTick.error})`);
assert(hitTick.data?.state?.fighters?.[1]?.health === 20, `hit tick: P2 still has its health (got: ${hitTick.data?.state?.fighters?.[1]?.health})`);
assert(hitTick.data?.state?.fighters?.[0]?.power === 2000, `P1's PowerAdd controller raises its power to 2000 (got: ${hitTick.data?.state?.fighters?.[0]?.power})`);
assert(hitTick.data?.round?.outcome === 0, `hit tick reports OutcomeNone (got: ${hitTick.data?.round?.outcome})`);
assert(hitTick.data?.animations?.[0]?.animNo === 200, `hit tick: P1 stays in animNo 200, no further transition (got: ${hitTick.data?.animations?.[0]?.animNo})`);
assert(hitTick.data?.animations?.[0]?.animTime === 2, `hit tick: P1's animTime advances to 2 within animNo 200 (got: ${hitTick.data?.animations?.[0]?.animTime})`);
const [sound, ...otherSounds] = hitTick.data?.sounds?.[0] ?? [];
assert(sound?.group === 1 && sound.sample === 3 && sound.channel === -1 && otherSounds.length === 0, `hit tick: P1's PlaySnd controller triggers group 1 sample 3 (got: ${JSON.stringify(hitTick.data?.sounds?.[0])})`);
assert(sound?.mix?.volume === 256 && sound.mix.plays === 1, `hit tick: the sound plays once, as loud as in its file (got: ${JSON.stringify(sound?.mix)})`);
assert(Array.isArray(hitTick.data?.sounds?.[1]) && hitTick.data.sounds[1].length === 0, `hit tick: P2 (no PlaySnd controller of its own) has an empty sounds array, not null (got: ${JSON.stringify(hitTick.data?.sounds?.[1])})`);

assert(JSON.stringify(hitTick.data?.unsupported?.[0]) === JSON.stringify(["displaytoclipboard"]), `hit tick: P1's DisplayToClipboard is reported as unsupported (got: ${JSON.stringify(hitTick.data?.unsupported?.[0])})`);
assert(Array.isArray(hitTick.data?.unsupported?.[1]) && hitTick.data.unsupported[1].length === 0, `hit tick: P2 has an empty unsupported array (got: ${JSON.stringify(hitTick.data?.unsupported?.[1])})`);

// --- next tick: P2's health goes from 20 to 0 -- a KO, deciding round 1 for P1. ---
const koTick = call(globalThis.OpenKakutouEngine.tick, { matchId, inputs: [{}, {}] });
assert(koTick.error === null, `KO tick reports no error (got: ${koTick.error})`);
assert(koTick.data?.state?.fighters?.[1]?.health === 0, `KO tick: P2's health drops to 0 (got: ${koTick.data?.state?.fighters?.[1]?.health})`);
assert(koTick.data?.round?.outcome === 1, `KO tick reports OutcomeKO (got: ${koTick.data?.round?.outcome})`);
assert(koTick.data?.round?.winner === 0, `P1 (side 0) wins the round (got: ${koTick.data?.round?.winner})`);
assert(koTick.data?.progress?.wins?.[0] === 1, "P1's round win is recorded in progress");
assert(koTick.data?.matchOver === false, "bestOf 3 is not decided after a single round win");

// --- ticks past the KO, as a host showing it before resetRound does: the
// round's result is recorded once, so the wins stay at 1 and the match goes
// on (bestOf 3). ---
let round1Power = koTick.data?.state?.fighters?.[0]?.power;
for (let i = 0; i < 3; i++) {
	const after = call(globalThis.OpenKakutouEngine.tick, { matchId, inputs: [{}, {}] });
	round1Power = after.data?.state?.fighters?.[0]?.power;
	assert(after.error === null, `tick ${i + 1} past the KO reports no error (got: ${after.error})`);
	assert(after.data?.progress?.wins?.[0] === 1, `tick ${i + 1} past the KO: P1's wins stay at 1 (got: ${after.data?.progress?.wins?.[0]})`);
	assert(after.data?.matchOver === false, `tick ${i + 1} past the KO: the match is not over`);
}

// --- resetRound: both fighters restored for round 2 -- power is kept from
// round 1 whatever the request's starting fighters hold (Ikemen GO resets it
// in round 1 only, system.go:4425-4435): P1 ended round 1 with at least 2000
// (its PowerAdd, and the power of its hit), the request says 0. ---
const resetStarting = [
	{ ...newMatchRequest.starting[0], power: 0 },
	newMatchRequest.starting[1],
];
const reset = call(globalThis.OpenKakutouEngine.resetRound, {
	matchId,
	roundTimer: 1000,
	starting: resetStarting,
});
assert(reset.error === null, `resetRound reports no error (got: ${reset.error})`);
assert(reset.data?.state?.round === 2, `resetRound advances to round 2 (got: ${reset.data?.state?.round})`);
assert(reset.data?.state?.fighters?.[1]?.health === 20, `resetRound restores P2's health to 20 (got: ${reset.data?.state?.fighters?.[1]?.health})`);
assert(round1Power >= 2000, `P1 ends round 1 with at least 2000 power (got: ${round1Power})`);
assert(reset.data?.state?.fighters?.[0]?.power === round1Power, `resetRound keeps P1's round-1 power of ${round1Power} though the request says 0 (got: ${reset.data?.state?.fighters?.[0]?.power})`);
assert(reset.data?.animations?.[0]?.animNo === 0, `resetRound restores P1's animNo to its round-start state 0 (got: ${reset.data?.animations?.[0]?.animNo})`);
assert(reset.data?.animations?.[0]?.animTime === 0, `resetRound restores P1's animTime to 0 (got: ${reset.data?.animations?.[0]?.animTime})`);

// --- round 2: the same attack KOs P2 again; resetRound cleared the
// recorded result, so this KO counts and decides the best-of-3. ---
call(globalThis.OpenKakutouEngine.tick, { matchId, inputs: [{ buttons: { a: true } }, {}] });
call(globalThis.OpenKakutouEngine.tick, { matchId, inputs: [{}, {}] });
const secondKO = call(globalThis.OpenKakutouEngine.tick, { matchId, inputs: [{}, {}] });
assert(secondKO.data?.round?.outcome === 1, `round 2: the attack KOs P2 (got outcome: ${secondKO.data?.round?.outcome})`);
assert(secondKO.data?.progress?.wins?.[0] === 2, `round 2: P1's second KO is recorded (got: ${secondKO.data?.progress?.wins?.[0]})`);
assert(secondKO.data?.matchOver === true && secondKO.data?.matchWinner === 0, `round 2: P1 wins the best-of-3 (got: over ${secondKO.data?.matchOver}, winner ${secondKO.data?.matchWinner})`);

// --- error path: an unknown match ID must not crash the module ---
const unknown = call(globalThis.OpenKakutouEngine.tick, { matchId: 999999, inputs: [{}, {}] });
assert(unknown.data === null, "tick on an unknown matchId: data is null");
assert(typeof unknown.error === "string" && unknown.error.length > 0, `tick on an unknown matchId: error is a non-empty string (got: ${unknown.error})`);

// --- closeMatch: releases the session; the same matchId is then unknown ---
const closed = call(globalThis.OpenKakutouEngine.closeMatch, { matchId });
assert(closed.error === null, `closeMatch reports no error (got: ${closed.error})`);

const tickAfterClose = call(globalThis.OpenKakutouEngine.tick, { matchId, inputs: [{}, {}] });
assert(tickAfterClose.data === null, "tick on a closed matchId: data is null");
assert(typeof tickAfterClose.error === "string" && tickAfterClose.error.length > 0, `tick on a closed matchId: error is a non-empty string (got: ${tickAfterClose.error})`);

// --- error path: closing an already-unknown match ID reports an error, not a crash ---
const closeUnknown = call(globalThis.OpenKakutouEngine.closeMatch, { matchId: 999999 });
assert(closeUnknown.data === null, "closeMatch on an unknown matchId: data is null");
assert(typeof closeUnknown.error === "string" && closeUnknown.error.length > 0, `closeMatch on an unknown matchId: error is a non-empty string (got: ${closeUnknown.error})`);

// --- error path: a malformed request (wrong argument count) must not crash the module ---
let threw = false;
try {
	globalThis.OpenKakutouEngine.newMatch();
} catch {
	threw = true;
}
assert(!threw, "calling newMatch with no arguments does not throw");

if (process.exitCode) {
	console.error("smoke test FAILED");
} else {
	console.log("smoke test OK");
}
