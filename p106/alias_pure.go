//go:build !arm64 && !amd64

package p106

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "unsafe"
)

//go:linkname Fn40 github.com/goccy/spidermonkeywasm2go/p36.Fn40
func Fn40(*base.Module, int32, int32) int32

//go:linkname Fn81 github.com/goccy/spidermonkeywasm2go/p128.Fn81
func Fn81(*base.Module, int32, int32) int64

//go:linkname Fn159 github.com/goccy/spidermonkeywasm2go/p129.Fn159
func Fn159(*base.Module, int32)

//go:linkname Fn160 github.com/goccy/spidermonkeywasm2go/p129.Fn160
func Fn160(*base.Module)

//go:linkname Fn193 github.com/goccy/spidermonkeywasm2go/p127.Fn193
func Fn193(*base.Module, int32, int32)

//go:linkname Fn197 github.com/goccy/spidermonkeywasm2go/p48.Fn197
func Fn197(*base.Module, int32, int32, int32)

//go:linkname Fn315 github.com/goccy/spidermonkeywasm2go/p129.Fn315
func Fn315(*base.Module, int32, int32, int32, int32)

//go:linkname Fn316 github.com/goccy/spidermonkeywasm2go/p117.Fn316
func Fn316(*base.Module, int32, int32, int32, int32)

//go:linkname Fn317 github.com/goccy/spidermonkeywasm2go/p93.Fn317
func Fn317(*base.Module, int32, int32, int32, int32)

//go:linkname Fn324 github.com/goccy/spidermonkeywasm2go/p126.Fn324
func Fn324(*base.Module, int32, int32, int32, int32)

//go:linkname Fn349 github.com/goccy/spidermonkeywasm2go/p125.Fn349
func Fn349(*base.Module, int32)

