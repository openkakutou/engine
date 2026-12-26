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
	return out
end

local function json(value)
	if type(value) == 'number' then return string.format('%.17g', value) end
	if type(value) ~= 'table' then
		if type(value) == 'string' then return '"' .. value .. '"' end
		return tostring(value)
	end
	local parts = {}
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
