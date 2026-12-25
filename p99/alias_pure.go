//go:build !arm64 && !amd64

package p99

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "unsafe"
)

//go:linkname Fn28 github.com/goccy/spidermonkeywasm2go/p129.Fn28
func Fn28(*base.Module, int32) int64

//go:linkname Fn33 github.com/goccy/spidermonkeywasm2go/p14.Fn33
func Fn33(*base.Module, int32, int32) int32

//go:linkname Fn34 github.com/goccy/spidermonkeywasm2go/p18.Fn34
func Fn34(*base.Module, int32, int32, int32)

//go:linkname Fn35 github.com/goccy/spidermonkeywasm2go/p128.Fn35
func Fn35(*base.Module, int32, int64)

//go:linkname Fn40 github.com/goccy/spidermonkeywasm2go/p36.Fn40
func Fn40(*base.Module, int32, int32) int32

//go:linkname Fn46 github.com/goccy/spidermonkeywasm2go/p129.Fn46
func Fn46(*base.Module, int32, int32, int32)

//go:linkname Fn85 github.com/goccy/spidermonkeywasm2go/p128.Fn85
func Fn85(*base.Module, int32, int32, int32, int32)

//go:linkname Fn86 github.com/goccy/spidermonkeywasm2go/p129.Fn86
func Fn86(*base.Module, int32, int32)

//go:linkname Fn90 github.com/goccy/spidermonkeywasm2go/p106.Fn90
func Fn90(*base.Module, int32, int32, int32)

//go:linkname Fn120 github.com/goccy/spidermonkeywasm2go/p129.Fn120
func Fn120(*base.Module, int32)

//go:linkname Fn162 github.com/goccy/spidermonkeywasm2go/p115.Fn162
func Fn162(*base.Module, int32, int32) int32

//go:linkname Fn278 github.com/goccy/spidermonkeywasm2go/p129.Fn278
func Fn278(*base.Module, int32)

//go:linkname Fn300 github.com/goccy/spidermonkeywasm2go/p73.Fn300
func Fn300(*base.Module, int32, int32, int32)