//go:linkname Fn362 github.com/goccy/spidermonkeywasm2go/p52.Fn362
func Fn362(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn363 github.com/goccy/spidermonkeywasm2go/p126.Fn363
func Fn363(*base.Module, int32, int32)

//go:linkname Fn535 github.com/goccy/spidermonkeywasm2go/p48.Fn535
func Fn535(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn608 github.com/goccy/spidermonkeywasm2go/p129.Fn608
func Fn608(*base.Module)

//go:linkname Fn612 github.com/goccy/spidermonkeywasm2go/p126.Fn612
func Fn612(*base.Module, int32, int32) int32

//go:linkname Fn613 github.com/goccy/spidermonkeywasm2go/p123.Fn613
func Fn613(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn614 github.com/goccy/spidermonkeywasm2go/p126.Fn614
func Fn614(*base.Module, int32, int32, int32)

//go:linkname Fn615 github.com/goccy/spidermonkeywasm2go/p121.Fn615
func Fn615(*base.Module, int32, int32)

//go:linkname Fn622 github.com/goccy/spidermonkeywasm2go/p94.Fn622
func Fn622(*base.Module, int32, int32) int32

//go:linkname Fn624 github.com/goccy/spidermonkeywasm2go/p109.Fn624
func Fn624(*base.Module, int32, int32)

//go:linkname Fn732 github.com/goccy/spidermonkeywasm2go/p103.Fn732
func Fn732(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn733 github.com/goccy/spidermonkeywasm2go/p94.Fn733
func Fn733(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn734 github.com/goccy/spidermonkeywasm2go/p119.Fn734
func Fn734(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn736 github.com/goccy/spidermonkeywasm2go/p91.Fn736
func Fn736(*base.Module, int32, int32, int32, int64, int32)

//go:linkname Fn748 github.com/goccy/spidermonkeywasm2go/p94.Fn748
func Fn748(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn749 github.com/goccy/spidermonkeywasm2go/p111.Fn749
func Fn749(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn805 github.com/goccy/spidermonkeywasm2go/p129.Fn805
func Fn805(*base.Module, int32, int32) int32

//go:linkname Fn806 github.com/goccy/spidermonkeywasm2go/p129.Fn806
func Fn806(*base.Module, int32)

//go:linkname Fn894 github.com/goccy/spidermonkeywasm2go/p126.Fn894
func Fn894(*base.Module, int32) int32

//go:linkname Fn895 github.com/goccy/spidermonkeywasm2go/p127.Fn895
func Fn895(*base.Module, int32)

//go:linkname Fn897 github.com/goccy/spidermonkeywasm2go/p128.Fn897
func Fn897(*base.Module, int32, int32)

//go:linkname Fn909 github.com/goccy/spidermonkeywasm2go/p22.Fn909
func Fn909(*base.Module, int32) int32

//go:linkname Fn918 github.com/goccy/spidermonkeywasm2go/p129.Fn918
func Fn918(*base.Module, int32, int64, int32) int32

//go:linkname Fn927 github.com/goccy/spidermonkeywasm2go/p129.Fn927
func Fn927(*base.Module, int32) int32

//go:linkname Fn951 github.com/goccy/spidermonkeywasm2go/p99.Fn951
func Fn951(*base.Module, int32, int32) int32

//go:linkname Fn973 github.com/goccy/spidermonkeywasm2go/p129.Fn973
func Fn973(*base.Module, int32, int32, int32)

//go:linkname Fn976 github.com/goccy/spidermonkeywasm2go/p123.Fn976
func Fn976(*base.Module, int32, int32)

//go:linkname Fn985 github.com/goccy/spidermonkeywasm2go/p122.Fn985
func Fn985(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn990 github.com/goccy/spidermonkeywasm2go/p126.Fn990
func Fn990(*base.Module, int32)

//go:linkname Fn991 github.com/goccy/spidermonkeywasm2go/p105.Fn991
func Fn991(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn996 github.com/goccy/spidermonkeywasm2go/p127.Fn996
func Fn996(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1010 github.com/goccy/spidermonkeywasm2go/p117.Fn1010
func Fn1010(*base.Module, int32, int32, int32) int32

//go:linkname Fn1011 github.com/goccy/spidermonkeywasm2go/p128.Fn1011
func Fn1011(*base.Module, int32, int32, int32) int32

//go:linkname Fn1014 github.com/goccy/spidermonkeywasm2go/p117.Fn1014
func Fn1014(*base.Module, int32, int32) int32

//go:linkname Fn1015 github.com/goccy/spidermonkeywasm2go/p128.Fn1015
func Fn1015(*base.Module, int32, int32) int32

//go:linkname Fn1018 github.com/goccy/spidermonkeywasm2go/p125.Fn1018
func Fn1018(*base.Module, int32) int32

//go:linkname Fn1027 github.com/goccy/spidermonkeywasm2go/p127.Fn1027
func Fn1027(*base.Module, int32) int32

//go:linkname Fn1028 github.com/goccy/spidermonkeywasm2go/p129.Fn1028
func Fn1028(*base.Module, int32)

//go:linkname Fn1029 github.com/goccy/spidermonkeywasm2go/p109.Fn1029
func Fn1029(*base.Module, int32)

//go:linkname Fn1033 github.com/goccy/spidermonkeywasm2go/p129.Fn1033
func Fn1033(*base.Module, int32) int32

//go:linkname Fn1040 github.com/goccy/spidermonkeywasm2go/p129.Fn1040
func Fn1040(*base.Module, int32, int32) int32

//go:linkname Fn1044 github.com/goccy/spidermonkeywasm2go/p116.Fn1044
func Fn1044(*base.Module, int32) int32

//go:linkname Fn1046 github.com/goccy/spidermonkeywasm2go/p123.Fn1046
func Fn1046(*base.Module, int32) int32

//go:linkname Fn1052 github.com/goccy/spidermonkeywasm2go/p75.Fn1052
func Fn1052(*base.Module, int32, int32, int32) int32

//go:linkname Fn1061 github.com/goccy/spidermonkeywasm2go/p36.Fn1061
func Fn1061(*base.Module, int32) int32

//go:linkname Fn1062 github.com/goccy/spidermonkeywasm2go/p75.Fn1062
func Fn1062(*base.Module, int32)

//go:linkname Fn1063 github.com/goccy/spidermonkeywasm2go/p28.Fn1063
func Fn1063(*base.Module, int32, int32) int32

//go:linkname Fn1064 github.com/goccy/spidermonkeywasm2go/p88.Fn1064
func Fn1064(*base.Module, int32, int32) int32

//go:linkname Fn1069 github.com/goccy/spidermonkeywasm2go/p129.Fn1069
func Fn1069(*base.Module, int32, int32, int32)

//go:linkname Fn1079 github.com/goccy/spidermonkeywasm2go/p95.Fn1079
func Fn1079(*base.Module, int32, int32, int32) int32

//go:linkname Fn1084 github.com/goccy/spidermonkeywasm2go/p110.Fn1084
func Fn1084(*base.Module, int32, int32) int32

//go:linkname Fn1103 github.com/goccy/spidermonkeywasm2go/p125.Fn1103
func Fn1103(*base.Module, int32, int32) int32

//go:linkname Fn1105 github.com/goccy/spidermonkeywasm2go/p110.Fn1105
func Fn1105(*base.Module, int32, int32) int32

//go:linkname Fn1113 github.com/goccy/spidermonkeywasm2go/p125.Fn1113
func Fn1113(*base.Module, int32)

//go:linkname Fn1135 github.com/goccy/spidermonkeywasm2go/p104.Fn1135
func Fn1135(*base.Module, int32, int32) int32

//go:linkname Fn1154 github.com/goccy/spidermonkeywasm2go/p111.Fn1154
func Fn1154(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn1413 github.com/goccy/spidermonkeywasm2go/p118.Fn1413
func Fn1413(*base.Module, int32, int32)

//go:linkname Fn1422 github.com/goccy/spidermonkeywasm2go/p124.Fn1422
func Fn1422(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1536 github.com/goccy/spidermonkeywasm2go/p108.Fn1536
func Fn1536(*base.Module, int32, int32, int32) int32

//go:linkname Fn1579 github.com/goccy/spidermonkeywasm2go/p86.Fn1579
func Fn1579(*base.Module, float64, float64) float64

//go:linkname Fn1672 github.com/goccy/spidermonkeywasm2go/p113.Fn1672
func Fn1672(*base.Module, int32, int32, int32) int32

//go:linkname Fn1743 github.com/goccy/spidermonkeywasm2go/p116.Fn1743
func Fn1743(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1773 github.com/goccy/spidermonkeywasm2go/p129.Fn1773
func Fn1773(*base.Module, int32, int32) int32

//go:linkname Fn1778 github.com/goccy/spidermonkeywasm2go/p102.Fn1778
func Fn1778(*base.Module, int32, int32, int32) int32

//go:linkname Fn1790 github.com/goccy/spidermonkeywasm2go/p58.Fn1790
func Fn1790(*base.Module, int32, float64, int32) int32

//go:linkname Fn1950 github.com/goccy/spidermonkeywasm2go/p68.Fn1950
func Fn1950(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1962 github.com/goccy/spidermonkeywasm2go/p102.Fn1962
func Fn1962(*base.Module, int32, int32) int32

//go:linkname Fn1999 github.com/goccy/spidermonkeywasm2go/p78.Fn1999
func Fn1999(*base.Module, int32, int32) int32

//go:linkname Fn2002 github.com/goccy/spidermonkeywasm2go/p44.Fn2002
func Fn2002(*base.Module, int32, int32) int32

//go:linkname Fn2034 github.com/goccy/spidermonkeywasm2go/p129.Fn2034
func Fn2034(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn2497 github.com/goccy/spidermonkeywasm2go/p86.Fn2497
func Fn2497(*base.Module, int32, int32, int32) int32

//go:linkname Fn2534 github.com/goccy/spidermonkeywasm2go/p84.Fn2534
func Fn2534(*base.Module, int32)

//go:linkname Fn2560 github.com/goccy/spidermonkeywasm2go/p93.Fn2560
func Fn2560(*base.Module, int32, int32)

//go:linkname Fn2611 github.com/goccy/spidermonkeywasm2go/p103.Fn2611
func Fn2611(*base.Module, int32, int32) int32

//go:linkname Fn2612 github.com/goccy/spidermonkeywasm2go/p124.Fn2612
func Fn2612(*base.Module, int32, int32) int32

//go:linkname Fn2679 github.com/goccy/spidermonkeywasm2go/p103.Fn2679
func Fn2679(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2688 github.com/goccy/spidermonkeywasm2go/p128.Fn2688
func Fn2688(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2806 github.com/goccy/spidermonkeywasm2go/p80.Fn2806
func Fn2806(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2807 github.com/goccy/spidermonkeywasm2go/p79.Fn2807
func Fn2807(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2867 github.com/goccy/spidermonkeywasm2go/p80.Fn2867
func Fn2867(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2931 github.com/goccy/spidermonkeywasm2go/p79.Fn2931
func Fn2931(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn2962 github.com/goccy/spidermonkeywasm2go/p124.Fn2962
func Fn2962(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3105 github.com/goccy/spidermonkeywasm2go/p27.Fn3105
func Fn3105(*base.Module, int32, int32) int32

//go:linkname Fn3214 github.com/goccy/spidermonkeywasm2go/p86.Fn3214
func Fn3214(*base.Module, int32, int32) int32

//go:linkname Fn3296 github.com/goccy/spidermonkeywasm2go/p112.Fn3296
func Fn3296(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3341 github.com/goccy/spidermonkeywasm2go/p32.Fn3341
func Fn3341(*base.Module, int32, int32, int32) int32

//go:linkname Fn3359 github.com/goccy/spidermonkeywasm2go/p34.Fn3359
func Fn3359(*base.Module, int32, int32, int32) int32

//go:linkname Fn3364 github.com/goccy/spidermonkeywasm2go/p129.Fn3364
func Fn3364(*base.Module, int32) int32

//go:linkname Fn3395 github.com/goccy/spidermonkeywasm2go/p117.Fn3395
func Fn3395(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3396 github.com/goccy/spidermonkeywasm2go/p94.Fn3396
func Fn3396(*base.Module, int32, int32) int32

//go:linkname Fn3402 github.com/goccy/spidermonkeywasm2go/p82.Fn3402
func Fn3402(*base.Module, int32, int32)

//go:linkname Fn3403 github.com/goccy/spidermonkeywasm2go/p62.Fn3403
func Fn3403(*base.Module, int32, int32)

//go:linkname Fn3406 github.com/goccy/spidermonkeywasm2go/p115.Fn3406
func Fn3406(*base.Module, int32, int32, int32) int32

//go:linkname Fn3483 github.com/goccy/spidermonkeywasm2go/p122.Fn3483
func Fn3483(*base.Module, int32, int32)

//go:linkname Fn3508 github.com/goccy/spidermonkeywasm2go/p60.Fn3508
func Fn3508(*base.Module, int32, int32, int32)

//go:linkname Fn3511 github.com/goccy/spidermonkeywasm2go/p103.Fn3511
func Fn3511(*base.Module, int32)

//go:linkname Fn3522 github.com/goccy/spidermonkeywasm2go/p74.Fn3522
func Fn3522(*base.Module, int32, int32, int32)

//go:linkname Fn3524 github.com/goccy/spidermonkeywasm2go/p62.Fn3524
func Fn3524(*base.Module, int32, int32)

//go:linkname Fn3553 github.com/goccy/spidermonkeywasm2go/p112.Fn3553
func Fn3553(*base.Module, int32, int32)

//go:linkname Fn3554 github.com/goccy/spidermonkeywasm2go/p50.Fn3554
func Fn3554(*base.Module, int32, int32) int32

//go:linkname Fn3562 github.com/goccy/spidermonkeywasm2go/p52.Fn3562
func Fn3562(*base.Module, int32, int32) int32

//go:linkname Fn3563 github.com/goccy/spidermonkeywasm2go/p52.Fn3563
func Fn3563(*base.Module, int32, int32) int32

//go:linkname Fn3593 github.com/goccy/spidermonkeywasm2go/p124.Fn3593
func Fn3593(*base.Module, int32)

//go:linkname Fn3680 github.com/goccy/spidermonkeywasm2go/p109.Fn3680
func Fn3680(*base.Module, int32) int32

//go:linkname Fn3698 github.com/goccy/spidermonkeywasm2go/p63.Fn3698
func Fn3698(*base.Module, int32, int32, float64, int32)

//go:linkname Fn3711 github.com/goccy/spidermonkeywasm2go/p128.Fn3711
func Fn3711(*base.Module, int32, int32, int32)

//go:linkname Fn3720 github.com/goccy/spidermonkeywasm2go/p129.Fn3720
func Fn3720(*base.Module, int32, int32, int32)

//go:linkname Fn3820 github.com/goccy/spidermonkeywasm2go/p76.Fn3820
func Fn3820(*base.Module, int32)

//go:linkname Fn3821 github.com/goccy/spidermonkeywasm2go/p127.Fn3821
func Fn3821(*base.Module, int32)

//go:linkname Fn3894 github.com/goccy/spidermonkeywasm2go/p125.Fn3894
func Fn3894(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3977 github.com/goccy/spidermonkeywasm2go/p108.Fn3977
func Fn3977(*base.Module, int32, int32)

//go:linkname Fn4015 github.com/goccy/spidermonkeywasm2go/p99.Fn4015
func Fn4015(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4037 github.com/goccy/spidermonkeywasm2go/p129.Fn4037
func Fn4037(*base.Module, int32, int32) int32

//go:linkname Fn4079 github.com/goccy/spidermonkeywasm2go/p59.Fn4079
func Fn4079(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4207 github.com/goccy/spidermonkeywasm2go/p105.Fn4207
func Fn4207(*base.Module, int32, int32)

//go:linkname Fn4275 github.com/goccy/spidermonkeywasm2go/p115.Fn4275
func Fn4275(*base.Module, int32) int32

//go:linkname Fn4706 github.com/goccy/spidermonkeywasm2go/p120.Fn4706
func Fn4706(*base.Module, int32, int32)

//go:linkname Fn4707 github.com/goccy/spidermonkeywasm2go/p109.Fn4707
func Fn4707(*base.Module, int32, int64, int32)

//go:linkname Fn4916 github.com/goccy/spidermonkeywasm2go/p122.Fn4916
func Fn4916(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5137 github.com/goccy/spidermonkeywasm2go/p76.Fn5137
func Fn5137(*base.Module, int32, int32, int32) int32

//go:linkname Fn5138 github.com/goccy/spidermonkeywasm2go/p81.Fn5138
func Fn5138(*base.Module, int32, int32, int32) int32

//go:linkname Fn5155 github.com/goccy/spidermonkeywasm2go/p67.Fn5155
func Fn5155(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5157 github.com/goccy/spidermonkeywasm2go/p121.Fn5157
func Fn5157(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5250 github.com/goccy/spidermonkeywasm2go/p116.Fn5250
func Fn5250(*base.Module, int32)

//go:linkname Fn5350 github.com/goccy/spidermonkeywasm2go/p114.Fn5350
func Fn5350(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5355 github.com/goccy/spidermonkeywasm2go/p103.Fn5355
func Fn5355(*base.Module, int32, int32) int32

//go:linkname Fn5380 github.com/goccy/spidermonkeywasm2go/p109.Fn5380
func Fn5380(*base.Module, int32, int32, int64, int32) int32

//go:linkname Fn5381 github.com/goccy/spidermonkeywasm2go/p90.Fn5381
func Fn5381(*base.Module, int32, int32, int64) int32

//go:linkname Fn5390 github.com/goccy/spidermonkeywasm2go/p71.Fn5390
func Fn5390(*base.Module, int32, int32, int32) int32

//go:linkname Fn5438 github.com/goccy/spidermonkeywasm2go/p84.Fn5438
func Fn5438(*base.Module, int32, int32, int32) int32

//go:linkname Fn5610 github.com/goccy/spidermonkeywasm2go/p128.Fn5610
func Fn5610(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5955 github.com/goccy/spidermonkeywasm2go/p29.Fn5955
func Fn5955(*base.Module, int32, int32) int32

//go:linkname Fn5977 github.com/goccy/spidermonkeywasm2go/p82.Fn5977
func Fn5977(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5996 github.com/goccy/spidermonkeywasm2go/p113.Fn5996
func Fn5996(*base.Module, int32, int32) int32

//go:linkname Fn6029 github.com/goccy/spidermonkeywasm2go/p65.Fn6029
func Fn6029(*base.Module, int32, int32) int32

//go:linkname Fn6046 github.com/goccy/spidermonkeywasm2go/p64.Fn6046
func Fn6046(*base.Module, int32, int32) int32

//go:linkname Fn6416 github.com/goccy/spidermonkeywasm2go/p46.Fn6416
func Fn6416(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6418 github.com/goccy/spidermonkeywasm2go/p117.Fn6418
func Fn6418(*base.Module, int32, int32, int32)

//go:linkname Fn6421 github.com/goccy/spidermonkeywasm2go/p128.Fn6421
func Fn6421(*base.Module, int32) int32

//go:linkname Fn6424 github.com/goccy/spidermonkeywasm2go/p125.Fn6424
func Fn6424(*base.Module, int32, int32, int32)

//go:linkname Fn6538 github.com/goccy/spidermonkeywasm2go/p123.Fn6538
func Fn6538(*base.Module, int32, int32) int32

//go:linkname Fn6542 github.com/goccy/spidermonkeywasm2go/p76.Fn6542
func Fn6542(*base.Module, int32, int32, int32) int32

//go:linkname Fn6549 github.com/goccy/spidermonkeywasm2go/p115.Fn6549
func Fn6549(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6653 github.com/goccy/spidermonkeywasm2go/p66.Fn6653
func Fn6653(*base.Module, int32)

//go:linkname Fn6684 github.com/goccy/spidermonkeywasm2go/p116.Fn6684
func Fn6684(*base.Module, int32)

//go:linkname Fn6691 github.com/goccy/spidermonkeywasm2go/p128.Fn6691
func Fn6691(*base.Module, int32)

//go:linkname Fn6706 github.com/goccy/spidermonkeywasm2go/p16.Fn6706
func Fn6706(*base.Module, int32, int32) int32

//go:linkname Fn6727 github.com/goccy/spidermonkeywasm2go/p102.Fn6727
func Fn6727(*base.Module, int32, int32, int32) int32

//go:linkname Fn6732 github.com/goccy/spidermonkeywasm2go/p129.Fn6732
func Fn6732(*base.Module, int32)

//go:linkname Fn6744 github.com/goccy/spidermonkeywasm2go/p108.Fn6744
func Fn6744(*base.Module, int32, int32) int32

//go:linkname Fn6851 github.com/goccy/spidermonkeywasm2go/p104.Fn6851
func Fn6851(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6852 github.com/goccy/spidermonkeywasm2go/p96.Fn6852
func Fn6852(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6853 github.com/goccy/spidermonkeywasm2go/p70.Fn6853
func Fn6853(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6857 github.com/goccy/spidermonkeywasm2go/p72.Fn6857
func Fn6857(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6859 github.com/goccy/spidermonkeywasm2go/p83.Fn6859
func Fn6859(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6863 github.com/goccy/spidermonkeywasm2go/p57.Fn6863
func Fn6863(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6865 github.com/goccy/spidermonkeywasm2go/p119.Fn6865
func Fn6865(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6869 github.com/goccy/spidermonkeywasm2go/p80.Fn6869
func Fn6869(*base.Module, int32, int32, int32) int32

//go:linkname Fn6953 github.com/goccy/spidermonkeywasm2go/p107.Fn6953
func Fn6953(*base.Module, int32, int32) int32

//go:linkname Fn6979 github.com/goccy/spidermonkeywasm2go/p94.Fn6979
func Fn6979(*base.Module, int32, int32) int32

//go:linkname Fn7013 github.com/goccy/spidermonkeywasm2go/p41.Fn7013
func Fn7013(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7050 github.com/goccy/spidermonkeywasm2go/p128.Fn7050
func Fn7050(*base.Module, int32, int32, int32) int32

//go:linkname Fn7358 github.com/goccy/spidermonkeywasm2go/p76.Fn7358
func Fn7358(*base.Module, int32) int32

//go:linkname Fn7717 github.com/goccy/spidermonkeywasm2go/p46.Fn7717
func Fn7717(*base.Module, int32, int32) int32

//go:linkname Fn7812 github.com/goccy/spidermonkeywasm2go/p102.Fn7812
func Fn7812(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7817 github.com/goccy/spidermonkeywasm2go/p89.Fn7817
func Fn7817(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8264 github.com/goccy/spidermonkeywasm2go/p94.Fn8264
func Fn8264(*base.Module, int32, int32)

//go:linkname Fn8265 github.com/goccy/spidermonkeywasm2go/p94.Fn8265
func Fn8265(*base.Module, int32, int32)

//go:linkname Fn8438 github.com/goccy/spidermonkeywasm2go/p119.Fn8438
func Fn8438(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8440 github.com/goccy/spidermonkeywasm2go/p118.Fn8440
func Fn8440(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8475 github.com/goccy/spidermonkeywasm2go/p83.Fn8475
func Fn8475(*base.Module, int32) int32

//go:linkname Fn8478 github.com/goccy/spidermonkeywasm2go/p107.Fn8478
func Fn8478(*base.Module, int32, int32)

//go:linkname Fn8485 github.com/goccy/spidermonkeywasm2go/p99.Fn8485
func Fn8485(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8559 github.com/goccy/spidermonkeywasm2go/p121.Fn8559
func Fn8559(*base.Module, int32) int32

//go:linkname Fn8593 github.com/goccy/spidermonkeywasm2go/p121.Fn8593
func Fn8593(*base.Module, int32, int32) int32

//go:linkname Fn8594 github.com/goccy/spidermonkeywasm2go/p105.Fn8594
func Fn8594(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn8629 github.com/goccy/spidermonkeywasm2go/p83.Fn8629
func Fn8629(*base.Module, int32, int32, int32, int32)

//go:linkname Fn8749 github.com/goccy/spidermonkeywasm2go/p96.Fn8749
func Fn8749(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8750 github.com/goccy/spidermonkeywasm2go/p105.Fn8750
func Fn8750(*base.Module, int32, int32, int32) int32

//go:linkname Fn8754 github.com/goccy/spidermonkeywasm2go/p96.Fn8754
func Fn8754(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8759 github.com/goccy/spidermonkeywasm2go/p87.Fn8759
func Fn8759(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8846 github.com/goccy/spidermonkeywasm2go/p83.Fn8846
func Fn8846(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8850 github.com/goccy/spidermonkeywasm2go/p87.Fn8850
func Fn8850(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8856 github.com/goccy/spidermonkeywasm2go/p117.Fn8856
func Fn8856(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8891 github.com/goccy/spidermonkeywasm2go/p103.Fn8891
func Fn8891(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8901 github.com/goccy/spidermonkeywasm2go/p77.Fn8901
func Fn8901(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8933 github.com/goccy/spidermonkeywasm2go/p123.Fn8933
func Fn8933(*base.Module, int32, int32, int32)

//go:linkname Fn8958 github.com/goccy/spidermonkeywasm2go/p123.Fn8958
func Fn8958(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8978 github.com/goccy/spidermonkeywasm2go/p74.Fn8978
func Fn8978(*base.Module, int32, int32, int32, int32)

//go:linkname Fn8997 github.com/goccy/spidermonkeywasm2go/p111.Fn8997
func Fn8997(*base.Module, int32, int32, int32)

//go:linkname Fn9162 github.com/goccy/spidermonkeywasm2go/p92.Fn9162
func Fn9162(*base.Module, int32)

//go:linkname Fn9424 github.com/goccy/spidermonkeywasm2go/p93.Fn9424
func Fn9424(*base.Module, int32, int32) int32

//go:linkname Fn9895 github.com/goccy/spidermonkeywasm2go/p82.Fn9895
func Fn9895(*base.Module, int32, int32, int32)

//go:linkname Fn10648 github.com/goccy/spidermonkeywasm2go/p79.Fn10648
func Fn10648(*base.Module, int32, int32) int32

//go:linkname Fn10649 github.com/goccy/spidermonkeywasm2go/p80.Fn10649
func Fn10649(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10869 github.com/goccy/spidermonkeywasm2go/p129.Fn10869
func Fn10869(*base.Module, int32) int32

//go:linkname Fn10872 github.com/goccy/spidermonkeywasm2go/p129.Fn10872
func Fn10872(*base.Module)

//go:linkname Fn10873 github.com/goccy/spidermonkeywasm2go/p44.Fn10873
func Fn10873(*base.Module, int32, int32) int32

//go:linkname Fn10874 github.com/goccy/spidermonkeywasm2go/p44.Fn10874
func Fn10874(*base.Module, int32, int32)

//go:linkname Fn10886 github.com/goccy/spidermonkeywasm2go/p107.Fn10886
func Fn10886(*base.Module, float64, int32)

//go:linkname Fn10906 github.com/goccy/spidermonkeywasm2go/p44.Fn10906
func Fn10906(*base.Module, int32, int32, int32) int32

//go:linkname Fn11038 github.com/goccy/spidermonkeywasm2go/p129.Fn11038
func Fn11038(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11042 github.com/goccy/spidermonkeywasm2go/p114.Fn11042
func Fn11042(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11044 github.com/goccy/spidermonkeywasm2go/p118.Fn11044
func Fn11044(*base.Module, int32, int32, int32) int32

//go:linkname Fn11088 github.com/goccy/spidermonkeywasm2go/p124.Fn11088
func Fn11088(*base.Module, int32, int32, int32) int32

//go:linkname Fn11093 github.com/goccy/spidermonkeywasm2go/p118.Fn11093
func Fn11093(*base.Module, int32, int32) int32

//go:linkname Fn11114 github.com/goccy/spidermonkeywasm2go/p127.Fn11114
func Fn11114(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11124 github.com/goccy/spidermonkeywasm2go/p116.Fn11124
func Fn11124(*base.Module, int32, int32, int32) int32

//go:linkname Fn11169 github.com/goccy/spidermonkeywasm2go/p125.Fn11169
func Fn11169(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn11175 github.com/goccy/spidermonkeywasm2go/p124.Fn11175
func Fn11175(*base.Module, int32, int32, int32, int32) int32
