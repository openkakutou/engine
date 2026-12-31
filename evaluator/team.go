package evaluator

import (
	"math"
	"math/bits"

	"github.com/openkakutou/engine/v2/match"
)

// TeamInfo is where a fighter stands in its team, set by the engine before
// every tick for the team triggers (Ikemen GO's playerNo and the team
// tables sys.tmode, numSimul and numTurns). Its zero value is player 1 of a
// one-on-one match.
type TeamInfo struct {
	// PowerMax is the power cap of a side whose members share their power, 0 for a fighter with its own.
	PowerMax int
	// Slot is the fighter's player number less one, its root's for a helper
	// (match.TeamState's slot).
	Slot int
	// Mode is the mode of the fighter's side as TeamMode reads it: a Simul
	// or Tag side of one fighter is single (match.Team.Effective).
	Mode match.TeamMode
	// Size is the members of the side, TeamSize; 0 reads as 1.
	Size int
	// MemberNo is the fighter's place in its team, 0 for the first
	// (MemberNo less one), which a Tag order change moves.
	MemberNo int
	// Leader is the member (slot>>1) leading the side, TeamLeader less one
	// of its slot (sys.teamLeader, char.go:6423-6428).
	Leader int
	// Joined is the match's JoinOrder, which gives the players' ids.
	Joined JoinOrder
	// LifeShare is Options.Team.LifeShare, for GameOption.
	LifeShare bool
	// TurnsRecoveryBase and TurnsRecoveryBonus are Options.Turns.Recovery.Base
	// and .Bonus, percentages of the life max, for GameOption.
	TurnsRecoveryBase, TurnsRecoveryBonus float64
}

// slotsInIDOrder is the order Ikemen GO gives the players their ids in: the
// odd player numbers (P1, P3, P5, P7), then the even ones, from the first id
// (initPlayerID, system.go:2235-2262).
var slotsInIDOrder = [match.MaxPlayers]int{0, 2, 4, 6, 1, 3, 5, 7}

// JoinOrder is, for each slot, the place of its fighter among those that joined a Turns side since the match
// began, from 1; 0 for one that was there from the start. A member that joins takes an id above every other
// (initPlayerID, pruneCharId, v1.0.0, system.go:2163-2212).
type JoinOrder = [match.MaxPlayers]uint8

// IDBefore reports whether the player in slot a has a lower id than the one in
// slot b, whichever players are present: the order Ikemen GO runs a pair in
// (v1.0.0, char.go:13355-13363).
func IDBefore(joined JoinOrder, a, b int) bool {
	if a >= 0 && a < match.MaxPlayers && b >= 0 && b < match.MaxPlayers && joined[a] != joined[b] {
		return joined[a] < joined[b]
	}
	for _, slot := range slotsInIDOrder {
		if slot == a {
			return a != b
		}
		if slot == b {
			return false
		}
	}
	return false
}

// selfSlot is the slot of the fighter's player: its place in the team, which a Tick gives every fighter, one on one too, and
// never its side, which its teamside changes (v1.0.0's playerNo against teamside). A fighter that has no place yet, one built by
// hand, has the slot of its side.
func (c *Context) selfSlot() int {
	if len(c.Players) > 0 || c.Team.Size > 0 {
		return c.Team.Slot
	}
	return int(c.Side)
}

// rootAt is the player of slot (never a helper): self when it is the
// fighter's own, else that fighter itself; ok is false for an empty slot.
func (c *Context) rootAt(slot int) (player *Context, self, ok bool) {
	if slot < 0 || slot >= match.MaxPlayers {
		return nil, false, false
	}
	if slot == c.selfSlot() {
		return nil, true, true
	}
	if len(c.Players) > 0 {
		return c.Players[slot], false, c.Players[slot] != nil
	}
	if p2 := c.p2(); p2 != nil && slot == p2.selfSlot() {
		return p2, false, true
	}
	return nil, false, false
}

