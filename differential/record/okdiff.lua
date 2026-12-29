-- Ikemen GO external module for the differential traces (engine item 036).
-- Loaded with -loadmotif: it plays the replay named by OK_REPLAY and gives the
-- state of the fighters after each frame, as IKEMEN_DUMP lines. The key names
-- are the JSON names of Frame and Fighter in differential/trace.go (a test
-- checks it). A development build prints what __ikemen_debug_dump returns
-- (-debugdump); v1.0.0 has no such option, and with OK_DUMP=module the module
-- prints the lines itself (docs/differential.md, "Which version").
local replay = os.getenv('OK_REPLAY')
if replay ~= nil and replay ~= '' then
	print('okdiff: enterReplay ' .. tostring(enterReplay(replay)))
end

-- What the trace also holds (Detail in differential/trace.go): the helpers of
-- each player, then the projectiles and the explods of the player (o 0) and of each of
-- its helpers (o 1 for the first). Everything is only read; the counts come first,
-- because a redirection or an index that finds nothing writes a warning to the console.
-- The places of projectiles and explods are in the space of who made them, and an
-- explod that was given no id cannot be read (Explod.matchId, char.go:1849).
local detailed = os.getenv('OK_DETAIL') ~= '0'

local function readOwned(detail, playerNo, owner)
	for k = 0, numProj() - 1 do
		table.insert(detail.pr, {
			p = playerNo, o = owner, id = projVar(-1, k, 'projid'), an = projVar(-1, k, 'anim'),
			x = projVar(-1, k, 'pos x'), y = projVar(-1, k, 'pos y'),
			vx = projVar(-1, k, 'vel x'), vy = projVar(-1, k, 'vel y'),
			f = projVar(-1, k, 'facing'), hits = projVar(-1, k, 'projhits'),
		})
	end
	for k = 0, numExplod() - 1 do
		table.insert(detail.ex, {
			p = playerNo, o = owner, id = explodVar(-1, k, 'id'), an = explodVar(-1, k, 'anim'),
			x = explodVar(-1, k, 'pos x'), y = explodVar(-1, k, 'pos y'),
			f = explodVar(-1, k, 'facing'), time = explodVar(-1, k, 'time'),
		})
	end
end

-- soundsOf is what the player asked for since they were last stopped, as far as
-- soundVar shows it (script.go:10494-10568): the first of all its sounds and its helpers',
-- then the one of each channel of its own. Those of its helpers are not looked for: each
-- channel without a sound costs an error (soundOn), and a frame that is late is skipped.
local channels = 16

-- soundOn is the sound of a channel of the character read now, nil when it has none:
-- soundVar gives then a value that is not even nil, and any use of it an error.
local function soundOn(channel)
	local found, group = pcall(function()
		local value = soundVar(channel, 'group')
		return tonumber(tostring(value))
	end)
	if not found or group == nil then return nil end
	return {g = group, n = soundVar(channel, 'number')}
end

local function soundsOf(playerNo, sounds)
	player(playerNo)
	local first = soundOn(-1)
	if first == nil then return end
	table.insert(sounds, {p = playerNo, c = -1, g = first.g, n = first.n})
	for channel = 0, channels - 1 do
		local sound = soundOn(channel)
		if sound ~= nil then
			table.insert(sounds, {p = playerNo, c = channel, g = sound.g, n = sound.n})
		end
	end
end

-- The sounds are stopped once read, so that those of the next tick are told from them: no rule
-- depends on a sound being played but the trigger SoundVar. A tick can be read several
-- times (below): it keeps the sounds of the first, and later ones are the next tick's.
local soundTick, tickSounds, nextSounds = nil, {}, {}

local function readSounds(players)
	for i = 1, players do
		soundsOf(i, nextSounds)
	end
	stopAllCharSounds()
	if gameTime() ~= soundTick then
		soundTick, tickSounds, nextSounds = gameTime(), nextSounds, {}
	end
	return tickSounds
end

local function readDetail(players)
	local detail = {h = {}, pr = {}, ex = {}, snd = readSounds(players), sc = {}}
	for side = 1, 2 do
		player(side)
		detail.sc[side] = score()
	end
	for i = 1, players do
		player(i)
		local helpers = numHelper()
		readOwned(detail, i, 0)
		for k = 1, helpers do
			player(i)
			helper(-1, k - 1)
			table.insert(detail.h, {
				p = i, id = helperVar('id'), st = stateNo(), an = anim(),
				x = posX() + cameraPosX(), y = posY(), vx = velX(), vy = velY(),
				life = life(), mt = moveType(), sty = stateType(),
			})
			readOwned(detail, i, k)
		end
	end
	return detail
end

function __ikemen_debug_dump()
	if not player(1) or not player(2) then return nil end
	local out = {t = gameTime(), rs = roundState(), p = {}}
	for i = 1, 4 do
		if not player(i) then break end
		table.insert(out.p, {
			st = stateNo(), an = anim(), el = animElemNo(0),
			-- posX is relative to the camera: add it back for the stage position.
			x = posX() + cameraPosX(), y = posY(), vx = velX(), vy = velY(),
			life = life(), pow = power(), ctrl = ctrl(),
			mt = moveType(), sty = stateType(),
			mc = moveContact(), mh = moveHit(), mg = moveGuarded(),
		})
	end
	if detailed then out.d = readDetail(#out.p) end
	return out
end

local function json(value)
	if type(value) == 'number' then return string.format('%.17g', value) end
	if type(value) ~= 'table' then
		if type(value) == 'string' then return '"' .. value .. '"' end
		return tostring(value)
	end
	local parts = {}
	if next(value) == nil then return '[]' end
	if #value > 0 then
		for _, item in ipairs(value) do table.insert(parts, json(item)) end
		return '[' .. table.concat(parts, ',') .. ']'
	end
	for key, item in pairs(value) do table.insert(parts, '"' .. key .. '":' .. json(item)) end
	return '{' .. table.concat(parts, ',') .. '}'
end

-- Two places see a frame. The hook 'loop' runs once a tick, after the
-- fighters and the lifebar and before the drawing. The debug status is asked
-- for each frame drawn, and for no other: a frame without its OKDIFF_DRAWN is
-- one the program skipped (record.sh refuses the recording), and in the KO slow
-- motion, several frames to a tick, only it sees the last one, where the tick
-- ends. The first line of a tick is the one kept (ParseStdout).
local printsFrames = os.getenv('OK_DUMP') == 'module'

local function printFrame()
	if not printsFrames then return end
	local frame = __ikemen_debug_dump()
	if frame ~= nil then print('IKEMEN_DUMP:' .. json(frame)) end
end

function okdiffDrawn(playerNo)
	if playerNo ~= 1 then return '' end
	print('OKDIFF_DRAWN:' .. gameTime())
	printFrame()
	return ''
end

local shown = false
hook.add('loop', 'okdiff', function()
	if not shown then
		shown = true
		loadDebugStatus('okdiffDrawn')
		toggleDebugDisplay(true)
	end
	print('OKDIFF_TURN:' .. gameTime())
	printFrame()
end)
