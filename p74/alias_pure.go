//go:build !arm64 && !amd64

package p74

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "unsafe"
)

//go:linkname Fn40 github.com/goccy/spidermonkeywasm2go/p36.Fn40
func Fn40(*base.Module, int32, int32) int32

//go:linkname Fn44 github.com/goccy/spidermonkeywasm2go/p129.Fn44
func Fn44(*base.Module, int32, int32) int32

//go:linkname Fn108 github.com/goccy/spidermonkeywasm2go/p103.Fn108
func Fn108(*base.Module, int32, int32, int32)

//go:linkname Fn110 github.com/goccy/spidermonkeywasm2go/p47.Fn110
func Fn110(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn115 github.com/goccy/spidermonkeywasm2go/p129.Fn115
func Fn115(*base.Module)

//go:linkname Fn128 github.com/goccy/spidermonkeywasm2go/p129.Fn128
func Fn128(*base.Module, int32) int32

//go:linkname Fn151 github.com/goccy/spidermonkeywasm2go/p101.Fn151
func Fn151(*base.Module, int32, int32)

//go:linkname Fn157 github.com/goccy/spidermonkeywasm2go/p129.Fn157
func Fn157(*base.Module, int32, int32)

//go:linkname Fn158 github.com/goccy/spidermonkeywasm2go/p128.Fn158
func Fn158(*base.Module, int32, int32)

//go:linkname Fn159 github.com/goccy/spidermonkeywasm2go/p129.Fn159
func Fn159(*base.Module, int32)

//go:linkname Fn160 github.com/goccy/spidermonkeywasm2go/p129.Fn160
func Fn160(*base.Module)

//go:linkname Fn163 github.com/goccy/spidermonkeywasm2go/p128.Fn163
func Fn163(*base.Module, int32, int32) int32

//go:linkname Fn170 github.com/goccy/spidermonkeywasm2go/p120.Fn170
func Fn170(*base.Module, int32, int32, int32)

//go:linkname Fn171 github.com/goccy/spidermonkeywasm2go/p120.Fn171
func Fn171(*base.Module, int32, int32, int32, int32)

//go:linkname Fn174 github.com/goccy/spidermonkeywasm2go/p66.Fn174
func Fn174(*base.Module, int32, int32) int32

//go:linkname Fn197 github.com/goccy/spidermonkeywasm2go/p48.Fn197
func Fn197(*base.Module, int32, int32, int32)

//go:linkname Fn226 github.com/goccy/spidermonkeywasm2go/p48.Fn226
func Fn226(*base.Module, int32, int32, int32, int32)

//go:linkname Fn237 github.com/goccy/spidermonkeywasm2go/p128.Fn237
func Fn237(*base.Module, int32, int32, int32)

//go:linkname Fn239 github.com/goccy/spidermonkeywasm2go/p98.Fn239
func Fn239(*base.Module) int32

//go:linkname Fn291 github.com/goccy/spidermonkeywasm2go/p91.Fn291
func Fn291(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn311 github.com/goccy/spidermonkeywasm2go/p128.Fn311
func Fn311(*base.Module, int32) int32

//go:linkname Fn316 github.com/goccy/spidermonkeywasm2go/p117.Fn316
func Fn316(*base.Module, int32, int32, int32, int32)

//go:linkname Fn317 github.com/goccy/spidermonkeywasm2go/p93.Fn317
func Fn317(*base.Module, int32, int32, int32, int32)

//go:linkname Fn321 github.com/goccy/spidermonkeywasm2go/p126.Fn321
func Fn321(*base.Module, int32, int32)

//go:linkname Fn322 github.com/goccy/spidermonkeywasm2go/p85.Fn322
func Fn322(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn323 github.com/goccy/spidermonkeywasm2go/p115.Fn323
func Fn323(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn326 github.com/goccy/spidermonkeywasm2go/p126.Fn326
func Fn326(*base.Module, int32) int32

//go:linkname Fn578 github.com/goccy/spidermonkeywasm2go/p87.Fn578
func Fn578(*base.Module, float64, float64) float64

//go:linkname Fn608 github.com/goccy/spidermonkeywasm2go/p129.Fn608
func Fn608(*base.Module)

//go:linkname Fn609 github.com/goccy/spidermonkeywasm2go/p127.Fn609
func Fn609(*base.Module, int32, int32, int32)

//go:linkname Fn610 github.com/goccy/spidermonkeywasm2go/p129.Fn610
func Fn610(*base.Module, int32) int32

//go:linkname Fn612 github.com/goccy/spidermonkeywasm2go/p126.Fn612
func Fn612(*base.Module, int32, int32) int32

//go:linkname Fn613 github.com/goccy/spidermonkeywasm2go/p123.Fn613
func Fn613(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn614 github.com/goccy/spidermonkeywasm2go/p126.Fn614
func Fn614(*base.Module, int32, int32, int32)

//go:linkname Fn615 github.com/goccy/spidermonkeywasm2go/p121.Fn615
func Fn615(*base.Module, int32, int32)

//go:linkname Fn618 github.com/goccy/spidermonkeywasm2go/p128.Fn618
func Fn618(*base.Module, int32, int32, int32)

//go:linkname Fn624 github.com/goccy/spidermonkeywasm2go/p109.Fn624
func Fn624(*base.Module, int32, int32)

//go:linkname Fn897 github.com/goccy/spidermonkeywasm2go/p128.Fn897
func Fn897(*base.Module, int32, int32)

//go:linkname Fn899 github.com/goccy/spidermonkeywasm2go/p108.Fn899
func Fn899(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn909 github.com/goccy/spidermonkeywasm2go/p22.Fn909
func Fn909(*base.Module, int32) int32

//go:linkname Fn991 github.com/goccy/spidermonkeywasm2go/p105.Fn991
func Fn991(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1011 github.com/goccy/spidermonkeywasm2go/p128.Fn1011
func Fn1011(*base.Module, int32, int32, int32) int32

//go:linkname Fn1018 github.com/goccy/spidermonkeywasm2go/p125.Fn1018
func Fn1018(*base.Module, int32) int32

//go:linkname Fn1029 github.com/goccy/spidermonkeywasm2go/p109.Fn1029
func Fn1029(*base.Module, int32)

//go:linkname Fn1030 github.com/goccy/spidermonkeywasm2go/p128.Fn1030
func Fn1030(*base.Module, int32)

//go:linkname Fn1033 github.com/goccy/spidermonkeywasm2go/p129.Fn1033
func Fn1033(*base.Module, int32) int32

//go:linkname Fn1040 github.com/goccy/spidermonkeywasm2go/p129.Fn1040
func Fn1040(*base.Module, int32, int32) int32

//go:linkname Fn1044 github.com/goccy/spidermonkeywasm2go/p116.Fn1044
func Fn1044(*base.Module, int32) int32

//go:linkname Fn1046 github.com/goccy/spidermonkeywasm2go/p123.Fn1046
func Fn1046(*base.Module, int32) int32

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

//go:linkname Fn1070 github.com/goccy/spidermonkeywasm2go/p108.Fn1070
func Fn1070(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1071 github.com/goccy/spidermonkeywasm2go/p129.Fn1071
func Fn1071(*base.Module, int32, int32, int32)

//go:linkname Fn1103 github.com/goccy/spidermonkeywasm2go/p125.Fn1103
func Fn1103(*base.Module, int32, int32) int32

//go:linkname Fn1104 github.com/goccy/spidermonkeywasm2go/p113.Fn1104
func Fn1104(*base.Module, int32, int32) int32

//go:linkname Fn1113 github.com/goccy/spidermonkeywasm2go/p125.Fn1113
func Fn1113(*base.Module, int32)

//go:linkname Fn1121 github.com/goccy/spidermonkeywasm2go/p114.Fn1121
func Fn1121(*base.Module, int32, int32, int32)

//go:linkname Fn1126 github.com/goccy/spidermonkeywasm2go/p89.Fn1126
func Fn1126(*base.Module, int32, int32) int32

//go:linkname Fn1154 github.com/goccy/spidermonkeywasm2go/p111.Fn1154
func Fn1154(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn1158 github.com/goccy/spidermonkeywasm2go/p124.Fn1158
func Fn1158(*base.Module, int32, int32) int32

//go:linkname Fn1174 github.com/goccy/spidermonkeywasm2go/p124.Fn1174
func Fn1174(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn1181 github.com/goccy/spidermonkeywasm2go/p94.Fn1181
func Fn1181(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1191 github.com/goccy/spidermonkeywasm2go/p85.Fn1191
func Fn1191(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1413 github.com/goccy/spidermonkeywasm2go/p118.Fn1413
func Fn1413(*base.Module, int32, int32)

//go:linkname Fn1422 github.com/goccy/spidermonkeywasm2go/p124.Fn1422
func Fn1422(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1550 github.com/goccy/spidermonkeywasm2go/p112.Fn1550
func Fn1550(*base.Module, int32) int32

//go:linkname Fn1585 github.com/goccy/spidermonkeywasm2go/p120.Fn1585
func Fn1585(*base.Module, int32, int32)

//go:linkname Fn1633 github.com/goccy/spidermonkeywasm2go/p95.Fn1633
func Fn1633(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1745 github.com/goccy/spidermonkeywasm2go/p108.Fn1745
func Fn1745(*base.Module, int32, int32) int32

//go:linkname Fn1760 github.com/goccy/spidermonkeywasm2go/p100.Fn1760
func Fn1760(*base.Module, int32, int32) int32

//go:linkname Fn1773 github.com/goccy/spidermonkeywasm2go/p129.Fn1773
func Fn1773(*base.Module, int32, int32) int32

//go:linkname Fn1778 github.com/goccy/spidermonkeywasm2go/p102.Fn1778
func Fn1778(*base.Module, int32, int32, int32) int32

//go:linkname Fn1790 github.com/goccy/spidermonkeywasm2go/p58.Fn1790
func Fn1790(*base.Module, int32, float64, int32) int32

//go:linkname Fn1801 github.com/goccy/spidermonkeywasm2go/p107.Fn1801
func Fn1801(*base.Module, int32, int32) float64

//go:linkname Fn1803 github.com/goccy/spidermonkeywasm2go/p105.Fn1803
func Fn1803(*base.Module, int32, int32) float64

//go:linkname Fn1970 github.com/goccy/spidermonkeywasm2go/p120.Fn1970
func Fn1970(*base.Module, int32, int32, int32) int32

//go:linkname Fn1971 github.com/goccy/spidermonkeywasm2go/p117.Fn1971
func Fn1971(*base.Module, int32, int32, int32) int32

//go:linkname Fn2034 github.com/goccy/spidermonkeywasm2go/p129.Fn2034
func Fn2034(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn2035 github.com/goccy/spidermonkeywasm2go/p125.Fn2035
func Fn2035(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn2133 github.com/goccy/spidermonkeywasm2go/p32.Fn2133
func Fn2133(*base.Module, int32)

//go:linkname Fn2209 github.com/goccy/spidermonkeywasm2go/p78.Fn2209
func Fn2209(*base.Module, int32, int32, int32)

//go:linkname Fn2210 github.com/goccy/spidermonkeywasm2go/p126.Fn2210
func Fn2210(*base.Module, int32) int32

//go:linkname Fn2272 github.com/goccy/spidermonkeywasm2go/p43.Fn2272
func Fn2272(*base.Module, int32, int32, int32) int32

//go:linkname Fn2277 github.com/goccy/spidermonkeywasm2go/p123.Fn2277
func Fn2277(*base.Module, int32) int32

//go:linkname Fn2285 github.com/goccy/spidermonkeywasm2go/p99.Fn2285
func Fn2285(*base.Module, int32, int32, int32) int32

//go:linkname Fn2303 github.com/goccy/spidermonkeywasm2go/p120.Fn2303
func Fn2303(*base.Module, int32, int32)

//go:linkname Fn2611 github.com/goccy/spidermonkeywasm2go/p103.Fn2611
func Fn2611(*base.Module, int32, int32) int32

//go:linkname Fn2612 github.com/goccy/spidermonkeywasm2go/p124.Fn2612
func Fn2612(*base.Module, int32, int32) int32

//go:linkname Fn2614 github.com/goccy/spidermonkeywasm2go/p100.Fn2614
func Fn2614(*base.Module, int32, int32)

//go:linkname Fn2621 github.com/goccy/spidermonkeywasm2go/p123.Fn2621
func Fn2621(*base.Module, int32) int32

//go:linkname Fn2730 github.com/goccy/spidermonkeywasm2go/p109.Fn2730
func Fn2730(*base.Module, int32, int32) int32

//go:linkname Fn2959 github.com/goccy/spidermonkeywasm2go/p129.Fn2959
func Fn2959(*base.Module, int32, int32) int32

//go:linkname Fn2986 github.com/goccy/spidermonkeywasm2go/p120.Fn2986
func Fn2986(*base.Module, int32, int32) int32

//go:linkname Fn2990 github.com/goccy/spidermonkeywasm2go/p119.Fn2990
func Fn2990(*base.Module, int32, int32, int32) int32

//go:linkname Fn2991 github.com/goccy/spidermonkeywasm2go/p124.Fn2991
func Fn2991(*base.Module, int32, int32) int32

//go:linkname Fn2992 github.com/goccy/spidermonkeywasm2go/p122.Fn2992
func Fn2992(*base.Module, int32, int32, int32) int32

//go:linkname Fn2994 github.com/goccy/spidermonkeywasm2go/p103.Fn2994
func Fn2994(*base.Module, int32, int32) int32

//go:linkname Fn3000 github.com/goccy/spidermonkeywasm2go/p92.Fn3000
func Fn3000(*base.Module, int32, float64) int32

//go:linkname Fn3021 github.com/goccy/spidermonkeywasm2go/p10.Fn3021
func Fn3021(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3025 github.com/goccy/spidermonkeywasm2go/p121.Fn3025
func Fn3025(*base.Module, int32, int32) int32

//go:linkname Fn3069 github.com/goccy/spidermonkeywasm2go/p67.Fn3069
func Fn3069(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3087 github.com/goccy/spidermonkeywasm2go/p115.Fn3087
func Fn3087(*base.Module, int32, int32, int32)

//go:linkname Fn3088 github.com/goccy/spidermonkeywasm2go/p30.Fn3088
func Fn3088(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3089 github.com/goccy/spidermonkeywasm2go/p108.Fn3089
func Fn3089(*base.Module, int32) int32

//go:linkname Fn3093 github.com/goccy/spidermonkeywasm2go/p96.Fn3093
func Fn3093(*base.Module, int32) int32

//go:linkname Fn3103 github.com/goccy/spidermonkeywasm2go/p94.Fn3103
func Fn3103(*base.Module, int32, int32, int32) int32

//go:linkname Fn3105 github.com/goccy/spidermonkeywasm2go/p27.Fn3105
func Fn3105(*base.Module, int32, int32) int32

//go:linkname Fn3106 github.com/goccy/spidermonkeywasm2go/p103.Fn3106
func Fn3106(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3108 github.com/goccy/spidermonkeywasm2go/p125.Fn3108
func Fn3108(*base.Module, int32)

//go:linkname Fn3109 github.com/goccy/spidermonkeywasm2go/p110.Fn3109
func Fn3109(*base.Module, int32)

//go:linkname Fn3110 github.com/goccy/spidermonkeywasm2go/p124.Fn3110
func Fn3110(*base.Module, int32) int32

//go:linkname Fn3111 github.com/goccy/spidermonkeywasm2go/p123.Fn3111
func Fn3111(*base.Module, int32, int32, int32)

//go:linkname Fn3141 github.com/goccy/spidermonkeywasm2go/p68.Fn3141
func Fn3141(*base.Module, int32) int32

//go:linkname Fn3149 github.com/goccy/spidermonkeywasm2go/p109.Fn3149
func Fn3149(*base.Module, int32, int32, int32) int32

//go:linkname Fn3189 github.com/goccy/spidermonkeywasm2go/p96.Fn3189
func Fn3189(*base.Module, int32) int32

//go:linkname Fn3190 github.com/goccy/spidermonkeywasm2go/p68.Fn3190
func Fn3190(*base.Module, int32) int32

//go:linkname Fn3193 github.com/goccy/spidermonkeywasm2go/p103.Fn3193
func Fn3193(*base.Module, int32, int32) int32

//go:linkname Fn3242 github.com/goccy/spidermonkeywasm2go/p82.Fn3242
func Fn3242(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3281 github.com/goccy/spidermonkeywasm2go/p47.Fn3281
func Fn3281(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3388 github.com/goccy/spidermonkeywasm2go/p125.Fn3388
func Fn3388(*base.Module, int32, int32)

//go:linkname Fn3394 github.com/goccy/spidermonkeywasm2go/p70.Fn3394
func Fn3394(*base.Module, int32, int32, int32) int32

//go:linkname Fn3396 github.com/goccy/spidermonkeywasm2go/p94.Fn3396
func Fn3396(*base.Module, int32, int32) int32

//go:linkname Fn3483 github.com/goccy/spidermonkeywasm2go/p122.Fn3483
func Fn3483(*base.Module, int32, int32)

//go:linkname Fn3508 github.com/goccy/spidermonkeywasm2go/p60.Fn3508
func Fn3508(*base.Module, int32, int32, int32)

//go:linkname Fn3511 github.com/goccy/spidermonkeywasm2go/p103.Fn3511
func Fn3511(*base.Module, int32)

//go:linkname Fn3524 github.com/goccy/spidermonkeywasm2go/p62.Fn3524
func Fn3524(*base.Module, int32, int32)

//go:linkname Fn3537 github.com/goccy/spidermonkeywasm2go/p128.Fn3537
func Fn3537(*base.Module, int32)

//go:linkname Fn3593 github.com/goccy/spidermonkeywasm2go/p124.Fn3593
func Fn3593(*base.Module, int32)

//go:linkname Fn3680 github.com/goccy/spidermonkeywasm2go/p109.Fn3680
func Fn3680(*base.Module, int32) int32

//go:linkname Fn3876 github.com/goccy/spidermonkeywasm2go/p23.Fn3876
func Fn3876(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn4016 github.com/goccy/spidermonkeywasm2go/p66.Fn4016
func Fn4016(*base.Module, int32, int32)

//go:linkname Fn4037 github.com/goccy/spidermonkeywasm2go/p129.Fn4037
func Fn4037(*base.Module, int32, int32) int32

//go:linkname Fn4078 github.com/goccy/spidermonkeywasm2go/p98.Fn4078
func Fn4078(*base.Module, int32, int32) int32

//go:linkname Fn4079 github.com/goccy/spidermonkeywasm2go/p59.Fn4079
func Fn4079(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4345 github.com/goccy/spidermonkeywasm2go/p100.Fn4345
func Fn4345(*base.Module, int32, int32) int32

//go:linkname Fn4706 github.com/goccy/spidermonkeywasm2go/p120.Fn4706
func Fn4706(*base.Module, int32, int32)

//go:linkname Fn4724 github.com/goccy/spidermonkeywasm2go/p106.Fn4724
func Fn4724(*base.Module, int32, int32)

//go:linkname Fn4759 github.com/goccy/spidermonkeywasm2go/p129.Fn4759
func Fn4759(*base.Module, int32, int32, int32) int32

//go:linkname Fn4823 github.com/goccy/spidermonkeywasm2go/p77.Fn4823
func Fn4823(*base.Module, int32) int32

//go:linkname Fn4829 github.com/goccy/spidermonkeywasm2go/p125.Fn4829
func Fn4829(*base.Module, int32, int32, int32) int32

//go:linkname Fn4830 github.com/goccy/spidermonkeywasm2go/p116.Fn4830
func Fn4830(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn4918 github.com/goccy/spidermonkeywasm2go/p90.Fn4918
func Fn4918(*base.Module, int32, int32) int32

//go:linkname Fn5034 github.com/goccy/spidermonkeywasm2go/p123.Fn5034
func Fn5034(*base.Module, int32, int32, int32) int32

//go:linkname Fn5083 github.com/goccy/spidermonkeywasm2go/p110.Fn5083
func Fn5083(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5128 github.com/goccy/spidermonkeywasm2go/p98.Fn5128
func Fn5128(*base.Module, int32, int32)

//go:linkname Fn5133 github.com/goccy/spidermonkeywasm2go/p125.Fn5133
func Fn5133(*base.Module, int32, int32) int32

//go:linkname Fn5155 github.com/goccy/spidermonkeywasm2go/p67.Fn5155
func Fn5155(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5250 github.com/goccy/spidermonkeywasm2go/p116.Fn5250
func Fn5250(*base.Module, int32)

//go:linkname Fn5282 github.com/goccy/spidermonkeywasm2go/p110.Fn5282
func Fn5282(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5321 github.com/goccy/spidermonkeywasm2go/p104.Fn5321
func Fn5321(*base.Module, int32, int32) int32

//go:linkname Fn5386 github.com/goccy/spidermonkeywasm2go/p79.Fn5386
func Fn5386(*base.Module, int32, int32) int32

//go:linkname Fn5390 github.com/goccy/spidermonkeywasm2go/p71.Fn5390
func Fn5390(*base.Module, int32, int32, int32) int32

//go:linkname Fn5435 github.com/goccy/spidermonkeywasm2go/p118.Fn5435
func Fn5435(*base.Module, int32, int32) int32

//go:linkname Fn5438 github.com/goccy/spidermonkeywasm2go/p84.Fn5438
func Fn5438(*base.Module, int32, int32, int32) int32

//go:linkname Fn5450 github.com/goccy/spidermonkeywasm2go/p119.Fn5450
func Fn5450(*base.Module, int32, int32, int32) int32

//go:linkname Fn5501 github.com/goccy/spidermonkeywasm2go/p37.Fn5501
func Fn5501(*base.Module, int32, int32, int32)

//go:linkname Fn5502 github.com/goccy/spidermonkeywasm2go/p73.Fn5502
func Fn5502(*base.Module, int32, int32)

//go:linkname Fn5545 github.com/goccy/spidermonkeywasm2go/p81.Fn5545
func Fn5545(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5610 github.com/goccy/spidermonkeywasm2go/p128.Fn5610
func Fn5610(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5688 github.com/goccy/spidermonkeywasm2go/p120.Fn5688
func Fn5688(*base.Module, int32, int32, int32)

//go:linkname Fn5881 github.com/goccy/spidermonkeywasm2go/p67.Fn5881
func Fn5881(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5955 github.com/goccy/spidermonkeywasm2go/p29.Fn5955
func Fn5955(*base.Module, int32, int32) int32

//go:linkname Fn5972 github.com/goccy/spidermonkeywasm2go/p70.Fn5972
func Fn5972(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5977 github.com/goccy/spidermonkeywasm2go/p82.Fn5977
func Fn5977(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5995 github.com/goccy/spidermonkeywasm2go/p116.Fn5995
func Fn5995(*base.Module, int32, int32, int32) int32

//go:linkname Fn6155 github.com/goccy/spidermonkeywasm2go/p106.Fn6155
func Fn6155(*base.Module, int32, int32, int32) int32

//go:linkname Fn6423 github.com/goccy/spidermonkeywasm2go/p125.Fn6423
func Fn6423(*base.Module, int32, int32, int32)

//go:linkname Fn6436 github.com/goccy/spidermonkeywasm2go/p43.Fn6436
func Fn6436(*base.Module, int32, int32, int32) int32

//go:linkname Fn6524 github.com/goccy/spidermonkeywasm2go/p128.Fn6524
func Fn6524(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6542 github.com/goccy/spidermonkeywasm2go/p76.Fn6542
func Fn6542(*base.Module, int32, int32, int32) int32

//go:linkname Fn6549 github.com/goccy/spidermonkeywasm2go/p115.Fn6549
func Fn6549(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6632 github.com/goccy/spidermonkeywasm2go/p77.Fn6632
func Fn6632(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6684 github.com/goccy/spidermonkeywasm2go/p116.Fn6684
func Fn6684(*base.Module, int32)

//go:linkname Fn6691 github.com/goccy/spidermonkeywasm2go/p128.Fn6691
func Fn6691(*base.Module, int32)

//go:linkname Fn6720 github.com/goccy/spidermonkeywasm2go/p40.Fn6720
func Fn6720(*base.Module, int32, int32, int32) int32

//go:linkname Fn6721 github.com/goccy/spidermonkeywasm2go/p36.Fn6721
func Fn6721(*base.Module, int32, int32, int32) int32

//go:linkname Fn6732 github.com/goccy/spidermonkeywasm2go/p129.Fn6732
func Fn6732(*base.Module, int32)

//go:linkname Fn6760 github.com/goccy/spidermonkeywasm2go/p53.Fn6760
func Fn6760(*base.Module, int32, int32) int32

//go:linkname Fn6838 github.com/goccy/spidermonkeywasm2go/p121.Fn6838
func Fn6838(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6841 github.com/goccy/spidermonkeywasm2go/p70.Fn6841
func Fn6841(*base.Module, int32, int32, int32) int32

//go:linkname Fn6851 github.com/goccy/spidermonkeywasm2go/p104.Fn6851
func Fn6851(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6859 github.com/goccy/spidermonkeywasm2go/p83.Fn6859
func Fn6859(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6869 github.com/goccy/spidermonkeywasm2go/p80.Fn6869
func Fn6869(*base.Module, int32, int32, int32) int32

//go:linkname Fn6949 github.com/goccy/spidermonkeywasm2go/p46.Fn6949
func Fn6949(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6953 github.com/goccy/spidermonkeywasm2go/p107.Fn6953
func Fn6953(*base.Module, int32, int32) int32

//go:linkname Fn6959 github.com/goccy/spidermonkeywasm2go/p94.Fn6959
func Fn6959(*base.Module, int32, int32, int32) int32

//go:linkname Fn7000 github.com/goccy/spidermonkeywasm2go/p28.Fn7000
func Fn7000(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7007 github.com/goccy/spidermonkeywasm2go/p108.Fn7007
func Fn7007(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7065 github.com/goccy/spidermonkeywasm2go/p105.Fn7065
func Fn7065(*base.Module, int32, int32) int32

//go:linkname Fn7071 github.com/goccy/spidermonkeywasm2go/p106.Fn7071
func Fn7071(*base.Module, int32) int32

//go:linkname Fn7072 github.com/goccy/spidermonkeywasm2go/p100.Fn7072
func Fn7072(*base.Module, int32) int32

//go:linkname Fn7098 github.com/goccy/spidermonkeywasm2go/p73.Fn7098
func Fn7098(*base.Module, int32, int32, int32) int32

//go:linkname Fn7190 github.com/goccy/spidermonkeywasm2go/p100.Fn7190
func Fn7190(*base.Module, int32, int32, int32) int32

//go:linkname Fn7353 github.com/goccy/spidermonkeywasm2go/p121.Fn7353
func Fn7353(*base.Module, int32)

//go:linkname Fn7413 github.com/goccy/spidermonkeywasm2go/p9.Fn7413
func Fn7413(*base.Module, int32, int32, int32) int32

//go:linkname Fn7425 github.com/goccy/spidermonkeywasm2go/p33.Fn7425
func Fn7425(*base.Module, int32, int32, int32) int32

//go:linkname Fn7429 github.com/goccy/spidermonkeywasm2go/p7.Fn7429
func Fn7429(*base.Module, int32, int32) int32

//go:linkname Fn7442 github.com/goccy/spidermonkeywasm2go/p81.Fn7442
func Fn7442(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7444 github.com/goccy/spidermonkeywasm2go/p18.Fn7444
func Fn7444(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7450 github.com/goccy/spidermonkeywasm2go/p75.Fn7450
func Fn7450(*base.Module, int32, int32) int32

//go:linkname Fn7515 github.com/goccy/spidermonkeywasm2go/p80.Fn7515
func Fn7515(*base.Module, int32, int32) int32

//go:linkname Fn7516 github.com/goccy/spidermonkeywasm2go/p69.Fn7516
func Fn7516(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7586 github.com/goccy/spidermonkeywasm2go/p103.Fn7586
func Fn7586(*base.Module, int32, int32) int32

//go:linkname Fn7587 github.com/goccy/spidermonkeywasm2go/p92.Fn7587
func Fn7587(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7589 github.com/goccy/spidermonkeywasm2go/p103.Fn7589
func Fn7589(*base.Module, int32, int32) int32

//go:linkname Fn7590 github.com/goccy/spidermonkeywasm2go/p78.Fn7590
func Fn7590(*base.Module, int32, int32)

//go:linkname Fn7591 github.com/goccy/spidermonkeywasm2go/p112.Fn7591
func Fn7591(*base.Module, int32, int32) int32

//go:linkname Fn7638 github.com/goccy/spidermonkeywasm2go/p106.Fn7638
func Fn7638(*base.Module, int32, int32, int32)

//go:linkname Fn7815 github.com/goccy/spidermonkeywasm2go/p54.Fn7815
func Fn7815(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7832 github.com/goccy/spidermonkeywasm2go/p84.Fn7832
func Fn7832(*base.Module, int32, int32) int32

//go:linkname Fn7838 github.com/goccy/spidermonkeywasm2go/p53.Fn7838
func Fn7838(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7953 github.com/goccy/spidermonkeywasm2go/p58.Fn7953
func Fn7953(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8059 github.com/goccy/spidermonkeywasm2go/p98.Fn8059
func Fn8059(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8475 github.com/goccy/spidermonkeywasm2go/p83.Fn8475
func Fn8475(*base.Module, int32) int32

//go:linkname Fn8478 github.com/goccy/spidermonkeywasm2go/p107.Fn8478
func Fn8478(*base.Module, int32, int32)

//go:linkname Fn8485 github.com/goccy/spidermonkeywasm2go/p99.Fn8485
func Fn8485(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8492 github.com/goccy/spidermonkeywasm2go/p33.Fn8492
func Fn8492(*base.Module) int32

//go:linkname Fn8593 github.com/goccy/spidermonkeywasm2go/p121.Fn8593
func Fn8593(*base.Module, int32, int32) int32

//go:linkname Fn8594 github.com/goccy/spidermonkeywasm2go/p105.Fn8594
func Fn8594(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn8667 github.com/goccy/spidermonkeywasm2go/p117.Fn8667
func Fn8667(*base.Module, int32, int32) int32

//go:linkname Fn8668 github.com/goccy/spidermonkeywasm2go/p93.Fn8668
func Fn8668(*base.Module, int32, int32, int32)

//go:linkname Fn8669 github.com/goccy/spidermonkeywasm2go/p107.Fn8669
func Fn8669(*base.Module, int32, int32) int32

//go:linkname Fn8670 github.com/goccy/spidermonkeywasm2go/p83.Fn8670
func Fn8670(*base.Module, int32, int32, int32) int32

//go:linkname Fn8674 github.com/goccy/spidermonkeywasm2go/p122.Fn8674
func Fn8674(*base.Module, int32) int32

//go:linkname Fn8696 github.com/goccy/spidermonkeywasm2go/p98.Fn8696
func Fn8696(*base.Module, int32, int32, int32, int32)

//go:linkname Fn8749 github.com/goccy/spidermonkeywasm2go/p96.Fn8749
func Fn8749(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8750 github.com/goccy/spidermonkeywasm2go/p105.Fn8750
func Fn8750(*base.Module, int32, int32, int32) int32

//go:linkname Fn8843 github.com/goccy/spidermonkeywasm2go/p104.Fn8843
func Fn8843(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8846 github.com/goccy/spidermonkeywasm2go/p83.Fn8846
func Fn8846(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8848 github.com/goccy/spidermonkeywasm2go/p69.Fn8848
func Fn8848(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8856 github.com/goccy/spidermonkeywasm2go/p117.Fn8856
func Fn8856(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8857 github.com/goccy/spidermonkeywasm2go/p106.Fn8857
func Fn8857(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8876 github.com/goccy/spidermonkeywasm2go/p121.Fn8876
func Fn8876(*base.Module, int32, int32, int32) int32

//go:linkname Fn8891 github.com/goccy/spidermonkeywasm2go/p103.Fn8891
func Fn8891(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8892 github.com/goccy/spidermonkeywasm2go/p114.Fn8892
func Fn8892(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8894 github.com/goccy/spidermonkeywasm2go/p126.Fn8894
func Fn8894(*base.Module, int32, int32, int32) int32

//go:linkname Fn8933 github.com/goccy/spidermonkeywasm2go/p123.Fn8933
func Fn8933(*base.Module, int32, int32, int32)

//go:linkname Fn8935 github.com/goccy/spidermonkeywasm2go/p117.Fn8935
func Fn8935(*base.Module, int32, int32)

//go:linkname Fn8961 github.com/goccy/spidermonkeywasm2go/p99.Fn8961
func Fn8961(*base.Module, int32, int32, int32) int32

//go:linkname Fn8970 github.com/goccy/spidermonkeywasm2go/p127.Fn8970
func Fn8970(*base.Module, int32, int32, int32)

//go:linkname Fn8974 github.com/goccy/spidermonkeywasm2go/p127.Fn8974
func Fn8974(*base.Module, int32, int32)

//go:linkname Fn9233 github.com/goccy/spidermonkeywasm2go/p75.Fn9233
func Fn9233(*base.Module, int32, int32, int32) int32

//go:linkname Fn9332 github.com/goccy/spidermonkeywasm2go/p117.Fn9332
func Fn9332(*base.Module, int32)

//go:linkname Fn9336 github.com/goccy/spidermonkeywasm2go/p103.Fn9336
func Fn9336(*base.Module, int32, int32, int32)

//go:linkname Fn9506 github.com/goccy/spidermonkeywasm2go/p125.Fn9506
func Fn9506(*base.Module, int32) int32

//go:linkname Fn9517 github.com/goccy/spidermonkeywasm2go/p97.Fn9517
func Fn9517(*base.Module, int32)

//go:linkname Fn9530 github.com/goccy/spidermonkeywasm2go/p107.Fn9530
func Fn9530(*base.Module, int32, float64)

//go:linkname Fn9543 github.com/goccy/spidermonkeywasm2go/p107.Fn9543
func Fn9543(*base.Module, int32) int32

//go:linkname Fn9548 github.com/goccy/spidermonkeywasm2go/p62.Fn9548
func Fn9548(*base.Module, int32, int32, int32)

//go:linkname Fn9904 github.com/goccy/spidermonkeywasm2go/p128.Fn9904
func Fn9904(*base.Module, int32)

//go:linkname Fn9909 github.com/goccy/spidermonkeywasm2go/p103.Fn9909
func Fn9909(*base.Module, int32)

//go:linkname Fn9910 github.com/goccy/spidermonkeywasm2go/p126.Fn9910
func Fn9910(*base.Module, int32)

//go:linkname Fn9975 github.com/goccy/spidermonkeywasm2go/p125.Fn9975
func Fn9975(*base.Module, int32, int32, int32) int32

//go:linkname Fn10287 github.com/goccy/spidermonkeywasm2go/p78.Fn10287
func Fn10287(*base.Module, int32, int32, int32, int32, float64, int32) int32

//go:linkname Fn10403 github.com/goccy/spidermonkeywasm2go/p103.Fn10403
func Fn10403(*base.Module, int32, int32) int32

//go:linkname Fn10463 github.com/goccy/spidermonkeywasm2go/p98.Fn10463
func Fn10463(*base.Module, int32, int32, int32)

//go:linkname Fn10466 github.com/goccy/spidermonkeywasm2go/p103.Fn10466
func Fn10466(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10578 github.com/goccy/spidermonkeywasm2go/p103.Fn10578
func Fn10578(*base.Module) int32

//go:linkname Fn10583 github.com/goccy/spidermonkeywasm2go/p55.Fn10583
func Fn10583(*base.Module, int32, int32) int32

//go:linkname Fn10585 github.com/goccy/spidermonkeywasm2go/p106.Fn10585
func Fn10585(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10586 github.com/goccy/spidermonkeywasm2go/p114.Fn10586
func Fn10586(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10589 github.com/goccy/spidermonkeywasm2go/p117.Fn10589
func Fn10589(*base.Module, int32) int32

//go:linkname Fn10822 github.com/goccy/spidermonkeywasm2go/p90.Fn10822
func Fn10822(*base.Module)

//go:linkname Fn10869 github.com/goccy/spidermonkeywasm2go/p129.Fn10869
func Fn10869(*base.Module, int32) int32

//go:linkname Fn10873 github.com/goccy/spidermonkeywasm2go/p44.Fn10873
func Fn10873(*base.Module, int32, int32) int32

//go:linkname Fn10874 github.com/goccy/spidermonkeywasm2go/p44.Fn10874
func Fn10874(*base.Module, int32, int32)

//go:linkname Fn10933 github.com/goccy/spidermonkeywasm2go/p114.Fn10933
func Fn10933(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn11038 github.com/goccy/spidermonkeywasm2go/p129.Fn11038
func Fn11038(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11042 github.com/goccy/spidermonkeywasm2go/p114.Fn11042
func Fn11042(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11044 github.com/goccy/spidermonkeywasm2go/p118.Fn11044
func Fn11044(*base.Module, int32, int32, int32) int32

//go:linkname Fn11088 github.com/goccy/spidermonkeywasm2go/p124.Fn11088
func Fn11088(*base.Module, int32, int32, int32) int32

//go:linkname Fn11124 github.com/goccy/spidermonkeywasm2go/p116.Fn11124
func Fn11124(*base.Module, int32, int32, int32) int32

//go:linkname Fn11164 github.com/goccy/spidermonkeywasm2go/p127.Fn11164
func Fn11164(*base.Module, int32, int32, int32, int32) int32
