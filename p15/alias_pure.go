//go:build !arm64 && !amd64

package p15

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "unsafe"
)

//go:linkname Fn28 github.com/goccy/spidermonkeywasm2go/p129.Fn28
func Fn28(*base.Module, int32) int64

//go:linkname Fn31 github.com/goccy/spidermonkeywasm2go/p128.Fn31
func Fn31(*base.Module, int32) int64

//go:linkname Fn32 github.com/goccy/spidermonkeywasm2go/p129.Fn32
func Fn32(*base.Module, int32)

//go:linkname Fn33 github.com/goccy/spidermonkeywasm2go/p14.Fn33
func Fn33(*base.Module, int32, int32) int32

//go:linkname Fn39 github.com/goccy/spidermonkeywasm2go/p129.Fn39
func Fn39(*base.Module, int32, int64)

//go:linkname Fn107 github.com/goccy/spidermonkeywasm2go/p129.Fn107
func Fn107(*base.Module, int32) int32

//go:linkname Fn117 github.com/goccy/spidermonkeywasm2go/p129.Fn117
func Fn117(*base.Module, int32)

//go:linkname Fn119 github.com/goccy/spidermonkeywasm2go/p128.Fn119
func Fn119(*base.Module, int32, int32)

//go:linkname Fn120 github.com/goccy/spidermonkeywasm2go/p129.Fn120
func Fn120(*base.Module, int32)

//go:linkname Fn143 github.com/goccy/spidermonkeywasm2go/p129.Fn143
func Fn143(*base.Module, int32)

//go:linkname Fn148 github.com/goccy/spidermonkeywasm2go/p129.Fn148
func Fn148(*base.Module, int32, int32, int32) int32

//go:linkname Fn193 github.com/goccy/spidermonkeywasm2go/p127.Fn193
func Fn193(*base.Module, int32, int32)

//go:linkname Fn197 github.com/goccy/spidermonkeywasm2go/p48.Fn197
func Fn197(*base.Module, int32, int32, int32)

