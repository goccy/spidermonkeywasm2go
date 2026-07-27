//go:build !amd64 && !arm64

package p1

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "unsafe"
)

//go:linkname Fn27 github.com/goccy/spidermonkeywasm2go/p7.Fn27
func Fn27(m *base.Module, l0 int32) int32

//go:linkname Fn28 github.com/goccy/spidermonkeywasm2go/p7.Fn28
func Fn28(m *base.Module, l0 int32) int64

//go:linkname Fn29 github.com/goccy/spidermonkeywasm2go/p7.Fn29
func Fn29(m *base.Module, l0 int32)

//go:linkname Fn31 github.com/goccy/spidermonkeywasm2go/p7.Fn31
func Fn31(m *base.Module, l0 int32) int64

//go:linkname Fn32 github.com/goccy/spidermonkeywasm2go/p7.Fn32
func Fn32(m *base.Module, l0 int32)

//go:linkname Fn39 github.com/goccy/spidermonkeywasm2go/p7.Fn39
func Fn39(m *base.Module, l0 int32, l1 int64)

//go:linkname Fn118 github.com/goccy/spidermonkeywasm2go/p7.Fn118
func Fn118(m *base.Module, l0 int32)

//go:linkname Fn121 github.com/goccy/spidermonkeywasm2go/p7.Fn121
func Fn121(m *base.Module, l0 int32)

//go:linkname Fn144 github.com/goccy/spidermonkeywasm2go/p7.Fn144
func Fn144(m *base.Module, l0 int32)