// presentSlots has a bit set for each slot that holds a player.
func (c *Context) presentSlots() uint8 {
	present := slotBit(c.selfSlot())
	if len(c.Players) == 0 {
		if c.Side >= 0 || c.Team.Size > 0 {
			// One on one there is always the other side, which a fighter read through a
			// redirection does not carry.
			present |= slotBit(int(match.SideP1)) | slotBit(int(match.SideP2))
		}
		return present
	}
	for slot := range c.Players {
		if c.Players[slot] != nil {
			present |= slotBit(slot)
		}
	}
	return present
}

// slotBit is the bit of slot, 0 for one that is no slot.
func slotBit(slot int) uint8 {
	if slot < 0 || slot >= match.MaxPlayers {
		return 0
	}
	return 1 << slot
}

// idOf is the player id of the player in slot, which must be present.
func idOf(slot int, present uint8, joined JoinOrder) int {
	if joined[slot] > 0 {
		return firstPlayerID + bits.OnesCount8(present) + int(joined[slot]) - 1
	}
	id := firstPlayerID
	for _, s := range slotsInIDOrder {
		if s == slot {
			return id
		}
		if present&(1<<s) != 0 {
			id++
		}
	}
	return id
}

// slotOfID is the slot of the player with that id, ok false for none
// (playerID, system.go:1732-1749); helperOfID finds a helper.
func slotOfID(id int, present uint8, joined JoinOrder) (slot int, ok bool) {
	for _, s := range slotsInIDOrder {
		if present&(1<<s) != 0 && idOf(s, present, joined) == id {
			return s, true
		}
	}
	return 0, false
}

// playerID is the fighter's own player id. The helpers of a round take the ids after the last
// player's, in the order they are made, and none is given twice (newCharId and pruneCharId,
// v1.0.0, system.go:2196-2265).
func (c *Context) playerID() int {
	if c.IsHelper {
		return lastPlayerID(c.presentSlots(), c.Team.Joined) + c.MadeOrder
	}
	return idOf(c.selfSlot(), c.presentSlots(), c.Team.Joined)
}

// strikerID is the player id of who landed the hit last taken (ghv.playerid), -1 without one.
// shortcut: -1 too for a helper that is gone, whose id Ikemen GO keeps: PlayerIDExist is false for both.
func (c *Context) strikerID() int {
	if !c.GetHit.HasStriker {
		return -1
	}
	return c.idOfRef(TargetRef{Slot: c.GetHit.StrikerSlot, Serial: c.GetHit.StrikerSerial})
}

// idOfRef is the player id of a player or helper, -1 for a helper that is gone.
func (c *Context) idOfRef(ref TargetRef) int {
	present := c.presentSlots()
	if ref.Serial == 0 {
		return idOf(ref.Slot, present, c.Team.Joined)
	}
	helper := c.charOf(ref)
	if helper == nil {
		return -1
	}
	return lastPlayerID(present, c.Team.Joined) + helper.MadeOrder
}

// lastPlayerID is the highest id of the players present.
func lastPlayerID(present uint8, joined JoinOrder) int {
	last := firstPlayerID
	for slot := range match.MaxPlayers {
		if present&slotBit(slot) != 0 {
			last = max(last, idOf(slot, present, joined))
		}
	}
	return last
}

// RefOfID is the player or the helper with that id, ok false for none, as for any negative one (playerID, v1.0.0,
// system.go:1643-1646).
func (c *Context) RefOfID(id int) (ref TargetRef, ok bool) {
	if id < 0 {
		return TargetRef{}, false
	}
	if id == c.playerID() {
		return TargetRef{Slot: c.selfSlot(), Serial: c.HelperSerial}, true
	}
	slot, ok := slotOfID(id, c.presentSlots(), c.Team.Joined)
	if ok {
		return TargetRef{Slot: slot}, true
	}
	helper, _ := c.helperOfID(id)
	if helper == nil {
		return TargetRef{}, false
	}
	return TargetRef{Slot: helper.Team.Slot, Serial: helper.HelperSerial}, true
}

// OfID is the player or the helper with that id as the fighter sees it now, the fighter itself included, nil for an id
// nobody has.
func (c *Context) OfID(id int) *Context {
	ref, ok := c.RefOfID(id)
	if !ok {
		return nil
	}
	return c.OfRef(ref)
}

