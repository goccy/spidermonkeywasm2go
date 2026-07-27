//go:build !amd64 && !arm64

package p3

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "unsafe"
)

//go:linkname Fn40 github.com/goccy/spidermonkeywasm2go/p7.Fn40
func Fn40(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn105 github.com/goccy/spidermonkeywasm2go/p7.Fn105
func Fn105(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname Fn106 github.com/goccy/spidermonkeywasm2go/p7.Fn106
func Fn106(m *base.Module, l0 int64)

//go:linkname Fn117 github.com/goccy/spidermonkeywasm2go/p7.Fn117
func Fn117(m *base.Module, l0 int32)

//go:linkname Fn118 github.com/goccy/spidermonkeywasm2go/p7.Fn118
func Fn118(m *base.Module, l0 int32)

//go:linkname Fn127 github.com/goccy/spidermonkeywasm2go/p6.Fn127
func Fn127(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn128 github.com/goccy/spidermonkeywasm2go/p5.Fn128
func Fn128(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn129 github.com/goccy/spidermonkeywasm2go/p7.Fn129
func Fn129(m *base.Module, l0 int32) int32

//go:linkname Fn130 github.com/goccy/spidermonkeywasm2go/p7.Fn130
func Fn130(m *base.Module, l0 int32)

//go:linkname Fn136 github.com/goccy/spidermonkeywasm2go/p7.Fn136
func Fn136(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn137 github.com/goccy/spidermonkeywasm2go/p7.Fn137
func Fn137(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn138 github.com/goccy/spidermonkeywasm2go/p7.Fn138
func Fn138(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn139 github.com/goccy/spidermonkeywasm2go/p7.Fn139
func Fn139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn141 github.com/goccy/spidermonkeywasm2go/p7.Fn141
func Fn141(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn149 github.com/goccy/spidermonkeywasm2go/p7.Fn149
func Fn149(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn157 github.com/goccy/spidermonkeywasm2go/p7.Fn157
func Fn157(m *base.Module)

//go:linkname Fn159 github.com/goccy/spidermonkeywasm2go/p7.Fn159
func Fn159(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn160 github.com/goccy/spidermonkeywasm2go/p7.Fn160
func Fn160(m *base.Module, l0 int32)

//go:linkname Fn161 github.com/goccy/spidermonkeywasm2go/p7.Fn161
func Fn161(m *base.Module)

//go:linkname Fn163 github.com/goccy/spidermonkeywasm2go/p0.Fn163
func Fn163(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn181 github.com/goccy/spidermonkeywasm2go/p6.Fn181
func Fn181(m *base.Module, l0 int32) int32

//go:linkname Fn192 github.com/goccy/spidermonkeywasm2go/p7.Fn192
func Fn192(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn195 github.com/goccy/spidermonkeywasm2go/p6.Fn195
func Fn195(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn201 github.com/goccy/spidermonkeywasm2go/p5.Fn201
func Fn201(m *base.Module, l0 float64) float64

//go:linkname Fn202 github.com/goccy/spidermonkeywasm2go/p5.Fn202
func Fn202(m *base.Module, l0 float64) float64

//go:linkname Fn203 github.com/goccy/spidermonkeywasm2go/p5.Fn203
func Fn203(m *base.Module, l0 float64) int32

//go:linkname Fn205 github.com/goccy/spidermonkeywasm2go/p4.Fn205
func Fn205(m *base.Module, l0 int32) float64

//go:linkname Fn206 github.com/goccy/spidermonkeywasm2go/p5.Fn206
func Fn206(m *base.Module, l0 int32) int64

//go:linkname Fn207 github.com/goccy/spidermonkeywasm2go/p5.Fn207
func Fn207(m *base.Module, l0 float64) float64

//go:linkname Fn209 github.com/goccy/spidermonkeywasm2go/p6.Fn209
func Fn209(m *base.Module, l0 float64, l1 float64, l2 float64) float64

//go:linkname Fn210 github.com/goccy/spidermonkeywasm2go/p6.Fn210
func Fn210(m *base.Module, l0 float64) float64

//go:linkname Fn211 github.com/goccy/spidermonkeywasm2go/p5.Fn211
func Fn211(m *base.Module, l0 float64) float64

//go:linkname Fn218 github.com/goccy/spidermonkeywasm2go/p7.Fn218
func Fn218(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn231 github.com/goccy/spidermonkeywasm2go/p7.Fn231
func Fn231(m *base.Module, l0 int32)

//go:linkname Fn241 github.com/goccy/spidermonkeywasm2go/p6.Fn241
func Fn241(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn247 github.com/goccy/spidermonkeywasm2go/p6.Fn247
func Fn247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn250 github.com/goccy/spidermonkeywasm2go/p7.Fn250
func Fn250(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn257 github.com/goccy/spidermonkeywasm2go/p4.Fn257
func Fn257(m *base.Module, l0 int64) int64

//go:linkname Fn261 github.com/goccy/spidermonkeywasm2go/p5.Fn261
func Fn261(m *base.Module, l0 int64) int64

//go:linkname Fn278 github.com/goccy/spidermonkeywasm2go/p7.Fn278
func Fn278(m *base.Module, l0 int32) int32

//go:linkname Fn279 github.com/goccy/spidermonkeywasm2go/p7.Fn279
func Fn279(m *base.Module, l0 int32)

//go:linkname Fn285 github.com/goccy/spidermonkeywasm2go/p6.Fn285
func Fn285(m *base.Module, l0 int32) int32

//go:linkname Fn286 github.com/goccy/spidermonkeywasm2go/p7.Fn286
func Fn286(m *base.Module, l0 int32) int32

//go:linkname Fn287 github.com/goccy/spidermonkeywasm2go/p7.Fn287
func Fn287(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn291 github.com/goccy/spidermonkeywasm2go/p6.Fn291
func Fn291(m *base.Module, l0 int32) int32

//go:linkname Fn294 github.com/goccy/spidermonkeywasm2go/p7.Fn294
func Fn294(m *base.Module, l0 int32)

//go:linkname Fn299 github.com/goccy/spidermonkeywasm2go/p6.Fn299
func Fn299(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn303 github.com/goccy/spidermonkeywasm2go/p7.Fn303
func Fn303(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn304 github.com/goccy/spidermonkeywasm2go/p7.Fn304
func Fn304(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn306 github.com/goccy/spidermonkeywasm2go/p6.Fn306
func Fn306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn311 github.com/goccy/spidermonkeywasm2go/p7.Fn311
func Fn311(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn312 github.com/goccy/spidermonkeywasm2go/p7.Fn312
func Fn312(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn314 github.com/goccy/spidermonkeywasm2go/p7.Fn314
func Fn314(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn316 github.com/goccy/spidermonkeywasm2go/p7.Fn316
func Fn316(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn324 github.com/goccy/spidermonkeywasm2go/p6.Fn324
func Fn324(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn346 github.com/goccy/spidermonkeywasm2go/p7.Fn346
func Fn346(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn348 github.com/goccy/spidermonkeywasm2go/p7.Fn348
func Fn348(m *base.Module)

//go:linkname Fn400 github.com/goccy/spidermonkeywasm2go/p7.Fn400
func Fn400(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn404 github.com/goccy/spidermonkeywasm2go/p7.Fn404
func Fn404(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn405 github.com/goccy/spidermonkeywasm2go/p7.Fn405
func Fn405(m *base.Module, l0 int32) int32

//go:linkname Fn407 github.com/goccy/spidermonkeywasm2go/p7.Fn407
func Fn407(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn417 github.com/goccy/spidermonkeywasm2go/p5.Fn417
func Fn417(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn418 github.com/goccy/spidermonkeywasm2go/p6.Fn418
func Fn418(m *base.Module, l0 int32, l1 int64)

//go:linkname Fn422 github.com/goccy/spidermonkeywasm2go/p7.Fn422
func Fn422(m *base.Module, l0 int32)

//go:linkname Fn423 github.com/goccy/spidermonkeywasm2go/p7.Fn423
func Fn423(m *base.Module, l0 int32)

//go:linkname Fn425 github.com/goccy/spidermonkeywasm2go/p7.Fn425
func Fn425(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn429 github.com/goccy/spidermonkeywasm2go/p7.Fn429
func Fn429(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn460 github.com/goccy/spidermonkeywasm2go/p7.Fn460
func Fn460(m *base.Module)

//go:linkname Fn490 github.com/goccy/spidermonkeywasm2go/p5.Fn490
func Fn490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn508 github.com/goccy/spidermonkeywasm2go/p5.Fn508
func Fn508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn510 github.com/goccy/spidermonkeywasm2go/p7.Fn510
func Fn510(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn551 github.com/goccy/spidermonkeywasm2go/p5.Fn551
func Fn551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname Fn558 github.com/goccy/spidermonkeywasm2go/p5.Fn558
func Fn558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn560 github.com/goccy/spidermonkeywasm2go/p5.Fn560
func Fn560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname Fn566 github.com/goccy/spidermonkeywasm2go/p5.Fn566
func Fn566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn597 github.com/goccy/spidermonkeywasm2go/p7.Fn597
func Fn597(m *base.Module, l0 int32)

//go:linkname Fn599 github.com/goccy/spidermonkeywasm2go/p7.Fn599
func Fn599(m *base.Module, l0 int32)

//go:linkname Fn600 github.com/goccy/spidermonkeywasm2go/p7.Fn600
func Fn600(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn688 github.com/goccy/spidermonkeywasm2go/p7.Fn688
func Fn688(m *base.Module, l0 int32) int32

//go:linkname Fn689 github.com/goccy/spidermonkeywasm2go/p7.Fn689
func Fn689(m *base.Module, l0 int32)

//go:linkname Fn693 github.com/goccy/spidermonkeywasm2go/p6.Fn693
func Fn693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn703 github.com/goccy/spidermonkeywasm2go/p7.Fn703
func Fn703(m *base.Module, l0 int32) int32

//go:linkname Fn705 github.com/goccy/spidermonkeywasm2go/p7.Fn705
func Fn705(m *base.Module, l0 int32)

//go:linkname Fn706 github.com/goccy/spidermonkeywasm2go/p7.Fn706
func Fn706(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn716 github.com/goccy/spidermonkeywasm2go/p6.Fn716
func Fn716(m *base.Module, l0 int32) int32

//go:linkname Fn718 github.com/goccy/spidermonkeywasm2go/p7.Fn718
func Fn718(m *base.Module, l0 int32)

//go:linkname Fn749 github.com/goccy/spidermonkeywasm2go/p7.Fn749
func Fn749(m *base.Module, l0 float32) float32

//go:linkname Fn755 github.com/goccy/spidermonkeywasm2go/p7.Fn755
func Fn755(m *base.Module, l0 float32) float32

//go:linkname Fn760 github.com/goccy/spidermonkeywasm2go/p7.Fn760
func Fn760(m *base.Module, l0 int32)

//go:linkname Fn761 github.com/goccy/spidermonkeywasm2go/p6.Fn761
func Fn761(m *base.Module, l0 int32) int32

//go:linkname Fn770 github.com/goccy/spidermonkeywasm2go/p7.Fn770
func Fn770(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn774 github.com/goccy/spidermonkeywasm2go/p7.Fn774
func Fn774(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn777 github.com/goccy/spidermonkeywasm2go/p7.Fn777
func Fn777(m *base.Module, l0 int32) int32

//go:linkname Fn787 github.com/goccy/spidermonkeywasm2go/p7.Fn787
func Fn787(m *base.Module, l0 int32)

//go:linkname Fn805 github.com/goccy/spidermonkeywasm2go/p7.Fn805
func Fn805(m *base.Module, l0 int32) int32

//go:linkname Fn806 github.com/goccy/spidermonkeywasm2go/p4.Fn806
func Fn806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64

//go:linkname Fn808 github.com/goccy/spidermonkeywasm2go/p7.Fn808
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn812 github.com/goccy/spidermonkeywasm2go/p7.Fn812
func Fn812(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn817 github.com/goccy/spidermonkeywasm2go/p7.Fn817
func Fn817(m *base.Module, l0 int32) int32

//go:linkname Fn821 github.com/goccy/spidermonkeywasm2go/p7.Fn821
func Fn821(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn826 github.com/goccy/spidermonkeywasm2go/p7.Fn826
func Fn826(m *base.Module, l0 int32) int32

//go:linkname Fn833 github.com/goccy/spidermonkeywasm2go/p7.Fn833
func Fn833(m *base.Module, l0 int32) int32

//go:linkname Fn839 github.com/goccy/spidermonkeywasm2go/p7.Fn839
func Fn839(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn843 github.com/goccy/spidermonkeywasm2go/p6.Fn843
func Fn843(m *base.Module, l0 int32) int32

//go:linkname Fn845 github.com/goccy/spidermonkeywasm2go/p6.Fn845
func Fn845(m *base.Module, l0 int32) int32

//go:linkname Fn855 github.com/goccy/spidermonkeywasm2go/p7.Fn855
func Fn855(m *base.Module)

//go:linkname Fn856 github.com/goccy/spidermonkeywasm2go/p2.Fn856
func Fn856(m *base.Module, l0 int32, l1 int32, l2 int32) float64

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

//go:linkname Fn870 github.com/goccy/spidermonkeywasm2go/p0.Fn870
func Fn870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32

//go:linkname Fn871 github.com/goccy/spidermonkeywasm2go/p5.Fn871
func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn872 github.com/goccy/spidermonkeywasm2go/p6.Fn872
func Fn872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn876 github.com/goccy/spidermonkeywasm2go/p0.Fn876
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn879 github.com/goccy/spidermonkeywasm2go/p0.Fn879
func Fn879(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn884 github.com/goccy/spidermonkeywasm2go/p7.Fn884
func Fn884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn887 github.com/goccy/spidermonkeywasm2go/p0.Fn887
func Fn887(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn888 github.com/goccy/spidermonkeywasm2go/p0.Fn888
func Fn888(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn889 github.com/goccy/spidermonkeywasm2go/p0.Fn889
func Fn889(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn892 github.com/goccy/spidermonkeywasm2go/p0.Fn892
func Fn892(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname Fn893 github.com/goccy/spidermonkeywasm2go/p6.Fn893
func Fn893(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn895 github.com/goccy/spidermonkeywasm2go/p5.Fn895
func Fn895(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32

//go:linkname Fn896 github.com/goccy/spidermonkeywasm2go/p4.Fn896
func Fn896(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname Fn901 github.com/goccy/spidermonkeywasm2go/p6.Fn901
func Fn901(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname Fn905 github.com/goccy/spidermonkeywasm2go/p6.Fn905
func Fn905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn906 github.com/goccy/spidermonkeywasm2go/p6.Fn906
func Fn906(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn908 github.com/goccy/spidermonkeywasm2go/p0.Fn908
func Fn908(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname Fn909 github.com/goccy/spidermonkeywasm2go/p5.Fn909
func Fn909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn910 github.com/goccy/spidermonkeywasm2go/p6.Fn910
func Fn910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn912 github.com/goccy/spidermonkeywasm2go/p0.Fn912
func Fn912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn913 github.com/goccy/spidermonkeywasm2go/p0.Fn913
func Fn913(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn914 github.com/goccy/spidermonkeywasm2go/p0.Fn914
func Fn914(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn922 github.com/goccy/spidermonkeywasm2go/p6.Fn922
func Fn922(m *base.Module, l0 int32) int32

//go:linkname Fn924 github.com/goccy/spidermonkeywasm2go/p0.Fn924
func Fn924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn925 github.com/goccy/spidermonkeywasm2go/p6.Fn925
func Fn925(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn929 github.com/goccy/spidermonkeywasm2go/p5.Fn929
func Fn929(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn941 github.com/goccy/spidermonkeywasm2go/p6.Fn941
func Fn941(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn953 github.com/goccy/spidermonkeywasm2go/p6.Fn953
func Fn953(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn969 github.com/goccy/spidermonkeywasm2go/p7.Fn969
func Fn969(m *base.Module, l0 int32) int32

//go:linkname Fn970 github.com/goccy/spidermonkeywasm2go/p5.Fn970
func Fn970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn1071 github.com/goccy/spidermonkeywasm2go/p6.Fn1071
func Fn1071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32) int32

//go:linkname Fn1072 github.com/goccy/spidermonkeywasm2go/p5.Fn1072
func Fn1072(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn1074 github.com/goccy/spidermonkeywasm2go/p6.Fn1074
func Fn1074(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn1078 github.com/goccy/spidermonkeywasm2go/p6.Fn1078
func Fn1078(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn1079 github.com/goccy/spidermonkeywasm2go/p6.Fn1079
func Fn1079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1117 github.com/goccy/spidermonkeywasm2go/p0.Fn1117
func Fn1117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn1119 github.com/goccy/spidermonkeywasm2go/p7.Fn1119
func Fn1119(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1121 github.com/goccy/spidermonkeywasm2go/p0.Fn1121
func Fn1121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1123 github.com/goccy/spidermonkeywasm2go/p0.Fn1123
func Fn1123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn1124 github.com/goccy/spidermonkeywasm2go/p0.Fn1124
func Fn1124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn1125 github.com/goccy/spidermonkeywasm2go/p0.Fn1125
func Fn1125(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1126 github.com/goccy/spidermonkeywasm2go/p0.Fn1126
func Fn1126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1128 github.com/goccy/spidermonkeywasm2go/p0.Fn1128
func Fn1128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1129 github.com/goccy/spidermonkeywasm2go/p6.Fn1129
func Fn1129(m *base.Module, l0 int32) int32

//go:linkname Fn1137 github.com/goccy/spidermonkeywasm2go/p0.Fn1137
func Fn1137(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn1145 github.com/goccy/spidermonkeywasm2go/p0.Fn1145
func Fn1145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1146 github.com/goccy/spidermonkeywasm2go/p0.Fn1146
func Fn1146(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1154 github.com/goccy/spidermonkeywasm2go/p0.Fn1154
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1156 github.com/goccy/spidermonkeywasm2go/p0.Fn1156
func Fn1156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn1157 github.com/goccy/spidermonkeywasm2go/p0.Fn1157
func Fn1157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1159 github.com/goccy/spidermonkeywasm2go/p0.Fn1159
func Fn1159(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1163 github.com/goccy/spidermonkeywasm2go/p6.Fn1163
func Fn1163(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn1165 github.com/goccy/spidermonkeywasm2go/p5.Fn1165
func Fn1165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn1166 github.com/goccy/spidermonkeywasm2go/p6.Fn1166
func Fn1166(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn1168 github.com/goccy/spidermonkeywasm2go/p0.Fn1168
func Fn1168(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1169 github.com/goccy/spidermonkeywasm2go/p0.Fn1169
func Fn1169(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1171 github.com/goccy/spidermonkeywasm2go/p0.Fn1171
func Fn1171(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1173 github.com/goccy/spidermonkeywasm2go/p6.Fn1173
func Fn1173(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1174 github.com/goccy/spidermonkeywasm2go/p0.Fn1174
func Fn1174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn1199 github.com/goccy/spidermonkeywasm2go/p6.Fn1199
func Fn1199(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn1200 github.com/goccy/spidermonkeywasm2go/p5.Fn1200
func Fn1200(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1201 github.com/goccy/spidermonkeywasm2go/p6.Fn1201
func Fn1201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn1214 github.com/goccy/spidermonkeywasm2go/p4.Fn1214
func Fn1214(m *base.Module, l0 float64, l1 float64) float64

//go:linkname Fn1307 github.com/goccy/spidermonkeywasm2go/p0.Fn1307
func Fn1307(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1310 github.com/goccy/spidermonkeywasm2go/p6.Fn1310
func Fn1310(m *base.Module, l0 int32) int32

//go:linkname Fn1311 github.com/goccy/spidermonkeywasm2go/p6.Fn1311
func Fn1311(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn1318 github.com/goccy/spidermonkeywasm2go/p4.Fn1318
func Fn1318(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1335 github.com/goccy/spidermonkeywasm2go/p0.Fn1335
func Fn1335(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1351 github.com/goccy/spidermonkeywasm2go/p6.Fn1351
func Fn1351(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn1352 github.com/goccy/spidermonkeywasm2go/p6.Fn1352
func Fn1352(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1390 github.com/goccy/spidermonkeywasm2go/p7.Fn1390
func Fn1390(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1391 github.com/goccy/spidermonkeywasm2go/p6.Fn1391
func Fn1391(m *base.Module, l0 int32) int32

//go:linkname Fn1392 github.com/goccy/spidermonkeywasm2go/p4.Fn1392
func Fn1392(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1393 github.com/goccy/spidermonkeywasm2go/p6.Fn1393
func Fn1393(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1441 github.com/goccy/spidermonkeywasm2go/p0.Fn1441
func Fn1441(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1444 github.com/goccy/spidermonkeywasm2go/p0.Fn1444
func Fn1444(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1445 github.com/goccy/spidermonkeywasm2go/p7.Fn1445
func Fn1445(m *base.Module, l0 int32) int32

//go:linkname Fn1471 github.com/goccy/spidermonkeywasm2go/p6.Fn1471
func Fn1471(m *base.Module, l0 int32, l1 int32) int64

//go:linkname Fn1473 github.com/goccy/spidermonkeywasm2go/p0.Fn1473
func Fn1473(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1480 github.com/goccy/spidermonkeywasm2go/p0.Fn1480
func Fn1480(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn1481 github.com/goccy/spidermonkeywasm2go/p6.Fn1481
func Fn1481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1482 github.com/goccy/spidermonkeywasm2go/p5.Fn1482
func Fn1482(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1484 github.com/goccy/spidermonkeywasm2go/p7.Fn1484
func Fn1484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1486 github.com/goccy/spidermonkeywasm2go/p0.Fn1486
func Fn1486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn1488 github.com/goccy/spidermonkeywasm2go/p5.Fn1488
func Fn1488(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1494 github.com/goccy/spidermonkeywasm2go/p6.Fn1494
func Fn1494(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname Fn1497 github.com/goccy/spidermonkeywasm2go/p5.Fn1497
func Fn1497(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1498 github.com/goccy/spidermonkeywasm2go/p6.Fn1498
func Fn1498(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn1499 github.com/goccy/spidermonkeywasm2go/p7.Fn1499
func Fn1499(m *base.Module, l0 int32)

//go:linkname Fn1500 github.com/goccy/spidermonkeywasm2go/p6.Fn1500
func Fn1500(m *base.Module, l0 int32)

//go:linkname Fn1501 github.com/goccy/spidermonkeywasm2go/p5.Fn1501
func Fn1501(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1502 github.com/goccy/spidermonkeywasm2go/p6.Fn1502
func Fn1502(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1507 github.com/goccy/spidermonkeywasm2go/p7.Fn1507
func Fn1507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn1509 github.com/goccy/spidermonkeywasm2go/p0.Fn1509
func Fn1509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1510 github.com/goccy/spidermonkeywasm2go/p0.Fn1510
func Fn1510(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn1511 github.com/goccy/spidermonkeywasm2go/p1.Fn1511
func Fn1511(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1525 github.com/goccy/spidermonkeywasm2go/p7.Fn1525
func Fn1525(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1531 github.com/goccy/spidermonkeywasm2go/p6.Fn1531
func Fn1531(m *base.Module, l0 int32) int32

//go:linkname Fn1536 github.com/goccy/spidermonkeywasm2go/p0.Fn1536
func Fn1536(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn1537 github.com/goccy/spidermonkeywasm2go/p7.Fn1537
func Fn1537(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1538 github.com/goccy/spidermonkeywasm2go/p7.Fn1538
func Fn1538(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1539 github.com/goccy/spidermonkeywasm2go/p0.Fn1539
func Fn1539(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn1543 github.com/goccy/spidermonkeywasm2go/p7.Fn1543
func Fn1543(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1551 github.com/goccy/spidermonkeywasm2go/p7.Fn1551
func Fn1551(m *base.Module, l0 int32) int32

//go:linkname Fn1552 github.com/goccy/spidermonkeywasm2go/p5.Fn1552
func Fn1552(m *base.Module, l0 float64, l1 float64, l2 float64) float64

//go:linkname Fn1558 github.com/goccy/spidermonkeywasm2go/p6.Fn1558
func Fn1558(m *base.Module, l0 int32, l1 float64) float64

//go:linkname Fn1564 github.com/goccy/spidermonkeywasm2go/p6.Fn1564
func Fn1564(m *base.Module, l0 int32, l1 int32, l2 float64) int32

//go:linkname Fn1565 github.com/goccy/spidermonkeywasm2go/p1.Fn1565
func Fn1565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1566 github.com/goccy/spidermonkeywasm2go/p7.Fn1566
func Fn1566(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1624 github.com/goccy/spidermonkeywasm2go/p4.Fn1624
func Fn1624(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1637 github.com/goccy/spidermonkeywasm2go/p6.Fn1637
func Fn1637(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1639 github.com/goccy/spidermonkeywasm2go/p7.Fn1639
func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1661 github.com/goccy/spidermonkeywasm2go/p4.Fn1661
func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1662 github.com/goccy/spidermonkeywasm2go/p0.Fn1662
func Fn1662(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1663 github.com/goccy/spidermonkeywasm2go/p0.Fn1663
func Fn1663(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1664 github.com/goccy/spidermonkeywasm2go/p6.Fn1664
func Fn1664(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn1665 github.com/goccy/spidermonkeywasm2go/p6.Fn1665
func Fn1665(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn1669 github.com/goccy/spidermonkeywasm2go/p7.Fn1669
func Fn1669(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1674 github.com/goccy/spidermonkeywasm2go/p0.Fn1674
func Fn1674(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1684 github.com/goccy/spidermonkeywasm2go/p6.Fn1684
func Fn1684(m *base.Module, l0 int32, l1 float64, l2 int32) int32

//go:linkname Fn1685 github.com/goccy/spidermonkeywasm2go/p7.Fn1685
func Fn1685(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1702 github.com/goccy/spidermonkeywasm2go/p0.Fn1702
func Fn1702(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1704 github.com/goccy/spidermonkeywasm2go/p0.Fn1704
func Fn1704(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1791 github.com/goccy/spidermonkeywasm2go/p7.Fn1791
func Fn1791(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1802 github.com/goccy/spidermonkeywasm2go/p7.Fn1802
func Fn1802(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1804 github.com/goccy/spidermonkeywasm2go/p7.Fn1804
func Fn1804(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1813 github.com/goccy/spidermonkeywasm2go/p6.Fn1813
func Fn1813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn1814 github.com/goccy/spidermonkeywasm2go/p7.Fn1814
func Fn1814(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1820 github.com/goccy/spidermonkeywasm2go/p6.Fn1820
func Fn1820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn1824 github.com/goccy/spidermonkeywasm2go/p7.Fn1824
func Fn1824(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn1848 github.com/goccy/spidermonkeywasm2go/p6.Fn1848
func Fn1848(m *base.Module, l0 int32) int32

//go:linkname Fn1849 github.com/goccy/spidermonkeywasm2go/p6.Fn1849
func Fn1849(m *base.Module, l0 int32) int32

//go:linkname Fn1850 github.com/goccy/spidermonkeywasm2go/p6.Fn1850
func Fn1850(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1857 github.com/goccy/spidermonkeywasm2go/p5.Fn1857
func Fn1857(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn1860 github.com/goccy/spidermonkeywasm2go/p5.Fn1860
func Fn1860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn1861 github.com/goccy/spidermonkeywasm2go/p0.Fn1861
func Fn1861(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn1888 github.com/goccy/spidermonkeywasm2go/p0.Fn1888
func Fn1888(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1889 github.com/goccy/spidermonkeywasm2go/p7.Fn1889
func Fn1889(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn1890 github.com/goccy/spidermonkeywasm2go/p5.Fn1890
func Fn1890(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn1891 github.com/goccy/spidermonkeywasm2go/p0.Fn1891
func Fn1891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn1896 github.com/goccy/spidermonkeywasm2go/p5.Fn1896
func Fn1896(m *base.Module, l0 int64, l1 int32, l2 int32) int32

//go:linkname Fn1908 github.com/goccy/spidermonkeywasm2go/p6.Fn1908
func Fn1908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn1911 github.com/goccy/spidermonkeywasm2go/p6.Fn1911
func Fn1911(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32

//go:linkname Fn1914 github.com/goccy/spidermonkeywasm2go/p7.Fn1914
func Fn1914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn1915 github.com/goccy/spidermonkeywasm2go/p7.Fn1915
func Fn1915(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1931 github.com/goccy/spidermonkeywasm2go/p6.Fn1931
func Fn1931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn1932 github.com/goccy/spidermonkeywasm2go/p7.Fn1932
func Fn1932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn1933 github.com/goccy/spidermonkeywasm2go/p7.Fn1933
func Fn1933(m *base.Module, l0 int32) int32

//go:linkname Fn1934 github.com/goccy/spidermonkeywasm2go/p7.Fn1934
func Fn1934(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn1935 github.com/goccy/spidermonkeywasm2go/p5.Fn1935
func Fn1935(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn1936 github.com/goccy/spidermonkeywasm2go/p6.Fn1936
func Fn1936(m *base.Module, l0 int32) int32

//go:linkname Fn1956 github.com/goccy/spidermonkeywasm2go/p4.Fn1956
func Fn1956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn1997 github.com/goccy/spidermonkeywasm2go/p0.Fn1997
func Fn1997(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname Fn2019 github.com/goccy/spidermonkeywasm2go/p0.Fn2019
func Fn2019(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2021 github.com/goccy/spidermonkeywasm2go/p0.Fn2021
func Fn2021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2037 github.com/goccy/spidermonkeywasm2go/p0.Fn2037
func Fn2037(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2042 github.com/goccy/spidermonkeywasm2go/p5.Fn2042
func Fn2042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2068 github.com/goccy/spidermonkeywasm2go/p7.Fn2068
func Fn2068(m *base.Module, l0 int32) int32

//go:linkname Fn2075 github.com/goccy/spidermonkeywasm2go/p7.Fn2075
func Fn2075(m *base.Module, l0 int32) int32

//go:linkname Fn2084 github.com/goccy/spidermonkeywasm2go/p0.Fn2084
func Fn2084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn2091 github.com/goccy/spidermonkeywasm2go/p7.Fn2091
func Fn2091(m *base.Module, l0 int32) int32

//go:linkname Fn2092 github.com/goccy/spidermonkeywasm2go/p6.Fn2092
func Fn2092(m *base.Module, l0 int32)

//go:linkname Fn2093 github.com/goccy/spidermonkeywasm2go/p6.Fn2093
func Fn2093(m *base.Module, l0 int32)

//go:linkname Fn2096 github.com/goccy/spidermonkeywasm2go/p7.Fn2096
func Fn2096(m *base.Module, l0 int32) int32

//go:linkname Fn2097 github.com/goccy/spidermonkeywasm2go/p0.Fn2097
func Fn2097(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2098 github.com/goccy/spidermonkeywasm2go/p0.Fn2098
func Fn2098(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2099 github.com/goccy/spidermonkeywasm2go/p7.Fn2099
func Fn2099(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2100 github.com/goccy/spidermonkeywasm2go/p0.Fn2100
func Fn2100(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2102 github.com/goccy/spidermonkeywasm2go/p0.Fn2102
func Fn2102(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2109 github.com/goccy/spidermonkeywasm2go/p0.Fn2109
func Fn2109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn2117 github.com/goccy/spidermonkeywasm2go/p6.Fn2117
func Fn2117(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2126 github.com/goccy/spidermonkeywasm2go/p7.Fn2126
func Fn2126(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2128 github.com/goccy/spidermonkeywasm2go/p6.Fn2128
func Fn2128(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2133 github.com/goccy/spidermonkeywasm2go/p6.Fn2133
func Fn2133(m *base.Module, l0 int32)

//go:linkname Fn2135 github.com/goccy/spidermonkeywasm2go/p4.Fn2135
func Fn2135(m *base.Module, l0 int32)

//go:linkname Fn2136 github.com/goccy/spidermonkeywasm2go/p7.Fn2136
func Fn2136(m *base.Module, l0 int32) int32

//go:linkname Fn2139 github.com/goccy/spidermonkeywasm2go/p6.Fn2139
func Fn2139(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname Fn2142 github.com/goccy/spidermonkeywasm2go/p7.Fn2142
func Fn2142(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname Fn2143 github.com/goccy/spidermonkeywasm2go/p4.Fn2143
func Fn2143(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname Fn2146 github.com/goccy/spidermonkeywasm2go/p7.Fn2146
func Fn2146(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2149 github.com/goccy/spidermonkeywasm2go/p6.Fn2149
func Fn2149(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn2157 github.com/goccy/spidermonkeywasm2go/p5.Fn2157
func Fn2157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn2182 github.com/goccy/spidermonkeywasm2go/p6.Fn2182
func Fn2182(m *base.Module, l0 int32)

//go:linkname Fn2186 github.com/goccy/spidermonkeywasm2go/p0.Fn2186
func Fn2186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn2226 github.com/goccy/spidermonkeywasm2go/p6.Fn2226
func Fn2226(m *base.Module, l0 int32) int32

//go:linkname Fn2231 github.com/goccy/spidermonkeywasm2go/p6.Fn2231
func Fn2231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2233 github.com/goccy/spidermonkeywasm2go/p6.Fn2233
func Fn2233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2263 github.com/goccy/spidermonkeywasm2go/p6.Fn2263
func Fn2263(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2264 github.com/goccy/spidermonkeywasm2go/p0.Fn2264
func Fn2264(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2286 github.com/goccy/spidermonkeywasm2go/p6.Fn2286
func Fn2286(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn2289 github.com/goccy/spidermonkeywasm2go/p0.Fn2289
func Fn2289(m *base.Module, l0 int32) int32

//go:linkname Fn2290 github.com/goccy/spidermonkeywasm2go/p6.Fn2290
func Fn2290(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2294 github.com/goccy/spidermonkeywasm2go/p0.Fn2294
func Fn2294(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2295 github.com/goccy/spidermonkeywasm2go/p0.Fn2295
func Fn2295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2296 github.com/goccy/spidermonkeywasm2go/p0.Fn2296
func Fn2296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn2300 github.com/goccy/spidermonkeywasm2go/p6.Fn2300
func Fn2300(m *base.Module, l0 int32)

//go:linkname Fn2311 github.com/goccy/spidermonkeywasm2go/p6.Fn2311
func Fn2311(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2312 github.com/goccy/spidermonkeywasm2go/p5.Fn2312
func Fn2312(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2327 github.com/goccy/spidermonkeywasm2go/p0.Fn2327
func Fn2327(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2335 github.com/goccy/spidermonkeywasm2go/p0.Fn2335
func Fn2335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2338 github.com/goccy/spidermonkeywasm2go/p6.Fn2338
func Fn2338(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2348 github.com/goccy/spidermonkeywasm2go/p7.Fn2348
func Fn2348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn2352 github.com/goccy/spidermonkeywasm2go/p0.Fn2352
func Fn2352(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2371 github.com/goccy/spidermonkeywasm2go/p0.Fn2371
func Fn2371(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2372 github.com/goccy/spidermonkeywasm2go/p7.Fn2372
func Fn2372(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2374 github.com/goccy/spidermonkeywasm2go/p5.Fn2374
func Fn2374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2377 github.com/goccy/spidermonkeywasm2go/p7.Fn2377
func Fn2377(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2378 github.com/goccy/spidermonkeywasm2go/p0.Fn2378
func Fn2378(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2447 github.com/goccy/spidermonkeywasm2go/p6.Fn2447
func Fn2447(m *base.Module, l0 int32)

//go:linkname Fn2471 github.com/goccy/spidermonkeywasm2go/p5.Fn2471
func Fn2471(m *base.Module, l0 int32)

//go:linkname Fn2473 github.com/goccy/spidermonkeywasm2go/p5.Fn2473
func Fn2473(m *base.Module, l0 int32) int32

//go:linkname Fn2481 github.com/goccy/spidermonkeywasm2go/p7.Fn2481
func Fn2481(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2482 github.com/goccy/spidermonkeywasm2go/p0.Fn2482
func Fn2482(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2485 github.com/goccy/spidermonkeywasm2go/p6.Fn2485
func Fn2485(m *base.Module, l0 int32)

//go:linkname Fn2491 github.com/goccy/spidermonkeywasm2go/p0.Fn2491
func Fn2491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2495 github.com/goccy/spidermonkeywasm2go/p5.Fn2495
func Fn2495(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2522 github.com/goccy/spidermonkeywasm2go/p4.Fn2522
func Fn2522(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn2528 github.com/goccy/spidermonkeywasm2go/p4.Fn2528
func Fn2528(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn2530 github.com/goccy/spidermonkeywasm2go/p4.Fn2530
func Fn2530(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn2541 github.com/goccy/spidermonkeywasm2go/p2.Fn2541
func Fn2541(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2547 github.com/goccy/spidermonkeywasm2go/p5.Fn2547
func Fn2547(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn2548 github.com/goccy/spidermonkeywasm2go/p6.Fn2548
func Fn2548(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn2567 github.com/goccy/spidermonkeywasm2go/p0.Fn2567
func Fn2567(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2571 github.com/goccy/spidermonkeywasm2go/p6.Fn2571
func Fn2571(m *base.Module, l0 int32)

//go:linkname Fn2572 github.com/goccy/spidermonkeywasm2go/p0.Fn2572
func Fn2572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2573 github.com/goccy/spidermonkeywasm2go/p0.Fn2573
func Fn2573(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2574 github.com/goccy/spidermonkeywasm2go/p0.Fn2574
func Fn2574(m *base.Module, l0 int32) int32

//go:linkname Fn2580 github.com/goccy/spidermonkeywasm2go/p7.Fn2580
func Fn2580(m *base.Module, l0 int32)

//go:linkname Fn2589 github.com/goccy/spidermonkeywasm2go/p0.Fn2589
func Fn2589(m *base.Module, l0 int32) int32

//go:linkname Fn2590 github.com/goccy/spidermonkeywasm2go/p0.Fn2590
func Fn2590(m *base.Module, l0 int32)

//go:linkname Fn2595 github.com/goccy/spidermonkeywasm2go/p0.Fn2595
func Fn2595(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2596 github.com/goccy/spidermonkeywasm2go/p0.Fn2596
func Fn2596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2604 github.com/goccy/spidermonkeywasm2go/p5.Fn2604
func Fn2604(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2610 github.com/goccy/spidermonkeywasm2go/p0.Fn2610
func Fn2610(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2611 github.com/goccy/spidermonkeywasm2go/p0.Fn2611
func Fn2611(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2615 github.com/goccy/spidermonkeywasm2go/p0.Fn2615
func Fn2615(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname Fn2617 github.com/goccy/spidermonkeywasm2go/p0.Fn2617
func Fn2617(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2621 github.com/goccy/spidermonkeywasm2go/p0.Fn2621
func Fn2621(m *base.Module, l0 int32)

//go:linkname Fn2622 github.com/goccy/spidermonkeywasm2go/p0.Fn2622
func Fn2622(m *base.Module, l0 int32)

//go:linkname Fn2625 github.com/goccy/spidermonkeywasm2go/p0.Fn2625
func Fn2625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn2626 github.com/goccy/spidermonkeywasm2go/p0.Fn2626
func Fn2626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn2627 github.com/goccy/spidermonkeywasm2go/p6.Fn2627
func Fn2627(m *base.Module, l0 int32) int32

//go:linkname Fn2628 github.com/goccy/spidermonkeywasm2go/p7.Fn2628
func Fn2628(m *base.Module, l0 int32)

//go:linkname Fn2633 github.com/goccy/spidermonkeywasm2go/p0.Fn2633
func Fn2633(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2636 github.com/goccy/spidermonkeywasm2go/p4.Fn2636
func Fn2636(m *base.Module, l0 int32)

//go:linkname Fn2639 github.com/goccy/spidermonkeywasm2go/p0.Fn2639
func Fn2639(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn2644 github.com/goccy/spidermonkeywasm2go/p0.Fn2644
func Fn2644(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2653 github.com/goccy/spidermonkeywasm2go/p0.Fn2653
func Fn2653(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2655 github.com/goccy/spidermonkeywasm2go/p0.Fn2655
func Fn2655(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2664 github.com/goccy/spidermonkeywasm2go/p0.Fn2664
func Fn2664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname Fn2675 github.com/goccy/spidermonkeywasm2go/p6.Fn2675
func Fn2675(m *base.Module, l0 int32)

//go:linkname Fn2676 github.com/goccy/spidermonkeywasm2go/p0.Fn2676
func Fn2676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn2678 github.com/goccy/spidermonkeywasm2go/p0.Fn2678
func Fn2678(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2685 github.com/goccy/spidermonkeywasm2go/p0.Fn2685
func Fn2685(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2723 github.com/goccy/spidermonkeywasm2go/p6.Fn2723
func Fn2723(m *base.Module, l0 int32) int32

//go:linkname Fn2742 github.com/goccy/spidermonkeywasm2go/p0.Fn2742
func Fn2742(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2751 github.com/goccy/spidermonkeywasm2go/p7.Fn2751
func Fn2751(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn2753 github.com/goccy/spidermonkeywasm2go/p0.Fn2753
func Fn2753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn2754 github.com/goccy/spidermonkeywasm2go/p7.Fn2754
func Fn2754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn2755 github.com/goccy/spidermonkeywasm2go/p7.Fn2755
func Fn2755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2756 github.com/goccy/spidermonkeywasm2go/p4.Fn2756
func Fn2756(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2759 github.com/goccy/spidermonkeywasm2go/p0.Fn2759
func Fn2759(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2761 github.com/goccy/spidermonkeywasm2go/p7.Fn2761
func Fn2761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2764 github.com/goccy/spidermonkeywasm2go/p0.Fn2764
func Fn2764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2765 github.com/goccy/spidermonkeywasm2go/p0.Fn2765
func Fn2765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn2766 github.com/goccy/spidermonkeywasm2go/p0.Fn2766
func Fn2766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn2768 github.com/goccy/spidermonkeywasm2go/p0.Fn2768
func Fn2768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2772 github.com/goccy/spidermonkeywasm2go/p0.Fn2772
func Fn2772(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2774 github.com/goccy/spidermonkeywasm2go/p0.Fn2774
func Fn2774(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2775 github.com/goccy/spidermonkeywasm2go/p4.Fn2775
func Fn2775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn2776 github.com/goccy/spidermonkeywasm2go/p4.Fn2776
func Fn2776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2777 github.com/goccy/spidermonkeywasm2go/p6.Fn2777
func Fn2777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2778 github.com/goccy/spidermonkeywasm2go/p7.Fn2778
func Fn2778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2780 github.com/goccy/spidermonkeywasm2go/p0.Fn2780
func Fn2780(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2785 github.com/goccy/spidermonkeywasm2go/p0.Fn2785
func Fn2785(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2786 github.com/goccy/spidermonkeywasm2go/p0.Fn2786
func Fn2786(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2787 github.com/goccy/spidermonkeywasm2go/p0.Fn2787
func Fn2787(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2789 github.com/goccy/spidermonkeywasm2go/p0.Fn2789
func Fn2789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2796 github.com/goccy/spidermonkeywasm2go/p5.Fn2796
func Fn2796(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn2797 github.com/goccy/spidermonkeywasm2go/p4.Fn2797
func Fn2797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2799 github.com/goccy/spidermonkeywasm2go/p0.Fn2799
func Fn2799(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2808 github.com/goccy/spidermonkeywasm2go/p7.Fn2808
func Fn2808(m *base.Module, l0 int32)

//go:linkname Fn2813 github.com/goccy/spidermonkeywasm2go/p6.Fn2813
func Fn2813(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn2821 github.com/goccy/spidermonkeywasm2go/p6.Fn2821
func Fn2821(m *base.Module, l0 int32)

//go:linkname Fn2827 github.com/goccy/spidermonkeywasm2go/p6.Fn2827
func Fn2827(m *base.Module, l0 int32)

//go:linkname Fn2833 github.com/goccy/spidermonkeywasm2go/p6.Fn2833
func Fn2833(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2841 github.com/goccy/spidermonkeywasm2go/p4.Fn2841
func Fn2841(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2846 github.com/goccy/spidermonkeywasm2go/p6.Fn2846
func Fn2846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn2872 github.com/goccy/spidermonkeywasm2go/p2.Fn2872
func Fn2872(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2873 github.com/goccy/spidermonkeywasm2go/p5.Fn2873
func Fn2873(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2875 github.com/goccy/spidermonkeywasm2go/p0.Fn2875
func Fn2875(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2876 github.com/goccy/spidermonkeywasm2go/p0.Fn2876
func Fn2876(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2877 github.com/goccy/spidermonkeywasm2go/p2.Fn2877
func Fn2877(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2878 github.com/goccy/spidermonkeywasm2go/p5.Fn2878
func Fn2878(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2879 github.com/goccy/spidermonkeywasm2go/p6.Fn2879
func Fn2879(m *base.Module, l0 int32) int32

//go:linkname Fn2885 github.com/goccy/spidermonkeywasm2go/p2.Fn2885
func Fn2885(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2888 github.com/goccy/spidermonkeywasm2go/p5.Fn2888
func Fn2888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn2889 github.com/goccy/spidermonkeywasm2go/p6.Fn2889
func Fn2889(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2892 github.com/goccy/spidermonkeywasm2go/p6.Fn2892
func Fn2892(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2893 github.com/goccy/spidermonkeywasm2go/p5.Fn2893
func Fn2893(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn2896 github.com/goccy/spidermonkeywasm2go/p0.Fn2896
func Fn2896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn2897 github.com/goccy/spidermonkeywasm2go/p6.Fn2897
func Fn2897(m *base.Module, l0 int32)

//go:linkname Fn2900 github.com/goccy/spidermonkeywasm2go/p5.Fn2900
func Fn2900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn2901 github.com/goccy/spidermonkeywasm2go/p5.Fn2901
func Fn2901(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn2915 github.com/goccy/spidermonkeywasm2go/p0.Fn2915
func Fn2915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn2920 github.com/goccy/spidermonkeywasm2go/p4.Fn2920
func Fn2920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2921 github.com/goccy/spidermonkeywasm2go/p0.Fn2921
func Fn2921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2925 github.com/goccy/spidermonkeywasm2go/p4.Fn2925
func Fn2925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2927 github.com/goccy/spidermonkeywasm2go/p0.Fn2927
func Fn2927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn2931 github.com/goccy/spidermonkeywasm2go/p0.Fn2931
func Fn2931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn2934 github.com/goccy/spidermonkeywasm2go/p4.Fn2934
func Fn2934(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn2939 github.com/goccy/spidermonkeywasm2go/p6.Fn2939
func Fn2939(m *base.Module, l0 int32) int32

//go:linkname Fn2940 github.com/goccy/spidermonkeywasm2go/p5.Fn2940
func Fn2940(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2945 github.com/goccy/spidermonkeywasm2go/p6.Fn2945
func Fn2945(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn2956 github.com/goccy/spidermonkeywasm2go/p6.Fn2956
func Fn2956(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn2958 github.com/goccy/spidermonkeywasm2go/p6.Fn2958
func Fn2958(m *base.Module, l0 int32) int64

//go:linkname Fn2963 github.com/goccy/spidermonkeywasm2go/p4.Fn2963
func Fn2963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn2974 github.com/goccy/spidermonkeywasm2go/p0.Fn2974
func Fn2974(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2979 github.com/goccy/spidermonkeywasm2go/p4.Fn2979
func Fn2979(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn2987 github.com/goccy/spidermonkeywasm2go/p7.Fn2987
func Fn2987(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn2992 github.com/goccy/spidermonkeywasm2go/p0.Fn2992
func Fn2992(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3006 github.com/goccy/spidermonkeywasm2go/p0.Fn3006
func Fn3006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname Fn3019 github.com/goccy/spidermonkeywasm2go/p6.Fn3019
func Fn3019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3021 github.com/goccy/spidermonkeywasm2go/p6.Fn3021
func Fn3021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3038 github.com/goccy/spidermonkeywasm2go/p6.Fn3038
func Fn3038(m *base.Module, l0 int32)

//go:linkname Fn3040 github.com/goccy/spidermonkeywasm2go/p5.Fn3040
func Fn3040(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn3043 github.com/goccy/spidermonkeywasm2go/p6.Fn3043
func Fn3043(m *base.Module, l0 int32) int32

//go:linkname Fn3044 github.com/goccy/spidermonkeywasm2go/p6.Fn3044
func Fn3044(m *base.Module, l0 int32) int32

//go:linkname Fn3079 github.com/goccy/spidermonkeywasm2go/p0.Fn3079
func Fn3079(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3080 github.com/goccy/spidermonkeywasm2go/p0.Fn3080
func Fn3080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3082 github.com/goccy/spidermonkeywasm2go/p6.Fn3082
func Fn3082(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn3089 github.com/goccy/spidermonkeywasm2go/p6.Fn3089
func Fn3089(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn3093 github.com/goccy/spidermonkeywasm2go/p6.Fn3093
func Fn3093(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3096 github.com/goccy/spidermonkeywasm2go/p6.Fn3096
func Fn3096(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn3139 github.com/goccy/spidermonkeywasm2go/p6.Fn3139
func Fn3139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3140 github.com/goccy/spidermonkeywasm2go/p4.Fn3140
func Fn3140(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3141 github.com/goccy/spidermonkeywasm2go/p5.Fn3141
func Fn3141(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3193 github.com/goccy/spidermonkeywasm2go/p6.Fn3193
func Fn3193(m *base.Module, l0 float64) float64

//go:linkname Fn3194 github.com/goccy/spidermonkeywasm2go/p2.Fn3194
func Fn3194(m *base.Module, l0 int32) int32

//go:linkname Fn3196 github.com/goccy/spidermonkeywasm2go/p2.Fn3196
func Fn3196(m *base.Module, l0 int32)

//go:linkname Fn3197 github.com/goccy/spidermonkeywasm2go/p7.Fn3197
func Fn3197(m *base.Module, l0 int32)

//go:linkname Fn3198 github.com/goccy/spidermonkeywasm2go/p0.Fn3198
func Fn3198(m *base.Module, l0 int32) int32

//go:linkname Fn3200 github.com/goccy/spidermonkeywasm2go/p6.Fn3200
func Fn3200(m *base.Module, l0 int32) int32

//go:linkname Fn3201 github.com/goccy/spidermonkeywasm2go/p7.Fn3201
func Fn3201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3202 github.com/goccy/spidermonkeywasm2go/p7.Fn3202
func Fn3202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3203 github.com/goccy/spidermonkeywasm2go/p6.Fn3203
func Fn3203(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn3211 github.com/goccy/spidermonkeywasm2go/p0.Fn3211
func Fn3211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn3232 github.com/goccy/spidermonkeywasm2go/p0.Fn3232
func Fn3232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3241 github.com/goccy/spidermonkeywasm2go/p6.Fn3241
func Fn3241(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn3250 github.com/goccy/spidermonkeywasm2go/p0.Fn3250
func Fn3250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3252 github.com/goccy/spidermonkeywasm2go/p0.Fn3252
func Fn3252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn3273 github.com/goccy/spidermonkeywasm2go/p0.Fn3273
func Fn3273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3524 github.com/goccy/spidermonkeywasm2go/p6.Fn3524
func Fn3524(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32

//go:linkname Fn3525 github.com/goccy/spidermonkeywasm2go/p7.Fn3525
func Fn3525(m *base.Module, l0 int32)

//go:linkname Fn3537 github.com/goccy/spidermonkeywasm2go/p7.Fn3537
func Fn3537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3545 github.com/goccy/spidermonkeywasm2go/p7.Fn3545
func Fn3545(m *base.Module, l0 int32)

//go:linkname Fn3568 github.com/goccy/spidermonkeywasm2go/p2.Fn3568
func Fn3568(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3569 github.com/goccy/spidermonkeywasm2go/p0.Fn3569
func Fn3569(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3571 github.com/goccy/spidermonkeywasm2go/p6.Fn3571
func Fn3571(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3574 github.com/goccy/spidermonkeywasm2go/p7.Fn3574
func Fn3574(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3578 github.com/goccy/spidermonkeywasm2go/p7.Fn3578
func Fn3578(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3582 github.com/goccy/spidermonkeywasm2go/p0.Fn3582
func Fn3582(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3584 github.com/goccy/spidermonkeywasm2go/p0.Fn3584
func Fn3584(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3585 github.com/goccy/spidermonkeywasm2go/p0.Fn3585
func Fn3585(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3586 github.com/goccy/spidermonkeywasm2go/p0.Fn3586
func Fn3586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3592 github.com/goccy/spidermonkeywasm2go/p0.Fn3592
func Fn3592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3595 github.com/goccy/spidermonkeywasm2go/p0.Fn3595
func Fn3595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3596 github.com/goccy/spidermonkeywasm2go/p0.Fn3596
func Fn3596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3602 github.com/goccy/spidermonkeywasm2go/p0.Fn3602
func Fn3602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3603 github.com/goccy/spidermonkeywasm2go/p0.Fn3603
func Fn3603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3605 github.com/goccy/spidermonkeywasm2go/p0.Fn3605
func Fn3605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3606 github.com/goccy/spidermonkeywasm2go/p0.Fn3606
func Fn3606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3608 github.com/goccy/spidermonkeywasm2go/p6.Fn3608
func Fn3608(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3610 github.com/goccy/spidermonkeywasm2go/p0.Fn3610
func Fn3610(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3612 github.com/goccy/spidermonkeywasm2go/p7.Fn3612
func Fn3612(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3613 github.com/goccy/spidermonkeywasm2go/p2.Fn3613
func Fn3613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname Fn3621 github.com/goccy/spidermonkeywasm2go/p6.Fn3621
func Fn3621(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3623 github.com/goccy/spidermonkeywasm2go/p2.Fn3623
func Fn3623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn3630 github.com/goccy/spidermonkeywasm2go/p6.Fn3630
func Fn3630(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3631 github.com/goccy/spidermonkeywasm2go/p6.Fn3631
func Fn3631(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn3635 github.com/goccy/spidermonkeywasm2go/p6.Fn3635
func Fn3635(m *base.Module, l0 int32)

//go:linkname Fn3650 github.com/goccy/spidermonkeywasm2go/p6.Fn3650
func Fn3650(m *base.Module, l0 int32)

//go:linkname Fn3667 github.com/goccy/spidermonkeywasm2go/p5.Fn3667
func Fn3667(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3674 github.com/goccy/spidermonkeywasm2go/p5.Fn3674
func Fn3674(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn3679 github.com/goccy/spidermonkeywasm2go/p0.Fn3679
func Fn3679(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3682 github.com/goccy/spidermonkeywasm2go/p0.Fn3682
func Fn3682(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3709 github.com/goccy/spidermonkeywasm2go/p5.Fn3709
func Fn3709(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3755 github.com/goccy/spidermonkeywasm2go/p0.Fn3755
func Fn3755(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3767 github.com/goccy/spidermonkeywasm2go/p6.Fn3767
func Fn3767(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3768 github.com/goccy/spidermonkeywasm2go/p6.Fn3768
func Fn3768(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3781 github.com/goccy/spidermonkeywasm2go/p6.Fn3781
func Fn3781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn3782 github.com/goccy/spidermonkeywasm2go/p4.Fn3782
func Fn3782(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn3801 github.com/goccy/spidermonkeywasm2go/p0.Fn3801
func Fn3801(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3857 github.com/goccy/spidermonkeywasm2go/p6.Fn3857
func Fn3857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3858 github.com/goccy/spidermonkeywasm2go/p0.Fn3858
func Fn3858(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3859 github.com/goccy/spidermonkeywasm2go/p0.Fn3859
func Fn3859(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3860 github.com/goccy/spidermonkeywasm2go/p0.Fn3860
func Fn3860(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3861 github.com/goccy/spidermonkeywasm2go/p0.Fn3861
func Fn3861(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3862 github.com/goccy/spidermonkeywasm2go/p0.Fn3862
func Fn3862(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3863 github.com/goccy/spidermonkeywasm2go/p0.Fn3863
func Fn3863(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3864 github.com/goccy/spidermonkeywasm2go/p0.Fn3864
func Fn3864(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3865 github.com/goccy/spidermonkeywasm2go/p0.Fn3865
func Fn3865(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3866 github.com/goccy/spidermonkeywasm2go/p0.Fn3866
func Fn3866(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3867 github.com/goccy/spidermonkeywasm2go/p0.Fn3867
func Fn3867(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3868 github.com/goccy/spidermonkeywasm2go/p0.Fn3868
func Fn3868(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3869 github.com/goccy/spidermonkeywasm2go/p0.Fn3869
func Fn3869(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn3911 github.com/goccy/spidermonkeywasm2go/p0.Fn3911
func Fn3911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3913 github.com/goccy/spidermonkeywasm2go/p0.Fn3913
func Fn3913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3914 github.com/goccy/spidermonkeywasm2go/p5.Fn3914
func Fn3914(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32

//go:linkname Fn3915 github.com/goccy/spidermonkeywasm2go/p0.Fn3915
func Fn3915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3917 github.com/goccy/spidermonkeywasm2go/p0.Fn3917
func Fn3917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3919 github.com/goccy/spidermonkeywasm2go/p0.Fn3919
func Fn3919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3921 github.com/goccy/spidermonkeywasm2go/p0.Fn3921
func Fn3921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3923 github.com/goccy/spidermonkeywasm2go/p0.Fn3923
func Fn3923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3925 github.com/goccy/spidermonkeywasm2go/p0.Fn3925
func Fn3925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3927 github.com/goccy/spidermonkeywasm2go/p0.Fn3927
func Fn3927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3929 github.com/goccy/spidermonkeywasm2go/p0.Fn3929
func Fn3929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3931 github.com/goccy/spidermonkeywasm2go/p0.Fn3931
func Fn3931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn3933 github.com/goccy/spidermonkeywasm2go/p0.Fn3933
func Fn3933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn4071 github.com/goccy/spidermonkeywasm2go/p6.Fn4071
func Fn4071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn4074 github.com/goccy/spidermonkeywasm2go/p5.Fn4074
func Fn4074(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32)

//go:linkname Fn4075 github.com/goccy/spidermonkeywasm2go/p5.Fn4075
func Fn4075(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32)

//go:linkname Fn4076 github.com/goccy/spidermonkeywasm2go/p5.Fn4076
func Fn4076(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32)

//go:linkname Fn4077 github.com/goccy/spidermonkeywasm2go/p5.Fn4077
func Fn4077(m *base.Module, l0 int32, l1 float32, l2 int32, l3 int32)

//go:linkname Fn4078 github.com/goccy/spidermonkeywasm2go/p5.Fn4078
func Fn4078(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32)

//go:linkname Fn4079 github.com/goccy/spidermonkeywasm2go/p5.Fn4079
func Fn4079(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32)

//go:linkname Fn4080 github.com/goccy/spidermonkeywasm2go/p5.Fn4080
func Fn4080(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32)

//go:linkname Fn4082 github.com/goccy/spidermonkeywasm2go/p5.Fn4082
func Fn4082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn4083 github.com/goccy/spidermonkeywasm2go/p6.Fn4083
func Fn4083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64

//go:linkname Fn4084 github.com/goccy/spidermonkeywasm2go/p5.Fn4084
func Fn4084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64

//go:linkname Fn4085 github.com/goccy/spidermonkeywasm2go/p5.Fn4085
func Fn4085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64

//go:linkname Fn4086 github.com/goccy/spidermonkeywasm2go/p5.Fn4086
func Fn4086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64

//go:linkname Fn4087 github.com/goccy/spidermonkeywasm2go/p6.Fn4087
func Fn4087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64

//go:linkname Fn4088 github.com/goccy/spidermonkeywasm2go/p5.Fn4088
func Fn4088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64

//go:linkname Fn4089 github.com/goccy/spidermonkeywasm2go/p5.Fn4089
func Fn4089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64

//go:linkname Fn4090 github.com/goccy/spidermonkeywasm2go/p5.Fn4090
func Fn4090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64

//go:linkname Fn4091 github.com/goccy/spidermonkeywasm2go/p6.Fn4091
func Fn4091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64

//go:linkname Fn4092 github.com/goccy/spidermonkeywasm2go/p5.Fn4092
func Fn4092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64

//go:linkname Fn4093 github.com/goccy/spidermonkeywasm2go/p6.Fn4093
func Fn4093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64

//go:linkname Fn4101 github.com/goccy/spidermonkeywasm2go/p6.Fn4101
func Fn4101(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn4102 github.com/goccy/spidermonkeywasm2go/p6.Fn4102
func Fn4102(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn4103 github.com/goccy/spidermonkeywasm2go/p6.Fn4103
func Fn4103(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn4104 github.com/goccy/spidermonkeywasm2go/p6.Fn4104
func Fn4104(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn4133 github.com/goccy/spidermonkeywasm2go/p5.Fn4133
func Fn4133(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4134 github.com/goccy/spidermonkeywasm2go/p5.Fn4134
func Fn4134(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4137 github.com/goccy/spidermonkeywasm2go/p6.Fn4137
func Fn4137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn4140 github.com/goccy/spidermonkeywasm2go/p6.Fn4140
func Fn4140(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4223 github.com/goccy/spidermonkeywasm2go/p6.Fn4223
func Fn4223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn4231 github.com/goccy/spidermonkeywasm2go/p6.Fn4231
func Fn4231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn4232 github.com/goccy/spidermonkeywasm2go/p7.Fn4232
func Fn4232(m *base.Module, l0 int32)

//go:linkname Fn4233 github.com/goccy/spidermonkeywasm2go/p7.Fn4233
func Fn4233(m *base.Module, l0 int32)

//go:linkname Fn4239 github.com/goccy/spidermonkeywasm2go/p6.Fn4239
func Fn4239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn4240 github.com/goccy/spidermonkeywasm2go/p7.Fn4240
func Fn4240(m *base.Module, l0 int32)

//go:linkname Fn4247 github.com/goccy/spidermonkeywasm2go/p6.Fn4247
func Fn4247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn4248 github.com/goccy/spidermonkeywasm2go/p6.Fn4248
func Fn4248(m *base.Module, l0 int32) int32

//go:linkname Fn4259 github.com/goccy/spidermonkeywasm2go/p6.Fn4259
func Fn4259(m *base.Module, l0 int32) int32

//go:linkname Fn4263 github.com/goccy/spidermonkeywasm2go/p7.Fn4263
func Fn4263(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn4269 github.com/goccy/spidermonkeywasm2go/p6.Fn4269
func Fn4269(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4276 github.com/goccy/spidermonkeywasm2go/p2.Fn4276
func Fn4276(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4277 github.com/goccy/spidermonkeywasm2go/p6.Fn4277
func Fn4277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn4291 github.com/goccy/spidermonkeywasm2go/p4.Fn4291
func Fn4291(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4313 github.com/goccy/spidermonkeywasm2go/p4.Fn4313
func Fn4313(m *base.Module, l0 int32) int32

//go:linkname Fn4335 github.com/goccy/spidermonkeywasm2go/p7.Fn4335
func Fn4335(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4354 github.com/goccy/spidermonkeywasm2go/p4.Fn4354
func Fn4354(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4364 github.com/goccy/spidermonkeywasm2go/p7.Fn4364
func Fn4364(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4365 github.com/goccy/spidermonkeywasm2go/p6.Fn4365
func Fn4365(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4366 github.com/goccy/spidermonkeywasm2go/p4.Fn4366
func Fn4366(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4377 github.com/goccy/spidermonkeywasm2go/p4.Fn4377
func Fn4377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn4379 github.com/goccy/spidermonkeywasm2go/p5.Fn4379
func Fn4379(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4382 github.com/goccy/spidermonkeywasm2go/p5.Fn4382
func Fn4382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn4383 github.com/goccy/spidermonkeywasm2go/p6.Fn4383
func Fn4383(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4384 github.com/goccy/spidermonkeywasm2go/p2.Fn4384
func Fn4384(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4387 github.com/goccy/spidermonkeywasm2go/p6.Fn4387
func Fn4387(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64)

//go:linkname Fn4393 github.com/goccy/spidermonkeywasm2go/p7.Fn4393
func Fn4393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn4443 github.com/goccy/spidermonkeywasm2go/p7.Fn4443
func Fn4443(m *base.Module, l0 int32)

//go:linkname Fn4453 github.com/goccy/spidermonkeywasm2go/p4.Fn4453
func Fn4453(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4456 github.com/goccy/spidermonkeywasm2go/p5.Fn4456
func Fn4456(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4457 github.com/goccy/spidermonkeywasm2go/p6.Fn4457
func Fn4457(m *base.Module, l0 int32) int32

//go:linkname Fn4458 github.com/goccy/spidermonkeywasm2go/p7.Fn4458
func Fn4458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) int32

//go:linkname Fn4459 github.com/goccy/spidermonkeywasm2go/p7.Fn4459
func Fn4459(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4460 github.com/goccy/spidermonkeywasm2go/p6.Fn4460
func Fn4460(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4461 github.com/goccy/spidermonkeywasm2go/p6.Fn4461
func Fn4461(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4462 github.com/goccy/spidermonkeywasm2go/p6.Fn4462
func Fn4462(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4463 github.com/goccy/spidermonkeywasm2go/p6.Fn4463
func Fn4463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn4464 github.com/goccy/spidermonkeywasm2go/p6.Fn4464
func Fn4464(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4467 github.com/goccy/spidermonkeywasm2go/p6.Fn4467
func Fn4467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn4470 github.com/goccy/spidermonkeywasm2go/p5.Fn4470
func Fn4470(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4472 github.com/goccy/spidermonkeywasm2go/p5.Fn4472
func Fn4472(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn4473 github.com/goccy/spidermonkeywasm2go/p4.Fn4473
func Fn4473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn4474 github.com/goccy/spidermonkeywasm2go/p6.Fn4474
func Fn4474(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4495 github.com/goccy/spidermonkeywasm2go/p6.Fn4495
func Fn4495(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4496 github.com/goccy/spidermonkeywasm2go/p7.Fn4496
func Fn4496(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4499 github.com/goccy/spidermonkeywasm2go/p5.Fn4499
func Fn4499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn4500 github.com/goccy/spidermonkeywasm2go/p6.Fn4500
func Fn4500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn4501 github.com/goccy/spidermonkeywasm2go/p6.Fn4501
func Fn4501(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4502 github.com/goccy/spidermonkeywasm2go/p5.Fn4502
func Fn4502(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4541 github.com/goccy/spidermonkeywasm2go/p2.Fn4541
func Fn4541(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4548 github.com/goccy/spidermonkeywasm2go/p7.Fn4548
func Fn4548(m *base.Module, l0 int32)

//go:linkname Fn4552 github.com/goccy/spidermonkeywasm2go/p5.Fn4552
func Fn4552(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4555 github.com/goccy/spidermonkeywasm2go/p7.Fn4555
func Fn4555(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4556 github.com/goccy/spidermonkeywasm2go/p7.Fn4556
func Fn4556(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4557 github.com/goccy/spidermonkeywasm2go/p6.Fn4557
func Fn4557(m *base.Module, l0 int32) int32

//go:linkname Fn4560 github.com/goccy/spidermonkeywasm2go/p6.Fn4560
func Fn4560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn4561 github.com/goccy/spidermonkeywasm2go/p4.Fn4561
func Fn4561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 float64, l7 int32) int32

//go:linkname Fn4562 github.com/goccy/spidermonkeywasm2go/p6.Fn4562
func Fn4562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn4568 github.com/goccy/spidermonkeywasm2go/p6.Fn4568
func Fn4568(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4582 github.com/goccy/spidermonkeywasm2go/p6.Fn4582
func Fn4582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn4583 github.com/goccy/spidermonkeywasm2go/p6.Fn4583
func Fn4583(m *base.Module, l0 int32) int32

//go:linkname Fn4588 github.com/goccy/spidermonkeywasm2go/p5.Fn4588
func Fn4588(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn4592 github.com/goccy/spidermonkeywasm2go/p6.Fn4592
func Fn4592(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4593 github.com/goccy/spidermonkeywasm2go/p6.Fn4593
func Fn4593(m *base.Module, l0 int32) int32

//go:linkname Fn4594 github.com/goccy/spidermonkeywasm2go/p2.Fn4594
func Fn4594(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn4604 github.com/goccy/spidermonkeywasm2go/p4.Fn4604
func Fn4604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn4610 github.com/goccy/spidermonkeywasm2go/p7.Fn4610
func Fn4610(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4611 github.com/goccy/spidermonkeywasm2go/p6.Fn4611
func Fn4611(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4614 github.com/goccy/spidermonkeywasm2go/p4.Fn4614
func Fn4614(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn4615 github.com/goccy/spidermonkeywasm2go/p7.Fn4615
func Fn4615(m *base.Module, l0 int32) int32

//go:linkname Fn4623 github.com/goccy/spidermonkeywasm2go/p4.Fn4623
func Fn4623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname Fn4645 github.com/goccy/spidermonkeywasm2go/p2.Fn4645
func Fn4645(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4646 github.com/goccy/spidermonkeywasm2go/p5.Fn4646
func Fn4646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname Fn4648 github.com/goccy/spidermonkeywasm2go/p6.Fn4648
func Fn4648(m *base.Module, l0 int32) int32

//go:linkname Fn4669 github.com/goccy/spidermonkeywasm2go/p7.Fn4669
func Fn4669(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn4693 github.com/goccy/spidermonkeywasm2go/p6.Fn4693
func Fn4693(m *base.Module, l0 int32)

//go:linkname Fn4694 github.com/goccy/spidermonkeywasm2go/p6.Fn4694
func Fn4694(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn4704 github.com/goccy/spidermonkeywasm2go/p6.Fn4704
func Fn4704(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn4705 github.com/goccy/spidermonkeywasm2go/p6.Fn4705
func Fn4705(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn4731 github.com/goccy/spidermonkeywasm2go/p4.Fn4731
func Fn4731(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn4741 github.com/goccy/spidermonkeywasm2go/p5.Fn4741
func Fn4741(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn4742 github.com/goccy/spidermonkeywasm2go/p0.Fn4742
func Fn4742(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn4755 github.com/goccy/spidermonkeywasm2go/p7.Fn4755
func Fn4755(m *base.Module, l0 int32)

//go:linkname Fn4772 github.com/goccy/spidermonkeywasm2go/p7.Fn4772
func Fn4772(m *base.Module, l0 int32)

//go:linkname Fn4775 github.com/goccy/spidermonkeywasm2go/p6.Fn4775
func Fn4775(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn4780 github.com/goccy/spidermonkeywasm2go/p5.Fn4780
func Fn4780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn4782 github.com/goccy/spidermonkeywasm2go/p5.Fn4782
func Fn4782(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn4789 github.com/goccy/spidermonkeywasm2go/p5.Fn4789
func Fn4789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn5182 github.com/goccy/spidermonkeywasm2go/p6.Fn5182
func Fn5182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn5192 github.com/goccy/spidermonkeywasm2go/p0.Fn5192
func Fn5192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn5196 github.com/goccy/spidermonkeywasm2go/p0.Fn5196
func Fn5196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname Fn5197 github.com/goccy/spidermonkeywasm2go/p0.Fn5197
func Fn5197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname Fn5198 github.com/goccy/spidermonkeywasm2go/p6.Fn5198
func Fn5198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn5199 github.com/goccy/spidermonkeywasm2go/p2.Fn5199
func Fn5199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn5386 github.com/goccy/spidermonkeywasm2go/p5.Fn5386
func Fn5386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn5387 github.com/goccy/spidermonkeywasm2go/p4.Fn5387
func Fn5387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn5389 github.com/goccy/spidermonkeywasm2go/p5.Fn5389
func Fn5389(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn5390 github.com/goccy/spidermonkeywasm2go/p5.Fn5390
func Fn5390(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn5396 github.com/goccy/spidermonkeywasm2go/p6.Fn5396
func Fn5396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn5474 github.com/goccy/spidermonkeywasm2go/p7.Fn5474
func Fn5474(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5506 github.com/goccy/spidermonkeywasm2go/p7.Fn5506
func Fn5506(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5604 github.com/goccy/spidermonkeywasm2go/p6.Fn5604
func Fn5604(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5605 github.com/goccy/spidermonkeywasm2go/p7.Fn5605
func Fn5605(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5608 github.com/goccy/spidermonkeywasm2go/p7.Fn5608
func Fn5608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn5609 github.com/goccy/spidermonkeywasm2go/p7.Fn5609
func Fn5609(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5610 github.com/goccy/spidermonkeywasm2go/p4.Fn5610
func Fn5610(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn5611 github.com/goccy/spidermonkeywasm2go/p0.Fn5611
func Fn5611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn5612 github.com/goccy/spidermonkeywasm2go/p0.Fn5612
func Fn5612(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5620 github.com/goccy/spidermonkeywasm2go/p4.Fn5620
func Fn5620(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5622 github.com/goccy/spidermonkeywasm2go/p7.Fn5622
func Fn5622(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn5630 github.com/goccy/spidermonkeywasm2go/p6.Fn5630
func Fn5630(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn5634 github.com/goccy/spidermonkeywasm2go/p5.Fn5634
func Fn5634(m *base.Module, l0 int32)

//go:linkname Fn5635 github.com/goccy/spidermonkeywasm2go/p6.Fn5635
func Fn5635(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn5636 github.com/goccy/spidermonkeywasm2go/p6.Fn5636
func Fn5636(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn5637 github.com/goccy/spidermonkeywasm2go/p6.Fn5637
func Fn5637(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn5638 github.com/goccy/spidermonkeywasm2go/p6.Fn5638
func Fn5638(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5639 github.com/goccy/spidermonkeywasm2go/p4.Fn5639
func Fn5639(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5642 github.com/goccy/spidermonkeywasm2go/p5.Fn5642
func Fn5642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn5643 github.com/goccy/spidermonkeywasm2go/p6.Fn5643
func Fn5643(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5645 github.com/goccy/spidermonkeywasm2go/p6.Fn5645
func Fn5645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn5648 github.com/goccy/spidermonkeywasm2go/p6.Fn5648
func Fn5648(m *base.Module, l0 int32)

//go:linkname Fn5662 github.com/goccy/spidermonkeywasm2go/p2.Fn5662
func Fn5662(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5663 github.com/goccy/spidermonkeywasm2go/p4.Fn5663
func Fn5663(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5664 github.com/goccy/spidermonkeywasm2go/p4.Fn5664
func Fn5664(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5665 github.com/goccy/spidermonkeywasm2go/p6.Fn5665
func Fn5665(m *base.Module, l0 int32, l1 int64)

//go:linkname Fn5666 github.com/goccy/spidermonkeywasm2go/p6.Fn5666
func Fn5666(m *base.Module, l0 int32, l1 int64)

//go:linkname Fn5669 github.com/goccy/spidermonkeywasm2go/p6.Fn5669
func Fn5669(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn5670 github.com/goccy/spidermonkeywasm2go/p6.Fn5670
func Fn5670(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn5671 github.com/goccy/spidermonkeywasm2go/p4.Fn5671
func Fn5671(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn5672 github.com/goccy/spidermonkeywasm2go/p5.Fn5672
func Fn5672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn5687 github.com/goccy/spidermonkeywasm2go/p6.Fn5687
func Fn5687(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn5695 github.com/goccy/spidermonkeywasm2go/p5.Fn5695
func Fn5695(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn5699 github.com/goccy/spidermonkeywasm2go/p6.Fn5699
func Fn5699(m *base.Module, l0 int32)

//go:linkname Fn5701 github.com/goccy/spidermonkeywasm2go/p6.Fn5701
func Fn5701(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5706 github.com/goccy/spidermonkeywasm2go/p6.Fn5706
func Fn5706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn5708 github.com/goccy/spidermonkeywasm2go/p7.Fn5708
func Fn5708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn5710 github.com/goccy/spidermonkeywasm2go/p0.Fn5710
func Fn5710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn5724 github.com/goccy/spidermonkeywasm2go/p5.Fn5724
func Fn5724(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn5725 github.com/goccy/spidermonkeywasm2go/p5.Fn5725
func Fn5725(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn5727 github.com/goccy/spidermonkeywasm2go/p6.Fn5727
func Fn5727(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5730 github.com/goccy/spidermonkeywasm2go/p5.Fn5730
func Fn5730(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn5735 github.com/goccy/spidermonkeywasm2go/p5.Fn5735
func Fn5735(m *base.Module, l0 int32)

//go:linkname Fn5738 github.com/goccy/spidermonkeywasm2go/p6.Fn5738
func Fn5738(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5739 github.com/goccy/spidermonkeywasm2go/p7.Fn5739
func Fn5739(m *base.Module, l0 int32)

//go:linkname Fn5742 github.com/goccy/spidermonkeywasm2go/p6.Fn5742
func Fn5742(m *base.Module, l0 int32) int32

//go:linkname Fn5743 github.com/goccy/spidermonkeywasm2go/p7.Fn5743
func Fn5743(m *base.Module, l0 int32) int32

//go:linkname Fn5749 github.com/goccy/spidermonkeywasm2go/p4.Fn5749
func Fn5749(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn5755 github.com/goccy/spidermonkeywasm2go/p5.Fn5755
func Fn5755(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5756 github.com/goccy/spidermonkeywasm2go/p6.Fn5756
func Fn5756(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5757 github.com/goccy/spidermonkeywasm2go/p5.Fn5757
func Fn5757(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn5759 github.com/goccy/spidermonkeywasm2go/p7.Fn5759
func Fn5759(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5760 github.com/goccy/spidermonkeywasm2go/p5.Fn5760
func Fn5760(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5761 github.com/goccy/spidermonkeywasm2go/p6.Fn5761
func Fn5761(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5762 github.com/goccy/spidermonkeywasm2go/p7.Fn5762
func Fn5762(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5763 github.com/goccy/spidermonkeywasm2go/p6.Fn5763
func Fn5763(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5764 github.com/goccy/spidermonkeywasm2go/p4.Fn5764
func Fn5764(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5765 github.com/goccy/spidermonkeywasm2go/p6.Fn5765
func Fn5765(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5766 github.com/goccy/spidermonkeywasm2go/p6.Fn5766
func Fn5766(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5767 github.com/goccy/spidermonkeywasm2go/p5.Fn5767
func Fn5767(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5768 github.com/goccy/spidermonkeywasm2go/p6.Fn5768
func Fn5768(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5769 github.com/goccy/spidermonkeywasm2go/p7.Fn5769
func Fn5769(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5770 github.com/goccy/spidermonkeywasm2go/p6.Fn5770
func Fn5770(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5772 github.com/goccy/spidermonkeywasm2go/p6.Fn5772
func Fn5772(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5774 github.com/goccy/spidermonkeywasm2go/p7.Fn5774
func Fn5774(m *base.Module, l0 int32)

//go:linkname Fn5775 github.com/goccy/spidermonkeywasm2go/p7.Fn5775
func Fn5775(m *base.Module, l0 int32)

//go:linkname Fn5788 github.com/goccy/spidermonkeywasm2go/p6.Fn5788
func Fn5788(m *base.Module, l0 int32)

//go:linkname Fn5792 github.com/goccy/spidermonkeywasm2go/p6.Fn5792
func Fn5792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn5793 github.com/goccy/spidermonkeywasm2go/p7.Fn5793
func Fn5793(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn5812 github.com/goccy/spidermonkeywasm2go/p5.Fn5812
func Fn5812(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5813 github.com/goccy/spidermonkeywasm2go/p6.Fn5813
func Fn5813(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5814 github.com/goccy/spidermonkeywasm2go/p5.Fn5814
func Fn5814(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5858 github.com/goccy/spidermonkeywasm2go/p6.Fn5858
func Fn5858(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5859 github.com/goccy/spidermonkeywasm2go/p6.Fn5859
func Fn5859(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn5860 github.com/goccy/spidermonkeywasm2go/p6.Fn5860
func Fn5860(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn5861 github.com/goccy/spidermonkeywasm2go/p6.Fn5861
func Fn5861(m *base.Module, l0 int32)

//go:linkname Fn5918 github.com/goccy/spidermonkeywasm2go/p6.Fn5918
func Fn5918(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn5919 github.com/goccy/spidermonkeywasm2go/p6.Fn5919
func Fn5919(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn5925 github.com/goccy/spidermonkeywasm2go/p6.Fn5925
func Fn5925(m *base.Module, l0 int32) int32

//go:linkname Fn5939 github.com/goccy/spidermonkeywasm2go/p4.Fn5939
func Fn5939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn5954 github.com/goccy/spidermonkeywasm2go/p7.Fn5954
func Fn5954(m *base.Module, l0 int32) int32

//go:linkname Fn5957 github.com/goccy/spidermonkeywasm2go/p7.Fn5957
func Fn5957(m *base.Module, l0 int32)

//go:linkname Fn5962 github.com/goccy/spidermonkeywasm2go/p5.Fn5962
func Fn5962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn5989 github.com/goccy/spidermonkeywasm2go/p5.Fn5989
func Fn5989(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn5990 github.com/goccy/spidermonkeywasm2go/p7.Fn5990
func Fn5990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn6000 github.com/goccy/spidermonkeywasm2go/p4.Fn6000
func Fn6000(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6005 github.com/goccy/spidermonkeywasm2go/p6.Fn6005
func Fn6005(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6097 github.com/goccy/spidermonkeywasm2go/p7.Fn6097
func Fn6097(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6098 github.com/goccy/spidermonkeywasm2go/p7.Fn6098
func Fn6098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn6101 github.com/goccy/spidermonkeywasm2go/p6.Fn6101
func Fn6101(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6114 github.com/goccy/spidermonkeywasm2go/p6.Fn6114
func Fn6114(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6129 github.com/goccy/spidermonkeywasm2go/p7.Fn6129
func Fn6129(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6141 github.com/goccy/spidermonkeywasm2go/p7.Fn6141
func Fn6141(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6142 github.com/goccy/spidermonkeywasm2go/p4.Fn6142
func Fn6142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32)

//go:linkname Fn6143 github.com/goccy/spidermonkeywasm2go/p7.Fn6143
func Fn6143(m *base.Module)

//go:linkname Fn6162 github.com/goccy/spidermonkeywasm2go/p7.Fn6162
func Fn6162(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6223 github.com/goccy/spidermonkeywasm2go/p5.Fn6223
func Fn6223(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6224 github.com/goccy/spidermonkeywasm2go/p6.Fn6224
func Fn6224(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6226 github.com/goccy/spidermonkeywasm2go/p6.Fn6226
func Fn6226(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6229 github.com/goccy/spidermonkeywasm2go/p6.Fn6229
func Fn6229(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6247 github.com/goccy/spidermonkeywasm2go/p6.Fn6247
func Fn6247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6297 github.com/goccy/spidermonkeywasm2go/p6.Fn6297
func Fn6297(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6298 github.com/goccy/spidermonkeywasm2go/p2.Fn6298
func Fn6298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn6299 github.com/goccy/spidermonkeywasm2go/p6.Fn6299
func Fn6299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn6302 github.com/goccy/spidermonkeywasm2go/p4.Fn6302
func Fn6302(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6321 github.com/goccy/spidermonkeywasm2go/p6.Fn6321
func Fn6321(m *base.Module) int32

//go:linkname Fn6329 github.com/goccy/spidermonkeywasm2go/p5.Fn6329
func Fn6329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6330 github.com/goccy/spidermonkeywasm2go/p7.Fn6330
func Fn6330(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6332 github.com/goccy/spidermonkeywasm2go/p5.Fn6332
func Fn6332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname Fn6383 github.com/goccy/spidermonkeywasm2go/p2.Fn6383
func Fn6383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn6701 github.com/goccy/spidermonkeywasm2go/p5.Fn6701
func Fn6701(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6702 github.com/goccy/spidermonkeywasm2go/p6.Fn6702
func Fn6702(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6703 github.com/goccy/spidermonkeywasm2go/p7.Fn6703
func Fn6703(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6704 github.com/goccy/spidermonkeywasm2go/p6.Fn6704
func Fn6704(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6705 github.com/goccy/spidermonkeywasm2go/p6.Fn6705
func Fn6705(m *base.Module, l0 int32) int32

//go:linkname Fn6718 github.com/goccy/spidermonkeywasm2go/p6.Fn6718
func Fn6718(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6725 github.com/goccy/spidermonkeywasm2go/p1.Fn6725
func Fn6725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6727 github.com/goccy/spidermonkeywasm2go/p7.Fn6727
func Fn6727(m *base.Module, l0 int32)

//go:linkname Fn6730 github.com/goccy/spidermonkeywasm2go/p6.Fn6730
func Fn6730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn6732 github.com/goccy/spidermonkeywasm2go/p4.Fn6732
func Fn6732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6733 github.com/goccy/spidermonkeywasm2go/p7.Fn6733
func Fn6733(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6736 github.com/goccy/spidermonkeywasm2go/p6.Fn6736
func Fn6736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn6737 github.com/goccy/spidermonkeywasm2go/p6.Fn6737
func Fn6737(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6738 github.com/goccy/spidermonkeywasm2go/p6.Fn6738
func Fn6738(m *base.Module, l0 int32, l1 int32) int32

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

//go:linkname Fn6751 github.com/goccy/spidermonkeywasm2go/p7.Fn6751
func Fn6751(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6752 github.com/goccy/spidermonkeywasm2go/p7.Fn6752
func Fn6752(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6754 github.com/goccy/spidermonkeywasm2go/p7.Fn6754
func Fn6754(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6759 github.com/goccy/spidermonkeywasm2go/p7.Fn6759
func Fn6759(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6760 github.com/goccy/spidermonkeywasm2go/p7.Fn6760
func Fn6760(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6761 github.com/goccy/spidermonkeywasm2go/p7.Fn6761
func Fn6761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6764 github.com/goccy/spidermonkeywasm2go/p7.Fn6764
func Fn6764(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6769 github.com/goccy/spidermonkeywasm2go/p7.Fn6769
func Fn6769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn6770 github.com/goccy/spidermonkeywasm2go/p6.Fn6770
func Fn6770(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6797 github.com/goccy/spidermonkeywasm2go/p7.Fn6797
func Fn6797(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6800 github.com/goccy/spidermonkeywasm2go/p7.Fn6800
func Fn6800(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6802 github.com/goccy/spidermonkeywasm2go/p1.Fn6802
func Fn6802(m *base.Module, l0 int32) int32

//go:linkname Fn6808 github.com/goccy/spidermonkeywasm2go/p7.Fn6808
func Fn6808(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6816 github.com/goccy/spidermonkeywasm2go/p7.Fn6816
func Fn6816(m *base.Module, l0 int32) int32

//go:linkname Fn6820 github.com/goccy/spidermonkeywasm2go/p7.Fn6820
func Fn6820(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6821 github.com/goccy/spidermonkeywasm2go/p7.Fn6821
func Fn6821(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6822 github.com/goccy/spidermonkeywasm2go/p4.Fn6822
func Fn6822(m *base.Module, l0 int32) int32

//go:linkname Fn6823 github.com/goccy/spidermonkeywasm2go/p6.Fn6823
func Fn6823(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6827 github.com/goccy/spidermonkeywasm2go/p7.Fn6827
func Fn6827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn6832 github.com/goccy/spidermonkeywasm2go/p5.Fn6832
func Fn6832(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6833 github.com/goccy/spidermonkeywasm2go/p6.Fn6833
func Fn6833(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6872 github.com/goccy/spidermonkeywasm2go/p6.Fn6872
func Fn6872(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6873 github.com/goccy/spidermonkeywasm2go/p5.Fn6873
func Fn6873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn6876 github.com/goccy/spidermonkeywasm2go/p1.Fn6876
func Fn6876(m *base.Module, l0 int32) int32

//go:linkname Fn6901 github.com/goccy/spidermonkeywasm2go/p5.Fn6901
func Fn6901(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn6935 github.com/goccy/spidermonkeywasm2go/p6.Fn6935
func Fn6935(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6938 github.com/goccy/spidermonkeywasm2go/p5.Fn6938
func Fn6938(m *base.Module, l0 int32, l1 int32, l2 int32) int64

//go:linkname Fn6948 github.com/goccy/spidermonkeywasm2go/p7.Fn6948
func Fn6948(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6954 github.com/goccy/spidermonkeywasm2go/p7.Fn6954
func Fn6954(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6962 github.com/goccy/spidermonkeywasm2go/p5.Fn6962
func Fn6962(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn6965 github.com/goccy/spidermonkeywasm2go/p6.Fn6965
func Fn6965(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6985 github.com/goccy/spidermonkeywasm2go/p7.Fn6985
func Fn6985(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn6987 github.com/goccy/spidermonkeywasm2go/p0.Fn6987
func Fn6987(m *base.Module, l0 int32) int32

//go:linkname Fn6990 github.com/goccy/spidermonkeywasm2go/p0.Fn6990
func Fn6990(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn6991 github.com/goccy/spidermonkeywasm2go/p0.Fn6991
func Fn6991(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7005 github.com/goccy/spidermonkeywasm2go/p7.Fn7005
func Fn7005(m *base.Module, l0 int32)

//go:linkname Fn7006 github.com/goccy/spidermonkeywasm2go/p5.Fn7006
func Fn7006(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7009 github.com/goccy/spidermonkeywasm2go/p5.Fn7009
func Fn7009(m *base.Module, l0 int32) int32

//go:linkname Fn7016 github.com/goccy/spidermonkeywasm2go/p0.Fn7016
func Fn7016(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7017 github.com/goccy/spidermonkeywasm2go/p7.Fn7017
func Fn7017(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7019 github.com/goccy/spidermonkeywasm2go/p7.Fn7019
func Fn7019(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7119 github.com/goccy/spidermonkeywasm2go/p4.Fn7119
func Fn7119(m *base.Module, l0 int32) int32

//go:linkname Fn7153 github.com/goccy/spidermonkeywasm2go/p6.Fn7153
func Fn7153(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7154 github.com/goccy/spidermonkeywasm2go/p6.Fn7154
func Fn7154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7156 github.com/goccy/spidermonkeywasm2go/p7.Fn7156
func Fn7156(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7163 github.com/goccy/spidermonkeywasm2go/p5.Fn7163
func Fn7163(m *base.Module, l0 int32) int32

//go:linkname Fn7165 github.com/goccy/spidermonkeywasm2go/p4.Fn7165
func Fn7165(m *base.Module, l0 int32) int32

//go:linkname Fn7171 github.com/goccy/spidermonkeywasm2go/p6.Fn7171
func Fn7171(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7174 github.com/goccy/spidermonkeywasm2go/p6.Fn7174
func Fn7174(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7182 github.com/goccy/spidermonkeywasm2go/p6.Fn7182
func Fn7182(m *base.Module, l0 int32) int32

//go:linkname Fn7183 github.com/goccy/spidermonkeywasm2go/p6.Fn7183
func Fn7183(m *base.Module, l0 int32, l1 int32, l2 int64) int32

//go:linkname Fn7200 github.com/goccy/spidermonkeywasm2go/p6.Fn7200
func Fn7200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn7202 github.com/goccy/spidermonkeywasm2go/p6.Fn7202
func Fn7202(m *base.Module, l0 int32)

//go:linkname Fn7204 github.com/goccy/spidermonkeywasm2go/p5.Fn7204
func Fn7204(m *base.Module, l0 int32) int32

//go:linkname Fn7205 github.com/goccy/spidermonkeywasm2go/p7.Fn7205
func Fn7205(m *base.Module, l0 int32) int32

//go:linkname Fn7207 github.com/goccy/spidermonkeywasm2go/p7.Fn7207
func Fn7207(m *base.Module, l0 int32) int32

//go:linkname Fn7211 github.com/goccy/spidermonkeywasm2go/p7.Fn7211
func Fn7211(m *base.Module, l0 int32) int32

//go:linkname Fn7213 github.com/goccy/spidermonkeywasm2go/p4.Fn7213
func Fn7213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn7214 github.com/goccy/spidermonkeywasm2go/p6.Fn7214
func Fn7214(m *base.Module, l0 int32, l1 int32)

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

//go:linkname Fn7234 github.com/goccy/spidermonkeywasm2go/p6.Fn7234
func Fn7234(m *base.Module, l0 int32)

//go:linkname Fn7235 github.com/goccy/spidermonkeywasm2go/p6.Fn7235
func Fn7235(m *base.Module, l0 int32) int32

//go:linkname Fn7237 github.com/goccy/spidermonkeywasm2go/p6.Fn7237
func Fn7237(m *base.Module, l0 int32) int32

//go:linkname Fn7265 github.com/goccy/spidermonkeywasm2go/p5.Fn7265
func Fn7265(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7280 github.com/goccy/spidermonkeywasm2go/p6.Fn7280
func Fn7280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn7291 github.com/goccy/spidermonkeywasm2go/p6.Fn7291
func Fn7291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn7397 github.com/goccy/spidermonkeywasm2go/p7.Fn7397
func Fn7397(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn7398 github.com/goccy/spidermonkeywasm2go/p5.Fn7398
func Fn7398(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7412 github.com/goccy/spidermonkeywasm2go/p6.Fn7412
func Fn7412(m *base.Module, l0 int32)

//go:linkname Fn7419 github.com/goccy/spidermonkeywasm2go/p6.Fn7419
func Fn7419(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7427 github.com/goccy/spidermonkeywasm2go/p6.Fn7427
func Fn7427(m *base.Module, l0 int32)

//go:linkname Fn7464 github.com/goccy/spidermonkeywasm2go/p1.Fn7464
func Fn7464(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7473 github.com/goccy/spidermonkeywasm2go/p2.Fn7473
func Fn7473(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7475 github.com/goccy/spidermonkeywasm2go/p4.Fn7475
func Fn7475(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7479 github.com/goccy/spidermonkeywasm2go/p7.Fn7479
func Fn7479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7482 github.com/goccy/spidermonkeywasm2go/p6.Fn7482
func Fn7482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7483 github.com/goccy/spidermonkeywasm2go/p5.Fn7483
func Fn7483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7487 github.com/goccy/spidermonkeywasm2go/p4.Fn7487
func Fn7487(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7489 github.com/goccy/spidermonkeywasm2go/p6.Fn7489
func Fn7489(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7490 github.com/goccy/spidermonkeywasm2go/p6.Fn7490
func Fn7490(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7492 github.com/goccy/spidermonkeywasm2go/p7.Fn7492
func Fn7492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7495 github.com/goccy/spidermonkeywasm2go/p6.Fn7495
func Fn7495(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7506 github.com/goccy/spidermonkeywasm2go/p5.Fn7506
func Fn7506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn7507 github.com/goccy/spidermonkeywasm2go/p6.Fn7507
func Fn7507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn7509 github.com/goccy/spidermonkeywasm2go/p6.Fn7509
func Fn7509(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7510 github.com/goccy/spidermonkeywasm2go/p5.Fn7510
func Fn7510(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64) int32

//go:linkname Fn7511 github.com/goccy/spidermonkeywasm2go/p4.Fn7511
func Fn7511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7512 github.com/goccy/spidermonkeywasm2go/p6.Fn7512
func Fn7512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn7513 github.com/goccy/spidermonkeywasm2go/p6.Fn7513
func Fn7513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname Fn7515 github.com/goccy/spidermonkeywasm2go/p6.Fn7515
func Fn7515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn7519 github.com/goccy/spidermonkeywasm2go/p7.Fn7519
func Fn7519(m *base.Module, l0 int32, l1 int32, l2 float64)

//go:linkname Fn7520 github.com/goccy/spidermonkeywasm2go/p6.Fn7520
func Fn7520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname Fn7521 github.com/goccy/spidermonkeywasm2go/p5.Fn7521
func Fn7521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn7523 github.com/goccy/spidermonkeywasm2go/p5.Fn7523
func Fn7523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32) int32

//go:linkname Fn7524 github.com/goccy/spidermonkeywasm2go/p5.Fn7524
func Fn7524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn7526 github.com/goccy/spidermonkeywasm2go/p6.Fn7526
func Fn7526(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7529 github.com/goccy/spidermonkeywasm2go/p6.Fn7529
func Fn7529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn7530 github.com/goccy/spidermonkeywasm2go/p7.Fn7530
func Fn7530(m *base.Module, l0 int32) int32

//go:linkname Fn7535 github.com/goccy/spidermonkeywasm2go/p4.Fn7535
func Fn7535(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64)

//go:linkname Fn7536 github.com/goccy/spidermonkeywasm2go/p7.Fn7536
func Fn7536(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7538 github.com/goccy/spidermonkeywasm2go/p7.Fn7538
func Fn7538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7540 github.com/goccy/spidermonkeywasm2go/p6.Fn7540
func Fn7540(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32

//go:linkname Fn7541 github.com/goccy/spidermonkeywasm2go/p7.Fn7541
func Fn7541(m *base.Module, l0 int32, l1 float64, l2 int32) int32

//go:linkname Fn7542 github.com/goccy/spidermonkeywasm2go/p4.Fn7542
func Fn7542(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7543 github.com/goccy/spidermonkeywasm2go/p2.Fn7543
func Fn7543(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7547 github.com/goccy/spidermonkeywasm2go/p6.Fn7547
func Fn7547(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn7549 github.com/goccy/spidermonkeywasm2go/p4.Fn7549
func Fn7549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32

//go:linkname Fn7565 github.com/goccy/spidermonkeywasm2go/p2.Fn7565
func Fn7565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7602 github.com/goccy/spidermonkeywasm2go/p5.Fn7602
func Fn7602(m *base.Module, l0 float64, l1 int32) int32

//go:linkname Fn7733 github.com/goccy/spidermonkeywasm2go/p6.Fn7733
func Fn7733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn7734 github.com/goccy/spidermonkeywasm2go/p5.Fn7734
func Fn7734(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64) int32

//go:linkname Fn7735 github.com/goccy/spidermonkeywasm2go/p5.Fn7735
func Fn7735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn7737 github.com/goccy/spidermonkeywasm2go/p6.Fn7737
func Fn7737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn7738 github.com/goccy/spidermonkeywasm2go/p6.Fn7738
func Fn7738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn7739 github.com/goccy/spidermonkeywasm2go/p4.Fn7739
func Fn7739(m *base.Module, l0 int32, l1 int32) float64

//go:linkname Fn7745 github.com/goccy/spidermonkeywasm2go/p6.Fn7745
func Fn7745(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7751 github.com/goccy/spidermonkeywasm2go/p5.Fn7751
func Fn7751(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7752 github.com/goccy/spidermonkeywasm2go/p7.Fn7752
func Fn7752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7753 github.com/goccy/spidermonkeywasm2go/p6.Fn7753
func Fn7753(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32

//go:linkname Fn7754 github.com/goccy/spidermonkeywasm2go/p7.Fn7754
func Fn7754(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7755 github.com/goccy/spidermonkeywasm2go/p6.Fn7755
func Fn7755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7756 github.com/goccy/spidermonkeywasm2go/p4.Fn7756
func Fn7756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7757 github.com/goccy/spidermonkeywasm2go/p7.Fn7757
func Fn7757(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7759 github.com/goccy/spidermonkeywasm2go/p5.Fn7759
func Fn7759(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7768 github.com/goccy/spidermonkeywasm2go/p5.Fn7768
func Fn7768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname Fn7955 github.com/goccy/spidermonkeywasm2go/p5.Fn7955
func Fn7955(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7956 github.com/goccy/spidermonkeywasm2go/p5.Fn7956
func Fn7956(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7962 github.com/goccy/spidermonkeywasm2go/p6.Fn7962
func Fn7962(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7963 github.com/goccy/spidermonkeywasm2go/p5.Fn7963
func Fn7963(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7964 github.com/goccy/spidermonkeywasm2go/p5.Fn7964
func Fn7964(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7965 github.com/goccy/spidermonkeywasm2go/p5.Fn7965
func Fn7965(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7966 github.com/goccy/spidermonkeywasm2go/p5.Fn7966
func Fn7966(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7967 github.com/goccy/spidermonkeywasm2go/p6.Fn7967
func Fn7967(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7968 github.com/goccy/spidermonkeywasm2go/p5.Fn7968
func Fn7968(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7969 github.com/goccy/spidermonkeywasm2go/p5.Fn7969
func Fn7969(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7970 github.com/goccy/spidermonkeywasm2go/p5.Fn7970
func Fn7970(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7971 github.com/goccy/spidermonkeywasm2go/p5.Fn7971
func Fn7971(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7973 github.com/goccy/spidermonkeywasm2go/p5.Fn7973
func Fn7973(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7974 github.com/goccy/spidermonkeywasm2go/p5.Fn7974
func Fn7974(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7981 github.com/goccy/spidermonkeywasm2go/p5.Fn7981
func Fn7981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7982 github.com/goccy/spidermonkeywasm2go/p5.Fn7982
func Fn7982(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn7983 github.com/goccy/spidermonkeywasm2go/p6.Fn7983
func Fn7983(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7985 github.com/goccy/spidermonkeywasm2go/p5.Fn7985
func Fn7985(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn7986 github.com/goccy/spidermonkeywasm2go/p6.Fn7986
func Fn7986(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn7990 github.com/goccy/spidermonkeywasm2go/p6.Fn7990
func Fn7990(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7991 github.com/goccy/spidermonkeywasm2go/p6.Fn7991
func Fn7991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7992 github.com/goccy/spidermonkeywasm2go/p4.Fn7992
func Fn7992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7993 github.com/goccy/spidermonkeywasm2go/p6.Fn7993
func Fn7993(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7996 github.com/goccy/spidermonkeywasm2go/p6.Fn7996
func Fn7996(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn7997 github.com/goccy/spidermonkeywasm2go/p5.Fn7997
func Fn7997(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn7998 github.com/goccy/spidermonkeywasm2go/p5.Fn7998
func Fn7998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn7999 github.com/goccy/spidermonkeywasm2go/p4.Fn7999
func Fn7999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn8000 github.com/goccy/spidermonkeywasm2go/p7.Fn8000
func Fn8000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8015 github.com/goccy/spidermonkeywasm2go/p4.Fn8015
func Fn8015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32

//go:linkname Fn8016 github.com/goccy/spidermonkeywasm2go/p7.Fn8016
func Fn8016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8017 github.com/goccy/spidermonkeywasm2go/p5.Fn8017
func Fn8017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8018 github.com/goccy/spidermonkeywasm2go/p6.Fn8018
func Fn8018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8019 github.com/goccy/spidermonkeywasm2go/p4.Fn8019
func Fn8019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn8038 github.com/goccy/spidermonkeywasm2go/p6.Fn8038
func Fn8038(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8135 github.com/goccy/spidermonkeywasm2go/p7.Fn8135
func Fn8135(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8141 github.com/goccy/spidermonkeywasm2go/p5.Fn8141
func Fn8141(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn8144 github.com/goccy/spidermonkeywasm2go/p6.Fn8144
func Fn8144(m *base.Module, l0 int32)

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

//go:linkname Fn8159 github.com/goccy/spidermonkeywasm2go/p6.Fn8159
func Fn8159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn8160 github.com/goccy/spidermonkeywasm2go/p6.Fn8160
func Fn8160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn8181 github.com/goccy/spidermonkeywasm2go/p6.Fn8181
func Fn8181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn8182 github.com/goccy/spidermonkeywasm2go/p6.Fn8182
func Fn8182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8183 github.com/goccy/spidermonkeywasm2go/p7.Fn8183
func Fn8183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn8186 github.com/goccy/spidermonkeywasm2go/p5.Fn8186
func Fn8186(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn8187 github.com/goccy/spidermonkeywasm2go/p4.Fn8187
func Fn8187(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn8192 github.com/goccy/spidermonkeywasm2go/p1.Fn8192
func Fn8192(m *base.Module, l0 int32) int32

//go:linkname Fn8195 github.com/goccy/spidermonkeywasm2go/p6.Fn8195
func Fn8195(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn8197 github.com/goccy/spidermonkeywasm2go/p1.Fn8197
func Fn8197(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8198 github.com/goccy/spidermonkeywasm2go/p7.Fn8198
func Fn8198(m *base.Module, l0 int32) int32

//go:linkname Fn8200 github.com/goccy/spidermonkeywasm2go/p7.Fn8200
func Fn8200(m *base.Module, l0 int32) int32

//go:linkname Fn8202 github.com/goccy/spidermonkeywasm2go/p1.Fn8202
func Fn8202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8203 github.com/goccy/spidermonkeywasm2go/p6.Fn8203
func Fn8203(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8204 github.com/goccy/spidermonkeywasm2go/p7.Fn8204
func Fn8204(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8206 github.com/goccy/spidermonkeywasm2go/p7.Fn8206
func Fn8206(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn8207 github.com/goccy/spidermonkeywasm2go/p1.Fn8207
func Fn8207(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn8208 github.com/goccy/spidermonkeywasm2go/p1.Fn8208
func Fn8208(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn8209 github.com/goccy/spidermonkeywasm2go/p2.Fn8209
func Fn8209(m *base.Module) int32

//go:linkname Fn8213 github.com/goccy/spidermonkeywasm2go/p6.Fn8213
func Fn8213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8215 github.com/goccy/spidermonkeywasm2go/p7.Fn8215
func Fn8215(m *base.Module, l0 int32) int32

//go:linkname Fn8227 github.com/goccy/spidermonkeywasm2go/p7.Fn8227
func Fn8227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8232 github.com/goccy/spidermonkeywasm2go/p1.Fn8232
func Fn8232(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn8233 github.com/goccy/spidermonkeywasm2go/p6.Fn8233
func Fn8233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32)

//go:linkname Fn8235 github.com/goccy/spidermonkeywasm2go/p5.Fn8235
func Fn8235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8237 github.com/goccy/spidermonkeywasm2go/p1.Fn8237
func Fn8237(m *base.Module, l0 int32)

//go:linkname Fn8242 github.com/goccy/spidermonkeywasm2go/p1.Fn8242
func Fn8242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn8243 github.com/goccy/spidermonkeywasm2go/p7.Fn8243
func Fn8243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn8252 github.com/goccy/spidermonkeywasm2go/p5.Fn8252
func Fn8252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn8254 github.com/goccy/spidermonkeywasm2go/p7.Fn8254
func Fn8254(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8258 github.com/goccy/spidermonkeywasm2go/p6.Fn8258
func Fn8258(m *base.Module, l0 int32) int32

//go:linkname Fn8260 github.com/goccy/spidermonkeywasm2go/p4.Fn8260
func Fn8260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn8261 github.com/goccy/spidermonkeywasm2go/p6.Fn8261
func Fn8261(m *base.Module, l0 int32) int32

//go:linkname Fn8305 github.com/goccy/spidermonkeywasm2go/p5.Fn8305
func Fn8305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8307 github.com/goccy/spidermonkeywasm2go/p5.Fn8307
func Fn8307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8308 github.com/goccy/spidermonkeywasm2go/p6.Fn8308
func Fn8308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8312 github.com/goccy/spidermonkeywasm2go/p5.Fn8312
func Fn8312(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8319 github.com/goccy/spidermonkeywasm2go/p5.Fn8319
func Fn8319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn8321 github.com/goccy/spidermonkeywasm2go/p4.Fn8321
func Fn8321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn8324 github.com/goccy/spidermonkeywasm2go/p4.Fn8324
func Fn8324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8328 github.com/goccy/spidermonkeywasm2go/p6.Fn8328
func Fn8328(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8332 github.com/goccy/spidermonkeywasm2go/p5.Fn8332
func Fn8332(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8335 github.com/goccy/spidermonkeywasm2go/p6.Fn8335
func Fn8335(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8336 github.com/goccy/spidermonkeywasm2go/p6.Fn8336
func Fn8336(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8337 github.com/goccy/spidermonkeywasm2go/p7.Fn8337
func Fn8337(m *base.Module) float64

//go:linkname Fn8339 github.com/goccy/spidermonkeywasm2go/p7.Fn8339
func Fn8339(m *base.Module, l0 int32) int32

//go:linkname Fn8340 github.com/goccy/spidermonkeywasm2go/p5.Fn8340
func Fn8340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn8341 github.com/goccy/spidermonkeywasm2go/p6.Fn8341
func Fn8341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8343 github.com/goccy/spidermonkeywasm2go/p6.Fn8343
func Fn8343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn8346 github.com/goccy/spidermonkeywasm2go/p5.Fn8346
func Fn8346(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn8349 github.com/goccy/spidermonkeywasm2go/p6.Fn8349
func Fn8349(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8350 github.com/goccy/spidermonkeywasm2go/p5.Fn8350
func Fn8350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn8360 github.com/goccy/spidermonkeywasm2go/p6.Fn8360
func Fn8360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8378 github.com/goccy/spidermonkeywasm2go/p4.Fn8378
func Fn8378(m *base.Module, l0 int32) int32

//go:linkname Fn8380 github.com/goccy/spidermonkeywasm2go/p7.Fn8380
func Fn8380(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8382 github.com/goccy/spidermonkeywasm2go/p7.Fn8382
func Fn8382(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8384 github.com/goccy/spidermonkeywasm2go/p7.Fn8384
func Fn8384(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn8387 github.com/goccy/spidermonkeywasm2go/p6.Fn8387
func Fn8387(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn8391 github.com/goccy/spidermonkeywasm2go/p5.Fn8391
func Fn8391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32

//go:linkname Fn8392 github.com/goccy/spidermonkeywasm2go/p4.Fn8392
func Fn8392(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8400 github.com/goccy/spidermonkeywasm2go/p6.Fn8400
func Fn8400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8403 github.com/goccy/spidermonkeywasm2go/p6.Fn8403
func Fn8403(m *base.Module, l0 int32)

//go:linkname Fn8405 github.com/goccy/spidermonkeywasm2go/p6.Fn8405
func Fn8405(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8406 github.com/goccy/spidermonkeywasm2go/p5.Fn8406
func Fn8406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn8408 github.com/goccy/spidermonkeywasm2go/p6.Fn8408
func Fn8408(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8419 github.com/goccy/spidermonkeywasm2go/p5.Fn8419
func Fn8419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname Fn8429 github.com/goccy/spidermonkeywasm2go/p6.Fn8429
func Fn8429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8435 github.com/goccy/spidermonkeywasm2go/p4.Fn8435
func Fn8435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8440 github.com/goccy/spidermonkeywasm2go/p1.Fn8440
func Fn8440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8453 github.com/goccy/spidermonkeywasm2go/p6.Fn8453
func Fn8453(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn8472 github.com/goccy/spidermonkeywasm2go/p6.Fn8472
func Fn8472(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8473 github.com/goccy/spidermonkeywasm2go/p6.Fn8473
func Fn8473(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8475 github.com/goccy/spidermonkeywasm2go/p6.Fn8475
func Fn8475(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8476 github.com/goccy/spidermonkeywasm2go/p4.Fn8476
func Fn8476(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8477 github.com/goccy/spidermonkeywasm2go/p5.Fn8477
func Fn8477(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8480 github.com/goccy/spidermonkeywasm2go/p6.Fn8480
func Fn8480(m *base.Module, l0 int32) int32

//go:linkname Fn8486 github.com/goccy/spidermonkeywasm2go/p6.Fn8486
func Fn8486(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8494 github.com/goccy/spidermonkeywasm2go/p6.Fn8494
func Fn8494(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8499 github.com/goccy/spidermonkeywasm2go/p6.Fn8499
func Fn8499(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn8501 github.com/goccy/spidermonkeywasm2go/p6.Fn8501
func Fn8501(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn8502 github.com/goccy/spidermonkeywasm2go/p6.Fn8502
func Fn8502(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8503 github.com/goccy/spidermonkeywasm2go/p5.Fn8503
func Fn8503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8512 github.com/goccy/spidermonkeywasm2go/p1.Fn8512
func Fn8512(m *base.Module, l0 int32) int32

//go:linkname Fn8528 github.com/goccy/spidermonkeywasm2go/p5.Fn8528
func Fn8528(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8535 github.com/goccy/spidermonkeywasm2go/p7.Fn8535
func Fn8535(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8536 github.com/goccy/spidermonkeywasm2go/p7.Fn8536
func Fn8536(m *base.Module, l0 int32)

//go:linkname Fn8537 github.com/goccy/spidermonkeywasm2go/p5.Fn8537
func Fn8537(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8539 github.com/goccy/spidermonkeywasm2go/p6.Fn8539
func Fn8539(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8559 github.com/goccy/spidermonkeywasm2go/p6.Fn8559
func Fn8559(m *base.Module, l0 int32, l1 int32, l2 int32)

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

//go:linkname Fn8570 github.com/goccy/spidermonkeywasm2go/p5.Fn8570
func Fn8570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn8572 github.com/goccy/spidermonkeywasm2go/p7.Fn8572
func Fn8572(m *base.Module, l0 int32) int32

//go:linkname Fn8574 github.com/goccy/spidermonkeywasm2go/p7.Fn8574
func Fn8574(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8589 github.com/goccy/spidermonkeywasm2go/p6.Fn8589
func Fn8589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8590 github.com/goccy/spidermonkeywasm2go/p6.Fn8590
func Fn8590(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8591 github.com/goccy/spidermonkeywasm2go/p6.Fn8591
func Fn8591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn8595 github.com/goccy/spidermonkeywasm2go/p7.Fn8595
func Fn8595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8599 github.com/goccy/spidermonkeywasm2go/p6.Fn8599
func Fn8599(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8608 github.com/goccy/spidermonkeywasm2go/p4.Fn8608
func Fn8608(m *base.Module, l0 int32) int32

//go:linkname Fn8611 github.com/goccy/spidermonkeywasm2go/p7.Fn8611
func Fn8611(m *base.Module, l0 int32) int32

//go:linkname Fn8663 github.com/goccy/spidermonkeywasm2go/p7.Fn8663
func Fn8663(m *base.Module, l0 int32)

//go:linkname Fn8664 github.com/goccy/spidermonkeywasm2go/p7.Fn8664
func Fn8664(m *base.Module, l0 int32)

//go:linkname Fn8670 github.com/goccy/spidermonkeywasm2go/p6.Fn8670
func Fn8670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8671 github.com/goccy/spidermonkeywasm2go/p1.Fn8671
func Fn8671(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8673 github.com/goccy/spidermonkeywasm2go/p6.Fn8673
func Fn8673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8674 github.com/goccy/spidermonkeywasm2go/p1.Fn8674
func Fn8674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn8675 github.com/goccy/spidermonkeywasm2go/p6.Fn8675
func Fn8675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8676 github.com/goccy/spidermonkeywasm2go/p1.Fn8676
func Fn8676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8678 github.com/goccy/spidermonkeywasm2go/p6.Fn8678
func Fn8678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8680 github.com/goccy/spidermonkeywasm2go/p6.Fn8680
func Fn8680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8681 github.com/goccy/spidermonkeywasm2go/p1.Fn8681
func Fn8681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8683 github.com/goccy/spidermonkeywasm2go/p1.Fn8683
func Fn8683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8723 github.com/goccy/spidermonkeywasm2go/p6.Fn8723
func Fn8723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname Fn8729 github.com/goccy/spidermonkeywasm2go/p4.Fn8729
func Fn8729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn8730 github.com/goccy/spidermonkeywasm2go/p6.Fn8730
func Fn8730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn8731 github.com/goccy/spidermonkeywasm2go/p6.Fn8731
func Fn8731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn8743 github.com/goccy/spidermonkeywasm2go/p4.Fn8743
func Fn8743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8761 github.com/goccy/spidermonkeywasm2go/p7.Fn8761
func Fn8761(m *base.Module, l0 int32)

//go:linkname Fn8764 github.com/goccy/spidermonkeywasm2go/p6.Fn8764
func Fn8764(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn8767 github.com/goccy/spidermonkeywasm2go/p6.Fn8767
func Fn8767(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn8792 github.com/goccy/spidermonkeywasm2go/p5.Fn8792
func Fn8792(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8793 github.com/goccy/spidermonkeywasm2go/p7.Fn8793
func Fn8793(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn8796 github.com/goccy/spidermonkeywasm2go/p6.Fn8796
func Fn8796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8799 github.com/goccy/spidermonkeywasm2go/p7.Fn8799
func Fn8799(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn8871 github.com/goccy/spidermonkeywasm2go/p7.Fn8871
func Fn8871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn8906 github.com/goccy/spidermonkeywasm2go/p6.Fn8906
func Fn8906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn8952 github.com/goccy/spidermonkeywasm2go/p6.Fn8952
func Fn8952(m *base.Module, l0 int32) int32

//go:linkname Fn9032 github.com/goccy/spidermonkeywasm2go/p7.Fn9032
func Fn9032(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9048 github.com/goccy/spidermonkeywasm2go/p4.Fn9048
func Fn9048(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9063 github.com/goccy/spidermonkeywasm2go/p7.Fn9063
func Fn9063(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9064 github.com/goccy/spidermonkeywasm2go/p4.Fn9064
func Fn9064(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9066 github.com/goccy/spidermonkeywasm2go/p7.Fn9066
func Fn9066(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9092 github.com/goccy/spidermonkeywasm2go/p6.Fn9092
func Fn9092(m *base.Module, l0 int32)

//go:linkname Fn9098 github.com/goccy/spidermonkeywasm2go/p6.Fn9098
func Fn9098(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9106 github.com/goccy/spidermonkeywasm2go/p2.Fn9106
func Fn9106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn9113 github.com/goccy/spidermonkeywasm2go/p4.Fn9113
func Fn9113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn9114 github.com/goccy/spidermonkeywasm2go/p6.Fn9114
func Fn9114(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9116 github.com/goccy/spidermonkeywasm2go/p5.Fn9116
func Fn9116(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9122 github.com/goccy/spidermonkeywasm2go/p5.Fn9122
func Fn9122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn9124 github.com/goccy/spidermonkeywasm2go/p4.Fn9124
func Fn9124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn9138 github.com/goccy/spidermonkeywasm2go/p2.Fn9138
func Fn9138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn9141 github.com/goccy/spidermonkeywasm2go/p5.Fn9141
func Fn9141(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9163 github.com/goccy/spidermonkeywasm2go/p6.Fn9163
func Fn9163(m *base.Module, l0 int32)

//go:linkname Fn9164 github.com/goccy/spidermonkeywasm2go/p5.Fn9164
func Fn9164(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9167 github.com/goccy/spidermonkeywasm2go/p5.Fn9167
func Fn9167(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9171 github.com/goccy/spidermonkeywasm2go/p6.Fn9171
func Fn9171(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9173 github.com/goccy/spidermonkeywasm2go/p6.Fn9173
func Fn9173(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9178 github.com/goccy/spidermonkeywasm2go/p6.Fn9178
func Fn9178(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9328 github.com/goccy/spidermonkeywasm2go/p6.Fn9328
func Fn9328(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9329 github.com/goccy/spidermonkeywasm2go/p6.Fn9329
func Fn9329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn9330 github.com/goccy/spidermonkeywasm2go/p5.Fn9330
func Fn9330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn9331 github.com/goccy/spidermonkeywasm2go/p6.Fn9331
func Fn9331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn9333 github.com/goccy/spidermonkeywasm2go/p6.Fn9333
func Fn9333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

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

//go:linkname Fn9346 github.com/goccy/spidermonkeywasm2go/p6.Fn9346
func Fn9346(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9347 github.com/goccy/spidermonkeywasm2go/p6.Fn9347
func Fn9347(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9348 github.com/goccy/spidermonkeywasm2go/p5.Fn9348
func Fn9348(m *base.Module, l0 int32)

//go:linkname Fn9349 github.com/goccy/spidermonkeywasm2go/p6.Fn9349
func Fn9349(m *base.Module, l0 int32, l1 int64)

//go:linkname Fn9350 github.com/goccy/spidermonkeywasm2go/p5.Fn9350
func Fn9350(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9354 github.com/goccy/spidermonkeywasm2go/p6.Fn9354
func Fn9354(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9356 github.com/goccy/spidermonkeywasm2go/p5.Fn9356
func Fn9356(m *base.Module, l0 int32) float64

//go:linkname Fn9361 github.com/goccy/spidermonkeywasm2go/p6.Fn9361
func Fn9361(m *base.Module, l0 int32, l1 float64)

//go:linkname Fn9362 github.com/goccy/spidermonkeywasm2go/p6.Fn9362
func Fn9362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn9363 github.com/goccy/spidermonkeywasm2go/p6.Fn9363
func Fn9363(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9365 github.com/goccy/spidermonkeywasm2go/p7.Fn9365
func Fn9365(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9367 github.com/goccy/spidermonkeywasm2go/p6.Fn9367
func Fn9367(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9368 github.com/goccy/spidermonkeywasm2go/p6.Fn9368
func Fn9368(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9370 github.com/goccy/spidermonkeywasm2go/p5.Fn9370
func Fn9370(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9374 github.com/goccy/spidermonkeywasm2go/p6.Fn9374
func Fn9374(m *base.Module, l0 int32) int32

//go:linkname Fn9378 github.com/goccy/spidermonkeywasm2go/p5.Fn9378
func Fn9378(m *base.Module, l0 int32)

//go:linkname Fn9384 github.com/goccy/spidermonkeywasm2go/p1.Fn9384
func Fn9384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn9385 github.com/goccy/spidermonkeywasm2go/p4.Fn9385
func Fn9385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn9394 github.com/goccy/spidermonkeywasm2go/p4.Fn9394
func Fn9394(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9397 github.com/goccy/spidermonkeywasm2go/p7.Fn9397
func Fn9397(m *base.Module, l0 int32)

//go:linkname Fn9419 github.com/goccy/spidermonkeywasm2go/p6.Fn9419
func Fn9419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn9420 github.com/goccy/spidermonkeywasm2go/p6.Fn9420
func Fn9420(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9475 github.com/goccy/spidermonkeywasm2go/p5.Fn9475
func Fn9475(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9525 github.com/goccy/spidermonkeywasm2go/p4.Fn9525
func Fn9525(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9536 github.com/goccy/spidermonkeywasm2go/p5.Fn9536
func Fn9536(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9537 github.com/goccy/spidermonkeywasm2go/p5.Fn9537
func Fn9537(m *base.Module, l0 int32)

//go:linkname Fn9553 github.com/goccy/spidermonkeywasm2go/p6.Fn9553
func Fn9553(m *base.Module, l0 int32) int32

//go:linkname Fn9557 github.com/goccy/spidermonkeywasm2go/p5.Fn9557
func Fn9557(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9558 github.com/goccy/spidermonkeywasm2go/p7.Fn9558
func Fn9558(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9560 github.com/goccy/spidermonkeywasm2go/p6.Fn9560
func Fn9560(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9561 github.com/goccy/spidermonkeywasm2go/p6.Fn9561
func Fn9561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn9565 github.com/goccy/spidermonkeywasm2go/p5.Fn9565
func Fn9565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn9571 github.com/goccy/spidermonkeywasm2go/p5.Fn9571
func Fn9571(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9574 github.com/goccy/spidermonkeywasm2go/p6.Fn9574
func Fn9574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn9590 github.com/goccy/spidermonkeywasm2go/p5.Fn9590
func Fn9590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn9609 github.com/goccy/spidermonkeywasm2go/p7.Fn9609
func Fn9609(m *base.Module, l0 int32) int32

//go:linkname Fn9613 github.com/goccy/spidermonkeywasm2go/p6.Fn9613
func Fn9613(m *base.Module, l0 int32) int32

//go:linkname Fn9615 github.com/goccy/spidermonkeywasm2go/p5.Fn9615
func Fn9615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn9645 github.com/goccy/spidermonkeywasm2go/p6.Fn9645
func Fn9645(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9658 github.com/goccy/spidermonkeywasm2go/p6.Fn9658
func Fn9658(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9659 github.com/goccy/spidermonkeywasm2go/p6.Fn9659
func Fn9659(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9664 github.com/goccy/spidermonkeywasm2go/p5.Fn9664
func Fn9664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32)

//go:linkname Fn9665 github.com/goccy/spidermonkeywasm2go/p7.Fn9665
func Fn9665(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9667 github.com/goccy/spidermonkeywasm2go/p5.Fn9667
func Fn9667(m *base.Module, l0 int32)

//go:linkname Fn9673 github.com/goccy/spidermonkeywasm2go/p5.Fn9673
func Fn9673(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9684 github.com/goccy/spidermonkeywasm2go/p1.Fn9684
func Fn9684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn9692 github.com/goccy/spidermonkeywasm2go/p6.Fn9692
func Fn9692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn9711 github.com/goccy/spidermonkeywasm2go/p7.Fn9711
func Fn9711(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9724 github.com/goccy/spidermonkeywasm2go/p6.Fn9724
func Fn9724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn9730 github.com/goccy/spidermonkeywasm2go/p4.Fn9730
func Fn9730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn9737 github.com/goccy/spidermonkeywasm2go/p7.Fn9737
func Fn9737(m *base.Module, l0 int32)

//go:linkname Fn9739 github.com/goccy/spidermonkeywasm2go/p5.Fn9739
func Fn9739(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32, l4 int32)

//go:linkname Fn9740 github.com/goccy/spidermonkeywasm2go/p6.Fn9740
func Fn9740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32)

//go:linkname Fn9741 github.com/goccy/spidermonkeywasm2go/p7.Fn9741
func Fn9741(m *base.Module, l0 int32)

//go:linkname Fn9743 github.com/goccy/spidermonkeywasm2go/p7.Fn9743
func Fn9743(m *base.Module, l0 int32)

//go:linkname Fn9748 github.com/goccy/spidermonkeywasm2go/p4.Fn9748
func Fn9748(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9755 github.com/goccy/spidermonkeywasm2go/p6.Fn9755
func Fn9755(m *base.Module, l0 int32)

//go:linkname Fn9796 github.com/goccy/spidermonkeywasm2go/p6.Fn9796
func Fn9796(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9807 github.com/goccy/spidermonkeywasm2go/p7.Fn9807
func Fn9807(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9808 github.com/goccy/spidermonkeywasm2go/p7.Fn9808
func Fn9808(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn9809 github.com/goccy/spidermonkeywasm2go/p6.Fn9809
func Fn9809(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9810 github.com/goccy/spidermonkeywasm2go/p5.Fn9810
func Fn9810(m *base.Module, l0 int32, l1 int32, l2 float64)

//go:linkname Fn9811 github.com/goccy/spidermonkeywasm2go/p7.Fn9811
func Fn9811(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9890 github.com/goccy/spidermonkeywasm2go/p6.Fn9890
func Fn9890(m *base.Module, l0 int32) int32

//go:linkname Fn9891 github.com/goccy/spidermonkeywasm2go/p2.Fn9891
func Fn9891(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn9893 github.com/goccy/spidermonkeywasm2go/p7.Fn9893
func Fn9893(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9982 github.com/goccy/spidermonkeywasm2go/p7.Fn9982
func Fn9982(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9984 github.com/goccy/spidermonkeywasm2go/p7.Fn9984
func Fn9984(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn9996 github.com/goccy/spidermonkeywasm2go/p7.Fn9996
func Fn9996(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn9997 github.com/goccy/spidermonkeywasm2go/p7.Fn9997
func Fn9997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn10011 github.com/goccy/spidermonkeywasm2go/p5.Fn10011
func Fn10011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10037 github.com/goccy/spidermonkeywasm2go/p2.Fn10037
func Fn10037(m *base.Module, l0 int32) int32

//go:linkname Fn10064 github.com/goccy/spidermonkeywasm2go/p6.Fn10064
func Fn10064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn10067 github.com/goccy/spidermonkeywasm2go/p5.Fn10067
func Fn10067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn10131 github.com/goccy/spidermonkeywasm2go/p2.Fn10131
func Fn10131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn10147 github.com/goccy/spidermonkeywasm2go/p5.Fn10147
func Fn10147(m *base.Module, l0 int32, l1 int32) int64

//go:linkname Fn10150 github.com/goccy/spidermonkeywasm2go/p6.Fn10150
func Fn10150(m *base.Module, l0 int32) int32

//go:linkname Fn10157 github.com/goccy/spidermonkeywasm2go/p6.Fn10157
func Fn10157(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn10174 github.com/goccy/spidermonkeywasm2go/p5.Fn10174
func Fn10174(m *base.Module, l0 int32) int32

//go:linkname Fn10178 github.com/goccy/spidermonkeywasm2go/p6.Fn10178
func Fn10178(m *base.Module, l0 int32)

//go:linkname Fn10183 github.com/goccy/spidermonkeywasm2go/p6.Fn10183
func Fn10183(m *base.Module, l0 int32) int32

//go:linkname Fn10187 github.com/goccy/spidermonkeywasm2go/p6.Fn10187
func Fn10187(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn10193 github.com/goccy/spidermonkeywasm2go/p5.Fn10193
func Fn10193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn10200 github.com/goccy/spidermonkeywasm2go/p2.Fn10200
func Fn10200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32

//go:linkname Fn10238 github.com/goccy/spidermonkeywasm2go/p5.Fn10238
func Fn10238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10244 github.com/goccy/spidermonkeywasm2go/p7.Fn10244
func Fn10244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10247 github.com/goccy/spidermonkeywasm2go/p6.Fn10247
func Fn10247(m *base.Module, l0 int32, l1 int64, l2 int32) int32

//go:linkname Fn10249 github.com/goccy/spidermonkeywasm2go/p5.Fn10249
func Fn10249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10250 github.com/goccy/spidermonkeywasm2go/p5.Fn10250
func Fn10250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10257 github.com/goccy/spidermonkeywasm2go/p5.Fn10257
func Fn10257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10262 github.com/goccy/spidermonkeywasm2go/p6.Fn10262
func Fn10262(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn10263 github.com/goccy/spidermonkeywasm2go/p7.Fn10263
func Fn10263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn10264 github.com/goccy/spidermonkeywasm2go/p4.Fn10264
func Fn10264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn10276 github.com/goccy/spidermonkeywasm2go/p2.Fn10276
func Fn10276(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn10277 github.com/goccy/spidermonkeywasm2go/p6.Fn10277
func Fn10277(m *base.Module, l0 int32)

//go:linkname Fn10282 github.com/goccy/spidermonkeywasm2go/p6.Fn10282
func Fn10282(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn10287 github.com/goccy/spidermonkeywasm2go/p5.Fn10287
func Fn10287(m *base.Module, l0 int32) int32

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

//go:linkname Fn10378 github.com/goccy/spidermonkeywasm2go/p1.Fn10378
func Fn10378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32)

//go:linkname Fn10380 github.com/goccy/spidermonkeywasm2go/p5.Fn10380
func Fn10380(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn10388 github.com/goccy/spidermonkeywasm2go/p6.Fn10388
func Fn10388(m *base.Module, l0 int32) int32

//go:linkname Fn10394 github.com/goccy/spidermonkeywasm2go/p5.Fn10394
func Fn10394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10439 github.com/goccy/spidermonkeywasm2go/p6.Fn10439
func Fn10439(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn10458 github.com/goccy/spidermonkeywasm2go/p4.Fn10458
func Fn10458(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn10469 github.com/goccy/spidermonkeywasm2go/p4.Fn10469
func Fn10469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10478 github.com/goccy/spidermonkeywasm2go/p7.Fn10478
func Fn10478(m *base.Module, l0 int32)

//go:linkname Fn10500 github.com/goccy/spidermonkeywasm2go/p5.Fn10500
func Fn10500(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn10509 github.com/goccy/spidermonkeywasm2go/p5.Fn10509
func Fn10509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn10558 github.com/goccy/spidermonkeywasm2go/p4.Fn10558
func Fn10558(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn10559 github.com/goccy/spidermonkeywasm2go/p6.Fn10559
func Fn10559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn10616 github.com/goccy/spidermonkeywasm2go/p7.Fn10616
func Fn10616(m *base.Module, l0 int32) int32

//go:linkname Fn10621 github.com/goccy/spidermonkeywasm2go/p5.Fn10621
func Fn10621(m *base.Module) int32

//go:linkname Fn10622 github.com/goccy/spidermonkeywasm2go/p7.Fn10622
func Fn10622(m *base.Module) int32

//go:linkname Fn10623 github.com/goccy/spidermonkeywasm2go/p6.Fn10623
func Fn10623(m *base.Module, l0 int32) int32

//go:linkname Fn10628 github.com/goccy/spidermonkeywasm2go/p4.Fn10628
func Fn10628(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn10631 github.com/goccy/spidermonkeywasm2go/p6.Fn10631
func Fn10631(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn10671 github.com/goccy/spidermonkeywasm2go/p6.Fn10671
func Fn10671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10678 github.com/goccy/spidermonkeywasm2go/p7.Fn10678
func Fn10678(m *base.Module, l0 int32)

//go:linkname Fn10679 github.com/goccy/spidermonkeywasm2go/p5.Fn10679
func Fn10679(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn10683 github.com/goccy/spidermonkeywasm2go/p4.Fn10683
func Fn10683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32

//go:linkname Fn10685 github.com/goccy/spidermonkeywasm2go/p7.Fn10685
func Fn10685(m *base.Module, l0 int32, l1 int32, l2 int32)

//go:linkname Fn10695 github.com/goccy/spidermonkeywasm2go/p5.Fn10695
func Fn10695(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn10796 github.com/goccy/spidermonkeywasm2go/p6.Fn10796
func Fn10796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn10815 github.com/goccy/spidermonkeywasm2go/p6.Fn10815
func Fn10815(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn10827 github.com/goccy/spidermonkeywasm2go/p4.Fn10827
func Fn10827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32

//go:linkname Fn10831 github.com/goccy/spidermonkeywasm2go/p5.Fn10831
func Fn10831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32

//go:linkname Fn10862 github.com/goccy/spidermonkeywasm2go/p5.Fn10862
func Fn10862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32

//go:linkname Fn10864 github.com/goccy/spidermonkeywasm2go/p6.Fn10864
func Fn10864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn10865 github.com/goccy/spidermonkeywasm2go/p4.Fn10865
func Fn10865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32)

//go:linkname Fn10868 github.com/goccy/spidermonkeywasm2go/p6.Fn10868
func Fn10868(m *base.Module, l0 int32, l1 float64) float64

//go:linkname Fn10869 github.com/goccy/spidermonkeywasm2go/p6.Fn10869
func Fn10869(m *base.Module, l0 int32, l1 float64) float64

//go:linkname Fn10920 github.com/goccy/spidermonkeywasm2go/p4.Fn10920
func Fn10920(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn10922 github.com/goccy/spidermonkeywasm2go/p7.Fn10922
func Fn10922(m *base.Module, l0 int32) int32

//go:linkname Fn10955 github.com/goccy/spidermonkeywasm2go/p5.Fn10955
func Fn10955(m *base.Module, l0 int32)

//go:linkname Fn10974 github.com/goccy/spidermonkeywasm2go/p7.Fn10974
func Fn10974(m *base.Module, l0 int32, l1 int32) int32

//go:linkname Fn10976 github.com/goccy/spidermonkeywasm2go/p7.Fn10976
func Fn10976(m *base.Module)

//go:linkname Fn10978 github.com/goccy/spidermonkeywasm2go/p2.Fn10978
func Fn10978(m *base.Module, l0 int32, l1 int32)

//go:linkname Fn10979 github.com/goccy/spidermonkeywasm2go/p2.Fn10979
func Fn10979(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)

//go:linkname Fn11007 github.com/goccy/spidermonkeywasm2go/p2.Fn11007
func Fn11007(m *base.Module, l0 int32, l1 int32, l2 int32) int32

//go:linkname Fn11011 github.com/goccy/spidermonkeywasm2go/p7.Fn11011
func Fn11011(m *base.Module, l0 int32)

//go:linkname Fn11012 github.com/goccy/spidermonkeywasm2go/p7.Fn11012
func Fn11012(m *base.Module, l0 int32)

//go:linkname Fn11013 github.com/goccy/spidermonkeywasm2go/p7.Fn11013
func Fn11013(m *base.Module, l0 int32)