//go:linkname Fn149 github.com/goccy/spidermonkeywasm2go/p7.Fn149
func Fn149(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn161 github.com/goccy/spidermonkeywasm2go/p7.Fn161
func Fn161(m *base.Module)

//go:linkname Fn163 github.com/goccy/spidermonkeywasm2go/p0.Fn163
func Fn163(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn194 github.com/goccy/spidermonkeywasm2go/p3.Fn194
func Fn194(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn240 github.com/goccy/spidermonkeywasm2go/p6.Fn240
func Fn240(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn243 github.com/goccy/spidermonkeywasm2go/p3.Fn243
func Fn243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn247 github.com/goccy/spidermonkeywasm2go/p6.Fn247
func Fn247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn338 github.com/goccy/spidermonkeywasm2go/p3.Fn338
func Fn338(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn376 github.com/goccy/spidermonkeywasm2go/p7.Fn376
func Fn376(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn379 github.com/goccy/spidermonkeywasm2go/p7.Fn379
func Fn379(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn382 github.com/goccy/spidermonkeywasm2go/p7.Fn382
func Fn382(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn385 github.com/goccy/spidermonkeywasm2go/p7.Fn385
func Fn385(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn388 github.com/goccy/spidermonkeywasm2go/p7.Fn388
func Fn388(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn391 github.com/goccy/spidermonkeywasm2go/p7.Fn391
func Fn391(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn394 github.com/goccy/spidermonkeywasm2go/p7.Fn394
func Fn394(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn397 github.com/goccy/spidermonkeywasm2go/p7.Fn397
func Fn397(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn417 github.com/goccy/spidermonkeywasm2go/p5.Fn417
func Fn417(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn688 github.com/goccy/spidermonkeywasm2go/p7.Fn688
func Fn688(m *base.Module, l0 int32) int32

//go:linkname Fn689 github.com/goccy/spidermonkeywasm2go/p7.Fn689
func Fn689(m *base.Module, l0 int32)

//go:linkname Fn703 github.com/goccy/spidermonkeywasm2go/p7.Fn703
func Fn703(m *base.Module, l0 int32) int32

//go:linkname Fn706 github.com/goccy/spidermonkeywasm2go/p7.Fn706
func Fn706(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn716 github.com/goccy/spidermonkeywasm2go/p6.Fn716
func Fn716(m *base.Module, l0 int32) int32

//go:linkname Fn719 github.com/goccy/spidermonkeywasm2go/p6.Fn719
func Fn719(m *base.Module, l0 int32)

//go:linkname Fn733 github.com/goccy/spidermonkeywasm2go/p7.Fn733
func Fn733(m *base.Module, l0 int32)

//go:linkname Fn761 github.com/goccy/spidermonkeywasm2go/p6.Fn761
func Fn761(m *base.Module, l0 int32) int32

//go:linkname Fn769 github.com/goccy/spidermonkeywasm2go/p5.Fn769
func Fn769(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn770 github.com/goccy/spidermonkeywasm2go/p7.Fn770
func Fn770(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn782 github.com/goccy/spidermonkeywasm2go/p6.Fn782
func Fn782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn787 github.com/goccy/spidermonkeywasm2go/p7.Fn787
func Fn787(m *base.Module, l0 int32)

//go:linkname Fn788 github.com/goccy/spidermonkeywasm2go/p7.Fn788
func Fn788(m *base.Module, l0 int32)

//go:linkname Fn808 github.com/goccy/spidermonkeywasm2go/p7.Fn808
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn811 github.com/goccy/spidermonkeywasm2go/p7.Fn811
func Fn811(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn812 github.com/goccy/spidermonkeywasm2go/p7.Fn812
func Fn812(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn817 github.com/goccy/spidermonkeywasm2go/p7.Fn817
func Fn817(m *base.Module, l0 int32) int32

//go:linkname Fn821 github.com/goccy/spidermonkeywasm2go/p7.Fn821
func Fn821(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn822 github.com/goccy/spidermonkeywasm2go/p4.Fn822
func Fn822(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn823 github.com/goccy/spidermonkeywasm2go/p6.Fn823
func Fn823(m *base.Module, l0 int32) int32

//go:linkname Fn828 github.com/goccy/spidermonkeywasm2go/p6.Fn828
func Fn828(m *base.Module, l0 int32)

//go:linkname Fn833 github.com/goccy/spidermonkeywasm2go/p7.Fn833
func Fn833(m *base.Module, l0 int32) int32

//go:linkname Fn843 github.com/goccy/spidermonkeywasm2go/p6.Fn843
func Fn843(m *base.Module, l0 int32) int32

//go:linkname Fn845 github.com/goccy/spidermonkeywasm2go/p6.Fn845
func Fn845(m *base.Module, l0 int32) int32

//go:linkname Fn861 github.com/goccy/spidermonkeywasm2go/p2.Fn861
func Fn861(m *base.Module, l0 int32) int32

//go:linkname Fn862 github.com/goccy/spidermonkeywasm2go/p4.Fn862
func Fn862(m *base.Module, l0 int32)

//go:linkname Fn863 github.com/goccy/spidermonkeywasm2go/p7.Fn863
func Fn863(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn864 github.com/goccy/spidermonkeywasm2go/p5.Fn864
func Fn864(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn867 github.com/goccy/spidermonkeywasm2go/p6.Fn867
func Fn867(m *base.Module, l0 int32) int32

//go:linkname Fn869 github.com/goccy/spidermonkeywasm2go/p0.Fn869
func Fn869(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn871 github.com/goccy/spidermonkeywasm2go/p5.Fn871
func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn874 github.com/goccy/spidermonkeywasm2go/p0.Fn874
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn879 github.com/goccy/spidermonkeywasm2go/p0.Fn879
func Fn879(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn880 github.com/goccy/spidermonkeywasm2go/p0.Fn880
func Fn880(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn884 github.com/goccy/spidermonkeywasm2go/p7.Fn884
func Fn884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn887 github.com/goccy/spidermonkeywasm2go/p0.Fn887
func Fn887(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn888 github.com/goccy/spidermonkeywasm2go/p0.Fn888
func Fn888(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn889 github.com/goccy/spidermonkeywasm2go/p0.Fn889
func Fn889(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn894 github.com/goccy/spidermonkeywasm2go/p3.Fn894
func Fn894(m *base.Module, l0 int32) int32

//go:linkname Fn895 github.com/goccy/spidermonkeywasm2go/p5.Fn895
func Fn895(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname Fn896 github.com/goccy/spidermonkeywasm2go/p4.Fn896
func Fn896(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname Fn899 github.com/goccy/spidermonkeywasm2go/p0.Fn899
func Fn899(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn900 github.com/goccy/spidermonkeywasm2go/p7.Fn900
func Fn900(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn901 github.com/goccy/spidermonkeywasm2go/p6.Fn901
func Fn901(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname Fn904 github.com/goccy/spidermonkeywasm2go/p6.Fn904
func Fn904(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn905 github.com/goccy/spidermonkeywasm2go/p6.Fn905
func Fn905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn912 github.com/goccy/spidermonkeywasm2go/p0.Fn912
func Fn912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn920 github.com/goccy/spidermonkeywasm2go/p0.Fn920
func Fn920(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn922 github.com/goccy/spidermonkeywasm2go/p6.Fn922
func Fn922(m *base.Module, l0 int32) int32

//go:linkname Fn953 github.com/goccy/spidermonkeywasm2go/p6.Fn953
func Fn953(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn969 github.com/goccy/spidermonkeywasm2go/p7.Fn969
func Fn969(m *base.Module, l0 int32) int32

//go:linkname Fn1039 github.com/goccy/spidermonkeywasm2go/p5.Fn1039
func Fn1039(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1065 github.com/goccy/spidermonkeywasm2go/p5.Fn1065
func Fn1065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1123 github.com/goccy/spidermonkeywasm2go/p0.Fn1123
func Fn1123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn1124 github.com/goccy/spidermonkeywasm2go/p0.Fn1124
func Fn1124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn1125 github.com/goccy/spidermonkeywasm2go/p0.Fn1125
func Fn1125(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1139 github.com/goccy/spidermonkeywasm2go/p0.Fn1139
func Fn1139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1173 github.com/goccy/spidermonkeywasm2go/p6.Fn1173
func Fn1173(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1175 github.com/goccy/spidermonkeywasm2go/p4.Fn1175
func Fn1175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1176 github.com/goccy/spidermonkeywasm2go/p5.Fn1176
func Fn1176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1177 github.com/goccy/spidermonkeywasm2go/p5.Fn1177
func Fn1177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1178 github.com/goccy/spidermonkeywasm2go/p5.Fn1178
func Fn1178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1179 github.com/goccy/spidermonkeywasm2go/p5.Fn1179
func Fn1179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1181 github.com/goccy/spidermonkeywasm2go/p6.Fn1181
func Fn1181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1182 github.com/goccy/spidermonkeywasm2go/p6.Fn1182
func Fn1182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1183 github.com/goccy/spidermonkeywasm2go/p6.Fn1183
func Fn1183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1184 github.com/goccy/spidermonkeywasm2go/p5.Fn1184
func Fn1184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1199 github.com/goccy/spidermonkeywasm2go/p6.Fn1199
func Fn1199(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn1201 github.com/goccy/spidermonkeywasm2go/p6.Fn1201
func Fn1201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn1202 github.com/goccy/spidermonkeywasm2go/p6.Fn1202
func Fn1202(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1214 github.com/goccy/spidermonkeywasm2go/p4.Fn1214
func Fn1214(m *base.Module, l0 float64, l1 float64) float64

//go:linkname Fn1230 github.com/goccy/spidermonkeywasm2go/p6.Fn1230
func Fn1230(m *base.Module, l0 float64, l1 float64) float64

//go:linkname Fn1318 github.com/goccy/spidermonkeywasm2go/p4.Fn1318
func Fn1318(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1335 github.com/goccy/spidermonkeywasm2go/p0.Fn1335
func Fn1335(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1336 github.com/goccy/spidermonkeywasm2go/p0.Fn1336
func Fn1336(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1337 github.com/goccy/spidermonkeywasm2go/p4.Fn1337
func Fn1337(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn1338 github.com/goccy/spidermonkeywasm2go/p5.Fn1338
func Fn1338(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1339 github.com/goccy/spidermonkeywasm2go/p5.Fn1339
func Fn1339(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1340 github.com/goccy/spidermonkeywasm2go/p4.Fn1340
func Fn1340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn1341 github.com/goccy/spidermonkeywasm2go/p2.Fn1341
func Fn1341(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1345 github.com/goccy/spidermonkeywasm2go/p3.Fn1345
func Fn1345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn1351 github.com/goccy/spidermonkeywasm2go/p6.Fn1351
func Fn1351(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn1352 github.com/goccy/spidermonkeywasm2go/p6.Fn1352
func Fn1352(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1395 github.com/goccy/spidermonkeywasm2go/p6.Fn1395
func Fn1395(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1396 github.com/goccy/spidermonkeywasm2go/p6.Fn1396
func Fn1396(m *base.Module, l0 int32) int32

//go:linkname Fn1425 github.com/goccy/spidermonkeywasm2go/p6.Fn1425
func Fn1425(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1426 github.com/goccy/spidermonkeywasm2go/p6.Fn1426
func Fn1426(m *base.Module, l0 int32) int32

//go:linkname Fn1445 github.com/goccy/spidermonkeywasm2go/p7.Fn1445
func Fn1445(m *base.Module, l0 int32) int32

//go:linkname Fn1451 github.com/goccy/spidermonkeywasm2go/p0.Fn1451
func Fn1451(m *base.Module, l0 int32) int32

//go:linkname Fn1461 github.com/goccy/spidermonkeywasm2go/p7.Fn1461
func Fn1461(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1473 github.com/goccy/spidermonkeywasm2go/p0.Fn1473
func Fn1473(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1480 github.com/goccy/spidermonkeywasm2go/p0.Fn1480
func Fn1480(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn1497 github.com/goccy/spidermonkeywasm2go/p5.Fn1497
func Fn1497(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1498 github.com/goccy/spidermonkeywasm2go/p6.Fn1498
func Fn1498(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn1500 github.com/goccy/spidermonkeywasm2go/p6.Fn1500
func Fn1500(m *base.Module, l0 int32)

//go:linkname Fn1501 github.com/goccy/spidermonkeywasm2go/p5.Fn1501
func Fn1501(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1502 github.com/goccy/spidermonkeywasm2go/p6.Fn1502
func Fn1502(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1504 github.com/goccy/spidermonkeywasm2go/p5.Fn1504
func Fn1504(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn1509 github.com/goccy/spidermonkeywasm2go/p0.Fn1509
func Fn1509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1510 github.com/goccy/spidermonkeywasm2go/p0.Fn1510
func Fn1510(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn1525 github.com/goccy/spidermonkeywasm2go/p7.Fn1525
func Fn1525(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1530 github.com/goccy/spidermonkeywasm2go/p7.Fn1530
func Fn1530(m *base.Module, l0 int32)

//go:linkname Fn1531 github.com/goccy/spidermonkeywasm2go/p6.Fn1531
func Fn1531(m *base.Module, l0 int32) int32

//go:linkname Fn1536 github.com/goccy/spidermonkeywasm2go/p0.Fn1536
func Fn1536(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn1538 github.com/goccy/spidermonkeywasm2go/p7.Fn1538
func Fn1538(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1550 github.com/goccy/spidermonkeywasm2go/p5.Fn1550
func Fn1550(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn1552 github.com/goccy/spidermonkeywasm2go/p5.Fn1552
func Fn1552(m *base.Module, l0 float64, l1 float64, l2 float64) float64

//go:linkname Fn1554 github.com/goccy/spidermonkeywasm2go/p5.Fn1554
func Fn1554(m *base.Module, l0 int32, l1 float64)

//go:linkname Fn1558 github.com/goccy/spidermonkeywasm2go/p6.Fn1558
func Fn1558(m *base.Module, l0 int32, l1 float64) float64

//go:linkname Fn1661 github.com/goccy/spidermonkeywasm2go/p4.Fn1661
func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1662 github.com/goccy/spidermonkeywasm2go/p0.Fn1662
func Fn1662(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1669 github.com/goccy/spidermonkeywasm2go/p7.Fn1669
func Fn1669(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1685 github.com/goccy/spidermonkeywasm2go/p7.Fn1685
func Fn1685(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1695 github.com/goccy/spidermonkeywasm2go/p6.Fn1695
func Fn1695(m *base.Module, l0 int32, l1 int32) float64

//go:linkname Fn1697 github.com/goccy/spidermonkeywasm2go/p5.Fn1697
func Fn1697(m *base.Module, l0 int32, l1 int32) float64

//go:linkname Fn1699 github.com/goccy/spidermonkeywasm2go/p7.Fn1699
func Fn1699(m *base.Module, l0 int32) float64

//go:linkname Fn1700 github.com/goccy/spidermonkeywasm2go/p7.Fn1700
func Fn1700(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1702 github.com/goccy/spidermonkeywasm2go/p0.Fn1702
func Fn1702(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1705 github.com/goccy/spidermonkeywasm2go/p0.Fn1705
func Fn1705(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1802 github.com/goccy/spidermonkeywasm2go/p7.Fn1802
func Fn1802(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1804 github.com/goccy/spidermonkeywasm2go/p7.Fn1804
func Fn1804(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1847 github.com/goccy/spidermonkeywasm2go/p7.Fn1847
func Fn1847(m *base.Module, l0 int32) int32

//go:linkname Fn1848 github.com/goccy/spidermonkeywasm2go/p6.Fn1848
func Fn1848(m *base.Module, l0 int32) int32

//go:linkname Fn1849 github.com/goccy/spidermonkeywasm2go/p6.Fn1849
func Fn1849(m *base.Module, l0 int32) int32

//go:linkname Fn1891 github.com/goccy/spidermonkeywasm2go/p0.Fn1891
func Fn1891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn1912 github.com/goccy/spidermonkeywasm2go/p3.Fn1912
func Fn1912(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1927 github.com/goccy/spidermonkeywasm2go/p7.Fn1927
func Fn1927(m *base.Module, l0 int32) int32

//go:linkname Fn1933 github.com/goccy/spidermonkeywasm2go/p7.Fn1933
func Fn1933(m *base.Module, l0 int32) int32

//go:linkname Fn1934 github.com/goccy/spidermonkeywasm2go/p7.Fn1934
func Fn1934(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn1977 github.com/goccy/spidermonkeywasm2go/p0.Fn1977
func Fn1977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1984 github.com/goccy/spidermonkeywasm2go/p0.Fn1984
func Fn1984(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2005 github.com/goccy/spidermonkeywasm2go/p0.Fn2005
func Fn2005(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2017 github.com/goccy/spidermonkeywasm2go/p0.Fn2017
func Fn2017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2018 github.com/goccy/spidermonkeywasm2go/p0.Fn2018
func Fn2018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2021 github.com/goccy/spidermonkeywasm2go/p0.Fn2021
func Fn2021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2033 github.com/goccy/spidermonkeywasm2go/p0.Fn2033
func Fn2033(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2036 github.com/goccy/spidermonkeywasm2go/p6.Fn2036
func Fn2036(m *base.Module, l0 int32, l1 float64)

//go:linkname Fn2037 github.com/goccy/spidermonkeywasm2go/p0.Fn2037
func Fn2037(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2038 github.com/goccy/spidermonkeywasm2go/p5.Fn2038
func Fn2038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn2039 github.com/goccy/spidermonkeywasm2go/p7.Fn2039
func Fn2039(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn2102 github.com/goccy/spidermonkeywasm2go/p0.Fn2102
func Fn2102(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2117 github.com/goccy/spidermonkeywasm2go/p6.Fn2117
func Fn2117(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2122 github.com/goccy/spidermonkeywasm2go/p0.Fn2122
func Fn2122(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2126 github.com/goccy/spidermonkeywasm2go/p7.Fn2126
func Fn2126(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2170 github.com/goccy/spidermonkeywasm2go/p4.Fn2170
func Fn2170(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn2182 github.com/goccy/spidermonkeywasm2go/p6.Fn2182
func Fn2182(m *base.Module, l0 int32)

//go:linkname Fn2241 github.com/goccy/spidermonkeywasm2go/p0.Fn2241
func Fn2241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname Fn2256 github.com/goccy/spidermonkeywasm2go/p5.Fn2256
func Fn2256(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2257 github.com/goccy/spidermonkeywasm2go/p4.Fn2257
func Fn2257(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2258 github.com/goccy/spidermonkeywasm2go/p5.Fn2258
func Fn2258(m *base.Module, l0 int32)

//go:linkname Fn2328 github.com/goccy/spidermonkeywasm2go/p6.Fn2328
func Fn2328(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2338 github.com/goccy/spidermonkeywasm2go/p6.Fn2338
func Fn2338(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2339 github.com/goccy/spidermonkeywasm2go/p5.Fn2339
func Fn2339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2340 github.com/goccy/spidermonkeywasm2go/p7.Fn2340
func Fn2340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2342 github.com/goccy/spidermonkeywasm2go/p0.Fn2342
func Fn2342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn2344 github.com/goccy/spidermonkeywasm2go/p0.Fn2344
func Fn2344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn2347 github.com/goccy/spidermonkeywasm2go/p6.Fn2347
func Fn2347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn2357 github.com/goccy/spidermonkeywasm2go/p0.Fn2357
func Fn2357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2359 github.com/goccy/spidermonkeywasm2go/p7.Fn2359
func Fn2359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn2362 github.com/goccy/spidermonkeywasm2go/p0.Fn2362
func Fn2362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2363 github.com/goccy/spidermonkeywasm2go/p6.Fn2363
func Fn2363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn2368 github.com/goccy/spidermonkeywasm2go/p0.Fn2368
func Fn2368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2386 github.com/goccy/spidermonkeywasm2go/p5.Fn2386
func Fn2386(m *base.Module, l0 int32)

//go:linkname Fn2387 github.com/goccy/spidermonkeywasm2go/p7.Fn2387
func Fn2387(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2438 github.com/goccy/spidermonkeywasm2go/p6.Fn2438
func Fn2438(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2439 github.com/goccy/spidermonkeywasm2go/p6.Fn2439
func Fn2439(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2443 github.com/goccy/spidermonkeywasm2go/p4.Fn2443
func Fn2443(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn2491 github.com/goccy/spidermonkeywasm2go/p0.Fn2491
func Fn2491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2509 github.com/goccy/spidermonkeywasm2go/p0.Fn2509
func Fn2509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn2512 github.com/goccy/spidermonkeywasm2go/p6.Fn2512
func Fn2512(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn2518 github.com/goccy/spidermonkeywasm2go/p4.Fn2518
func Fn2518(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2520 github.com/goccy/spidermonkeywasm2go/p6.Fn2520
func Fn2520(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn2528 github.com/goccy/spidermonkeywasm2go/p4.Fn2528
func Fn2528(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn2541 github.com/goccy/spidermonkeywasm2go/p2.Fn2541
func Fn2541(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2547 github.com/goccy/spidermonkeywasm2go/p5.Fn2547
func Fn2547(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn2567 github.com/goccy/spidermonkeywasm2go/p0.Fn2567
func Fn2567(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2571 github.com/goccy/spidermonkeywasm2go/p6.Fn2571
func Fn2571(m *base.Module, l0 int32)

//go:linkname Fn2574 github.com/goccy/spidermonkeywasm2go/p0.Fn2574
func Fn2574(m *base.Module, l0 int32) int32

//go:linkname Fn2580 github.com/goccy/spidermonkeywasm2go/p7.Fn2580
func Fn2580(m *base.Module, l0 int32)

//go:linkname Fn2583 github.com/goccy/spidermonkeywasm2go/p5.Fn2583
func Fn2583(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2585 github.com/goccy/spidermonkeywasm2go/p0.Fn2585
func Fn2585(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2587 github.com/goccy/spidermonkeywasm2go/p0.Fn2587
func Fn2587(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2590 github.com/goccy/spidermonkeywasm2go/p0.Fn2590
func Fn2590(m *base.Module, l0 int32)

//go:linkname Fn2595 github.com/goccy/spidermonkeywasm2go/p0.Fn2595
func Fn2595(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2596 github.com/goccy/spidermonkeywasm2go/p0.Fn2596
func Fn2596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2603 github.com/goccy/spidermonkeywasm2go/p5.Fn2603
func Fn2603(m *base.Module, l0 int32)

//go:linkname Fn2604 github.com/goccy/spidermonkeywasm2go/p5.Fn2604
func Fn2604(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2610 github.com/goccy/spidermonkeywasm2go/p0.Fn2610
func Fn2610(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2611 github.com/goccy/spidermonkeywasm2go/p0.Fn2611
func Fn2611(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2614 github.com/goccy/spidermonkeywasm2go/p0.Fn2614
func Fn2614(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2616 github.com/goccy/spidermonkeywasm2go/p0.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2617 github.com/goccy/spidermonkeywasm2go/p0.Fn2617
func Fn2617(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2619 github.com/goccy/spidermonkeywasm2go/p3.Fn2619
func Fn2619(m *base.Module, l0 int32)

//go:linkname Fn2621 github.com/goccy/spidermonkeywasm2go/p0.Fn2621
func Fn2621(m *base.Module, l0 int32)

//go:linkname Fn2622 github.com/goccy/spidermonkeywasm2go/p0.Fn2622
func Fn2622(m *base.Module, l0 int32)

//go:linkname Fn2627 github.com/goccy/spidermonkeywasm2go/p6.Fn2627
func Fn2627(m *base.Module, l0 int32) int32

//go:linkname Fn2633 github.com/goccy/spidermonkeywasm2go/p0.Fn2633
func Fn2633(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2636 github.com/goccy/spidermonkeywasm2go/p4.Fn2636
func Fn2636(m *base.Module, l0 int32)

//go:linkname Fn2643 github.com/goccy/spidermonkeywasm2go/p6.Fn2643
func Fn2643(m *base.Module, l0 int32) int32

//go:linkname Fn2644 github.com/goccy/spidermonkeywasm2go/p0.Fn2644
func Fn2644(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2653 github.com/goccy/spidermonkeywasm2go/p0.Fn2653
func Fn2653(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2655 github.com/goccy/spidermonkeywasm2go/p0.Fn2655
func Fn2655(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2675 github.com/goccy/spidermonkeywasm2go/p6.Fn2675
func Fn2675(m *base.Module, l0 int32)

//go:linkname Fn2676 github.com/goccy/spidermonkeywasm2go/p0.Fn2676
func Fn2676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn2677 github.com/goccy/spidermonkeywasm2go/p7.Fn2677
func Fn2677(m *base.Module, l0 int32)

//go:linkname Fn2678 github.com/goccy/spidermonkeywasm2go/p0.Fn2678
func Fn2678(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2679 github.com/goccy/spidermonkeywasm2go/p0.Fn2679
func Fn2679(m *base.Module, l0 int32) int32

//go:linkname Fn2680 github.com/goccy/spidermonkeywasm2go/p0.Fn2680
func Fn2680(m *base.Module, l0 int32) int32

//go:linkname Fn2683 github.com/goccy/spidermonkeywasm2go/p0.Fn2683
func Fn2683(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2684 github.com/goccy/spidermonkeywasm2go/p0.Fn2684
func Fn2684(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2685 github.com/goccy/spidermonkeywasm2go/p0.Fn2685
func Fn2685(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2688 github.com/goccy/spidermonkeywasm2go/p7.Fn2688
func Fn2688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2689 github.com/goccy/spidermonkeywasm2go/p3.Fn2689
func Fn2689(m *base.Module, l0 int32) int32

//go:linkname Fn2690 github.com/goccy/spidermonkeywasm2go/p2.Fn2690
func Fn2690(m *base.Module, l0 int32) int32

//go:linkname Fn2691 github.com/goccy/spidermonkeywasm2go/p6.Fn2691
func Fn2691(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn2692 github.com/goccy/spidermonkeywasm2go/p3.Fn2692
func Fn2692(m *base.Module, l0 int32) int32

//go:linkname Fn2693 github.com/goccy/spidermonkeywasm2go/p2.Fn2693
func Fn2693(m *base.Module, l0 int32) int32

//go:linkname Fn2751 github.com/goccy/spidermonkeywasm2go/p7.Fn2751
func Fn2751(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn2753 github.com/goccy/spidermonkeywasm2go/p0.Fn2753
func Fn2753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn2760 github.com/goccy/spidermonkeywasm2go/p0.Fn2760
func Fn2760(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2765 github.com/goccy/spidermonkeywasm2go/p0.Fn2765
func Fn2765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn2766 github.com/goccy/spidermonkeywasm2go/p0.Fn2766
func Fn2766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn2775 github.com/goccy/spidermonkeywasm2go/p4.Fn2775
func Fn2775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn2776 github.com/goccy/spidermonkeywasm2go/p4.Fn2776
func Fn2776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2785 github.com/goccy/spidermonkeywasm2go/p0.Fn2785
func Fn2785(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2787 github.com/goccy/spidermonkeywasm2go/p0.Fn2787
func Fn2787(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2788 github.com/goccy/spidermonkeywasm2go/p0.Fn2788
func Fn2788(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2797 github.com/goccy/spidermonkeywasm2go/p4.Fn2797
func Fn2797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2798 github.com/goccy/spidermonkeywasm2go/p6.Fn2798
func Fn2798(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2799 github.com/goccy/spidermonkeywasm2go/p0.Fn2799
func Fn2799(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2807 github.com/goccy/spidermonkeywasm2go/p6.Fn2807
func Fn2807(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2808 github.com/goccy/spidermonkeywasm2go/p7.Fn2808
func Fn2808(m *base.Module, l0 int32)

//go:linkname Fn2896 github.com/goccy/spidermonkeywasm2go/p0.Fn2896
func Fn2896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn2900 github.com/goccy/spidermonkeywasm2go/p5.Fn2900
func Fn2900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn2901 github.com/goccy/spidermonkeywasm2go/p5.Fn2901
func Fn2901(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn2915 github.com/goccy/spidermonkeywasm2go/p0.Fn2915
func Fn2915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn2921 github.com/goccy/spidermonkeywasm2go/p0.Fn2921
func Fn2921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2948 github.com/goccy/spidermonkeywasm2go/p6.Fn2948
func Fn2948(m *base.Module, l0 int32) int32

//go:linkname Fn2974 github.com/goccy/spidermonkeywasm2go/p0.Fn2974
func Fn2974(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2976 github.com/goccy/spidermonkeywasm2go/p0.Fn2976
func Fn2976(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2977 github.com/goccy/spidermonkeywasm2go/p0.Fn2977
func Fn2977(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2979 github.com/goccy/spidermonkeywasm2go/p4.Fn2979
func Fn2979(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2980 github.com/goccy/spidermonkeywasm2go/p0.Fn2980
func Fn2980(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2992 github.com/goccy/spidermonkeywasm2go/p0.Fn2992
func Fn2992(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3038 github.com/goccy/spidermonkeywasm2go/p6.Fn3038
func Fn3038(m *base.Module, l0 int32)

//go:linkname Fn3040 github.com/goccy/spidermonkeywasm2go/p5.Fn3040
func Fn3040(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn3044 github.com/goccy/spidermonkeywasm2go/p6.Fn3044
func Fn3044(m *base.Module, l0 int32) int32

//go:linkname Fn3079 github.com/goccy/spidermonkeywasm2go/p0.Fn3079
func Fn3079(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3080 github.com/goccy/spidermonkeywasm2go/p0.Fn3080
func Fn3080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3081 github.com/goccy/spidermonkeywasm2go/p7.Fn3081
func Fn3081(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn3085 github.com/goccy/spidermonkeywasm2go/p6.Fn3085
func Fn3085(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3194 github.com/goccy/spidermonkeywasm2go/p2.Fn3194
func Fn3194(m *base.Module, l0 int32) int32

//go:linkname Fn3196 github.com/goccy/spidermonkeywasm2go/p2.Fn3196
func Fn3196(m *base.Module, l0 int32)

//go:linkname Fn3197 github.com/goccy/spidermonkeywasm2go/p7.Fn3197
func Fn3197(m *base.Module, l0 int32)

//go:linkname Fn3198 github.com/goccy/spidermonkeywasm2go/p0.Fn3198
func Fn3198(m *base.Module, l0 int32) int32

//go:linkname Fn3201 github.com/goccy/spidermonkeywasm2go/p7.Fn3201
func Fn3201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3204 github.com/goccy/spidermonkeywasm2go/p5.Fn3204
func Fn3204(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn3211 github.com/goccy/spidermonkeywasm2go/p0.Fn3211
func Fn3211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn3224 github.com/goccy/spidermonkeywasm2go/p6.Fn3224
func Fn3224(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn3226 github.com/goccy/spidermonkeywasm2go/p7.Fn3226
func Fn3226(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn3228 github.com/goccy/spidermonkeywasm2go/p0.Fn3228
func Fn3228(m *base.Module, l0 int32) int32

//go:linkname Fn3239 github.com/goccy/spidermonkeywasm2go/p5.Fn3239
func Fn3239(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3257 github.com/goccy/spidermonkeywasm2go/p6.Fn3257
func Fn3257(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3258 github.com/goccy/spidermonkeywasm2go/p4.Fn3258
func Fn3258(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3273 github.com/goccy/spidermonkeywasm2go/p0.Fn3273
func Fn3273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3284 github.com/goccy/spidermonkeywasm2go/p0.Fn3284
func Fn3284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn3301 github.com/goccy/spidermonkeywasm2go/p5.Fn3301
func Fn3301(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn3505 github.com/goccy/spidermonkeywasm2go/p7.Fn3505
func Fn3505(m *base.Module, l0 float64) int32

//go:linkname Fn3507 github.com/goccy/spidermonkeywasm2go/p7.Fn3507
func Fn3507(m *base.Module, l0 float64) int32

//go:linkname Fn3525 github.com/goccy/spidermonkeywasm2go/p7.Fn3525
func Fn3525(m *base.Module, l0 int32)

//go:linkname Fn3537 github.com/goccy/spidermonkeywasm2go/p7.Fn3537
func Fn3537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3541 github.com/goccy/spidermonkeywasm2go/p7.Fn3541
func Fn3541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3543 github.com/goccy/spidermonkeywasm2go/p7.Fn3543
func Fn3543(m *base.Module, l0 int32) int32

//go:linkname Fn3568 github.com/goccy/spidermonkeywasm2go/p2.Fn3568
func Fn3568(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3569 github.com/goccy/spidermonkeywasm2go/p0.Fn3569
func Fn3569(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3571 github.com/goccy/spidermonkeywasm2go/p6.Fn3571
func Fn3571(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3574 github.com/goccy/spidermonkeywasm2go/p7.Fn3574
func Fn3574(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3575 github.com/goccy/spidermonkeywasm2go/p7.Fn3575
func Fn3575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3577 github.com/goccy/spidermonkeywasm2go/p5.Fn3577
func Fn3577(m *base.Module, l0 int32) int32

//go:linkname Fn3578 github.com/goccy/spidermonkeywasm2go/p7.Fn3578
func Fn3578(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3582 github.com/goccy/spidermonkeywasm2go/p0.Fn3582
func Fn3582(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3585 github.com/goccy/spidermonkeywasm2go/p0.Fn3585
func Fn3585(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3586 github.com/goccy/spidermonkeywasm2go/p0.Fn3586
func Fn3586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3596 github.com/goccy/spidermonkeywasm2go/p0.Fn3596
func Fn3596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3608 github.com/goccy/spidermonkeywasm2go/p6.Fn3608
func Fn3608(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3610 github.com/goccy/spidermonkeywasm2go/p0.Fn3610
func Fn3610(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3614 github.com/goccy/spidermonkeywasm2go/p6.Fn3614
func Fn3614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn3618 github.com/goccy/spidermonkeywasm2go/p6.Fn3618
func Fn3618(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3620 github.com/goccy/spidermonkeywasm2go/p5.Fn3620
func Fn3620(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3621 github.com/goccy/spidermonkeywasm2go/p6.Fn3621
func Fn3621(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3622 github.com/goccy/spidermonkeywasm2go/p5.Fn3622
func Fn3622(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3625 github.com/goccy/spidermonkeywasm2go/p4.Fn3625
func Fn3625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3628 github.com/goccy/spidermonkeywasm2go/p7.Fn3628
func Fn3628(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3629 github.com/goccy/spidermonkeywasm2go/p7.Fn3629
func Fn3629(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3630 github.com/goccy/spidermonkeywasm2go/p6.Fn3630
func Fn3630(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3631 github.com/goccy/spidermonkeywasm2go/p6.Fn3631
func Fn3631(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn3632 github.com/goccy/spidermonkeywasm2go/p7.Fn3632
func Fn3632(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3633 github.com/goccy/spidermonkeywasm2go/p7.Fn3633
func Fn3633(m *base.Module, l0 int32, l1 float64) int32

//go:linkname Fn3638 github.com/goccy/spidermonkeywasm2go/p4.Fn3638
func Fn3638(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3639 github.com/goccy/spidermonkeywasm2go/p5.Fn3639
func Fn3639(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3640 github.com/goccy/spidermonkeywasm2go/p5.Fn3640
func Fn3640(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3641 github.com/goccy/spidermonkeywasm2go/p7.Fn3641
func Fn3641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn3642 github.com/goccy/spidermonkeywasm2go/p7.Fn3642
func Fn3642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn3643 github.com/goccy/spidermonkeywasm2go/p7.Fn3643
func Fn3643(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3644 github.com/goccy/spidermonkeywasm2go/p3.Fn3644
func Fn3644(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3648 github.com/goccy/spidermonkeywasm2go/p7.Fn3648
func Fn3648(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3649 github.com/goccy/spidermonkeywasm2go/p7.Fn3649
func Fn3649(m *base.Module, l0 int32) int32

//go:linkname Fn3688 github.com/goccy/spidermonkeywasm2go/p3.Fn3688
func Fn3688(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3697 github.com/goccy/spidermonkeywasm2go/p0.Fn3697
func Fn3697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn3698 github.com/goccy/spidermonkeywasm2go/p0.Fn3698
func Fn3698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn3755 github.com/goccy/spidermonkeywasm2go/p0.Fn3755
func Fn3755(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3768 github.com/goccy/spidermonkeywasm2go/p6.Fn3768
func Fn3768(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3782 github.com/goccy/spidermonkeywasm2go/p4.Fn3782
func Fn3782(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3800 github.com/goccy/spidermonkeywasm2go/p0.Fn3800
func Fn3800(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3801 github.com/goccy/spidermonkeywasm2go/p0.Fn3801
func Fn3801(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3802 github.com/goccy/spidermonkeywasm2go/p0.Fn3802
func Fn3802(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3803 github.com/goccy/spidermonkeywasm2go/p0.Fn3803
func Fn3803(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3804 github.com/goccy/spidermonkeywasm2go/p0.Fn3804
func Fn3804(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3805 github.com/goccy/spidermonkeywasm2go/p0.Fn3805
func Fn3805(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3806 github.com/goccy/spidermonkeywasm2go/p0.Fn3806
func Fn3806(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3807 github.com/goccy/spidermonkeywasm2go/p0.Fn3807
func Fn3807(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3808 github.com/goccy/spidermonkeywasm2go/p0.Fn3808
func Fn3808(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3809 github.com/goccy/spidermonkeywasm2go/p0.Fn3809
func Fn3809(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3810 github.com/goccy/spidermonkeywasm2go/p0.Fn3810
func Fn3810(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3811 github.com/goccy/spidermonkeywasm2go/p0.Fn3811
func Fn3811(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3812 github.com/goccy/spidermonkeywasm2go/p7.Fn3812
func Fn3812(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3813 github.com/goccy/spidermonkeywasm2go/p7.Fn3813
func Fn3813(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3814 github.com/goccy/spidermonkeywasm2go/p7.Fn3814
func Fn3814(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3815 github.com/goccy/spidermonkeywasm2go/p7.Fn3815
func Fn3815(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3816 github.com/goccy/spidermonkeywasm2go/p7.Fn3816
func Fn3816(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3817 github.com/goccy/spidermonkeywasm2go/p7.Fn3817
func Fn3817(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3818 github.com/goccy/spidermonkeywasm2go/p7.Fn3818
func Fn3818(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3819 github.com/goccy/spidermonkeywasm2go/p7.Fn3819
func Fn3819(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3820 github.com/goccy/spidermonkeywasm2go/p7.Fn3820
func Fn3820(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3821 github.com/goccy/spidermonkeywasm2go/p7.Fn3821
func Fn3821(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3822 github.com/goccy/spidermonkeywasm2go/p7.Fn3822
func Fn3822(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3823 github.com/goccy/spidermonkeywasm2go/p7.Fn3823
func Fn3823(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3824 github.com/goccy/spidermonkeywasm2go/p7.Fn3824
func Fn3824(m *base.Module, l0 int32) int32

//go:linkname Fn3825 github.com/goccy/spidermonkeywasm2go/p7.Fn3825
func Fn3825(m *base.Module, l0 int32) int32

//go:linkname Fn3826 github.com/goccy/spidermonkeywasm2go/p7.Fn3826
func Fn3826(m *base.Module, l0 int32) int32

//go:linkname Fn3827 github.com/goccy/spidermonkeywasm2go/p7.Fn3827
func Fn3827(m *base.Module, l0 int32) int32

//go:linkname Fn3828 github.com/goccy/spidermonkeywasm2go/p7.Fn3828
func Fn3828(m *base.Module, l0 int32) int32

//go:linkname Fn3829 github.com/goccy/spidermonkeywasm2go/p7.Fn3829
func Fn3829(m *base.Module, l0 int32) int32

//go:linkname Fn3830 github.com/goccy/spidermonkeywasm2go/p7.Fn3830
func Fn3830(m *base.Module, l0 int32) int32

//go:linkname Fn3831 github.com/goccy/spidermonkeywasm2go/p7.Fn3831
func Fn3831(m *base.Module, l0 int32) int32

//go:linkname Fn3832 github.com/goccy/spidermonkeywasm2go/p7.Fn3832
func Fn3832(m *base.Module, l0 int32) int32

//go:linkname Fn3833 github.com/goccy/spidermonkeywasm2go/p7.Fn3833
func Fn3833(m *base.Module, l0 int32) int32

//go:linkname Fn3834 github.com/goccy/spidermonkeywasm2go/p7.Fn3834
func Fn3834(m *base.Module, l0 int32) int32

//go:linkname Fn3835 github.com/goccy/spidermonkeywasm2go/p7.Fn3835
func Fn3835(m *base.Module, l0 int32) int32

//go:linkname Fn3836 github.com/goccy/spidermonkeywasm2go/p7.Fn3836
func Fn3836(m *base.Module, l0 int32) int32

//go:linkname Fn3837 github.com/goccy/spidermonkeywasm2go/p7.Fn3837
func Fn3837(m *base.Module, l0 int32) int32

//go:linkname Fn3838 github.com/goccy/spidermonkeywasm2go/p7.Fn3838
func Fn3838(m *base.Module, l0 int32) int32

//go:linkname Fn3839 github.com/goccy/spidermonkeywasm2go/p7.Fn3839
func Fn3839(m *base.Module, l0 int32) int32

//go:linkname Fn3840 github.com/goccy/spidermonkeywasm2go/p7.Fn3840
func Fn3840(m *base.Module, l0 int32) int32

//go:linkname Fn3841 github.com/goccy/spidermonkeywasm2go/p7.Fn3841
func Fn3841(m *base.Module, l0 int32) int32

//go:linkname Fn3842 github.com/goccy/spidermonkeywasm2go/p7.Fn3842
func Fn3842(m *base.Module, l0 int32) int32

//go:linkname Fn3843 github.com/goccy/spidermonkeywasm2go/p7.Fn3843
func Fn3843(m *base.Module, l0 int32) int32

//go:linkname Fn3844 github.com/goccy/spidermonkeywasm2go/p7.Fn3844
func Fn3844(m *base.Module, l0 int32) int32

//go:linkname Fn3845 github.com/goccy/spidermonkeywasm2go/p7.Fn3845
func Fn3845(m *base.Module, l0 int32) int32

//go:linkname Fn3846 github.com/goccy/spidermonkeywasm2go/p7.Fn3846
func Fn3846(m *base.Module, l0 int32) int32

//go:linkname Fn3847 github.com/goccy/spidermonkeywasm2go/p7.Fn3847
func Fn3847(m *base.Module, l0 int32) int32

//go:linkname Fn3889 github.com/goccy/spidermonkeywasm2go/p0.Fn3889
func Fn3889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3890 github.com/goccy/spidermonkeywasm2go/p2.Fn3890
func Fn3890(m *base.Module, l0 int32) int32

//go:linkname Fn3912 github.com/goccy/spidermonkeywasm2go/p5.Fn3912
func Fn3912(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3914 github.com/goccy/spidermonkeywasm2go/p5.Fn3914
func Fn3914(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3916 github.com/goccy/spidermonkeywasm2go/p5.Fn3916
func Fn3916(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3918 github.com/goccy/spidermonkeywasm2go/p5.Fn3918
func Fn3918(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3920 github.com/goccy/spidermonkeywasm2go/p5.Fn3920
func Fn3920(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3922 github.com/goccy/spidermonkeywasm2go/p5.Fn3922
func Fn3922(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3924 github.com/goccy/spidermonkeywasm2go/p5.Fn3924
func Fn3924(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3926 github.com/goccy/spidermonkeywasm2go/p5.Fn3926
func Fn3926(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3928 github.com/goccy/spidermonkeywasm2go/p5.Fn3928
func Fn3928(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3930 github.com/goccy/spidermonkeywasm2go/p5.Fn3930
func Fn3930(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3932 github.com/goccy/spidermonkeywasm2go/p5.Fn3932
func Fn3932(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3934 github.com/goccy/spidermonkeywasm2go/p5.Fn3934
func Fn3934(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3942 github.com/goccy/spidermonkeywasm2go/p0.Fn3942
func Fn3942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3945 github.com/goccy/spidermonkeywasm2go/p0.Fn3945
func Fn3945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3947 github.com/goccy/spidermonkeywasm2go/p0.Fn3947
func Fn3947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3949 github.com/goccy/spidermonkeywasm2go/p0.Fn3949
func Fn3949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3954 github.com/goccy/spidermonkeywasm2go/p0.Fn3954
func Fn3954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3956 github.com/goccy/spidermonkeywasm2go/p0.Fn3956
func Fn3956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3958 github.com/goccy/spidermonkeywasm2go/p0.Fn3958
func Fn3958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3963 github.com/goccy/spidermonkeywasm2go/p0.Fn3963
func Fn3963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3983 github.com/goccy/spidermonkeywasm2go/p7.Fn3983
func Fn3983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3986 github.com/goccy/spidermonkeywasm2go/p7.Fn3986
func Fn3986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3989 github.com/goccy/spidermonkeywasm2go/p7.Fn3989
func Fn3989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3992 github.com/goccy/spidermonkeywasm2go/p3.Fn3992
func Fn3992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3993 github.com/goccy/spidermonkeywasm2go/p5.Fn3993
func Fn3993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3994 github.com/goccy/spidermonkeywasm2go/p3.Fn3994
func Fn3994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3995 github.com/goccy/spidermonkeywasm2go/p5.Fn3995
func Fn3995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3996 github.com/goccy/spidermonkeywasm2go/p3.Fn3996
func Fn3996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3997 github.com/goccy/spidermonkeywasm2go/p5.Fn3997
func Fn3997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3998 github.com/goccy/spidermonkeywasm2go/p7.Fn3998
func Fn3998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn4001 github.com/goccy/spidermonkeywasm2go/p2.Fn4001
func Fn4001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn4002 github.com/goccy/spidermonkeywasm2go/p5.Fn4002
func Fn4002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn4072 github.com/goccy/spidermonkeywasm2go/p4.Fn4072
func Fn4072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn4073 github.com/goccy/spidermonkeywasm2go/p4.Fn4073
func Fn4073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn4151 github.com/goccy/spidermonkeywasm2go/p6.Fn4151
func Fn4151(m *base.Module, l0 int32) int32

//go:linkname Fn4152 github.com/goccy/spidermonkeywasm2go/p2.Fn4152
func Fn4152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn4153 github.com/goccy/spidermonkeywasm2go/p3.Fn4153
func Fn4153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn4154 github.com/goccy/spidermonkeywasm2go/p2.Fn4154
func Fn4154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn4155 github.com/goccy/spidermonkeywasm2go/p2.Fn4155
func Fn4155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn4175 github.com/goccy/spidermonkeywasm2go/p0.Fn4175
func Fn4175(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4232 github.com/goccy/spidermonkeywasm2go/p7.Fn4232
func Fn4232(m *base.Module, l0 int32)

//go:linkname Fn4233 github.com/goccy/spidermonkeywasm2go/p7.Fn4233
func Fn4233(m *base.Module, l0 int32)

//go:linkname Fn4263 github.com/goccy/spidermonkeywasm2go/p7.Fn4263
func Fn4263(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn4274 github.com/goccy/spidermonkeywasm2go/p6.Fn4274
func Fn4274(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn4276 github.com/goccy/spidermonkeywasm2go/p2.Fn4276
func Fn4276(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4278 github.com/goccy/spidermonkeywasm2go/p5.Fn4278
func Fn4278(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4288 github.com/goccy/spidermonkeywasm2go/p3.Fn4288
func Fn4288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn4289 github.com/goccy/spidermonkeywasm2go/p4.Fn4289
func Fn4289(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) int32

//go:linkname Fn4290 github.com/goccy/spidermonkeywasm2go/p5.Fn4290
func Fn4290(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32

//go:linkname Fn4292 github.com/goccy/spidermonkeywasm2go/p4.Fn4292
func Fn4292(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn4299 github.com/goccy/spidermonkeywasm2go/p7.Fn4299
func Fn4299(m *base.Module, l0 int32, l1 float64)

//go:linkname Fn4300 github.com/goccy/spidermonkeywasm2go/p7.Fn4300
func Fn4300(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn4306 github.com/goccy/spidermonkeywasm2go/p5.Fn4306
func Fn4306(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn4307 github.com/goccy/spidermonkeywasm2go/p6.Fn4307
func Fn4307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn4308 github.com/goccy/spidermonkeywasm2go/p5.Fn4308
func Fn4308(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4309 github.com/goccy/spidermonkeywasm2go/p4.Fn4309
func Fn4309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn4310 github.com/goccy/spidermonkeywasm2go/p6.Fn4310
func Fn4310(m *base.Module, l0 int32) int32

//go:linkname Fn4311 github.com/goccy/spidermonkeywasm2go/p4.Fn4311
func Fn4311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn4312 github.com/goccy/spidermonkeywasm2go/p6.Fn4312
func Fn4312(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4334 github.com/goccy/spidermonkeywasm2go/p6.Fn4334
func Fn4334(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4335 github.com/goccy/spidermonkeywasm2go/p7.Fn4335
func Fn4335(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4455 github.com/goccy/spidermonkeywasm2go/p5.Fn4455
func Fn4455(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4579 github.com/goccy/spidermonkeywasm2go/p2.Fn4579
func Fn4579(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32, l4 int32) int32

//go:linkname Fn4580 github.com/goccy/spidermonkeywasm2go/p7.Fn4580
func Fn4580(m *base.Module, l0 int32) int32

//go:linkname Fn4585 github.com/goccy/spidermonkeywasm2go/p6.Fn4585
func Fn4585(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn4587 github.com/goccy/spidermonkeywasm2go/p4.Fn4587
func Fn4587(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32)

//go:linkname Fn4589 github.com/goccy/spidermonkeywasm2go/p3.Fn4589
func Fn4589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn4590 github.com/goccy/spidermonkeywasm2go/p6.Fn4590
func Fn4590(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn4594 github.com/goccy/spidermonkeywasm2go/p2.Fn4594
func Fn4594(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn4604 github.com/goccy/spidermonkeywasm2go/p4.Fn4604
func Fn4604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn4611 github.com/goccy/spidermonkeywasm2go/p6.Fn4611
func Fn4611(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4695 github.com/goccy/spidermonkeywasm2go/p5.Fn4695
func Fn4695(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn4703 github.com/goccy/spidermonkeywasm2go/p4.Fn4703
func Fn4703(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4705 github.com/goccy/spidermonkeywasm2go/p6.Fn4705
func Fn4705(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn4706 github.com/goccy/spidermonkeywasm2go/p3.Fn4706
func Fn4706(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn4715 github.com/goccy/spidermonkeywasm2go/p6.Fn4715
func Fn4715(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4718 github.com/goccy/spidermonkeywasm2go/p0.Fn4718
func Fn4718(m *base.Module, l0 int32)

//go:linkname Fn4735 github.com/goccy/spidermonkeywasm2go/p0.Fn4735
func Fn4735(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4738 github.com/goccy/spidermonkeywasm2go/p6.Fn4738
func Fn4738(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4753 github.com/goccy/spidermonkeywasm2go/p4.Fn4753
func Fn4753(m *base.Module, l0 int32)

//go:linkname Fn4755 github.com/goccy/spidermonkeywasm2go/p7.Fn4755
func Fn4755(m *base.Module, l0 int32)

//go:linkname Fn4756 github.com/goccy/spidermonkeywasm2go/p6.Fn4756
func Fn4756(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn4757 github.com/goccy/spidermonkeywasm2go/p7.Fn4757
func Fn4757(m *base.Module, l0 int32) int32

//go:linkname Fn4758 github.com/goccy/spidermonkeywasm2go/p7.Fn4758
func Fn4758(m *base.Module, l0 int32) int32

//go:linkname Fn4759 github.com/goccy/spidermonkeywasm2go/p7.Fn4759
func Fn4759(m *base.Module, l0 int32) int32

//go:linkname Fn4760 github.com/goccy/spidermonkeywasm2go/p7.Fn4760
func Fn4760(m *base.Module, l0 int32) int32

//go:linkname Fn4761 github.com/goccy/spidermonkeywasm2go/p7.Fn4761
func Fn4761(m *base.Module, l0 int32) int32

//go:linkname Fn4762 github.com/goccy/spidermonkeywasm2go/p7.Fn4762
func Fn4762(m *base.Module, l0 int32) int32

//go:linkname Fn4763 github.com/goccy/spidermonkeywasm2go/p7.Fn4763
func Fn4763(m *base.Module, l0 int32) int32

//go:linkname Fn5323 github.com/goccy/spidermonkeywasm2go/p5.Fn5323
func Fn5323(m *base.Module, l0 int32)

//go:linkname Fn5324 github.com/goccy/spidermonkeywasm2go/p0.Fn5324
func Fn5324(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn5369 github.com/goccy/spidermonkeywasm2go/p7.Fn5369
func Fn5369(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5389 github.com/goccy/spidermonkeywasm2go/p5.Fn5389
func Fn5389(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn5390 github.com/goccy/spidermonkeywasm2go/p5.Fn5390
func Fn5390(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn5396 github.com/goccy/spidermonkeywasm2go/p6.Fn5396
func Fn5396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn5404 github.com/goccy/spidermonkeywasm2go/p7.Fn5404
func Fn5404(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5405 github.com/goccy/spidermonkeywasm2go/p5.Fn5405
func Fn5405(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn5424 github.com/goccy/spidermonkeywasm2go/p6.Fn5424
func Fn5424(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5439 github.com/goccy/spidermonkeywasm2go/p6.Fn5439
func Fn5439(m *base.Module, l0 int32) int32

//go:linkname Fn5440 github.com/goccy/spidermonkeywasm2go/p7.Fn5440
func Fn5440(m *base.Module, l0 int32) int32

//go:linkname Fn5441 github.com/goccy/spidermonkeywasm2go/p5.Fn5441
func Fn5441(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5443 github.com/goccy/spidermonkeywasm2go/p6.Fn5443
func Fn5443(m *base.Module, l0 int32) int32

//go:linkname Fn5444 github.com/goccy/spidermonkeywasm2go/p6.Fn5444
func Fn5444(m *base.Module, l0 int32) int32

//go:linkname Fn5445 github.com/goccy/spidermonkeywasm2go/p6.Fn5445
func Fn5445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn5446 github.com/goccy/spidermonkeywasm2go/p6.Fn5446
func Fn5446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn5447 github.com/goccy/spidermonkeywasm2go/p5.Fn5447
func Fn5447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn5448 github.com/goccy/spidermonkeywasm2go/p5.Fn5448
func Fn5448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn5607 github.com/goccy/spidermonkeywasm2go/p5.Fn5607
func Fn5607(m *base.Module, l0 int32) int32

//go:linkname Fn5611 github.com/goccy/spidermonkeywasm2go/p0.Fn5611
func Fn5611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn5612 github.com/goccy/spidermonkeywasm2go/p0.Fn5612
func Fn5612(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5613 github.com/goccy/spidermonkeywasm2go/p6.Fn5613
func Fn5613(m *base.Module, l0 int32)

//go:linkname Fn5618 github.com/goccy/spidermonkeywasm2go/p5.Fn5618
func Fn5618(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5640 github.com/goccy/spidermonkeywasm2go/p6.Fn5640
func Fn5640(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5644 github.com/goccy/spidermonkeywasm2go/p3.Fn5644
func Fn5644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn5657 github.com/goccy/spidermonkeywasm2go/p5.Fn5657
func Fn5657(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5658 github.com/goccy/spidermonkeywasm2go/p0.Fn5658
func Fn5658(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5689 github.com/goccy/spidermonkeywasm2go/p6.Fn5689
func Fn5689(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5691 github.com/goccy/spidermonkeywasm2go/p6.Fn5691
func Fn5691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn5692 github.com/goccy/spidermonkeywasm2go/p7.Fn5692
func Fn5692(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5693 github.com/goccy/spidermonkeywasm2go/p7.Fn5693
func Fn5693(m *base.Module, l0 int32)

//go:linkname Fn5695 github.com/goccy/spidermonkeywasm2go/p5.Fn5695
func Fn5695(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn5699 github.com/goccy/spidermonkeywasm2go/p6.Fn5699
func Fn5699(m *base.Module, l0 int32)

//go:linkname Fn5703 github.com/goccy/spidermonkeywasm2go/p6.Fn5703
func Fn5703(m *base.Module, l0 int32)

//go:linkname Fn5706 github.com/goccy/spidermonkeywasm2go/p6.Fn5706
func Fn5706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn5708 github.com/goccy/spidermonkeywasm2go/p7.Fn5708
func Fn5708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn5727 github.com/goccy/spidermonkeywasm2go/p6.Fn5727
func Fn5727(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5730 github.com/goccy/spidermonkeywasm2go/p5.Fn5730
func Fn5730(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn5743 github.com/goccy/spidermonkeywasm2go/p7.Fn5743
func Fn5743(m *base.Module, l0 int32) int32

//go:linkname Fn5775 github.com/goccy/spidermonkeywasm2go/p7.Fn5775
func Fn5775(m *base.Module, l0 int32)

//go:linkname Fn5788 github.com/goccy/spidermonkeywasm2go/p6.Fn5788
func Fn5788(m *base.Module, l0 int32)

//go:linkname Fn5791 github.com/goccy/spidermonkeywasm2go/p6.Fn5791
func Fn5791(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5858 github.com/goccy/spidermonkeywasm2go/p6.Fn5858
func Fn5858(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5859 github.com/goccy/spidermonkeywasm2go/p6.Fn5859
func Fn5859(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5860 github.com/goccy/spidermonkeywasm2go/p6.Fn5860
func Fn5860(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5861 github.com/goccy/spidermonkeywasm2go/p6.Fn5861
func Fn5861(m *base.Module, l0 int32)

//go:linkname Fn5874 github.com/goccy/spidermonkeywasm2go/p7.Fn5874
func Fn5874(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn5885 github.com/goccy/spidermonkeywasm2go/p6.Fn5885
func Fn5885(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5888 github.com/goccy/spidermonkeywasm2go/p6.Fn5888
func Fn5888(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5889 github.com/goccy/spidermonkeywasm2go/p5.Fn5889
func Fn5889(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn5890 github.com/goccy/spidermonkeywasm2go/p5.Fn5890
func Fn5890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn5891 github.com/goccy/spidermonkeywasm2go/p5.Fn5891
func Fn5891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn5892 github.com/goccy/spidermonkeywasm2go/p2.Fn5892
func Fn5892(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5893 github.com/goccy/spidermonkeywasm2go/p5.Fn5893
func Fn5893(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5894 github.com/goccy/spidermonkeywasm2go/p5.Fn5894
func Fn5894(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5895 github.com/goccy/spidermonkeywasm2go/p5.Fn5895
func Fn5895(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5896 github.com/goccy/spidermonkeywasm2go/p5.Fn5896
func Fn5896(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5897 github.com/goccy/spidermonkeywasm2go/p5.Fn5897
func Fn5897(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5898 github.com/goccy/spidermonkeywasm2go/p6.Fn5898
func Fn5898(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5899 github.com/goccy/spidermonkeywasm2go/p5.Fn5899
func Fn5899(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5900 github.com/goccy/spidermonkeywasm2go/p5.Fn5900
func Fn5900(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5901 github.com/goccy/spidermonkeywasm2go/p5.Fn5901
func Fn5901(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5903 github.com/goccy/spidermonkeywasm2go/p2.Fn5903
func Fn5903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn5904 github.com/goccy/spidermonkeywasm2go/p6.Fn5904
func Fn5904(m *base.Module, l0 int32)

//go:linkname Fn5920 github.com/goccy/spidermonkeywasm2go/p4.Fn5920
func Fn5920(m *base.Module, l0 int32)

//go:linkname Fn5923 github.com/goccy/spidermonkeywasm2go/p5.Fn5923
func Fn5923(m *base.Module, l0 int32) int32

//go:linkname Fn5980 github.com/goccy/spidermonkeywasm2go/p4.Fn5980
func Fn5980(m *base.Module, l0 int32)

//go:linkname Fn5981 github.com/goccy/spidermonkeywasm2go/p7.Fn5981
func Fn5981(m *base.Module, l0 int32)

//go:linkname Fn5991 github.com/goccy/spidermonkeywasm2go/p3.Fn5991
func Fn5991(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn5992 github.com/goccy/spidermonkeywasm2go/p3.Fn5992
func Fn5992(m *base.Module, l0 int32) int32

//go:linkname Fn5993 github.com/goccy/spidermonkeywasm2go/p6.Fn5993
func Fn5993(m *base.Module, l0 int32) int32

//go:linkname Fn5996 github.com/goccy/spidermonkeywasm2go/p5.Fn5996
func Fn5996(m *base.Module, l0 int32)

//go:linkname Fn5997 github.com/goccy/spidermonkeywasm2go/p4.Fn5997
func Fn5997(m *base.Module, l0 int32)

//go:linkname Fn6006 github.com/goccy/spidermonkeywasm2go/p6.Fn6006
func Fn6006(m *base.Module, l0 int32)

//go:linkname Fn6009 github.com/goccy/spidermonkeywasm2go/p5.Fn6009
func Fn6009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn6015 github.com/goccy/spidermonkeywasm2go/p6.Fn6015
func Fn6015(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6017 github.com/goccy/spidermonkeywasm2go/p7.Fn6017
func Fn6017(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname Fn6097 github.com/goccy/spidermonkeywasm2go/p7.Fn6097
func Fn6097(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6129 github.com/goccy/spidermonkeywasm2go/p7.Fn6129
func Fn6129(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6143 github.com/goccy/spidermonkeywasm2go/p7.Fn6143
func Fn6143(m *base.Module)

//go:linkname Fn6145 github.com/goccy/spidermonkeywasm2go/p6.Fn6145
func Fn6145(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6247 github.com/goccy/spidermonkeywasm2go/p6.Fn6247
func Fn6247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6255 github.com/goccy/spidermonkeywasm2go/p7.Fn6255
func Fn6255(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6256 github.com/goccy/spidermonkeywasm2go/p6.Fn6256
func Fn6256(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6259 github.com/goccy/spidermonkeywasm2go/p6.Fn6259
func Fn6259(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6264 github.com/goccy/spidermonkeywasm2go/p6.Fn6264
func Fn6264(m *base.Module, l0 int32) int32

//go:linkname Fn6265 github.com/goccy/spidermonkeywasm2go/p5.Fn6265
func Fn6265(m *base.Module, l0 int32)

//go:linkname Fn6266 github.com/goccy/spidermonkeywasm2go/p5.Fn6266
func Fn6266(m *base.Module, l0 int32)

//go:linkname Fn6267 github.com/goccy/spidermonkeywasm2go/p6.Fn6267
func Fn6267(m *base.Module, l0 int32) int32

//go:linkname Fn6268 github.com/goccy/spidermonkeywasm2go/p6.Fn6268
func Fn6268(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6269 github.com/goccy/spidermonkeywasm2go/p2.Fn6269
func Fn6269(m *base.Module, l0 int32) int32

//go:linkname Fn6271 github.com/goccy/spidermonkeywasm2go/p3.Fn6271
func Fn6271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn6272 github.com/goccy/spidermonkeywasm2go/p6.Fn6272
func Fn6272(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6273 github.com/goccy/spidermonkeywasm2go/p4.Fn6273
func Fn6273(m *base.Module, l0 int32) int32

//go:linkname Fn6274 github.com/goccy/spidermonkeywasm2go/p6.Fn6274
func Fn6274(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6275 github.com/goccy/spidermonkeywasm2go/p7.Fn6275
func Fn6275(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6276 github.com/goccy/spidermonkeywasm2go/p3.Fn6276
func Fn6276(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6277 github.com/goccy/spidermonkeywasm2go/p7.Fn6277
func Fn6277(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6278 github.com/goccy/spidermonkeywasm2go/p6.Fn6278
func Fn6278(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6280 github.com/goccy/spidermonkeywasm2go/p5.Fn6280
func Fn6280(m *base.Module, l0 int32)

//go:linkname Fn6281 github.com/goccy/spidermonkeywasm2go/p4.Fn6281
func Fn6281(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6282 github.com/goccy/spidermonkeywasm2go/p6.Fn6282
func Fn6282(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6284 github.com/goccy/spidermonkeywasm2go/p6.Fn6284
func Fn6284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname Fn6285 github.com/goccy/spidermonkeywasm2go/p5.Fn6285
func Fn6285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn6329 github.com/goccy/spidermonkeywasm2go/p5.Fn6329
func Fn6329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6331 github.com/goccy/spidermonkeywasm2go/p3.Fn6331
func Fn6331(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6383 github.com/goccy/spidermonkeywasm2go/p2.Fn6383
func Fn6383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn6703 github.com/goccy/spidermonkeywasm2go/p7.Fn6703
func Fn6703(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6704 github.com/goccy/spidermonkeywasm2go/p6.Fn6704
func Fn6704(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6705 github.com/goccy/spidermonkeywasm2go/p6.Fn6705
func Fn6705(m *base.Module, l0 int32) int32

//go:linkname Fn6718 github.com/goccy/spidermonkeywasm2go/p6.Fn6718
func Fn6718(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6726 github.com/goccy/spidermonkeywasm2go/p7.Fn6726
func Fn6726(m *base.Module, l0 int32)

//go:linkname Fn6727 github.com/goccy/spidermonkeywasm2go/p7.Fn6727
func Fn6727(m *base.Module, l0 int32)

//go:linkname Fn6728 github.com/goccy/spidermonkeywasm2go/p6.Fn6728
func Fn6728(m *base.Module, l0 int32, l1 int64, l2 int32)

//go:linkname Fn6730 github.com/goccy/spidermonkeywasm2go/p6.Fn6730
func Fn6730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn6731 github.com/goccy/spidermonkeywasm2go/p5.Fn6731
func Fn6731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn6732 github.com/goccy/spidermonkeywasm2go/p4.Fn6732
func Fn6732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6733 github.com/goccy/spidermonkeywasm2go/p7.Fn6733
func Fn6733(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6734 github.com/goccy/spidermonkeywasm2go/p7.Fn6734
func Fn6734(m *base.Module, l0 int32)

//go:linkname Fn6735 github.com/goccy/spidermonkeywasm2go/p6.Fn6735
func Fn6735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn6736 github.com/goccy/spidermonkeywasm2go/p6.Fn6736
func Fn6736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn6737 github.com/goccy/spidermonkeywasm2go/p6.Fn6737
func Fn6737(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6738 github.com/goccy/spidermonkeywasm2go/p6.Fn6738
func Fn6738(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6739 github.com/goccy/spidermonkeywasm2go/p6.Fn6739
func Fn6739(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6740 github.com/goccy/spidermonkeywasm2go/p7.Fn6740
func Fn6740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn6741 github.com/goccy/spidermonkeywasm2go/p5.Fn6741
func Fn6741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname Fn6742 github.com/goccy/spidermonkeywasm2go/p6.Fn6742
func Fn6742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn6743 github.com/goccy/spidermonkeywasm2go/p4.Fn6743
func Fn6743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn6744 github.com/goccy/spidermonkeywasm2go/p6.Fn6744
func Fn6744(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname Fn6745 github.com/goccy/spidermonkeywasm2go/p7.Fn6745
func Fn6745(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6746 github.com/goccy/spidermonkeywasm2go/p6.Fn6746
func Fn6746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6747 github.com/goccy/spidermonkeywasm2go/p7.Fn6747
func Fn6747(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6748 github.com/goccy/spidermonkeywasm2go/p7.Fn6748
func Fn6748(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6749 github.com/goccy/spidermonkeywasm2go/p5.Fn6749
func Fn6749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6750 github.com/goccy/spidermonkeywasm2go/p7.Fn6750
func Fn6750(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6751 github.com/goccy/spidermonkeywasm2go/p7.Fn6751
func Fn6751(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6752 github.com/goccy/spidermonkeywasm2go/p7.Fn6752
func Fn6752(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6753 github.com/goccy/spidermonkeywasm2go/p6.Fn6753
func Fn6753(m *base.Module, l0 int32) int32

//go:linkname Fn6754 github.com/goccy/spidermonkeywasm2go/p7.Fn6754
func Fn6754(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6756 github.com/goccy/spidermonkeywasm2go/p6.Fn6756
func Fn6756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6757 github.com/goccy/spidermonkeywasm2go/p7.Fn6757
func Fn6757(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6759 github.com/goccy/spidermonkeywasm2go/p7.Fn6759
func Fn6759(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6761 github.com/goccy/spidermonkeywasm2go/p7.Fn6761
func Fn6761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6762 github.com/goccy/spidermonkeywasm2go/p6.Fn6762
func Fn6762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6764 github.com/goccy/spidermonkeywasm2go/p7.Fn6764
func Fn6764(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6771 github.com/goccy/spidermonkeywasm2go/p7.Fn6771
func Fn6771(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6772 github.com/goccy/spidermonkeywasm2go/p7.Fn6772
func Fn6772(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6773 github.com/goccy/spidermonkeywasm2go/p7.Fn6773
func Fn6773(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6775 github.com/goccy/spidermonkeywasm2go/p4.Fn6775
func Fn6775(m *base.Module, l0 int32) int32

//go:linkname Fn6776 github.com/goccy/spidermonkeywasm2go/p4.Fn6776
func Fn6776(m *base.Module, l0 int32) int32

//go:linkname Fn6777 github.com/goccy/spidermonkeywasm2go/p5.Fn6777
func Fn6777(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6778 github.com/goccy/spidermonkeywasm2go/p5.Fn6778
func Fn6778(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6779 github.com/goccy/spidermonkeywasm2go/p5.Fn6779
func Fn6779(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6780 github.com/goccy/spidermonkeywasm2go/p4.Fn6780
func Fn6780(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6781 github.com/goccy/spidermonkeywasm2go/p5.Fn6781
func Fn6781(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6782 github.com/goccy/spidermonkeywasm2go/p4.Fn6782
func Fn6782(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6783 github.com/goccy/spidermonkeywasm2go/p3.Fn6783
func Fn6783(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6784 github.com/goccy/spidermonkeywasm2go/p5.Fn6784
func Fn6784(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6785 github.com/goccy/spidermonkeywasm2go/p4.Fn6785
func Fn6785(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6786 github.com/goccy/spidermonkeywasm2go/p5.Fn6786
func Fn6786(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6787 github.com/goccy/spidermonkeywasm2go/p4.Fn6787
func Fn6787(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6788 github.com/goccy/spidermonkeywasm2go/p5.Fn6788
func Fn6788(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6789 github.com/goccy/spidermonkeywasm2go/p4.Fn6789
func Fn6789(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6790 github.com/goccy/spidermonkeywasm2go/p4.Fn6790
func Fn6790(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6791 github.com/goccy/spidermonkeywasm2go/p7.Fn6791
func Fn6791(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6792 github.com/goccy/spidermonkeywasm2go/p6.Fn6792
func Fn6792(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6794 github.com/goccy/spidermonkeywasm2go/p7.Fn6794
func Fn6794(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6795 github.com/goccy/spidermonkeywasm2go/p7.Fn6795
func Fn6795(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6796 github.com/goccy/spidermonkeywasm2go/p7.Fn6796
func Fn6796(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6800 github.com/goccy/spidermonkeywasm2go/p7.Fn6800
func Fn6800(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6803 github.com/goccy/spidermonkeywasm2go/p4.Fn6803
func Fn6803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn6804 github.com/goccy/spidermonkeywasm2go/p6.Fn6804
func Fn6804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn6805 github.com/goccy/spidermonkeywasm2go/p5.Fn6805
func Fn6805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn6806 github.com/goccy/spidermonkeywasm2go/p6.Fn6806
func Fn6806(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6808 github.com/goccy/spidermonkeywasm2go/p7.Fn6808
func Fn6808(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6809 github.com/goccy/spidermonkeywasm2go/p7.Fn6809
func Fn6809(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6810 github.com/goccy/spidermonkeywasm2go/p7.Fn6810
func Fn6810(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6811 github.com/goccy/spidermonkeywasm2go/p7.Fn6811
func Fn6811(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6815 github.com/goccy/spidermonkeywasm2go/p7.Fn6815
func Fn6815(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6816 github.com/goccy/spidermonkeywasm2go/p7.Fn6816
func Fn6816(m *base.Module, l0 int32) int32

//go:linkname Fn6817 github.com/goccy/spidermonkeywasm2go/p7.Fn6817
func Fn6817(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6820 github.com/goccy/spidermonkeywasm2go/p7.Fn6820
func Fn6820(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6821 github.com/goccy/spidermonkeywasm2go/p7.Fn6821
func Fn6821(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6822 github.com/goccy/spidermonkeywasm2go/p4.Fn6822
func Fn6822(m *base.Module, l0 int32) int32

//go:linkname Fn6823 github.com/goccy/spidermonkeywasm2go/p6.Fn6823
func Fn6823(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6824 github.com/goccy/spidermonkeywasm2go/p7.Fn6824
func Fn6824(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6825 github.com/goccy/spidermonkeywasm2go/p7.Fn6825
func Fn6825(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6826 github.com/goccy/spidermonkeywasm2go/p7.Fn6826
func Fn6826(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6827 github.com/goccy/spidermonkeywasm2go/p7.Fn6827
func Fn6827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6828 github.com/goccy/spidermonkeywasm2go/p7.Fn6828
func Fn6828(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6831 github.com/goccy/spidermonkeywasm2go/p5.Fn6831
func Fn6831(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6832 github.com/goccy/spidermonkeywasm2go/p5.Fn6832
func Fn6832(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6833 github.com/goccy/spidermonkeywasm2go/p6.Fn6833
func Fn6833(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6834 github.com/goccy/spidermonkeywasm2go/p6.Fn6834
func Fn6834(m *base.Module, l0 int32) int32

//go:linkname Fn6835 github.com/goccy/spidermonkeywasm2go/p6.Fn6835
func Fn6835(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6836 github.com/goccy/spidermonkeywasm2go/p7.Fn6836
func Fn6836(m *base.Module, l0 int32)

//go:linkname Fn6837 github.com/goccy/spidermonkeywasm2go/p7.Fn6837
func Fn6837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6838 github.com/goccy/spidermonkeywasm2go/p6.Fn6838
func Fn6838(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6840 github.com/goccy/spidermonkeywasm2go/p7.Fn6840
func Fn6840(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6841 github.com/goccy/spidermonkeywasm2go/p7.Fn6841
func Fn6841(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6842 github.com/goccy/spidermonkeywasm2go/p7.Fn6842
func Fn6842(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6844 github.com/goccy/spidermonkeywasm2go/p6.Fn6844
func Fn6844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6845 github.com/goccy/spidermonkeywasm2go/p6.Fn6845
func Fn6845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn6846 github.com/goccy/spidermonkeywasm2go/p7.Fn6846
func Fn6846(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6847 github.com/goccy/spidermonkeywasm2go/p4.Fn6847
func Fn6847(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6848 github.com/goccy/spidermonkeywasm2go/p6.Fn6848
func Fn6848(m *base.Module, l0 int32)

//go:linkname Fn6849 github.com/goccy/spidermonkeywasm2go/p7.Fn6849
func Fn6849(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6850 github.com/goccy/spidermonkeywasm2go/p7.Fn6850
func Fn6850(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6851 github.com/goccy/spidermonkeywasm2go/p7.Fn6851
func Fn6851(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6852 github.com/goccy/spidermonkeywasm2go/p7.Fn6852
func Fn6852(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6853 github.com/goccy/spidermonkeywasm2go/p6.Fn6853
func Fn6853(m *base.Module, l0 int32) int32

//go:linkname Fn6854 github.com/goccy/spidermonkeywasm2go/p6.Fn6854
func Fn6854(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6855 github.com/goccy/spidermonkeywasm2go/p7.Fn6855
func Fn6855(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6856 github.com/goccy/spidermonkeywasm2go/p7.Fn6856
func Fn6856(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6857 github.com/goccy/spidermonkeywasm2go/p7.Fn6857
func Fn6857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6858 github.com/goccy/spidermonkeywasm2go/p7.Fn6858
func Fn6858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6859 github.com/goccy/spidermonkeywasm2go/p7.Fn6859
func Fn6859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6860 github.com/goccy/spidermonkeywasm2go/p7.Fn6860
func Fn6860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6861 github.com/goccy/spidermonkeywasm2go/p7.Fn6861
func Fn6861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6862 github.com/goccy/spidermonkeywasm2go/p7.Fn6862
func Fn6862(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6863 github.com/goccy/spidermonkeywasm2go/p7.Fn6863
func Fn6863(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6864 github.com/goccy/spidermonkeywasm2go/p7.Fn6864
func Fn6864(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6865 github.com/goccy/spidermonkeywasm2go/p6.Fn6865
func Fn6865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6866 github.com/goccy/spidermonkeywasm2go/p7.Fn6866
func Fn6866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn6867 github.com/goccy/spidermonkeywasm2go/p7.Fn6867
func Fn6867(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6868 github.com/goccy/spidermonkeywasm2go/p7.Fn6868
func Fn6868(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6869 github.com/goccy/spidermonkeywasm2go/p6.Fn6869
func Fn6869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn6870 github.com/goccy/spidermonkeywasm2go/p7.Fn6870
func Fn6870(m *base.Module, l0 int32) int32

//go:linkname Fn6871 github.com/goccy/spidermonkeywasm2go/p7.Fn6871
func Fn6871(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6874 github.com/goccy/spidermonkeywasm2go/p5.Fn6874
func Fn6874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn6875 github.com/goccy/spidermonkeywasm2go/p3.Fn6875
func Fn6875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn6877 github.com/goccy/spidermonkeywasm2go/p6.Fn6877
func Fn6877(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname Fn6878 github.com/goccy/spidermonkeywasm2go/p5.Fn6878
func Fn6878(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname Fn6885 github.com/goccy/spidermonkeywasm2go/p5.Fn6885
func Fn6885(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname Fn6886 github.com/goccy/spidermonkeywasm2go/p7.Fn6886
func Fn6886(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6887 github.com/goccy/spidermonkeywasm2go/p7.Fn6887
func Fn6887(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6888 github.com/goccy/spidermonkeywasm2go/p7.Fn6888
func Fn6888(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6889 github.com/goccy/spidermonkeywasm2go/p7.Fn6889
func Fn6889(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6890 github.com/goccy/spidermonkeywasm2go/p7.Fn6890
func Fn6890(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6891 github.com/goccy/spidermonkeywasm2go/p7.Fn6891
func Fn6891(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6892 github.com/goccy/spidermonkeywasm2go/p7.Fn6892
func Fn6892(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6893 github.com/goccy/spidermonkeywasm2go/p7.Fn6893
func Fn6893(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6894 github.com/goccy/spidermonkeywasm2go/p7.Fn6894
func Fn6894(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6895 github.com/goccy/spidermonkeywasm2go/p6.Fn6895
func Fn6895(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname Fn6896 github.com/goccy/spidermonkeywasm2go/p6.Fn6896
func Fn6896(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname Fn6897 github.com/goccy/spidermonkeywasm2go/p6.Fn6897
func Fn6897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn6905 github.com/goccy/spidermonkeywasm2go/p7.Fn6905
func Fn6905(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6930 github.com/goccy/spidermonkeywasm2go/p7.Fn6930
func Fn6930(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6931 github.com/goccy/spidermonkeywasm2go/p5.Fn6931
func Fn6931(m *base.Module)

//go:linkname Fn6932 github.com/goccy/spidermonkeywasm2go/p7.Fn6932
func Fn6932(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6934 github.com/goccy/spidermonkeywasm2go/p3.Fn6934
func Fn6934(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6965 github.com/goccy/spidermonkeywasm2go/p6.Fn6965
func Fn6965(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6978 github.com/goccy/spidermonkeywasm2go/p6.Fn6978
func Fn6978(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6985 github.com/goccy/spidermonkeywasm2go/p7.Fn6985
func Fn6985(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6987 github.com/goccy/spidermonkeywasm2go/p0.Fn6987
func Fn6987(m *base.Module, l0 int32) int32

//go:linkname Fn6990 github.com/goccy/spidermonkeywasm2go/p0.Fn6990
func Fn6990(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6991 github.com/goccy/spidermonkeywasm2go/p0.Fn6991
func Fn6991(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6992 github.com/goccy/spidermonkeywasm2go/p0.Fn6992
func Fn6992(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7017 github.com/goccy/spidermonkeywasm2go/p7.Fn7017
func Fn7017(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7019 github.com/goccy/spidermonkeywasm2go/p7.Fn7019
func Fn7019(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7023 github.com/goccy/spidermonkeywasm2go/p4.Fn7023
func Fn7023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn7050 github.com/goccy/spidermonkeywasm2go/p7.Fn7050
func Fn7050(m *base.Module, l0 int32)

//go:linkname Fn7051 github.com/goccy/spidermonkeywasm2go/p7.Fn7051
func Fn7051(m *base.Module, l0 int32)

//go:linkname Fn7063 github.com/goccy/spidermonkeywasm2go/p5.Fn7063
func Fn7063(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7070 github.com/goccy/spidermonkeywasm2go/p7.Fn7070
func Fn7070(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7118 github.com/goccy/spidermonkeywasm2go/p6.Fn7118
func Fn7118(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7120 github.com/goccy/spidermonkeywasm2go/p4.Fn7120
func Fn7120(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn7121 github.com/goccy/spidermonkeywasm2go/p2.Fn7121
func Fn7121(m *base.Module, l0 int32) int32

//go:linkname Fn7136 github.com/goccy/spidermonkeywasm2go/p5.Fn7136
func Fn7136(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7137 github.com/goccy/spidermonkeywasm2go/p5.Fn7137
func Fn7137(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7153 github.com/goccy/spidermonkeywasm2go/p6.Fn7153
func Fn7153(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7154 github.com/goccy/spidermonkeywasm2go/p6.Fn7154
func Fn7154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7156 github.com/goccy/spidermonkeywasm2go/p7.Fn7156
func Fn7156(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7157 github.com/goccy/spidermonkeywasm2go/p6.Fn7157
func Fn7157(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7160 github.com/goccy/spidermonkeywasm2go/p5.Fn7160
func Fn7160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname Fn7168 github.com/goccy/spidermonkeywasm2go/p4.Fn7168
func Fn7168(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn7178 github.com/goccy/spidermonkeywasm2go/p6.Fn7178
func Fn7178(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7180 github.com/goccy/spidermonkeywasm2go/p4.Fn7180
func Fn7180(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn7182 github.com/goccy/spidermonkeywasm2go/p6.Fn7182
func Fn7182(m *base.Module, l0 int32) int32

//go:linkname Fn7183 github.com/goccy/spidermonkeywasm2go/p6.Fn7183
func Fn7183(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname Fn7187 github.com/goccy/spidermonkeywasm2go/p5.Fn7187
func Fn7187(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname Fn7188 github.com/goccy/spidermonkeywasm2go/p7.Fn7188
func Fn7188(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7215 github.com/goccy/spidermonkeywasm2go/p3.Fn7215
func Fn7215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7216 github.com/goccy/spidermonkeywasm2go/p6.Fn7216
func Fn7216(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7217 github.com/goccy/spidermonkeywasm2go/p5.Fn7217
func Fn7217(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7218 github.com/goccy/spidermonkeywasm2go/p5.Fn7218
func Fn7218(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7219 github.com/goccy/spidermonkeywasm2go/p6.Fn7219
func Fn7219(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7220 github.com/goccy/spidermonkeywasm2go/p7.Fn7220
func Fn7220(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7221 github.com/goccy/spidermonkeywasm2go/p5.Fn7221
func Fn7221(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7222 github.com/goccy/spidermonkeywasm2go/p6.Fn7222
func Fn7222(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7223 github.com/goccy/spidermonkeywasm2go/p5.Fn7223
func Fn7223(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7224 github.com/goccy/spidermonkeywasm2go/p5.Fn7224
func Fn7224(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7225 github.com/goccy/spidermonkeywasm2go/p5.Fn7225
func Fn7225(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7226 github.com/goccy/spidermonkeywasm2go/p6.Fn7226
func Fn7226(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7227 github.com/goccy/spidermonkeywasm2go/p2.Fn7227
func Fn7227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn7231 github.com/goccy/spidermonkeywasm2go/p4.Fn7231
func Fn7231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7232 github.com/goccy/spidermonkeywasm2go/p6.Fn7232
func Fn7232(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn7233 github.com/goccy/spidermonkeywasm2go/p6.Fn7233
func Fn7233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7237 github.com/goccy/spidermonkeywasm2go/p6.Fn7237
func Fn7237(m *base.Module, l0 int32) int32

//go:linkname Fn7239 github.com/goccy/spidermonkeywasm2go/p5.Fn7239
func Fn7239(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7241 github.com/goccy/spidermonkeywasm2go/p2.Fn7241
func Fn7241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7255 github.com/goccy/spidermonkeywasm2go/p6.Fn7255
func Fn7255(m *base.Module, l0 int32) int32

//go:linkname Fn7256 github.com/goccy/spidermonkeywasm2go/p7.Fn7256
func Fn7256(m *base.Module, l0 int32)

//go:linkname Fn7257 github.com/goccy/spidermonkeywasm2go/p6.Fn7257
func Fn7257(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7264 github.com/goccy/spidermonkeywasm2go/p4.Fn7264
func Fn7264(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7265 github.com/goccy/spidermonkeywasm2go/p5.Fn7265
func Fn7265(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7267 github.com/goccy/spidermonkeywasm2go/p7.Fn7267
func Fn7267(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7272 github.com/goccy/spidermonkeywasm2go/p6.Fn7272
func Fn7272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7290 github.com/goccy/spidermonkeywasm2go/p5.Fn7290
func Fn7290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7305 github.com/goccy/spidermonkeywasm2go/p6.Fn7305
func Fn7305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7314 github.com/goccy/spidermonkeywasm2go/p7.Fn7314
func Fn7314(m *base.Module, l0 int32)

//go:linkname Fn7385 github.com/goccy/spidermonkeywasm2go/p6.Fn7385
func Fn7385(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7402 github.com/goccy/spidermonkeywasm2go/p6.Fn7402
func Fn7402(m *base.Module, l0 int32) int32

//go:linkname Fn7407 github.com/goccy/spidermonkeywasm2go/p5.Fn7407
func Fn7407(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7411 github.com/goccy/spidermonkeywasm2go/p6.Fn7411
func Fn7411(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn7412 github.com/goccy/spidermonkeywasm2go/p6.Fn7412
func Fn7412(m *base.Module, l0 int32)

//go:linkname Fn7413 github.com/goccy/spidermonkeywasm2go/p6.Fn7413
func Fn7413(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7416 github.com/goccy/spidermonkeywasm2go/p6.Fn7416
func Fn7416(m *base.Module, l0 int32) int32

//go:linkname Fn7418 github.com/goccy/spidermonkeywasm2go/p4.Fn7418
func Fn7418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn7421 github.com/goccy/spidermonkeywasm2go/p7.Fn7421
func Fn7421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn7422 github.com/goccy/spidermonkeywasm2go/p6.Fn7422
func Fn7422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn7425 github.com/goccy/spidermonkeywasm2go/p6.Fn7425
func Fn7425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn7426 github.com/goccy/spidermonkeywasm2go/p6.Fn7426
func Fn7426(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn7433 github.com/goccy/spidermonkeywasm2go/p4.Fn7433
func Fn7433(m *base.Module, l0 int32) int32

//go:linkname Fn7439 github.com/goccy/spidermonkeywasm2go/p6.Fn7439
func Fn7439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64) int32

//go:linkname Fn7440 github.com/goccy/spidermonkeywasm2go/p5.Fn7440
func Fn7440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn7441 github.com/goccy/spidermonkeywasm2go/p7.Fn7441
func Fn7441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7442 github.com/goccy/spidermonkeywasm2go/p7.Fn7442
func Fn7442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7443 github.com/goccy/spidermonkeywasm2go/p7.Fn7443
func Fn7443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7444 github.com/goccy/spidermonkeywasm2go/p7.Fn7444
func Fn7444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7445 github.com/goccy/spidermonkeywasm2go/p7.Fn7445
func Fn7445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7446 github.com/goccy/spidermonkeywasm2go/p6.Fn7446
func Fn7446(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7447 github.com/goccy/spidermonkeywasm2go/p6.Fn7447
func Fn7447(m *base.Module, l0 int32, l1 int64) int32

//go:linkname Fn7448 github.com/goccy/spidermonkeywasm2go/p6.Fn7448
func Fn7448(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7449 github.com/goccy/spidermonkeywasm2go/p6.Fn7449
func Fn7449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7450 github.com/goccy/spidermonkeywasm2go/p7.Fn7450
func Fn7450(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7451 github.com/goccy/spidermonkeywasm2go/p5.Fn7451
func Fn7451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7452 github.com/goccy/spidermonkeywasm2go/p6.Fn7452
func Fn7452(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7453 github.com/goccy/spidermonkeywasm2go/p4.Fn7453
func Fn7453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7454 github.com/goccy/spidermonkeywasm2go/p5.Fn7454
func Fn7454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7455 github.com/goccy/spidermonkeywasm2go/p5.Fn7455
func Fn7455(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7456 github.com/goccy/spidermonkeywasm2go/p6.Fn7456
func Fn7456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7457 github.com/goccy/spidermonkeywasm2go/p6.Fn7457
func Fn7457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7458 github.com/goccy/spidermonkeywasm2go/p4.Fn7458
func Fn7458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn7459 github.com/goccy/spidermonkeywasm2go/p7.Fn7459
func Fn7459(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7460 github.com/goccy/spidermonkeywasm2go/p5.Fn7460
func Fn7460(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname Fn7461 github.com/goccy/spidermonkeywasm2go/p5.Fn7461
func Fn7461(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7462 github.com/goccy/spidermonkeywasm2go/p4.Fn7462
func Fn7462(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7465 github.com/goccy/spidermonkeywasm2go/p6.Fn7465
func Fn7465(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7466 github.com/goccy/spidermonkeywasm2go/p6.Fn7466
func Fn7466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7467 github.com/goccy/spidermonkeywasm2go/p5.Fn7467
func Fn7467(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7468 github.com/goccy/spidermonkeywasm2go/p6.Fn7468
func Fn7468(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7469 github.com/goccy/spidermonkeywasm2go/p3.Fn7469
func Fn7469(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7470 github.com/goccy/spidermonkeywasm2go/p6.Fn7470
func Fn7470(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7471 github.com/goccy/spidermonkeywasm2go/p5.Fn7471
func Fn7471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7472 github.com/goccy/spidermonkeywasm2go/p6.Fn7472
func Fn7472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7526 github.com/goccy/spidermonkeywasm2go/p6.Fn7526
func Fn7526(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7543 github.com/goccy/spidermonkeywasm2go/p2.Fn7543
func Fn7543(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7734 github.com/goccy/spidermonkeywasm2go/p5.Fn7734
func Fn7734(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64) int32

//go:linkname Fn7745 github.com/goccy/spidermonkeywasm2go/p6.Fn7745
func Fn7745(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7746 github.com/goccy/spidermonkeywasm2go/p6.Fn7746
func Fn7746(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7963 github.com/goccy/spidermonkeywasm2go/p5.Fn7963
func Fn7963(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7964 github.com/goccy/spidermonkeywasm2go/p5.Fn7964
func Fn7964(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7968 github.com/goccy/spidermonkeywasm2go/p5.Fn7968
func Fn7968(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7969 github.com/goccy/spidermonkeywasm2go/p5.Fn7969
func Fn7969(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7997 github.com/goccy/spidermonkeywasm2go/p5.Fn7997
func Fn7997(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7998 github.com/goccy/spidermonkeywasm2go/p5.Fn7998
func Fn7998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8135 github.com/goccy/spidermonkeywasm2go/p7.Fn8135
func Fn8135(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8147 github.com/goccy/spidermonkeywasm2go/p5.Fn8147
func Fn8147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8152 github.com/goccy/spidermonkeywasm2go/p6.Fn8152
func Fn8152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8153 github.com/goccy/spidermonkeywasm2go/p6.Fn8153
func Fn8153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8154 github.com/goccy/spidermonkeywasm2go/p7.Fn8154
func Fn8154(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8156 github.com/goccy/spidermonkeywasm2go/p6.Fn8156
func Fn8156(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8157 github.com/goccy/spidermonkeywasm2go/p6.Fn8157
func Fn8157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8161 github.com/goccy/spidermonkeywasm2go/p3.Fn8161
func Fn8161(m *base.Module, l0 int32)

//go:linkname Fn8177 github.com/goccy/spidermonkeywasm2go/p6.Fn8177
func Fn8177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8178 github.com/goccy/spidermonkeywasm2go/p6.Fn8178
func Fn8178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8179 github.com/goccy/spidermonkeywasm2go/p6.Fn8179
func Fn8179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8180 github.com/goccy/spidermonkeywasm2go/p6.Fn8180
func Fn8180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8195 github.com/goccy/spidermonkeywasm2go/p6.Fn8195
func Fn8195(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn8198 github.com/goccy/spidermonkeywasm2go/p7.Fn8198
func Fn8198(m *base.Module, l0 int32) int32

//go:linkname Fn8200 github.com/goccy/spidermonkeywasm2go/p7.Fn8200
func Fn8200(m *base.Module, l0 int32) int32

//go:linkname Fn8203 github.com/goccy/spidermonkeywasm2go/p6.Fn8203
func Fn8203(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8209 github.com/goccy/spidermonkeywasm2go/p2.Fn8209
func Fn8209(m *base.Module) int32

//go:linkname Fn8212 github.com/goccy/spidermonkeywasm2go/p6.Fn8212
func Fn8212(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8214 github.com/goccy/spidermonkeywasm2go/p3.Fn8214
func Fn8214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8225 github.com/goccy/spidermonkeywasm2go/p4.Fn8225
func Fn8225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn8226 github.com/goccy/spidermonkeywasm2go/p7.Fn8226
func Fn8226(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn8227 github.com/goccy/spidermonkeywasm2go/p7.Fn8227
func Fn8227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8229 github.com/goccy/spidermonkeywasm2go/p7.Fn8229
func Fn8229(m *base.Module, l0 int32) int32

//go:linkname Fn8233 github.com/goccy/spidermonkeywasm2go/p6.Fn8233
func Fn8233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32)

//go:linkname Fn8235 github.com/goccy/spidermonkeywasm2go/p5.Fn8235
func Fn8235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8238 github.com/goccy/spidermonkeywasm2go/p5.Fn8238
func Fn8238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn8239 github.com/goccy/spidermonkeywasm2go/p4.Fn8239
func Fn8239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname Fn8240 github.com/goccy/spidermonkeywasm2go/p6.Fn8240
func Fn8240(m *base.Module, l0 int32) int32

//go:linkname Fn8244 github.com/goccy/spidermonkeywasm2go/p7.Fn8244
func Fn8244(m *base.Module, l0 int32) int32

//go:linkname Fn8248 github.com/goccy/spidermonkeywasm2go/p6.Fn8248
func Fn8248(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8249 github.com/goccy/spidermonkeywasm2go/p5.Fn8249
func Fn8249(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8252 github.com/goccy/spidermonkeywasm2go/p5.Fn8252
func Fn8252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn8253 github.com/goccy/spidermonkeywasm2go/p7.Fn8253
func Fn8253(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn8312 github.com/goccy/spidermonkeywasm2go/p5.Fn8312
func Fn8312(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8335 github.com/goccy/spidermonkeywasm2go/p6.Fn8335
func Fn8335(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8365 github.com/goccy/spidermonkeywasm2go/p5.Fn8365
func Fn8365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8366 github.com/goccy/spidermonkeywasm2go/p5.Fn8366
func Fn8366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8378 github.com/goccy/spidermonkeywasm2go/p4.Fn8378
func Fn8378(m *base.Module, l0 int32) int32

//go:linkname Fn8390 github.com/goccy/spidermonkeywasm2go/p3.Fn8390
func Fn8390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn8398 github.com/goccy/spidermonkeywasm2go/p7.Fn8398
func Fn8398(m *base.Module, l0 int32)

//go:linkname Fn8400 github.com/goccy/spidermonkeywasm2go/p6.Fn8400
func Fn8400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8401 github.com/goccy/spidermonkeywasm2go/p5.Fn8401
func Fn8401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8402 github.com/goccy/spidermonkeywasm2go/p6.Fn8402
func Fn8402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn8403 github.com/goccy/spidermonkeywasm2go/p6.Fn8403
func Fn8403(m *base.Module, l0 int32)

//go:linkname Fn8405 github.com/goccy/spidermonkeywasm2go/p6.Fn8405
func Fn8405(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8406 github.com/goccy/spidermonkeywasm2go/p5.Fn8406
func Fn8406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn8407 github.com/goccy/spidermonkeywasm2go/p6.Fn8407
func Fn8407(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn8419 github.com/goccy/spidermonkeywasm2go/p5.Fn8419
func Fn8419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname Fn8421 github.com/goccy/spidermonkeywasm2go/p6.Fn8421
func Fn8421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8426 github.com/goccy/spidermonkeywasm2go/p5.Fn8426
func Fn8426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8429 github.com/goccy/spidermonkeywasm2go/p6.Fn8429
func Fn8429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8430 github.com/goccy/spidermonkeywasm2go/p3.Fn8430
func Fn8430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname Fn8431 github.com/goccy/spidermonkeywasm2go/p7.Fn8431
func Fn8431(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn8432 github.com/goccy/spidermonkeywasm2go/p7.Fn8432
func Fn8432(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn8433 github.com/goccy/spidermonkeywasm2go/p7.Fn8433
func Fn8433(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn8435 github.com/goccy/spidermonkeywasm2go/p4.Fn8435
func Fn8435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8436 github.com/goccy/spidermonkeywasm2go/p6.Fn8436
func Fn8436(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8448 github.com/goccy/spidermonkeywasm2go/p6.Fn8448
func Fn8448(m *base.Module, l0 int32) int32

//go:linkname Fn8449 github.com/goccy/spidermonkeywasm2go/p6.Fn8449
func Fn8449(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8453 github.com/goccy/spidermonkeywasm2go/p6.Fn8453
func Fn8453(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn8454 github.com/goccy/spidermonkeywasm2go/p6.Fn8454
func Fn8454(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8455 github.com/goccy/spidermonkeywasm2go/p7.Fn8455
func Fn8455(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8456 github.com/goccy/spidermonkeywasm2go/p7.Fn8456
func Fn8456(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8457 github.com/goccy/spidermonkeywasm2go/p7.Fn8457
func Fn8457(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8458 github.com/goccy/spidermonkeywasm2go/p7.Fn8458
func Fn8458(m *base.Module, l0 int32) int32

//go:linkname Fn8459 github.com/goccy/spidermonkeywasm2go/p4.Fn8459
func Fn8459(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8460 github.com/goccy/spidermonkeywasm2go/p4.Fn8460
func Fn8460(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8461 github.com/goccy/spidermonkeywasm2go/p6.Fn8461
func Fn8461(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8462 github.com/goccy/spidermonkeywasm2go/p6.Fn8462
func Fn8462(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8472 github.com/goccy/spidermonkeywasm2go/p6.Fn8472
func Fn8472(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8475 github.com/goccy/spidermonkeywasm2go/p6.Fn8475
func Fn8475(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8477 github.com/goccy/spidermonkeywasm2go/p5.Fn8477
func Fn8477(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8480 github.com/goccy/spidermonkeywasm2go/p6.Fn8480
func Fn8480(m *base.Module, l0 int32) int32

//go:linkname Fn8486 github.com/goccy/spidermonkeywasm2go/p6.Fn8486
func Fn8486(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8502 github.com/goccy/spidermonkeywasm2go/p6.Fn8502
func Fn8502(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8506 github.com/goccy/spidermonkeywasm2go/p6.Fn8506
func Fn8506(m *base.Module, l0 int32) int32

//go:linkname Fn8532 github.com/goccy/spidermonkeywasm2go/p6.Fn8532
func Fn8532(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8534 github.com/goccy/spidermonkeywasm2go/p6.Fn8534
func Fn8534(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8539 github.com/goccy/spidermonkeywasm2go/p6.Fn8539
func Fn8539(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8540 github.com/goccy/spidermonkeywasm2go/p6.Fn8540
func Fn8540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8552 github.com/goccy/spidermonkeywasm2go/p7.Fn8552
func Fn8552(m *base.Module, l0 int32)

//go:linkname Fn8556 github.com/goccy/spidermonkeywasm2go/p5.Fn8556
func Fn8556(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8560 github.com/goccy/spidermonkeywasm2go/p5.Fn8560
func Fn8560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8561 github.com/goccy/spidermonkeywasm2go/p5.Fn8561
func Fn8561(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8562 github.com/goccy/spidermonkeywasm2go/p7.Fn8562
func Fn8562(m *base.Module, l0 int32)

//go:linkname Fn8565 github.com/goccy/spidermonkeywasm2go/p5.Fn8565
func Fn8565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn8567 github.com/goccy/spidermonkeywasm2go/p6.Fn8567
func Fn8567(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8568 github.com/goccy/spidermonkeywasm2go/p6.Fn8568
func Fn8568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8569 github.com/goccy/spidermonkeywasm2go/p3.Fn8569
func Fn8569(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8570 github.com/goccy/spidermonkeywasm2go/p5.Fn8570
func Fn8570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn8572 github.com/goccy/spidermonkeywasm2go/p7.Fn8572
func Fn8572(m *base.Module, l0 int32) int32

//go:linkname Fn8574 github.com/goccy/spidermonkeywasm2go/p7.Fn8574
func Fn8574(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8590 github.com/goccy/spidermonkeywasm2go/p6.Fn8590
func Fn8590(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8591 github.com/goccy/spidermonkeywasm2go/p6.Fn8591
func Fn8591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn8594 github.com/goccy/spidermonkeywasm2go/p7.Fn8594
func Fn8594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn8596 github.com/goccy/spidermonkeywasm2go/p7.Fn8596
func Fn8596(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn8617 github.com/goccy/spidermonkeywasm2go/p7.Fn8617
func Fn8617(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8663 github.com/goccy/spidermonkeywasm2go/p7.Fn8663
func Fn8663(m *base.Module, l0 int32)

//go:linkname Fn8664 github.com/goccy/spidermonkeywasm2go/p7.Fn8664
func Fn8664(m *base.Module, l0 int32)

//go:linkname Fn8665 github.com/goccy/spidermonkeywasm2go/p6.Fn8665
func Fn8665(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8666 github.com/goccy/spidermonkeywasm2go/p7.Fn8666
func Fn8666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8673 github.com/goccy/spidermonkeywasm2go/p6.Fn8673
func Fn8673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8675 github.com/goccy/spidermonkeywasm2go/p6.Fn8675
func Fn8675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8677 github.com/goccy/spidermonkeywasm2go/p6.Fn8677
func Fn8677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname Fn8678 github.com/goccy/spidermonkeywasm2go/p6.Fn8678
func Fn8678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8680 github.com/goccy/spidermonkeywasm2go/p6.Fn8680
func Fn8680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8692 github.com/goccy/spidermonkeywasm2go/p2.Fn8692
func Fn8692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname Fn8696 github.com/goccy/spidermonkeywasm2go/p6.Fn8696
func Fn8696(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn8697 github.com/goccy/spidermonkeywasm2go/p6.Fn8697
func Fn8697(m *base.Module, l0 int32)

//go:linkname Fn8718 github.com/goccy/spidermonkeywasm2go/p5.Fn8718
func Fn8718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8720 github.com/goccy/spidermonkeywasm2go/p6.Fn8720
func Fn8720(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8722 github.com/goccy/spidermonkeywasm2go/p6.Fn8722
func Fn8722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8729 github.com/goccy/spidermonkeywasm2go/p4.Fn8729
func Fn8729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn8743 github.com/goccy/spidermonkeywasm2go/p4.Fn8743
func Fn8743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8755 github.com/goccy/spidermonkeywasm2go/p5.Fn8755
func Fn8755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn8759 github.com/goccy/spidermonkeywasm2go/p7.Fn8759
func Fn8759(m *base.Module, l0 int32) int32

//go:linkname Fn8760 github.com/goccy/spidermonkeywasm2go/p7.Fn8760
func Fn8760(m *base.Module, l0 int32)

//go:linkname Fn8763 github.com/goccy/spidermonkeywasm2go/p6.Fn8763
func Fn8763(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn8764 github.com/goccy/spidermonkeywasm2go/p6.Fn8764
func Fn8764(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn8765 github.com/goccy/spidermonkeywasm2go/p6.Fn8765
func Fn8765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8793 github.com/goccy/spidermonkeywasm2go/p7.Fn8793
func Fn8793(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9044 github.com/goccy/spidermonkeywasm2go/p4.Fn9044
func Fn9044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn9045 github.com/goccy/spidermonkeywasm2go/p6.Fn9045
func Fn9045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn9065 github.com/goccy/spidermonkeywasm2go/p5.Fn9065
func Fn9065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn9066 github.com/goccy/spidermonkeywasm2go/p7.Fn9066
func Fn9066(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9098 github.com/goccy/spidermonkeywasm2go/p6.Fn9098
func Fn9098(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9103 github.com/goccy/spidermonkeywasm2go/p3.Fn9103
func Fn9103(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9115 github.com/goccy/spidermonkeywasm2go/p4.Fn9115
func Fn9115(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9138 github.com/goccy/spidermonkeywasm2go/p2.Fn9138
func Fn9138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn9140 github.com/goccy/spidermonkeywasm2go/p4.Fn9140
func Fn9140(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9144 github.com/goccy/spidermonkeywasm2go/p4.Fn9144
func Fn9144(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9178 github.com/goccy/spidermonkeywasm2go/p6.Fn9178
func Fn9178(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9194 github.com/goccy/spidermonkeywasm2go/p5.Fn9194
func Fn9194(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9312 github.com/goccy/spidermonkeywasm2go/p3.Fn9312
func Fn9312(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9335 github.com/goccy/spidermonkeywasm2go/p6.Fn9335
func Fn9335(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9336 github.com/goccy/spidermonkeywasm2go/p6.Fn9336
func Fn9336(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9337 github.com/goccy/spidermonkeywasm2go/p7.Fn9337
func Fn9337(m *base.Module, l0 int32) int32

//go:linkname Fn9338 github.com/goccy/spidermonkeywasm2go/p6.Fn9338
func Fn9338(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9339 github.com/goccy/spidermonkeywasm2go/p7.Fn9339
func Fn9339(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9343 github.com/goccy/spidermonkeywasm2go/p5.Fn9343
func Fn9343(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9375 github.com/goccy/spidermonkeywasm2go/p3.Fn9375
func Fn9375(m *base.Module, l0 int32) int32

//go:linkname Fn9386 github.com/goccy/spidermonkeywasm2go/p7.Fn9386
func Fn9386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn9389 github.com/goccy/spidermonkeywasm2go/p6.Fn9389
func Fn9389(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9393 github.com/goccy/spidermonkeywasm2go/p3.Fn9393
func Fn9393(m *base.Module, l0 int32)

//go:linkname Fn9394 github.com/goccy/spidermonkeywasm2go/p4.Fn9394
func Fn9394(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9395 github.com/goccy/spidermonkeywasm2go/p5.Fn9395
func Fn9395(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9400 github.com/goccy/spidermonkeywasm2go/p5.Fn9400
func Fn9400(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9403 github.com/goccy/spidermonkeywasm2go/p6.Fn9403
func Fn9403(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9406 github.com/goccy/spidermonkeywasm2go/p6.Fn9406
func Fn9406(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9407 github.com/goccy/spidermonkeywasm2go/p5.Fn9407
func Fn9407(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9408 github.com/goccy/spidermonkeywasm2go/p5.Fn9408
func Fn9408(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9409 github.com/goccy/spidermonkeywasm2go/p7.Fn9409
func Fn9409(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9411 github.com/goccy/spidermonkeywasm2go/p5.Fn9411
func Fn9411(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9412 github.com/goccy/spidermonkeywasm2go/p5.Fn9412
func Fn9412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn9465 github.com/goccy/spidermonkeywasm2go/p5.Fn9465
func Fn9465(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9466 github.com/goccy/spidermonkeywasm2go/p2.Fn9466
func Fn9466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname Fn9469 github.com/goccy/spidermonkeywasm2go/p5.Fn9469
func Fn9469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn9475 github.com/goccy/spidermonkeywasm2go/p5.Fn9475
func Fn9475(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9482 github.com/goccy/spidermonkeywasm2go/p4.Fn9482
func Fn9482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname Fn9525 github.com/goccy/spidermonkeywasm2go/p4.Fn9525
func Fn9525(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9526 github.com/goccy/spidermonkeywasm2go/p3.Fn9526
func Fn9526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn9559 github.com/goccy/spidermonkeywasm2go/p6.Fn9559
func Fn9559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn9562 github.com/goccy/spidermonkeywasm2go/p6.Fn9562
func Fn9562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn9568 github.com/goccy/spidermonkeywasm2go/p6.Fn9568
func Fn9568(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9570 github.com/goccy/spidermonkeywasm2go/p6.Fn9570
func Fn9570(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9600 github.com/goccy/spidermonkeywasm2go/p7.Fn9600
func Fn9600(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9601 github.com/goccy/spidermonkeywasm2go/p7.Fn9601
func Fn9601(m *base.Module, l0 int32)

//go:linkname Fn9602 github.com/goccy/spidermonkeywasm2go/p6.Fn9602
func Fn9602(m *base.Module, l0 int32, l1 float64)

//go:linkname Fn9603 github.com/goccy/spidermonkeywasm2go/p6.Fn9603
func Fn9603(m *base.Module, l0 int32, l1 float64, l2 int32)

//go:linkname Fn9616 github.com/goccy/spidermonkeywasm2go/p5.Fn9616
func Fn9616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn9618 github.com/goccy/spidermonkeywasm2go/p4.Fn9618
func Fn9618(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9632 github.com/goccy/spidermonkeywasm2go/p5.Fn9632
func Fn9632(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9645 github.com/goccy/spidermonkeywasm2go/p6.Fn9645
func Fn9645(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9664 github.com/goccy/spidermonkeywasm2go/p5.Fn9664
func Fn9664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname Fn9670 github.com/goccy/spidermonkeywasm2go/p4.Fn9670
func Fn9670(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9671 github.com/goccy/spidermonkeywasm2go/p5.Fn9671
func Fn9671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn9685 github.com/goccy/spidermonkeywasm2go/p2.Fn9685
func Fn9685(m *base.Module, l0 int32)

//go:linkname Fn9686 github.com/goccy/spidermonkeywasm2go/p3.Fn9686
func Fn9686(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9690 github.com/goccy/spidermonkeywasm2go/p7.Fn9690
func Fn9690(m *base.Module, l0 int32) int32

//go:linkname Fn9692 github.com/goccy/spidermonkeywasm2go/p6.Fn9692
func Fn9692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn9712 github.com/goccy/spidermonkeywasm2go/p7.Fn9712
func Fn9712(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9715 github.com/goccy/spidermonkeywasm2go/p6.Fn9715
func Fn9715(m *base.Module, l0 int32)

//go:linkname Fn9716 github.com/goccy/spidermonkeywasm2go/p6.Fn9716
func Fn9716(m *base.Module, l0 int32)

//go:linkname Fn9717 github.com/goccy/spidermonkeywasm2go/p6.Fn9717
func Fn9717(m *base.Module, l0 int32)

//go:linkname Fn9724 github.com/goccy/spidermonkeywasm2go/p6.Fn9724
func Fn9724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn9726 github.com/goccy/spidermonkeywasm2go/p6.Fn9726
func Fn9726(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9736 github.com/goccy/spidermonkeywasm2go/p5.Fn9736
func Fn9736(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9748 github.com/goccy/spidermonkeywasm2go/p4.Fn9748
func Fn9748(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9749 github.com/goccy/spidermonkeywasm2go/p4.Fn9749
func Fn9749(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9806 github.com/goccy/spidermonkeywasm2go/p7.Fn9806
func Fn9806(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9811 github.com/goccy/spidermonkeywasm2go/p7.Fn9811
func Fn9811(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn10156 github.com/goccy/spidermonkeywasm2go/p6.Fn10156
func Fn10156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10193 github.com/goccy/spidermonkeywasm2go/p5.Fn10193
func Fn10193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn10219 github.com/goccy/spidermonkeywasm2go/p5.Fn10219
func Fn10219(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn10222 github.com/goccy/spidermonkeywasm2go/p7.Fn10222
func Fn10222(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn10223 github.com/goccy/spidermonkeywasm2go/p6.Fn10223
func Fn10223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10224 github.com/goccy/spidermonkeywasm2go/p4.Fn10224
func Fn10224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10237 github.com/goccy/spidermonkeywasm2go/p3.Fn10237
func Fn10237(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn10238 github.com/goccy/spidermonkeywasm2go/p5.Fn10238
func Fn10238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10246 github.com/goccy/spidermonkeywasm2go/p3.Fn10246
func Fn10246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn10262 github.com/goccy/spidermonkeywasm2go/p6.Fn10262
func Fn10262(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn10264 github.com/goccy/spidermonkeywasm2go/p4.Fn10264
func Fn10264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn10267 github.com/goccy/spidermonkeywasm2go/p5.Fn10267
func Fn10267(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn10268 github.com/goccy/spidermonkeywasm2go/p5.Fn10268
func Fn10268(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn10286 github.com/goccy/spidermonkeywasm2go/p6.Fn10286
func Fn10286(m *base.Module, l0 int32)

//go:linkname Fn10287 github.com/goccy/spidermonkeywasm2go/p5.Fn10287
func Fn10287(m *base.Module, l0 int32) int32

//go:linkname Fn10288 github.com/goccy/spidermonkeywasm2go/p5.Fn10288
func Fn10288(m *base.Module, l0 int32)

//go:linkname Fn10289 github.com/goccy/spidermonkeywasm2go/p5.Fn10289
func Fn10289(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn10290 github.com/goccy/spidermonkeywasm2go/p6.Fn10290
func Fn10290(m *base.Module, l0 int32) int32

//go:linkname Fn10291 github.com/goccy/spidermonkeywasm2go/p3.Fn10291
func Fn10291(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn10303 github.com/goccy/spidermonkeywasm2go/p6.Fn10303
func Fn10303(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn10307 github.com/goccy/spidermonkeywasm2go/p7.Fn10307
func Fn10307(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn10312 github.com/goccy/spidermonkeywasm2go/p7.Fn10312
func Fn10312(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn10315 github.com/goccy/spidermonkeywasm2go/p7.Fn10315
func Fn10315(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn10318 github.com/goccy/spidermonkeywasm2go/p7.Fn10318
func Fn10318(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn10320 github.com/goccy/spidermonkeywasm2go/p7.Fn10320
func Fn10320(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn10329 github.com/goccy/spidermonkeywasm2go/p5.Fn10329
func Fn10329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn10331 github.com/goccy/spidermonkeywasm2go/p6.Fn10331
func Fn10331(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn10340 github.com/goccy/spidermonkeywasm2go/p3.Fn10340
func Fn10340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn10351 github.com/goccy/spidermonkeywasm2go/p3.Fn10351
func Fn10351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10382 github.com/goccy/spidermonkeywasm2go/p6.Fn10382
func Fn10382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn10383 github.com/goccy/spidermonkeywasm2go/p5.Fn10383
func Fn10383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10384 github.com/goccy/spidermonkeywasm2go/p4.Fn10384
func Fn10384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname Fn10385 github.com/goccy/spidermonkeywasm2go/p6.Fn10385
func Fn10385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn10386 github.com/goccy/spidermonkeywasm2go/p5.Fn10386
func Fn10386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn10387 github.com/goccy/spidermonkeywasm2go/p6.Fn10387
func Fn10387(m *base.Module, l0 int32) int32

//go:linkname Fn10597 github.com/goccy/spidermonkeywasm2go/p6.Fn10597
func Fn10597(m *base.Module, l0 int32) int32

//go:linkname Fn10616 github.com/goccy/spidermonkeywasm2go/p7.Fn10616
func Fn10616(m *base.Module, l0 int32) int32

//go:linkname Fn10830 github.com/goccy/spidermonkeywasm2go/p6.Fn10830
func Fn10830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10833 github.com/goccy/spidermonkeywasm2go/p6.Fn10833
func Fn10833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn10834 github.com/goccy/spidermonkeywasm2go/p6.Fn10834
func Fn10834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn10856 github.com/goccy/spidermonkeywasm2go/p7.Fn10856
func Fn10856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn10861 github.com/goccy/spidermonkeywasm2go/p5.Fn10861
func Fn10861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn10866 github.com/goccy/spidermonkeywasm2go/p6.Fn10866
func Fn10866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10870 github.com/goccy/spidermonkeywasm2go/p6.Fn10870
func Fn10870(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn10871 github.com/goccy/spidermonkeywasm2go/p5.Fn10871
func Fn10871(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn10976 github.com/goccy/spidermonkeywasm2go/p7.Fn10976
func Fn10976(m *base.Module)

//go:linkname Fn10978 github.com/goccy/spidermonkeywasm2go/p2.Fn10978
func Fn10978(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn11010 github.com/goccy/spidermonkeywasm2go/p6.Fn11010
func Fn11010(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn11013 github.com/goccy/spidermonkeywasm2go/p7.Fn11013
func Fn11013(m *base.Module, l0 int32)

//go:linkname Fn11218 github.com/goccy/spidermonkeywasm2go/p6.Fn11218
func Fn11218(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32)