// OfRef is the player or the helper ref names as the fighter sees it now, the fighter itself included, nil for a helper
// that is gone.
func (c *Context) OfRef(ref TargetRef) *Context {
	if ref == (TargetRef{Slot: c.selfSlot(), Serial: c.HelperSerial}) {
		return c
	}
	if ref.Serial == 0 {
		return c.playerAt(ref.Slot)
	}
	return c.findHelper(func(h *Context) bool { return h.Team.Slot == ref.Slot && h.HelperSerial == ref.Serial })
}

// Player is the player the fighter belongs to: the fighter itself for a player, its Root for a helper, whose power and combo
// are read there (powerOwner, v1.0.0, char.go:5486-5495; comboCount, char.go:5336-5341). A helper without a Root is its own
// player.
func (c *Context) Player() *Context {
	if c.IsHelper && c.Root != nil {
		return c.Root
	}
	return c
}

// playerAt is the player of slot, as the fighter reads it.
func (c *Context) playerAt(slot int) *Context {
	if len(c.Players) > slot {
		return c.Players[slot]
	}
	if c.IsHelper && slot == c.selfSlot() {
		return c.Root
	}
	return c.p2()
}

// helperOfID is the helper with that id, of any player; self when it is the fighter. One that ran
// DestroySelf has none any more (playerID, v1.0.0, system.go:1643-1662).
func (c *Context) helperOfID(id int) (helper *Context, self bool) {
	order := id - lastPlayerID(c.presentSlots(), c.Team.Joined)
	if order <= 0 {
		return nil, false
	}
	if c.IsHelper && c.MadeOrder == order {
		return nil, true
	}
	return c.findHelper(func(h *Context) bool { return h.MadeOrder == order }), false
}

// findHelper is the first helper is accepts among those of the fighter, then those of every player of a team match, or
// of its P2 in a one-on-one match; nil for none left.
func (c *Context) findHelper(is func(*Context) bool) *Context {
	if h := firstHelper(c.Helpers, is); h != nil {
		return h
	}
	if len(c.Players) == 0 {
		p2 := c.p2()
		if p2 == nil {
			return nil
		}
		return firstHelper(p2.Helpers, is)
	}
	for _, player := range c.Players {
		if player == nil {
			continue
		}
		if h := firstHelper(player.Helpers, is); h != nil {
			return h
		}
	}
	return nil
}

// firstHelper is the first of helpers that is accepts and that was not destroyed.
func firstHelper(helpers []*Context, is func(*Context) bool) *Context {
	for _, h := range helpers {
		if is(h) && !h.Destroyed {
			return h
		}
	}
	return nil
}

// teamSize is TeamSize (char.go:6430-6443); a neutral player has no team.
// shortcut: the attached characters a neutral player counts are not modelled.
func (c *Context) teamSize() int {
	if c.Side < 0 {
		return 0
	}
	return max(c.Team.Size, 1)
}

// teamMode is the mode TeamMode reads: single for a neutral player
// (bytecode.go:2722-2734).
func (c *Context) teamMode() match.TeamMode {
	if c.Side < 0 {
		return match.TeamSingle
	}
	return c.Team.Mode
}

// NumPartner is char.go:6179-6184: the other members of a Simul or Tag team,
// on the field or not, KO or not.
func (c *Context) NumPartner() int {
	mode := c.teamMode()
	if mode != match.TeamSimul && mode != match.TeamTag {
		return 0
	}
	return c.Team.Size - 1
}

// teamLeader is char.go:6423-6428: the fighter's own player number in a
// Single or Turns team or when neutral, else the leader of its team, the
// first member of the side until a Tag
// leader a Tag switch designates (changeTagLeader, char.go:6517-6582).
func (c *Context) teamLeader() int {
	mode := c.teamMode()
	if mode == match.TeamSingle || mode == match.TeamTurns {
		return c.Team.Slot + 1
	}
	return c.Team.Leader<<1 + c.Team.Slot&1 + 1
}

// isEnemy is char.go:5506-5526 for a player: not a neutral one, not of the
// fighter's own team and not on standby.
func (c *Context) isEnemy(other *Context) bool {
	return other.Side >= 0 && other.Side != c.Side && !other.Standby
}

