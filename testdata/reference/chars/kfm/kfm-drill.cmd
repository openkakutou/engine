; Commands of the drill characters (kfm-drill*.def), Kung Fu Man with states of our own: a button, alone or
; with a direction held, enters one state, so that a script plays one situation of the hit rules at a time.
;   button alone: 8000 x, 8100 y, 8200 z, 8300 a, 8400 b, 8500 c
;   with down: 8600 to 9100; with forward: 9200 to 9700; with back: 9800 to 10300, in the same order
;   start: 7900, back to the starting place

[Defaults]
command.time = 15
command.buffer.time = 1

[Command]
name = "FF"
command = F, F
time = 10

[Command]
name = "BB"
command = B, B
time = 10

[Command]
name = "recovery"
command = x+y
time = 1

[Command]
name = "x"
command = x
time = 1

[Command]
name = "y"
command = y
time = 1

[Command]
name = "z"
command = z
time = 1

[Command]
name = "a"
command = a
time = 1

[Command]
name = "b"
command = b
time = 1

[Command]
name = "c"
command = c
time = 1

[Command]
name = "start"
command = s
time = 1

[Command]
name = "holdfwd"
command = /$F
time = 1

[Command]
name = "holdback"
command = /$B
time = 1

[Command]
name = "holdup"
command = /$U
time = 1

[Command]
name = "holddown"
command = /$D
time = 1

[Statedef -1]

[State -1, Place]
type = ChangeState
value = 7900
triggerall = command = "start"
trigger1 = ctrl

[State -1, Drill]
type = ChangeState
value = 8000 + 600 * (command = "holddown") + 1200 * (command = "holdfwd") + 1800 * (command = "holdback") + 100 * (command = "y") + 200 * (command = "z") + 300 * (command = "a") + 400 * (command = "b") + 500 * (command = "c")
triggerall = command = "x" || command = "y" || command = "z" || command = "a" || command = "b" || command = "c"
trigger1 = ctrl
