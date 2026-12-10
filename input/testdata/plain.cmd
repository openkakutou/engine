; Plain command shapes (no "~", ">", charge or repeated step) of real .cmd
; files, for the plain-command invariant of corpus_test.go.

[Defaults]
command.time = 15
command.buffer.time = 1

[Command]
name = "a"
command = a

[Command]
name = "ab"
command = a+b

[Command]
name = "fwd_x"
command = F, x

[Command]
name = "down_y"
command = D, y

[Command]
name = "hold_fwd"
command = /$F
time = 1

[Command]
name = "df_a"
command = D, DF, a

[Command]
name = "xyz"
command = x, y, z