//go:linkname Fn202 github.com/goccy/spidermonkeywasm2go/p128.Fn202
func Fn202(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn256 github.com/goccy/spidermonkeywasm2go/p118.Fn256
func Fn256(*base.Module, int32, int32) int32

//go:linkname Fn301 github.com/goccy/spidermonkeywasm2go/p48.Fn301
func Fn301(*base.Module, int32, int32, int32)

//go:linkname Fn306 github.com/goccy/spidermonkeywasm2go/p128.Fn306
func Fn306(*base.Module)

//go:linkname Fn319 github.com/goccy/spidermonkeywasm2go/p126.Fn319
func Fn319(*base.Module, int32, int32)

//go:linkname Fn330 github.com/goccy/spidermonkeywasm2go/p113.Fn330
func Fn330(*base.Module, int32, int32) int32

//go:linkname Fn488 github.com/goccy/spidermonkeywasm2go/p128.Fn488
func Fn488(*base.Module, int32, int32) int32

//go:linkname Fn490 github.com/goccy/spidermonkeywasm2go/p120.Fn490
func Fn490(*base.Module, int32, int32) int32

//go:linkname Fn491 github.com/goccy/spidermonkeywasm2go/p109.Fn491
func Fn491(*base.Module, int32, int32, int32) int32

//go:linkname Fn493 github.com/goccy/spidermonkeywasm2go/p129.Fn493
func Fn493(*base.Module, int32, int32, int32)

//go:linkname Fn494 github.com/goccy/spidermonkeywasm2go/p104.Fn494
func Fn494(*base.Module, int32, int32)

//go:linkname Fn495 github.com/goccy/spidermonkeywasm2go/p72.Fn495
func Fn495(*base.Module, int32, int32, int32) int32

//go:linkname Fn523 github.com/goccy/spidermonkeywasm2go/p115.Fn523
func Fn523(*base.Module, int32, int32, int32)

//go:linkname Fn525 github.com/goccy/spidermonkeywasm2go/p104.Fn525
func Fn525(*base.Module, int32, int32)

//go:linkname Fn526 github.com/goccy/spidermonkeywasm2go/p127.Fn526
func Fn526(*base.Module, int32)

//go:linkname Fn527 github.com/goccy/spidermonkeywasm2go/p73.Fn527
func Fn527(*base.Module, int32, int32, int32) int32

//go:linkname Fn530 github.com/goccy/spidermonkeywasm2go/p129.Fn530
func Fn530(*base.Module, int32, int32, int32)

//go:linkname Fn535 github.com/goccy/spidermonkeywasm2go/p48.Fn535
func Fn535(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn897 github.com/goccy/spidermonkeywasm2go/p128.Fn897
func Fn897(*base.Module, int32, int32)

//go:linkname Fn918 github.com/goccy/spidermonkeywasm2go/p129.Fn918
func Fn918(*base.Module, int32, int64, int32) int32

//go:linkname Fn926 github.com/goccy/spidermonkeywasm2go/p120.Fn926
func Fn926(*base.Module, int32) int32

//go:linkname Fn973 github.com/goccy/spidermonkeywasm2go/p129.Fn973
func Fn973(*base.Module, int32, int32, int32)

//go:linkname Fn985 github.com/goccy/spidermonkeywasm2go/p122.Fn985
func Fn985(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn990 github.com/goccy/spidermonkeywasm2go/p126.Fn990
func Fn990(*base.Module, int32)

//go:linkname Fn1011 github.com/goccy/spidermonkeywasm2go/p128.Fn1011
func Fn1011(*base.Module, int32, int32, int32) int32

//go:linkname Fn1014 github.com/goccy/spidermonkeywasm2go/p117.Fn1014
func Fn1014(*base.Module, int32, int32) int32

//go:linkname Fn1018 github.com/goccy/spidermonkeywasm2go/p125.Fn1018
func Fn1018(*base.Module, int32) int32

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

//go:linkname Fn1064 github.com/goccy/spidermonkeywasm2go/p88.Fn1064
func Fn1064(*base.Module, int32, int32) int32

//go:linkname Fn1069 github.com/goccy/spidermonkeywasm2go/p129.Fn1069
func Fn1069(*base.Module, int32, int32, int32)

//go:linkname Fn1072 github.com/goccy/spidermonkeywasm2go/p16.Fn1072
func Fn1072(*base.Module, int32, int32) int32

//go:linkname Fn1073 github.com/goccy/spidermonkeywasm2go/p129.Fn1073
func Fn1073(*base.Module, int32, int32)

//go:linkname Fn1074 github.com/goccy/spidermonkeywasm2go/p129.Fn1074
func Fn1074(*base.Module, int32)

//go:linkname Fn1076 github.com/goccy/spidermonkeywasm2go/p128.Fn1076
func Fn1076(*base.Module, int32, int32, int32) int32

//go:linkname Fn1077 github.com/goccy/spidermonkeywasm2go/p128.Fn1077
func Fn1077(*base.Module, int32)

//go:linkname Fn1087 github.com/goccy/spidermonkeywasm2go/p129.Fn1087
func Fn1087(*base.Module, int32)

//go:linkname Fn1088 github.com/goccy/spidermonkeywasm2go/p129.Fn1088
func Fn1088(*base.Module, int32)

//go:linkname Fn1089 github.com/goccy/spidermonkeywasm2go/p32.Fn1089
func Fn1089(*base.Module, int32, int32, int32) int32

//go:linkname Fn1094 github.com/goccy/spidermonkeywasm2go/p129.Fn1094
func Fn1094(*base.Module, int32)

//go:linkname Fn1095 github.com/goccy/spidermonkeywasm2go/p123.Fn1095
func Fn1095(*base.Module, int32) int32

//go:linkname Fn1096 github.com/goccy/spidermonkeywasm2go/p129.Fn1096
func Fn1096(*base.Module, int32, int32)

//go:linkname Fn1118 github.com/goccy/spidermonkeywasm2go/p69.Fn1118
func Fn1118(*base.Module, int32, int32, int32)

//go:linkname Fn1127 github.com/goccy/spidermonkeywasm2go/p100.Fn1127
func Fn1127(*base.Module, int32, int32) int32

//go:linkname Fn1587 github.com/goccy/spidermonkeywasm2go/p129.Fn1587
func Fn1587(*base.Module, int32, int32) int32

//go:linkname Fn1778 github.com/goccy/spidermonkeywasm2go/p102.Fn1778
func Fn1778(*base.Module, int32, int32, int32) int32

//go:linkname Fn1790 github.com/goccy/spidermonkeywasm2go/p58.Fn1790
func Fn1790(*base.Module, int32, float64, int32) int32

//go:linkname Fn2534 github.com/goccy/spidermonkeywasm2go/p84.Fn2534
func Fn2534(*base.Module, int32)

//go:linkname Fn2560 github.com/goccy/spidermonkeywasm2go/p93.Fn2560
func Fn2560(*base.Module, int32, int32)

//go:linkname Fn2567 github.com/goccy/spidermonkeywasm2go/p90.Fn2567
func Fn2567(*base.Module, int32, int32) int32

//go:linkname Fn3173 github.com/goccy/spidermonkeywasm2go/p75.Fn3173
func Fn3173(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3174 github.com/goccy/spidermonkeywasm2go/p85.Fn3174
func Fn3174(*base.Module, int32, int32, int32) int32

//go:linkname Fn3175 github.com/goccy/spidermonkeywasm2go/p90.Fn3175
func Fn3175(*base.Module, int32, int32, int32) int32

//go:linkname Fn3176 github.com/goccy/spidermonkeywasm2go/p108.Fn3176
func Fn3176(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3179 github.com/goccy/spidermonkeywasm2go/p70.Fn3179
func Fn3179(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3184 github.com/goccy/spidermonkeywasm2go/p110.Fn3184
func Fn3184(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3187 github.com/goccy/spidermonkeywasm2go/p128.Fn3187
func Fn3187(*base.Module, int32, int32) int32

//go:linkname Fn3188 github.com/goccy/spidermonkeywasm2go/p92.Fn3188
func Fn3188(*base.Module, int32, int32, int32) int32

//go:linkname Fn3203 github.com/goccy/spidermonkeywasm2go/p104.Fn3203
func Fn3203(*base.Module, int32, int32)

//go:linkname Fn3223 github.com/goccy/spidermonkeywasm2go/p88.Fn3223
func Fn3223(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3224 github.com/goccy/spidermonkeywasm2go/p93.Fn3224
func Fn3224(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3482 github.com/goccy/spidermonkeywasm2go/p124.Fn3482
func Fn3482(*base.Module, int32)

//go:linkname Fn3523 github.com/goccy/spidermonkeywasm2go/p106.Fn3523
func Fn3523(*base.Module, int32, int32, int32) int32

//go:linkname Fn3711 github.com/goccy/spidermonkeywasm2go/p128.Fn3711
func Fn3711(*base.Module, int32, int32, int32)

//go:linkname Fn3712 github.com/goccy/spidermonkeywasm2go/p129.Fn3712
func Fn3712(*base.Module, int32, int32) int32

//go:linkname Fn3713 github.com/goccy/spidermonkeywasm2go/p110.Fn3713
func Fn3713(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn3714 github.com/goccy/spidermonkeywasm2go/p121.Fn3714
func Fn3714(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3720 github.com/goccy/spidermonkeywasm2go/p129.Fn3720
func Fn3720(*base.Module, int32, int32, int32)

//go:linkname Fn3747 github.com/goccy/spidermonkeywasm2go/p116.Fn3747
func Fn3747(*base.Module, int32)

//go:linkname Fn3820 github.com/goccy/spidermonkeywasm2go/p76.Fn3820
func Fn3820(*base.Module, int32)

//go:linkname Fn3821 github.com/goccy/spidermonkeywasm2go/p127.Fn3821
func Fn3821(*base.Module, int32)

//go:linkname Fn4988 github.com/goccy/spidermonkeywasm2go/p105.Fn4988
func Fn4988(*base.Module)

//go:linkname Fn4989 github.com/goccy/spidermonkeywasm2go/p72.Fn4989
func Fn4989(*base.Module, int32)

//go:linkname Fn5250 github.com/goccy/spidermonkeywasm2go/p116.Fn5250
func Fn5250(*base.Module, int32)

//go:linkname Fn5390 github.com/goccy/spidermonkeywasm2go/p71.Fn5390
func Fn5390(*base.Module, int32, int32, int32) int32

//go:linkname Fn5504 github.com/goccy/spidermonkeywasm2go/p113.Fn5504
func Fn5504(*base.Module, int32) int32

//go:linkname Fn5614 github.com/goccy/spidermonkeywasm2go/p125.Fn5614
func Fn5614(*base.Module, int32)

//go:linkname Fn5666 github.com/goccy/spidermonkeywasm2go/p87.Fn5666
func Fn5666(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5668 github.com/goccy/spidermonkeywasm2go/p78.Fn5668
func Fn5668(*base.Module, int32, int32) int32

//go:linkname Fn5955 github.com/goccy/spidermonkeywasm2go/p29.Fn5955
func Fn5955(*base.Module, int32, int32) int32

//go:linkname Fn5958 github.com/goccy/spidermonkeywasm2go/p118.Fn5958
func Fn5958(*base.Module, int32, int32) int32

//go:linkname Fn5975 github.com/goccy/spidermonkeywasm2go/p80.Fn5975
func Fn5975(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5976 github.com/goccy/spidermonkeywasm2go/p81.Fn5976
func Fn5976(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6155 github.com/goccy/spidermonkeywasm2go/p106.Fn6155
func Fn6155(*base.Module, int32, int32, int32) int32

//go:linkname Fn6667 github.com/goccy/spidermonkeywasm2go/p17.Fn6667
func Fn6667(*base.Module, int32, int32) int32

//go:linkname Fn6684 github.com/goccy/spidermonkeywasm2go/p116.Fn6684
func Fn6684(*base.Module, int32)

//go:linkname Fn6691 github.com/goccy/spidermonkeywasm2go/p128.Fn6691
func Fn6691(*base.Module, int32)

//go:linkname Fn6729 github.com/goccy/spidermonkeywasm2go/p67.Fn6729
func Fn6729(*base.Module, int32)

//go:linkname Fn6737 github.com/goccy/spidermonkeywasm2go/p126.Fn6737
func Fn6737(*base.Module, int32) int32

//go:linkname Fn6859 github.com/goccy/spidermonkeywasm2go/p83.Fn6859
func Fn6859(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6869 github.com/goccy/spidermonkeywasm2go/p80.Fn6869
func Fn6869(*base.Module, int32, int32, int32) int32

//go:linkname Fn7059 github.com/goccy/spidermonkeywasm2go/p95.Fn7059
func Fn7059(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7061 github.com/goccy/spidermonkeywasm2go/p108.Fn7061
func Fn7061(*base.Module, int32, int32) int32

//go:linkname Fn7062 github.com/goccy/spidermonkeywasm2go/p101.Fn7062
func Fn7062(*base.Module, int32, int32, int32)

//go:linkname Fn7063 github.com/goccy/spidermonkeywasm2go/p46.Fn7063
func Fn7063(*base.Module, int32) int32

//go:linkname Fn7349 github.com/goccy/spidermonkeywasm2go/p91.Fn7349
func Fn7349(*base.Module, int32, int32) int32

//go:linkname Fn7358 github.com/goccy/spidermonkeywasm2go/p76.Fn7358
func Fn7358(*base.Module, int32) int32

//go:linkname Fn8614 github.com/goccy/spidermonkeywasm2go/p62.Fn8614
func Fn8614(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10869 github.com/goccy/spidermonkeywasm2go/p129.Fn10869
func Fn10869(*base.Module, int32) int32

//go:linkname Fn10873 github.com/goccy/spidermonkeywasm2go/p44.Fn10873
func Fn10873(*base.Module, int32, int32) int32

//go:linkname Fn10874 github.com/goccy/spidermonkeywasm2go/p44.Fn10874
func Fn10874(*base.Module, int32, int32)

//go:linkname Fn11038 github.com/goccy/spidermonkeywasm2go/p129.Fn11038
func Fn11038(*base.Module, int32, int32, int32, int32)
