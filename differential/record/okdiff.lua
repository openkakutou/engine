-- Ikemen GO external module for the differential traces (engine item 036).
-- Loaded with -loadmotif: it plays the replay named by OK_REPLAY and, with
-- -debugdump, answers each frame with the state of both fighters. The key
-- names are the JSON names of Frame and Fighter in differential/trace.go (a
-- test checks it).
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