// numEnemy is char.go:6002-6012: the enemies of every team, knocked out or
// not.
func (c *Context) numEnemy() int {
	if len(c.Players) == 0 {
		if c.p2() != nil {
			return 1
		}
		return 0
	}
	n := 0
	for slot := range c.Players {
		if c.Players[slot] != nil && c.isEnemy(c.Players[slot]) {
			n++
		}
	}
	return n
}

// numPlayer is char.go:6027-6040: every player and helper.
func (c *Context) numPlayer() int {
	n := 1 + len(c.Helpers)
	for slot := 0; slot < match.MaxPlayers; slot++ {
		if other, self, ok := c.rootAt(slot); ok && !self {
			n += 1 + len(other.Helpers)
		}
	}
	return n
}

// playerIndex is the index-th character of Ikemen GO's creation order (v1.0.0, sys.go:1674-1690): the players by slot,
// then the live helpers in the order they were made, whoever made them; ok false past the last. self is true for the
// fighter's own player.
func (c *Context) playerIndex(index int) (player *Context, self, ok bool) {
	if index < 0 {
		return nil, false, false
	}
	for slot := 0; slot < match.MaxPlayers; slot++ {
		player, self, ok = c.rootAt(slot)
		if !ok {
			continue
		}
		if index == 0 {
			return player, self, true
		}
		index--
	}
	helper := c.helperOfRank(index)
	return helper, false, helper != nil
}

// maxPartnerIndex is the last partner(n) there is: Ikemen GO's table holds
// twelve players and partner rejects n past len(sys.chars)/2-2 = 4
// (char.go:5385-5386).
const maxPartnerIndex = 4

// partner is partner(n) (char.go:5384-5411): n counts from 0 over the other
// roots of the fighter's own player-number side, in member order, whatever
// their state; none for an empty slot or a neutral player.
func (c *Context) partner(n int) *Context {
	n = max(n, 0)
	if n > maxPartnerIndex {
		return nil
	}
	self := c.selfSlot()
	slot := self&1 + n<<1
	switch {
	case n == self>>1:
		slot = self + 2
	case n > self>>1:
		slot += 2
	}
	other, isSelf, ok := c.rootAt(slot)
	if !ok || isSelf || other.Side < 0 {
		return nil
	}
	return other
}

// BehindBuffer is how much farther an enemy behind the fighter counts when its P2 is looked for, in the fighter's
// space: 30 of the common space (nightly 4aa65050, char.go:4319), 30 of the fighter's own in v1.0.0 (char.go:14301).
func (c *Context) BehindBuffer() float64 {
	const buffer = 30
	if c.Ikemen100Bugs {
		return buffer
	}
	return match.FromCommon(buffer, c.Scl())
}

// sortedEnemies is the slots of the enemies in the order of the nearest-enemy
// lists (enemyNear, v1.0.0, char.go:14247-14330): the root players by distance along
// the fighter's facing, ties to the lower slot (the lower player id). The p2
// list (p2list, true for P2 and the P4, P6 and P8 triggers) puts an enemy
// behind the fighter BehindBuffer farther and leaves out the knocked out ones; the
// other list (enemyNear(n)) keeps every root player. It returns the slots
// and how many.
func (c *Context) sortedEnemies(p2list bool) (slots [match.MaxPlayers]int, count int) {
	var dists [match.MaxPlayers]float64
	x := DistancePlace(c, binderSeen(c)).X
	for slot := 0; slot < match.MaxPlayers; slot++ {
		other, self, ok := c.rootAt(slot)
		if !ok || self || !c.isEnemy(other) {
			continue
		}
		if p2list && other.OverKO {
			continue
		}
		gap := match.ToCommon(other.Position.X, other.Scl()) - x
		dist := match.FromCommon(gap, c.Scl()) * facingSign(c.Facing)
		if p2list && dist < 0 {
			dist -= c.BehindBuffer()
		}
		dist = math.Abs(dist)
		at := count
		for at > 0 && dists[at-1] > dist {
			slots[at], dists[at] = slots[at-1], dists[at-1]
			at--
		}
		slots[at], dists[at] = slot, dist
		count++
	}
	return slots, count
}

