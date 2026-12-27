# Reference fixtures provenance

Unmodified third-party files, committed whatever their licence (roadmap decision 044), except chars/kfm640: Kung Fu Man with every length doubled for a 640 by 480 localcoord (item 116), made by chars/kfm640/double.py from chars/kfm; its kfm.sff and kfm.snd are unmodified copies; and chars/kfm/kfm-targets.def, .cmd and .cns: Kung Fu Man with five grabs of our own (item 117, round 19); and chars/kfm640/kfm-projectile.def, .cns and .air: the doubled one with a projectile of our own; and the drill characters (item 127, decision 065): kfm-drill*.cns, their states, and kfm-drill.cmd are ours, their .def and their constants (kfm-drill.const) are Kung Fu Man's. A test checks every SHA-256 below and that no file is unlisted.

- Ikemen GO: github.com/ikemen-engine/Ikemen-GO @ 54d4148a728153c2097a0fb899a06812b2d3e193; system.zss, functions.zss and common.const @ 81c6da71d689625e20db79586815b695da00dd6d, the release v1.0.0
- Ikemen GO Screenpack: github.com/ikemen-engine/Ikemen-GO-Screenpack @ c3d5059a6b70f863bda906e39d1a9c8f73c4082e (Elecbyte content under Elecbyte's non-commercial terms, see its README)
- MUGEN 1.1 install: data/common1.cns (Elecbyte)

| path | sha256 | source | licence |
|---|---|---|---|
| chars/kfm/ending.def | a20eef6761aa419c989d06a19af790c48d96e56d28f115674353fd11c6b4f479 | Ikemen-GO-Screenpack @ c3d5059a chars/kfm/ending.def | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/ending.sff | abd3b10e42d3518a86c214ee38a394c8e2f08984e165387c47fa7a1153a37484 | Ikemen-GO-Screenpack @ c3d5059a chars/kfm/ending.sff | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/intro.def | 44172e5aa8612ffd485b8d04236339fd70b2eab480075d5937eac448bc91713e | Ikemen-GO-Screenpack @ c3d5059a chars/kfm/intro.def | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/intro.sff | ea90366a6f85fd60e4940de3c37636c7b4c80a96c61e72edd02fd07e0d18229d | Ikemen-GO-Screenpack @ c3d5059a chars/kfm/intro.sff | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm-drill.cmd | 73a8f002690b37976f99711a01ed4a29267bfe2ba40072336475c9c255058caf | written for testdata/differential/drill-* | MIT, as this repository |
| chars/kfm/kfm-drill.cns | 62600f56b2e0dc0e6e7ccb9c762e5d88c33f3c4d42a9645f6183a033b404d8dc | written for testdata/differential/drill-* | MIT, as this repository |
| chars/kfm/kfm-drill.const | e58c58cdfe909096ef55c773a0f7203a45954fc012dfd0dd180816df534be993 | chars/kfm/kfm.cns, its constants without the states | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm-drill.def | 1a59038b93716f2d1def8897b4345e685f1b283301c95c74e00588773d7dcdea | chars/kfm/kfm.def with the files of the drill character | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm-drill-ik.def | 53d8fadcf782f0212a52b0b9877765eaccbb943ebdd2213f0cfd1961b59a6d76 | chars/kfm/kfm.def with the files of the drill character and an ikemenversion | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm-drill2.cns | cb6f309003d22a102177449ce85f5c016949df160188436cc079582e29442b81 | written for testdata/differential/drill-* | MIT, as this repository |
| chars/kfm/kfm-drill2.def | b0e933735a7f384e9751970e809faece77a7b3744284bff31af467d14cd89d9d | chars/kfm/kfm.def with the files of the drill character | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm-drill3.cns | daf3faf34a0443f7837af3a6bb1b7ba8c6fc2ce48c80751de53548b3e4260365 | written for testdata/differential/drill-projectile-trades | MIT, as this repository |
| chars/kfm/kfm-drill3.def | e96c1ee8b745c0e1474c9a98ca1de9a270f51570b112eba35053fe328a32a8c4 | chars/kfm/kfm.def with the files of the drill character | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm-drill4.cns | 287fef5229cd24a3088cb5b23668c5b521dba0a5e0657063c3f32a7c3c332b50 | written for testdata/differential/drill-round-end* | MIT, as this repository |
| chars/kfm/kfm-drill4.def | c8f8daa3d2ec07253811fdc89dcac5f37ff42896146856f4854b67e8124de1a1 | chars/kfm/kfm.def with the files of the drill character | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm-drill4-800.const | bb5703e9d8cf9848673aee74e76235825c951a77154fa9ed13860943da85cf7a | chars/kfm/kfm-drill.const with a life of 800 | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm-drill4-800.def | 604e9cdeafa3ca32589f7272d0c33c36b03805e6debac795b9fdfb09267f205b | chars/kfm/kfm.def with the files of the drill character | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm-drill5.cns | a7e1e99561e17249032e34e9207e4a0193ccae99492ecb36387a847ad840eb0d | written for testdata/differential/drill-reversal-rules | MIT, as this repository |
| chars/kfm/kfm-drill5.def | 99d8814b777d56ee0c0ded41a535ae05a1c2bd5e58534dbf4c6df7cea1fdd03f | chars/kfm/kfm.def with the files of the drill character | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm-drill6.cns | 35cf24b6cb61b8d6f23306310026ed4d64d8ffd5da3c1c9c743d736aabfce558 | written for testdata/differential/drill-alive and drill-neutral | MIT, as this repository |
| chars/kfm/kfm-drill6.def | 70c3daf838632e2d01da9c5d9cf0a9720c4e5e9bb30a3d99d5e8764e37b66835 | chars/kfm/kfm.def with the files of the drill character | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm-drill2-ik.def | 80d2d2a2836f698164b23e4bacd5f8a784dbd25c9e9d6cd1eee6469dcf4cd71a | chars/kfm/kfm.def with the files of the drill character and an ikemenversion | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm640/kfm-drill.cmd | 73a8f002690b37976f99711a01ed4a29267bfe2ba40072336475c9c255058caf | copy of chars/kfm/kfm-drill.cmd | MIT, as this repository |
| chars/kfm640/kfm-drill.const | 2b151c25d39ad19d9ce98855a5abab906e08e0bc46b0360c3b1cd3b33319003e | chars/kfm640/kfm.cns, its constants without the states | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm640/kfm-drill2.cns | cb6f309003d22a102177449ce85f5c016949df160188436cc079582e29442b81 | copy of chars/kfm/kfm-drill2.cns | MIT, as this repository |
| chars/kfm640/kfm-drill2.def | 0363fb5522527b125279b882a88ccbe0dd9e7a497710b7055900611c0cc9b385 | chars/kfm640/kfm.def with the files of the drill character | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm-targets.cmd | 478af9a2920638fbb2e24f57a61ae710b26dc46bf649aec31f48ee861f9c5c38 | chars/kfm/kfm.cmd with the ChangeStates to the grabs and the controllers of 7300 in Statedef -1 | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm-targets.cns | 6dc4bcfc96fcb6b4c903f5968db30529b9b1228f84b36f9f4ad034603f36251b | written for testdata/differential/kfm-targets | MIT, as this repository |
| chars/kfm/kfm-targets.def | 232076eb99217f8db4273587c14a3ff4247e2cb51703e30b6f4f0781827c15b9 | chars/kfm/kfm.def with kfm-targets.cmd and st1 = kfm-targets.cns | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm.air | 749c13eca8c6c550884df992615a12b9a694f42874410d470a3bcd8a4ee54a39 | Ikemen-GO-Screenpack @ c3d5059a chars/kfm/kfm.air | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm.cmd | 2c4a52e3f425d6a1a4303a44405ac060f3c122f1a4a1a5447d3dc95ee3adb88b | Ikemen-GO-Screenpack @ c3d5059a chars/kfm/kfm.cmd | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm.cns | 13aa62f6b6febab4fd02b58b5316ac080bca236c629519f25756dc8b6740a1a5 | Ikemen-GO-Screenpack @ c3d5059a chars/kfm/kfm.cns | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm.def | 8f38b34cd5a564fdf29e9212fca074c71aff6dfe80d50ed68cc6e6dfb0b56ed5 | Ikemen-GO-Screenpack @ c3d5059a chars/kfm/kfm.def | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm.sff | d838a37e81ad32969799d18e00fda239441727b29b80c05970550ab546ddcca0 | Ikemen-GO-Screenpack @ c3d5059a chars/kfm/kfm.sff | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/kfm.snd | daae16a39cc22b5eaf7b40c09a20076ee2278c1fb34ab40af4caa3f3b4db669a | Ikemen-GO-Screenpack @ c3d5059a chars/kfm/kfm.snd | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/movelist.dat | 2f7d3dc2fd50bde1826158333a2a357cf880dff5986cad3280ad1b83e986aefc | Ikemen-GO-Screenpack @ c3d5059a chars/kfm/movelist.dat | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm/readme.txt | f084aa6ec127804568fb0f409fbfd1bc5ab71aaa448283dbaf732f42e86301ac | Ikemen-GO-Screenpack @ c3d5059a chars/kfm/readme.txt | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm_zss/AI.zss | dfb060bf737720c3dc8c71452f7b4dc7a2ac3586cdba5ec26e952ac6b9e57d26 | Ikemen-GO-Screenpack @ c3d5059a chars/kfm_zss/AI.zss | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm_zss/command.zss | dc3ffad8b4b73057e3c5246301669581020bd59c1e8bc215b9eda564f33ea958 | Ikemen-GO-Screenpack @ c3d5059a chars/kfm_zss/command.zss | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm_zss/ending.def | a20eef6761aa419c989d06a19af790c48d96e56d28f115674353fd11c6b4f479 | Ikemen-GO-Screenpack @ c3d5059a chars/kfm_zss/ending.def | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm_zss/ending.sff | abd3b10e42d3518a86c214ee38a394c8e2f08984e165387c47fa7a1153a37484 | Ikemen-GO-Screenpack @ c3d5059a chars/kfm_zss/ending.sff | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm_zss/hits.zss | cb153b82f9d945e386410b4aacb69e7dcb5615de9fd141179c35f5f5b32a2cad | Ikemen-GO-Screenpack @ c3d5059a chars/kfm_zss/hits.zss | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm_zss/intro.def | 44172e5aa8612ffd485b8d04236339fd70b2eab480075d5937eac448bc91713e | Ikemen-GO-Screenpack @ c3d5059a chars/kfm_zss/intro.def | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm_zss/intro.sff | ea90366a6f85fd60e4940de3c37636c7b4c80a96c61e72edd02fd07e0d18229d | Ikemen-GO-Screenpack @ c3d5059a chars/kfm_zss/intro.sff | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm_zss/kfm.air | 09ec6a79b887321f5ffe141dbf9842ec915414de52f047c39221b7a39aed62e4 | Ikemen-GO-Screenpack @ c3d5059a chars/kfm_zss/kfm.air | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm_zss/kfm.cmd | f49bc50c2431370d8f5b5cb927bca4330d25e719603371eab4d01d2187862920 | Ikemen-GO-Screenpack @ c3d5059a chars/kfm_zss/kfm.cmd | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm_zss/kfm.const | dd1b01133c7000e4e460615711d3acd5d88dd9cd9b7c70d83047d82289ca4036 | Ikemen-GO-Screenpack @ c3d5059a chars/kfm_zss/kfm.const | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm_zss/kfm.sff | 4124a7836529f67a97ce7a869c789e2238336eb84e88f1a74566bb751321f875 | Ikemen-GO-Screenpack @ c3d5059a chars/kfm_zss/kfm.sff | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm_zss/kfm.snd | daae16a39cc22b5eaf7b40c09a20076ee2278c1fb34ab40af4caa3f3b4db669a | Ikemen-GO-Screenpack @ c3d5059a chars/kfm_zss/kfm.snd | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm_zss/kfm.zss | 806ff9d7677adce78ae5b15baa6701fe7d07f18a7b3fbd745618bb86f1ae8230 | Ikemen-GO-Screenpack @ c3d5059a chars/kfm_zss/kfm.zss | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm_zss/kfm_zss.def | 79cf72a836db6ab371dc87357622ea8ad5b4b969bf7618229202a30efe3d7157 | Ikemen-GO-Screenpack @ c3d5059a chars/kfm_zss/kfm_zss.def | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm_zss/movelist.dat | 2f7d3dc2fd50bde1826158333a2a357cf880dff5986cad3280ad1b83e986aefc | Ikemen-GO-Screenpack @ c3d5059a chars/kfm_zss/movelist.dat | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm_zss/readme.txt | f084aa6ec127804568fb0f409fbfd1bc5ab71aaa448283dbaf732f42e86301ac | Ikemen-GO-Screenpack @ c3d5059a chars/kfm_zss/readme.txt | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| common.cmd | 8a8f7700016d2ab50cfe1eba424f197ac961f068db1a16e424f767e9beed1a96 | Ikemen-GO @ 54d4148a data/common.cmd | MIT (LICENCE-ikemen-go.txt) |
| common.const | cdea2bceba6fb130be0a75bf85a13e04e782a6d74723bc6faa53a088604ffd47 | Ikemen-GO @ 81c6da71 (v1.0.0) data/common.const | MIT (LICENCE-ikemen-go.txt) |
| common1.cns | d3c28a9f20794098fd7d2655f7027449cd7fc9a261c0998ccf9738c3f19e208c | MUGEN 1.1 install data/common1.cns | Elecbyte (MUGEN) |
| common1.cns.zss | d801465c831877ce8c8833a30ab500307501599a88b9abbf662b95d25f6341d0 | Ikemen-GO @ 54d4148a data/common1.cns.zss | MIT (LICENCE-ikemen-go.txt) |
| tag.zss | 4fd31fe4e5bdb3a6a2d3b4d3dd5b7173abd5ef58f1bfc2fc4704098358039104 | Ikemen-GO @ 54d4148a data/tag.zss | MIT (LICENCE-ikemen-go.txt) |
| system.zss | 8782d1ed6832d7dc1866ed7bbcb9c1a85e9a56ff65a9445b534d74d543eeb892 | Ikemen-GO @ 81c6da71 (v1.0.0) data/system.zss | MIT (LICENCE-ikemen-go.txt) |
| action.zss | 5b47c678f5824806998bc0d48cd9a0fc64adcd4dda9a5dea26c3cb4349fdc60e | Ikemen-GO @ 54d4148a data/action.zss | MIT (LICENCE-ikemen-go.txt) |
| functions.zss | eb93b5c79136799b21da509dbdcd7e897bd182819ee06f6683829602e9cbc00b | Ikemen-GO @ 81c6da71 (v1.0.0) data/functions.zss | MIT (LICENCE-ikemen-go.txt) |
| LICENCE-ikemen-go-screenpack.txt | 231698bd8541d1a4503cec171bdc88c1dbbd92c146840730d5e840a1adb095f5 | Ikemen-GO-Screenpack @ c3d5059a LICENCE.txt | as stated in the file |
| LICENCE-ikemen-go.txt | 0779202d0207f16bb50a76f04da4d5458c78d69e48a423f75536154006a1f558 | Ikemen-GO @ 54d4148a LICENCE.txt | MIT |
| chars/kfm640/double.py | 7ed94159b12e9665a44ba506da4b30584943138e84249f76d3dd4ad335acf7a7 | written for this repository (item 116): makes the derived files above from chars/kfm | this repository |
| chars/kfm640/kfm.air | 1ac5fd9ca83adca3e686109c2098b28bc528fec4e13a920b274ef6a830446f80 | chars/kfm/kfm.air, every Clsn box doubled by double.py | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm640/kfm.cmd | a71f394076e76003da0ae42885ee9dc27df56cb1d09156affadd13748e24b31a | chars/kfm/kfm.cmd, the distances of the throw doubled by double.py | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm640/kfm.cns | 57b6431eb7d95d2668cc5823927e034d0e29441e96209cb94719476613d6ec27 | chars/kfm/kfm.cns, every length doubled by double.py | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm640/kfm.def | 43f8e4895ff8b30041f19617faa8bb9542c37464f761f186e0a87d80d10481bc | chars/kfm/kfm.def with localcoord = 640,480 (derived by double.py) | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm640/kfm.sff | d838a37e81ad32969799d18e00fda239441727b29b80c05970550ab546ddcca0 | Ikemen-GO-Screenpack @ c3d5059a chars/kfm/kfm.sff (unmodified) | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm640/kfm.snd | daae16a39cc22b5eaf7b40c09a20076ee2278c1fb34ab40af4caa3f3b4db669a | Ikemen-GO-Screenpack @ c3d5059a chars/kfm/kfm.snd (unmodified) | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm640/kfm-projectile.air | 9129f8a26c47c5114cf2d007694fc45b8d22f8bb2ebc6538e82a1bb6e46426e0 | chars/kfm640/kfm.air with the action 7000 of a projectile | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm640/kfm-projectile.cns | f048753ee61a7f8e7c91ecf6d62ecf167b73ca8dfcaa718d8071b75475ba7eb0 | chars/kfm640/kfm.cns with a projectile fired by the light punch, state 200 | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
| chars/kfm640/kfm-projectile.def | fa793e61eeeee7e714af2d16b6201912a43b881378ea2d31c526fdc250f04a62 | chars/kfm640/kfm.def with kfm-projectile.cns and kfm-projectile.air | Elecbyte non-commercial terms (see readme.txt and Screenpack README) |