//go:linkname Fn303 github.com/goccy/spidermonkeywasm2go/p82.Fn303
func Fn303(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn516 github.com/goccy/spidermonkeywasm2go/p45.Fn516
func Fn516(*base.Module, int32, float64)

//go:linkname Fn606 github.com/goccy/spidermonkeywasm2go/p71.Fn606
func Fn606(*base.Module, int32) int32

//go:linkname Fn609 github.com/goccy/spidermonkeywasm2go/p127.Fn609
func Fn609(*base.Module, int32, int32, int32)

//go:linkname Fn610 github.com/goccy/spidermonkeywasm2go/p129.Fn610
func Fn610(*base.Module, int32) int32

//go:linkname Fn612 github.com/goccy/spidermonkeywasm2go/p126.Fn612
func Fn612(*base.Module, int32, int32) int32

//go:linkname Fn613 github.com/goccy/spidermonkeywasm2go/p123.Fn613
func Fn613(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn618 github.com/goccy/spidermonkeywasm2go/p128.Fn618
func Fn618(*base.Module, int32, int32, int32)

//go:linkname Fn914 github.com/goccy/spidermonkeywasm2go/p128.Fn914
func Fn914(*base.Module, int32, int32) int32

//go:linkname Fn918 github.com/goccy/spidermonkeywasm2go/p129.Fn918
func Fn918(*base.Module, int32, int64, int32) int32

//go:linkname Fn926 github.com/goccy/spidermonkeywasm2go/p120.Fn926
func Fn926(*base.Module, int32) int32

//go:linkname Fn927 github.com/goccy/spidermonkeywasm2go/p129.Fn927
func Fn927(*base.Module, int32) int32

//go:linkname Fn929 github.com/goccy/spidermonkeywasm2go/p107.Fn929
func Fn929(*base.Module, int32)

//go:linkname Fn943 github.com/goccy/spidermonkeywasm2go/p129.Fn943
func Fn943(*base.Module, int32)

//go:linkname Fn973 github.com/goccy/spidermonkeywasm2go/p129.Fn973
func Fn973(*base.Module, int32, int32, int32)

//go:linkname Fn976 github.com/goccy/spidermonkeywasm2go/p123.Fn976
func Fn976(*base.Module, int32, int32)

//go:linkname Fn985 github.com/goccy/spidermonkeywasm2go/p122.Fn985
func Fn985(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1000 github.com/goccy/spidermonkeywasm2go/p129.Fn1000
func Fn1000(*base.Module, int32, int32)

//go:linkname Fn1004 github.com/goccy/spidermonkeywasm2go/p129.Fn1004
func Fn1004(*base.Module, int32, int32, int32) int32

//go:linkname Fn1014 github.com/goccy/spidermonkeywasm2go/p117.Fn1014
func Fn1014(*base.Module, int32, int32) int32

//go:linkname Fn1018 github.com/goccy/spidermonkeywasm2go/p125.Fn1018
func Fn1018(*base.Module, int32) int32

//go:linkname Fn1023 github.com/goccy/spidermonkeywasm2go/p85.Fn1023
func Fn1023(*base.Module, int32, int32) int32

//go:linkname Fn1027 github.com/goccy/spidermonkeywasm2go/p127.Fn1027
func Fn1027(*base.Module, int32) int32

//go:linkname Fn1028 github.com/goccy/spidermonkeywasm2go/p129.Fn1028
func Fn1028(*base.Module, int32)

//go:linkname Fn1029 github.com/goccy/spidermonkeywasm2go/p109.Fn1029
func Fn1029(*base.Module, int32)

//go:linkname Fn1038 github.com/goccy/spidermonkeywasm2go/p128.Fn1038
func Fn1038(*base.Module, int32, int32) int32

//go:linkname Fn1039 github.com/goccy/spidermonkeywasm2go/p90.Fn1039
func Fn1039(*base.Module, int32, int32, int32) int32

//go:linkname Fn1040 github.com/goccy/spidermonkeywasm2go/p129.Fn1040
func Fn1040(*base.Module, int32, int32) int32

//go:linkname Fn1044 github.com/goccy/spidermonkeywasm2go/p116.Fn1044
func Fn1044(*base.Module, int32) int32

//go:linkname Fn1048 github.com/goccy/spidermonkeywasm2go/p128.Fn1048
func Fn1048(*base.Module) int32

//go:linkname Fn1061 github.com/goccy/spidermonkeywasm2go/p36.Fn1061
func Fn1061(*base.Module, int32) int32

//go:linkname Fn1062 github.com/goccy/spidermonkeywasm2go/p75.Fn1062
func Fn1062(*base.Module, int32)

//go:linkname Fn1063 github.com/goccy/spidermonkeywasm2go/p28.Fn1063
func Fn1063(*base.Module, int32, int32) int32

//go:linkname Fn1064 github.com/goccy/spidermonkeywasm2go/p88.Fn1064
func Fn1064(*base.Module, int32, int32) int32

//go:linkname Fn1068 github.com/goccy/spidermonkeywasm2go/p129.Fn1068
func Fn1068(*base.Module, int32, int32)

//go:linkname Fn1069 github.com/goccy/spidermonkeywasm2go/p129.Fn1069
func Fn1069(*base.Module, int32, int32, int32)

//go:linkname Fn1071 github.com/goccy/spidermonkeywasm2go/p129.Fn1071
func Fn1071(*base.Module, int32, int32, int32)

//go:linkname Fn1091 github.com/goccy/spidermonkeywasm2go/p118.Fn1091
func Fn1091(*base.Module, int32, int32, int32) int32

//go:linkname Fn1092 github.com/goccy/spidermonkeywasm2go/p98.Fn1092
func Fn1092(*base.Module, int32, int32, int32) int32

//go:linkname Fn1126 github.com/goccy/spidermonkeywasm2go/p89.Fn1126
func Fn1126(*base.Module, int32, int32) int32

//go:linkname Fn1132 github.com/goccy/spidermonkeywasm2go/p128.Fn1132
func Fn1132(*base.Module, int32, int32)

//go:linkname Fn1154 github.com/goccy/spidermonkeywasm2go/p111.Fn1154
func Fn1154(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn1206 github.com/goccy/spidermonkeywasm2go/p121.Fn1206
func Fn1206(*base.Module, int32, int32, int32)

//go:linkname Fn1413 github.com/goccy/spidermonkeywasm2go/p118.Fn1413
func Fn1413(*base.Module, int32, int32)

//go:linkname Fn1422 github.com/goccy/spidermonkeywasm2go/p124.Fn1422
func Fn1422(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1535 github.com/goccy/spidermonkeywasm2go/p112.Fn1535
func Fn1535(*base.Module, int32, int32) int32

//go:linkname Fn1633 github.com/goccy/spidermonkeywasm2go/p95.Fn1633
func Fn1633(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1672 github.com/goccy/spidermonkeywasm2go/p113.Fn1672
func Fn1672(*base.Module, int32, int32, int32) int32

//go:linkname Fn1754 github.com/goccy/spidermonkeywasm2go/p109.Fn1754
func Fn1754(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1755 github.com/goccy/spidermonkeywasm2go/p55.Fn1755
func Fn1755(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1756 github.com/goccy/spidermonkeywasm2go/p74.Fn1756
func Fn1756(*base.Module, int32, int32, int32) int32

//go:linkname Fn1757 github.com/goccy/spidermonkeywasm2go/p91.Fn1757
func Fn1757(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1773 github.com/goccy/spidermonkeywasm2go/p129.Fn1773
func Fn1773(*base.Module, int32, int32) int32

//go:linkname Fn1777 github.com/goccy/spidermonkeywasm2go/p98.Fn1777
func Fn1777(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1778 github.com/goccy/spidermonkeywasm2go/p102.Fn1778
func Fn1778(*base.Module, int32, int32, int32) int32

//go:linkname Fn1790 github.com/goccy/spidermonkeywasm2go/p58.Fn1790
func Fn1790(*base.Module, int32, float64, int32) int32

//go:linkname Fn2399 github.com/goccy/spidermonkeywasm2go/p121.Fn2399
func Fn2399(*base.Module, int32) int32

//go:linkname Fn2400 github.com/goccy/spidermonkeywasm2go/p119.Fn2400
func Fn2400(*base.Module, int32, int32, int32) int32

//go:linkname Fn2497 github.com/goccy/spidermonkeywasm2go/p86.Fn2497
func Fn2497(*base.Module, int32, int32, int32) int32

//go:linkname Fn2534 github.com/goccy/spidermonkeywasm2go/p84.Fn2534
func Fn2534(*base.Module, int32)

//go:linkname Fn2560 github.com/goccy/spidermonkeywasm2go/p93.Fn2560
func Fn2560(*base.Module, int32, int32)

//go:linkname Fn2567 github.com/goccy/spidermonkeywasm2go/p90.Fn2567
func Fn2567(*base.Module, int32, int32) int32

//go:linkname Fn2611 github.com/goccy/spidermonkeywasm2go/p103.Fn2611
func Fn2611(*base.Module, int32, int32) int32

//go:linkname Fn2612 github.com/goccy/spidermonkeywasm2go/p124.Fn2612
func Fn2612(*base.Module, int32, int32) int32

//go:linkname Fn2906 github.com/goccy/spidermonkeywasm2go/p96.Fn2906
func Fn2906(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2946 github.com/goccy/spidermonkeywasm2go/p103.Fn2946
func Fn2946(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2959 github.com/goccy/spidermonkeywasm2go/p129.Fn2959
func Fn2959(*base.Module, int32, int32) int32

//go:linkname Fn2990 github.com/goccy/spidermonkeywasm2go/p119.Fn2990
func Fn2990(*base.Module, int32, int32, int32) int32

//go:linkname Fn3000 github.com/goccy/spidermonkeywasm2go/p92.Fn3000
func Fn3000(*base.Module, int32, float64) int32

//go:linkname Fn3179 github.com/goccy/spidermonkeywasm2go/p70.Fn3179
func Fn3179(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3237 github.com/goccy/spidermonkeywasm2go/p107.Fn3237
func Fn3237(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3242 github.com/goccy/spidermonkeywasm2go/p82.Fn3242
func Fn3242(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3281 github.com/goccy/spidermonkeywasm2go/p47.Fn3281
func Fn3281(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3359 github.com/goccy/spidermonkeywasm2go/p34.Fn3359
func Fn3359(*base.Module, int32, int32, int32) int32

//go:linkname Fn3361 github.com/goccy/spidermonkeywasm2go/p54.Fn3361
func Fn3361(*base.Module, int32, int32, int32) int32

//go:linkname Fn3388 github.com/goccy/spidermonkeywasm2go/p125.Fn3388
func Fn3388(*base.Module, int32, int32)

//go:linkname Fn3458 github.com/goccy/spidermonkeywasm2go/p83.Fn3458
func Fn3458(*base.Module, int32, int32, int32) int32

//go:linkname Fn3485 github.com/goccy/spidermonkeywasm2go/p111.Fn3485
func Fn3485(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn3508 github.com/goccy/spidermonkeywasm2go/p60.Fn3508
func Fn3508(*base.Module, int32, int32, int32)

//go:linkname Fn3511 github.com/goccy/spidermonkeywasm2go/p103.Fn3511
func Fn3511(*base.Module, int32)

//go:linkname Fn3522 github.com/goccy/spidermonkeywasm2go/p74.Fn3522
func Fn3522(*base.Module, int32, int32, int32)

//go:linkname Fn3524 github.com/goccy/spidermonkeywasm2go/p62.Fn3524
func Fn3524(*base.Module, int32, int32)

//go:linkname Fn3533 github.com/goccy/spidermonkeywasm2go/p108.Fn3533
func Fn3533(*base.Module, int32, int32)

//go:linkname Fn3537 github.com/goccy/spidermonkeywasm2go/p128.Fn3537
func Fn3537(*base.Module, int32)

//go:linkname Fn3593 github.com/goccy/spidermonkeywasm2go/p124.Fn3593
func Fn3593(*base.Module, int32)

//go:linkname Fn3720 github.com/goccy/spidermonkeywasm2go/p129.Fn3720
func Fn3720(*base.Module, int32, int32, int32)

//go:linkname Fn3834 github.com/goccy/spidermonkeywasm2go/p128.Fn3834
func Fn3834(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3969 github.com/goccy/spidermonkeywasm2go/p100.Fn3969
func Fn3969(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3970 github.com/goccy/spidermonkeywasm2go/p93.Fn3970
func Fn3970(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn3971 github.com/goccy/spidermonkeywasm2go/p88.Fn3971
func Fn3971(*base.Module, int32, int32, int32)

//go:linkname Fn4016 github.com/goccy/spidermonkeywasm2go/p66.Fn4016
func Fn4016(*base.Module, int32, int32)

//go:linkname Fn4086 github.com/goccy/spidermonkeywasm2go/p103.Fn4086
func Fn4086(*base.Module, int32, int32)

//go:linkname Fn4228 github.com/goccy/spidermonkeywasm2go/p54.Fn4228
func Fn4228(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn4231 github.com/goccy/spidermonkeywasm2go/p53.Fn4231
func Fn4231(*base.Module, int32, int32) int32

//go:linkname Fn4276 github.com/goccy/spidermonkeywasm2go/p53.Fn4276
func Fn4276(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn4283 github.com/goccy/spidermonkeywasm2go/p56.Fn4283
func Fn4283(*base.Module, int32, int32) int32

//go:linkname Fn4323 github.com/goccy/spidermonkeywasm2go/p0.Fn4323
func Fn4323(*base.Module, int32, int32, int32)

//go:linkname Fn4344 github.com/goccy/spidermonkeywasm2go/p36.Fn4344
func Fn4344(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4706 github.com/goccy/spidermonkeywasm2go/p120.Fn4706
func Fn4706(*base.Module, int32, int32)

//go:linkname Fn4707 github.com/goccy/spidermonkeywasm2go/p109.Fn4707
func Fn4707(*base.Module, int32, int64, int32)

//go:linkname Fn4729 github.com/goccy/spidermonkeywasm2go/p21.Fn4729
func Fn4729(*base.Module, int32) int32

//go:linkname Fn4977 github.com/goccy/spidermonkeywasm2go/p111.Fn4977
func Fn4977(*base.Module, int32, int32, int32)

//go:linkname Fn5119 github.com/goccy/spidermonkeywasm2go/p121.Fn5119
func Fn5119(*base.Module, int32) int32

//go:linkname Fn5120 github.com/goccy/spidermonkeywasm2go/p124.Fn5120
func Fn5120(*base.Module, int32) int32

//go:linkname Fn5137 github.com/goccy/spidermonkeywasm2go/p76.Fn5137
func Fn5137(*base.Module, int32, int32, int32) int32

//go:linkname Fn5138 github.com/goccy/spidermonkeywasm2go/p81.Fn5138
func Fn5138(*base.Module, int32, int32, int32) int32

//go:linkname Fn5155 github.com/goccy/spidermonkeywasm2go/p67.Fn5155
func Fn5155(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5157 github.com/goccy/spidermonkeywasm2go/p121.Fn5157
func Fn5157(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5159 github.com/goccy/spidermonkeywasm2go/p110.Fn5159
func Fn5159(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5303 github.com/goccy/spidermonkeywasm2go/p50.Fn5303
func Fn5303(*base.Module, int32, int32) int32

//go:linkname Fn5390 github.com/goccy/spidermonkeywasm2go/p71.Fn5390
func Fn5390(*base.Module, int32, int32, int32) int32

//go:linkname Fn5423 github.com/goccy/spidermonkeywasm2go/p116.Fn5423
func Fn5423(*base.Module, int32)

//go:linkname Fn5426 github.com/goccy/spidermonkeywasm2go/p92.Fn5426
func Fn5426(*base.Module, int32)

//go:linkname Fn5427 github.com/goccy/spidermonkeywasm2go/p125.Fn5427
func Fn5427(*base.Module, int32, int32, int32)

//go:linkname Fn5434 github.com/goccy/spidermonkeywasm2go/p125.Fn5434
func Fn5434(*base.Module, int32, int32) int32

//go:linkname Fn5496 github.com/goccy/spidermonkeywasm2go/p124.Fn5496
func Fn5496(*base.Module, int32)

//go:linkname Fn5608 github.com/goccy/spidermonkeywasm2go/p108.Fn5608
func Fn5608(*base.Module, float64) float64

//go:linkname Fn5610 github.com/goccy/spidermonkeywasm2go/p128.Fn5610
func Fn5610(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5615 github.com/goccy/spidermonkeywasm2go/p29.Fn5615
func Fn5615(*base.Module, int32) int32

//go:linkname Fn5688 github.com/goccy/spidermonkeywasm2go/p120.Fn5688
func Fn5688(*base.Module, int32, int32, int32)

//go:linkname Fn5881 github.com/goccy/spidermonkeywasm2go/p67.Fn5881
func Fn5881(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5928 github.com/goccy/spidermonkeywasm2go/p101.Fn5928
func Fn5928(*base.Module, int32) int32

//go:linkname Fn5930 github.com/goccy/spidermonkeywasm2go/p82.Fn5930
func Fn5930(*base.Module, int32, int32, int32)

//go:linkname Fn6456 github.com/goccy/spidermonkeywasm2go/p116.Fn6456
func Fn6456(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6491 github.com/goccy/spidermonkeywasm2go/p109.Fn6491
func Fn6491(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6549 github.com/goccy/spidermonkeywasm2go/p115.Fn6549
func Fn6549(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6632 github.com/goccy/spidermonkeywasm2go/p77.Fn6632
func Fn6632(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6684 github.com/goccy/spidermonkeywasm2go/p116.Fn6684
func Fn6684(*base.Module, int32)

//go:linkname Fn6691 github.com/goccy/spidermonkeywasm2go/p128.Fn6691
func Fn6691(*base.Module, int32)

//go:linkname Fn6732 github.com/goccy/spidermonkeywasm2go/p129.Fn6732
func Fn6732(*base.Module, int32)

//go:linkname Fn6741 github.com/goccy/spidermonkeywasm2go/p102.Fn6741
func Fn6741(*base.Module, int32, int32) int32

//go:linkname Fn6760 github.com/goccy/spidermonkeywasm2go/p53.Fn6760
func Fn6760(*base.Module, int32, int32) int32

//go:linkname Fn6762 github.com/goccy/spidermonkeywasm2go/p114.Fn6762
func Fn6762(*base.Module, int32, int32) int32

//go:linkname Fn6768 github.com/goccy/spidermonkeywasm2go/p122.Fn6768
func Fn6768(*base.Module, int32, int32) int32

//go:linkname Fn6838 github.com/goccy/spidermonkeywasm2go/p121.Fn6838
func Fn6838(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6850 github.com/goccy/spidermonkeywasm2go/p114.Fn6850
func Fn6850(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6851 github.com/goccy/spidermonkeywasm2go/p104.Fn6851
func Fn6851(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6852 github.com/goccy/spidermonkeywasm2go/p96.Fn6852
func Fn6852(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6869 github.com/goccy/spidermonkeywasm2go/p80.Fn6869
func Fn6869(*base.Module, int32, int32, int32) int32

//go:linkname Fn6898 github.com/goccy/spidermonkeywasm2go/p89.Fn6898
func Fn6898(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6986 github.com/goccy/spidermonkeywasm2go/p104.Fn6986
func Fn6986(*base.Module, int32, int32, int32)

//go:linkname Fn7090 github.com/goccy/spidermonkeywasm2go/p113.Fn7090
func Fn7090(*base.Module, int32, int32, int32, int32)

//go:linkname Fn7106 github.com/goccy/spidermonkeywasm2go/p94.Fn7106
func Fn7106(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn7170 github.com/goccy/spidermonkeywasm2go/p124.Fn7170
func Fn7170(*base.Module, int32) int32

//go:linkname Fn7211 github.com/goccy/spidermonkeywasm2go/p72.Fn7211
func Fn7211(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7352 github.com/goccy/spidermonkeywasm2go/p118.Fn7352
func Fn7352(*base.Module, int32, int32) int32

//go:linkname Fn7353 github.com/goccy/spidermonkeywasm2go/p121.Fn7353
func Fn7353(*base.Module, int32)

//go:linkname Fn7823 github.com/goccy/spidermonkeywasm2go/p83.Fn7823
func Fn7823(*base.Module, int32, float64, float64, float64, float64, float64, float64)

//go:linkname Fn7833 github.com/goccy/spidermonkeywasm2go/p39.Fn7833
func Fn7833(*base.Module, int32, int32, int32) int32

//go:linkname Fn8282 github.com/goccy/spidermonkeywasm2go/p64.Fn8282
func Fn8282(*base.Module, int32, int32) int32

//go:linkname Fn8295 github.com/goccy/spidermonkeywasm2go/p96.Fn8295
func Fn8295(*base.Module, int32, int32)

//go:linkname Fn8438 github.com/goccy/spidermonkeywasm2go/p119.Fn8438
func Fn8438(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8440 github.com/goccy/spidermonkeywasm2go/p118.Fn8440
func Fn8440(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8475 github.com/goccy/spidermonkeywasm2go/p83.Fn8475
func Fn8475(*base.Module, int32) int32

//go:linkname Fn8478 github.com/goccy/spidermonkeywasm2go/p107.Fn8478
func Fn8478(*base.Module, int32, int32)

//go:linkname Fn8479 github.com/goccy/spidermonkeywasm2go/p12.Fn8479
func Fn8479(*base.Module, int32, int32, int32) int32

//go:linkname Fn8480 github.com/goccy/spidermonkeywasm2go/p124.Fn8480
func Fn8480(*base.Module, int32, int32, int32) int32

//go:linkname Fn8566 github.com/goccy/spidermonkeywasm2go/p89.Fn8566
func Fn8566(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8640 github.com/goccy/spidermonkeywasm2go/p55.Fn8640
func Fn8640(*base.Module, int32, int32, int32, int32)

//go:linkname Fn8669 github.com/goccy/spidermonkeywasm2go/p107.Fn8669
func Fn8669(*base.Module, int32, int32) int32

//go:linkname Fn8674 github.com/goccy/spidermonkeywasm2go/p122.Fn8674
func Fn8674(*base.Module, int32) int32

//go:linkname Fn8730 github.com/goccy/spidermonkeywasm2go/p26.Fn8730
func Fn8730(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn8749 github.com/goccy/spidermonkeywasm2go/p96.Fn8749
func Fn8749(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8750 github.com/goccy/spidermonkeywasm2go/p105.Fn8750
func Fn8750(*base.Module, int32, int32, int32) int32

//go:linkname Fn8759 github.com/goccy/spidermonkeywasm2go/p87.Fn8759
func Fn8759(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8846 github.com/goccy/spidermonkeywasm2go/p83.Fn8846
func Fn8846(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8848 github.com/goccy/spidermonkeywasm2go/p69.Fn8848
func Fn8848(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8849 github.com/goccy/spidermonkeywasm2go/p106.Fn8849
func Fn8849(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8850 github.com/goccy/spidermonkeywasm2go/p87.Fn8850
func Fn8850(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8856 github.com/goccy/spidermonkeywasm2go/p117.Fn8856
func Fn8856(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8862 github.com/goccy/spidermonkeywasm2go/p72.Fn8862
func Fn8862(*base.Module, int32, int32, int32) int32

//go:linkname Fn8891 github.com/goccy/spidermonkeywasm2go/p103.Fn8891
func Fn8891(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9121 github.com/goccy/spidermonkeywasm2go/p116.Fn9121
func Fn9121(*base.Module, int32) int32

//go:linkname Fn9128 github.com/goccy/spidermonkeywasm2go/p84.Fn9128
func Fn9128(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9332 github.com/goccy/spidermonkeywasm2go/p117.Fn9332
func Fn9332(*base.Module, int32)

//go:linkname Fn9495 github.com/goccy/spidermonkeywasm2go/p75.Fn9495
func Fn9495(*base.Module, int32, int32, int32) int32

//go:linkname Fn9506 github.com/goccy/spidermonkeywasm2go/p125.Fn9506
func Fn9506(*base.Module, int32) int32

//go:linkname Fn9517 github.com/goccy/spidermonkeywasm2go/p97.Fn9517
func Fn9517(*base.Module, int32)

//go:linkname Fn9530 github.com/goccy/spidermonkeywasm2go/p107.Fn9530
func Fn9530(*base.Module, int32, float64)

//go:linkname Fn9548 github.com/goccy/spidermonkeywasm2go/p62.Fn9548
func Fn9548(*base.Module, int32, int32, int32)

//go:linkname Fn9895 github.com/goccy/spidermonkeywasm2go/p82.Fn9895
func Fn9895(*base.Module, int32, int32, int32)

//go:linkname Fn9897 github.com/goccy/spidermonkeywasm2go/p79.Fn9897
func Fn9897(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9911 github.com/goccy/spidermonkeywasm2go/p30.Fn9911
func Fn9911(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10175 github.com/goccy/spidermonkeywasm2go/p36.Fn10175
func Fn10175(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn10180 github.com/goccy/spidermonkeywasm2go/p69.Fn10180
func Fn10180(*base.Module, int32)

//go:linkname Fn10461 github.com/goccy/spidermonkeywasm2go/p128.Fn10461
func Fn10461(*base.Module, int32)

//go:linkname Fn10465 github.com/goccy/spidermonkeywasm2go/p122.Fn10465
func Fn10465(*base.Module, int32, int32) int32

//go:linkname Fn10469 github.com/goccy/spidermonkeywasm2go/p128.Fn10469
func Fn10469(*base.Module, int32, int32)

//go:linkname Fn10871 github.com/goccy/spidermonkeywasm2go/p87.Fn10871
func Fn10871(*base.Module, int32)

//go:linkname Fn10872 github.com/goccy/spidermonkeywasm2go/p129.Fn10872
func Fn10872(*base.Module)

//go:linkname Fn10873 github.com/goccy/spidermonkeywasm2go/p44.Fn10873
func Fn10873(*base.Module, int32, int32) int32

//go:linkname Fn10874 github.com/goccy/spidermonkeywasm2go/p44.Fn10874
func Fn10874(*base.Module, int32, int32)

//go:linkname Fn11036 github.com/goccy/spidermonkeywasm2go/p114.Fn11036
func Fn11036(*base.Module, int32, int32, int32) int32

//go:linkname Fn11038 github.com/goccy/spidermonkeywasm2go/p129.Fn11038
func Fn11038(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11080 github.com/goccy/spidermonkeywasm2go/p123.Fn11080
func Fn11080(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11088 github.com/goccy/spidermonkeywasm2go/p124.Fn11088
func Fn11088(*base.Module, int32, int32, int32) int32

//go:linkname Fn11090 github.com/goccy/spidermonkeywasm2go/p117.Fn11090
func Fn11090(*base.Module, int32, int32, int32) int32

//go:linkname Fn11114 github.com/goccy/spidermonkeywasm2go/p127.Fn11114
func Fn11114(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11124 github.com/goccy/spidermonkeywasm2go/p116.Fn11124
func Fn11124(*base.Module, int32, int32, int32) int32

//go:linkname Fn11177 github.com/goccy/spidermonkeywasm2go/p125.Fn11177
func Fn11177(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11179 github.com/goccy/spidermonkeywasm2go/p125.Fn11179
func Fn11179(*base.Module, int32, int32) int32