// ChooseP2 looks again for the P2 of a fighter that has moved on x in the middle of its turn, with several enemies on
// the field: the nearest from where it now stands (setPosX, enemyNear, v1.0.0, char.go:7465-7478, 14251-14330; the
// match drill-nearest-again, tick 236). It keeps the one it had when every enemy is knocked out.
// shortcut: the step its velocity makes at the end of the turn does not look again, nor does an enemy it binds.
func (c *Context) ChooseP2() {
	if len(c.Players) == 0 {
		return
	}
	slots, count := c.sortedEnemies(true)
	if count == 0 || slots[0] == c.P2Slot {
		return
	}
	c.P2Slot, c.P2, c.P2Last = slots[0], c.Players[slots[0]], false
}

// nthEnemy is enemy(n) (char.go:5428-5449): the n-th enemy in player-number
// order; none for a negative n.
func (c *Context) nthEnemy(n int) *Context {
	if n < 0 {
		return nil
	}
	for slot := 0; slot < match.MaxPlayers; slot++ {
		other, self, ok := c.rootAt(slot)
		if !ok || self || !c.isEnemy(other) {
			continue
		}
		if n == 0 {
			return other
		}
		n--
	}
	return nil
}

// nthNearest is the n-th enemy of the nearest-enemy list, enemyNear(n)
// (char.go:5451-5462) or, with p2list, the one P2, P4, P6 and P8 read.
func (c *Context) nthNearest(n int, p2list bool) *Context {
	if n < 0 {
		return nil
	}
	slots, count := c.sortedEnemies(p2list)
	if n >= count {
		return nil
	}
	other, _, _ := c.rootAt(slots[n])
	return other
}

// compilePlayerExists is PlayerIDExist(id) (system.go:1752-1758), PlayerNoExist(n)
// (system.go:1805-1813) and PlayerIndexExist(i) (system.go:1785-1791).
func compilePlayerExists(n callNode) code {
	return compileUnary(n, func(ctx *Context, arg Value) Value {
		found := false
		switch n.name {
		case "playeridexist":
			_, found = slotOfID(arg.Int(), ctx.presentSlots(), ctx.Team.Joined)
			if !found {
				helper, self := ctx.helperOfID(arg.Int())
				found = helper != nil || self
			}
		case "playernoexist":
			_, _, found = ctx.rootAt(arg.Int() - 1)
		default:
			_, _, found = ctx.playerIndex(arg.Int())
		}
		return boolValue(found)
	})
}

// teamModes are the words the TeamMode trigger is compared to
// (system.go:218-231).
var teamModes = map[string]match.TeamMode{
	"single": match.TeamSingle, "simul": match.TeamSimul, "turns": match.TeamTurns, "tag": match.TeamTag,
}

// nthPlayerName is the player the P3 to P8 name triggers read
// (bytecode.go:3115-3150): P3, P5 and P7 are the partners 0 to 2, P4, P6 and
// P8 the 2nd to 4th of the p2 list.
func nthPlayerName(trigger string, ctx *Context) *Context {
	switch trigger {
	case "p3name":
		return ctx.partner(0)
	case "p5name":
		return ctx.partner(1)
	case "p7name":
		return ctx.partner(2)
	case "p4name":
		return ctx.nthNearest(1, true)
	case "p6name":
		return ctx.nthNearest(2, true)
	}
	return ctx.nthNearest(3, true)
}

// MaxLife is the fighter's life max: the match's (LifeMax) when the engine
// gives one, else its [Data] life constant (1000 by default).
func (c *Context) MaxLife() int {
	if c.LifeMax > 0 {
		return c.LifeMax
	}
	return constOr(c, "data.life", 1000)
}

// EachChar calls do on every player and every helper the fighter reaches, itself included, the helpers that ran
// DestroySelf in the tick too: they leave their list when the tick ends.
func (c *Context) EachChar(do func(*Context)) {
	for _, player := range c.playersReached() {
		if player == nil {
			continue
		}
		do(player)
		for _, helper := range player.Helpers {
			do(helper)
		}
	}
}

// playersReached are the players the fighter reads: every one of a team match, else its own and its P2.
func (c *Context) playersReached() []*Context {
	if len(c.Players) > 0 {
		return c.Players
	}
	return []*Context{c.Player(), c.p2()}
}
