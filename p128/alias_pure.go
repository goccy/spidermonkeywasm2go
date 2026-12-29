//go:build !arm64 && !amd64

package p128

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "unsafe"
)

//go:linkname Fn33 github.com/goccy/spidermonkeywasm2go/p14.Fn33
func Fn33(*base.Module, int32, int32) int32

//go:linkname Fn84 github.com/goccy/spidermonkeywasm2go/p105.Fn84
func Fn84(*base.Module, int32, int32)

//go:linkname Fn155 github.com/goccy/spidermonkeywasm2go/p129.Fn155
func Fn155(*base.Module, int32)

//go:linkname Fn191 github.com/goccy/spidermonkeywasm2go/p48.Fn191
func Fn191(*base.Module, int32, int32)

//go:linkname Fn193 github.com/goccy/spidermonkeywasm2go/p127.Fn193
func Fn193(*base.Module, int32, int32)

//go:linkname Fn195 github.com/goccy/spidermonkeywasm2go/p48.Fn195
func Fn195(*base.Module)

//go:linkname Fn197 github.com/goccy/spidermonkeywasm2go/p48.Fn197
func Fn197(*base.Module, int32, int32, int32)

//go:linkname Fn201 github.com/goccy/spidermonkeywasm2go/p111.Fn201
func Fn201(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn288 github.com/goccy/spidermonkeywasm2go/p123.Fn288
func Fn288(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn301 github.com/goccy/spidermonkeywasm2go/p48.Fn301
func Fn301(*base.Module, int32, int32, int32)

//go:linkname Fn315 github.com/goccy/spidermonkeywasm2go/p129.Fn315
func Fn315(*base.Module, int32, int32, int32, int32)

//go:linkname Fn348 github.com/goccy/spidermonkeywasm2go/p76.Fn348
func Fn348(*base.Module, int32, int32, int32)

//go:linkname Fn349 github.com/goccy/spidermonkeywasm2go/p125.Fn349
func Fn349(*base.Module, int32)

//go:linkname Fn523 github.com/goccy/spidermonkeywasm2go/p115.Fn523
func Fn523(*base.Module, int32, int32, int32)

//go:linkname Fn535 github.com/goccy/spidermonkeywasm2go/p48.Fn535
func Fn535(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn605 github.com/goccy/spidermonkeywasm2go/p127.Fn605
func Fn605(*base.Module, int32, int32, int32)

//go:linkname Fn608 github.com/goccy/spidermonkeywasm2go/p129.Fn608
func Fn608(*base.Module)

//go:linkname Fn609 github.com/goccy/spidermonkeywasm2go/p127.Fn609
func Fn609(*base.Module, int32, int32, int32)

//go:linkname Fn612 github.com/goccy/spidermonkeywasm2go/p126.Fn612
func Fn612(*base.Module, int32, int32) int32

//go:linkname Fn613 github.com/goccy/spidermonkeywasm2go/p123.Fn613
func Fn613(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn615 github.com/goccy/spidermonkeywasm2go/p121.Fn615
func Fn615(*base.Module, int32, int32)

//go:linkname Fn622 github.com/goccy/spidermonkeywasm2go/p94.Fn622
func Fn622(*base.Module, int32, int32) int32

//go:linkname Fn651 github.com/goccy/spidermonkeywasm2go/p127.Fn651
func Fn651(*base.Module, int32)

//go:linkname Fn658 github.com/goccy/spidermonkeywasm2go/p123.Fn658
func Fn658(*base.Module, int32, int32) int32

//go:linkname Fn659 github.com/goccy/spidermonkeywasm2go/p126.Fn659
func Fn659(*base.Module, int32, int32)

//go:linkname Fn667 github.com/goccy/spidermonkeywasm2go/p129.Fn667
func Fn667(*base.Module)

//go:linkname Fn703 github.com/goccy/spidermonkeywasm2go/p60.Fn703
func Fn703(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn722 github.com/goccy/spidermonkeywasm2go/p61.Fn722
func Fn722(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn758 github.com/goccy/spidermonkeywasm2go/p88.Fn758
func Fn758(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn767 github.com/goccy/spidermonkeywasm2go/p89.Fn767
func Fn767(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn801 github.com/goccy/spidermonkeywasm2go/p35.Fn801
func Fn801(*base.Module) int32

//go:linkname Fn805 github.com/goccy/spidermonkeywasm2go/p129.Fn805
func Fn805(*base.Module, int32, int32) int32

//go:linkname Fn806 github.com/goccy/spidermonkeywasm2go/p129.Fn806
func Fn806(*base.Module, int32)

//go:linkname Fn894 github.com/goccy/spidermonkeywasm2go/p126.Fn894
func Fn894(*base.Module, int32) int32

//go:linkname Fn895 github.com/goccy/spidermonkeywasm2go/p127.Fn895
func Fn895(*base.Module, int32)

//go:linkname Fn899 github.com/goccy/spidermonkeywasm2go/p108.Fn899
func Fn899(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn909 github.com/goccy/spidermonkeywasm2go/p22.Fn909
func Fn909(*base.Module, int32) int32

//go:linkname Fn918 github.com/goccy/spidermonkeywasm2go/p129.Fn918
func Fn918(*base.Module, int32, int64, int32) int32

//go:linkname Fn919 github.com/goccy/spidermonkeywasm2go/p129.Fn919
func Fn919(*base.Module, int32, int32) int32

//go:linkname Fn921 github.com/goccy/spidermonkeywasm2go/p129.Fn921
func Fn921(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn927 github.com/goccy/spidermonkeywasm2go/p129.Fn927
func Fn927(*base.Module, int32) int32

//go:linkname Fn932 github.com/goccy/spidermonkeywasm2go/p129.Fn932
func Fn932(*base.Module, int32) int32

//go:linkname Fn952 github.com/goccy/spidermonkeywasm2go/p106.Fn952
func Fn952(*base.Module) int32

//go:linkname Fn964 github.com/goccy/spidermonkeywasm2go/p127.Fn964
func Fn964(*base.Module, int32)

//go:linkname Fn973 github.com/goccy/spidermonkeywasm2go/p129.Fn973
func Fn973(*base.Module, int32, int32, int32)

//go:linkname Fn975 github.com/goccy/spidermonkeywasm2go/p116.Fn975
func Fn975(*base.Module, int32, int32) int32

//go:linkname Fn976 github.com/goccy/spidermonkeywasm2go/p123.Fn976
func Fn976(*base.Module, int32, int32)

//go:linkname Fn980 github.com/goccy/spidermonkeywasm2go/p127.Fn980
func Fn980(*base.Module, int32) int32

//go:linkname Fn985 github.com/goccy/spidermonkeywasm2go/p122.Fn985
func Fn985(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn990 github.com/goccy/spidermonkeywasm2go/p126.Fn990
func Fn990(*base.Module, int32)

//go:linkname Fn991 github.com/goccy/spidermonkeywasm2go/p105.Fn991
func Fn991(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn996 github.com/goccy/spidermonkeywasm2go/p127.Fn996
func Fn996(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1007 github.com/goccy/spidermonkeywasm2go/p82.Fn1007
func Fn1007(*base.Module, int32, int32, int32, int64) int64

//go:linkname Fn1014 github.com/goccy/spidermonkeywasm2go/p117.Fn1014
func Fn1014(*base.Module, int32, int32) int32

//go:linkname Fn1018 github.com/goccy/spidermonkeywasm2go/p125.Fn1018
func Fn1018(*base.Module, int32) int32

//go:linkname Fn1027 github.com/goccy/spidermonkeywasm2go/p127.Fn1027
func Fn1027(*base.Module, int32) int32

//go:linkname Fn1028 github.com/goccy/spidermonkeywasm2go/p129.Fn1028
func Fn1028(*base.Module, int32)

//go:linkname Fn1029 github.com/goccy/spidermonkeywasm2go/p109.Fn1029
func Fn1029(*base.Module, int32)

//go:linkname Fn1032 github.com/goccy/spidermonkeywasm2go/p123.Fn1032
func Fn1032(*base.Module, int32, int32, int32)

//go:linkname Fn1033 github.com/goccy/spidermonkeywasm2go/p129.Fn1033
func Fn1033(*base.Module, int32) int32

//go:linkname Fn1040 github.com/goccy/spidermonkeywasm2go/p129.Fn1040
func Fn1040(*base.Module, int32, int32) int32

//go:linkname Fn1041 github.com/goccy/spidermonkeywasm2go/p84.Fn1041
func Fn1041(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1043 github.com/goccy/spidermonkeywasm2go/p122.Fn1043
func Fn1043(*base.Module, int32) int32

//go:linkname Fn1044 github.com/goccy/spidermonkeywasm2go/p116.Fn1044
func Fn1044(*base.Module, int32) int32

//go:linkname Fn1046 github.com/goccy/spidermonkeywasm2go/p123.Fn1046
func Fn1046(*base.Module, int32) int32

//go:linkname Fn1052 github.com/goccy/spidermonkeywasm2go/p75.Fn1052
func Fn1052(*base.Module, int32, int32, int32) int32

//go:linkname Fn1057 github.com/goccy/spidermonkeywasm2go/p41.Fn1057
func Fn1057(*base.Module, int32, int32, int32) float64

//go:linkname Fn1061 github.com/goccy/spidermonkeywasm2go/p36.Fn1061
func Fn1061(*base.Module, int32) int32

//go:linkname Fn1062 github.com/goccy/spidermonkeywasm2go/p75.Fn1062
func Fn1062(*base.Module, int32)

//go:linkname Fn1063 github.com/goccy/spidermonkeywasm2go/p28.Fn1063
func Fn1063(*base.Module, int32, int32) int32

//go:linkname Fn1064 github.com/goccy/spidermonkeywasm2go/p88.Fn1064
func Fn1064(*base.Module, int32, int32) int32

//go:linkname Fn1066 github.com/goccy/spidermonkeywasm2go/p105.Fn1066
func Fn1066(*base.Module, int32, int32, int32) int32

//go:linkname Fn1069 github.com/goccy/spidermonkeywasm2go/p129.Fn1069
func Fn1069(*base.Module, int32, int32, int32)

//go:linkname Fn1105 github.com/goccy/spidermonkeywasm2go/p110.Fn1105
func Fn1105(*base.Module, int32, int32) int32

//go:linkname Fn1106 github.com/goccy/spidermonkeywasm2go/p106.Fn1106
func Fn1106(*base.Module, int32, int32) int32

//go:linkname Fn1116 github.com/goccy/spidermonkeywasm2go/p95.Fn1116
func Fn1116(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn1120 github.com/goccy/spidermonkeywasm2go/p102.Fn1120
func Fn1120(*base.Module, int32, int32, int32) int32

//go:linkname Fn1126 github.com/goccy/spidermonkeywasm2go/p89.Fn1126
func Fn1126(*base.Module, int32, int32) int32

//go:linkname Fn1135 github.com/goccy/spidermonkeywasm2go/p104.Fn1135
func Fn1135(*base.Module, int32, int32) int32

//go:linkname Fn1413 github.com/goccy/spidermonkeywasm2go/p118.Fn1413
func Fn1413(*base.Module, int32, int32)

//go:linkname Fn1420 github.com/goccy/spidermonkeywasm2go/p125.Fn1420
func Fn1420(*base.Module, int32, int32)

//go:linkname Fn1422 github.com/goccy/spidermonkeywasm2go/p124.Fn1422
func Fn1422(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1423 github.com/goccy/spidermonkeywasm2go/p77.Fn1423
func Fn1423(*base.Module, int32, int32) int32

//go:linkname Fn1604 github.com/goccy/spidermonkeywasm2go/p109.Fn1604
func Fn1604(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1610 github.com/goccy/spidermonkeywasm2go/p61.Fn1610
func Fn1610(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1618 github.com/goccy/spidermonkeywasm2go/p100.Fn1618
func Fn1618(*base.Module, int32, int32)

//go:linkname Fn1621 github.com/goccy/spidermonkeywasm2go/p64.Fn1621
func Fn1621(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1629 github.com/goccy/spidermonkeywasm2go/p67.Fn1629
func Fn1629(*base.Module, int32, int32, int32) int32

//go:linkname Fn1644 github.com/goccy/spidermonkeywasm2go/p109.Fn1644
func Fn1644(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1655 github.com/goccy/spidermonkeywasm2go/p105.Fn1655
func Fn1655(*base.Module, int32, int32)

//go:linkname Fn1723 github.com/goccy/spidermonkeywasm2go/p37.Fn1723
func Fn1723(*base.Module, int32) int32

//go:linkname Fn1732 github.com/goccy/spidermonkeywasm2go/p105.Fn1732
func Fn1732(*base.Module, int32) int32

//go:linkname Fn1801 github.com/goccy/spidermonkeywasm2go/p107.Fn1801
func Fn1801(*base.Module, int32, int32) float64

//go:linkname Fn1803 github.com/goccy/spidermonkeywasm2go/p105.Fn1803
func Fn1803(*base.Module, int32, int32) float64

//go:linkname Fn1918 github.com/goccy/spidermonkeywasm2go/p114.Fn1918
func Fn1918(*base.Module, int32, int32)

//go:linkname Fn2034 github.com/goccy/spidermonkeywasm2go/p129.Fn2034
func Fn2034(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn2133 github.com/goccy/spidermonkeywasm2go/p32.Fn2133
func Fn2133(*base.Module, int32)

//go:linkname Fn2277 github.com/goccy/spidermonkeywasm2go/p123.Fn2277
func Fn2277(*base.Module, int32) int32

//go:linkname Fn2475 github.com/goccy/spidermonkeywasm2go/p61.Fn2475
func Fn2475(*base.Module, int32, int32) int32

//go:linkname Fn2614 github.com/goccy/spidermonkeywasm2go/p100.Fn2614
func Fn2614(*base.Module, int32, int32)

//go:linkname Fn2653 github.com/goccy/spidermonkeywasm2go/p92.Fn2653
func Fn2653(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2654 github.com/goccy/spidermonkeywasm2go/p98.Fn2654
func Fn2654(*base.Module, int32, int32) int32

//go:linkname Fn2739 github.com/goccy/spidermonkeywasm2go/p127.Fn2739
func Fn2739(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2743 github.com/goccy/spidermonkeywasm2go/p77.Fn2743
func Fn2743(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn2771 github.com/goccy/spidermonkeywasm2go/p124.Fn2771
func Fn2771(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn2780 github.com/goccy/spidermonkeywasm2go/p96.Fn2780
func Fn2780(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2783 github.com/goccy/spidermonkeywasm2go/p101.Fn2783
func Fn2783(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2784 github.com/goccy/spidermonkeywasm2go/p98.Fn2784
func Fn2784(*base.Module, int32) int32

//go:linkname Fn2842 github.com/goccy/spidermonkeywasm2go/p92.Fn2842
func Fn2842(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2843 github.com/goccy/spidermonkeywasm2go/p98.Fn2843
func Fn2843(*base.Module, int32, int32) int32

//go:linkname Fn2886 github.com/goccy/spidermonkeywasm2go/p103.Fn2886
func Fn2886(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn2906 github.com/goccy/spidermonkeywasm2go/p96.Fn2906
func Fn2906(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2909 github.com/goccy/spidermonkeywasm2go/p101.Fn2909
func Fn2909(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2910 github.com/goccy/spidermonkeywasm2go/p98.Fn2910
func Fn2910(*base.Module, int32) int32

//go:linkname Fn2953 github.com/goccy/spidermonkeywasm2go/p129.Fn2953
func Fn2953(*base.Module, int32, int32) int32

//go:linkname Fn2959 github.com/goccy/spidermonkeywasm2go/p129.Fn2959
func Fn2959(*base.Module, int32, int32) int32

//go:linkname Fn2985 github.com/goccy/spidermonkeywasm2go/p119.Fn2985
func Fn2985(*base.Module, int32, int32) int32

//go:linkname Fn3002 github.com/goccy/spidermonkeywasm2go/p104.Fn3002
func Fn3002(*base.Module, int32, int32) int32

//go:linkname Fn3105 github.com/goccy/spidermonkeywasm2go/p27.Fn3105
func Fn3105(*base.Module, int32, int32) int32

//go:linkname Fn3133 github.com/goccy/spidermonkeywasm2go/p44.Fn3133
func Fn3133(*base.Module, int32, int32) int32

//go:linkname Fn3188 github.com/goccy/spidermonkeywasm2go/p92.Fn3188
func Fn3188(*base.Module, int32, int32, int32) int32

//go:linkname Fn3264 github.com/goccy/spidermonkeywasm2go/p83.Fn3264
func Fn3264(*base.Module, int32, int32, int32) int32

//go:linkname Fn3280 github.com/goccy/spidermonkeywasm2go/p129.Fn3280
func Fn3280(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3282 github.com/goccy/spidermonkeywasm2go/p129.Fn3282
func Fn3282(*base.Module, int32, int32, int32) int32

//go:linkname Fn3289 github.com/goccy/spidermonkeywasm2go/p11.Fn3289
func Fn3289(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3290 github.com/goccy/spidermonkeywasm2go/p129.Fn3290
func Fn3290(*base.Module, int32, int32, int32) int32

//go:linkname Fn3297 github.com/goccy/spidermonkeywasm2go/p127.Fn3297
func Fn3297(*base.Module, int32)

//go:linkname Fn3324 github.com/goccy/spidermonkeywasm2go/p31.Fn3324
func Fn3324(*base.Module, int32, int32, int32) int32

//go:linkname Fn3341 github.com/goccy/spidermonkeywasm2go/p32.Fn3341
func Fn3341(*base.Module, int32, int32, int32) int32

//go:linkname Fn3351 github.com/goccy/spidermonkeywasm2go/p34.Fn3351
func Fn3351(*base.Module, int32, int32, int32) int32

//go:linkname Fn3359 github.com/goccy/spidermonkeywasm2go/p34.Fn3359
func Fn3359(*base.Module, int32, int32, int32) int32

//go:linkname Fn3388 github.com/goccy/spidermonkeywasm2go/p125.Fn3388
func Fn3388(*base.Module, int32, int32)

//go:linkname Fn3394 github.com/goccy/spidermonkeywasm2go/p70.Fn3394
func Fn3394(*base.Module, int32, int32, int32) int32

//go:linkname Fn3395 github.com/goccy/spidermonkeywasm2go/p117.Fn3395
func Fn3395(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3396 github.com/goccy/spidermonkeywasm2go/p94.Fn3396
func Fn3396(*base.Module, int32, int32) int32

//go:linkname Fn3406 github.com/goccy/spidermonkeywasm2go/p115.Fn3406
func Fn3406(*base.Module, int32, int32, int32) int32

//go:linkname Fn3419 github.com/goccy/spidermonkeywasm2go/p106.Fn3419
func Fn3419(*base.Module, int32, int32) int32

//go:linkname Fn3478 github.com/goccy/spidermonkeywasm2go/p103.Fn3478
func Fn3478(*base.Module, int32, int32, int32) int32

//go:linkname Fn3491 github.com/goccy/spidermonkeywasm2go/p108.Fn3491
func Fn3491(*base.Module, int32, int32, int32)

//go:linkname Fn3508 github.com/goccy/spidermonkeywasm2go/p60.Fn3508
func Fn3508(*base.Module, int32, int32, int32)

//go:linkname Fn3511 github.com/goccy/spidermonkeywasm2go/p103.Fn3511
func Fn3511(*base.Module, int32)

//go:linkname Fn3522 github.com/goccy/spidermonkeywasm2go/p74.Fn3522
func Fn3522(*base.Module, int32, int32, int32)

//go:linkname Fn3526 github.com/goccy/spidermonkeywasm2go/p105.Fn3526
func Fn3526(*base.Module, int32, int32)

//go:linkname Fn3528 github.com/goccy/spidermonkeywasm2go/p127.Fn3528
func Fn3528(*base.Module, int32, int32) int32

//go:linkname Fn3529 github.com/goccy/spidermonkeywasm2go/p124.Fn3529
func Fn3529(*base.Module, int32, int32)

//go:linkname Fn3533 github.com/goccy/spidermonkeywasm2go/p108.Fn3533
func Fn3533(*base.Module, int32, int32)

//go:linkname Fn3536 github.com/goccy/spidermonkeywasm2go/p119.Fn3536
func Fn3536(*base.Module, int32, int32)

//go:linkname Fn3547 github.com/goccy/spidermonkeywasm2go/p120.Fn3547
func Fn3547(*base.Module, int32, int32)

//go:linkname Fn3593 github.com/goccy/spidermonkeywasm2go/p124.Fn3593
func Fn3593(*base.Module, int32)

//go:linkname Fn3680 github.com/goccy/spidermonkeywasm2go/p109.Fn3680
func Fn3680(*base.Module, int32) int32

//go:linkname Fn3686 github.com/goccy/spidermonkeywasm2go/p125.Fn3686
func Fn3686(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3688 github.com/goccy/spidermonkeywasm2go/p93.Fn3688
func Fn3688(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn3700 github.com/goccy/spidermonkeywasm2go/p98.Fn3700
func Fn3700(*base.Module, int32, int32, int32) int32

//go:linkname Fn3718 github.com/goccy/spidermonkeywasm2go/p120.Fn3718
func Fn3718(*base.Module, int32, int32) int32

//go:linkname Fn3720 github.com/goccy/spidermonkeywasm2go/p129.Fn3720
func Fn3720(*base.Module, int32, int32, int32)

//go:linkname Fn3729 github.com/goccy/spidermonkeywasm2go/p118.Fn3729
func Fn3729(*base.Module, int32, int32)

//go:linkname Fn3730 github.com/goccy/spidermonkeywasm2go/p121.Fn3730
func Fn3730(*base.Module, int32, int32)

//go:linkname Fn3731 github.com/goccy/spidermonkeywasm2go/p111.Fn3731
func Fn3731(*base.Module, int32)

//go:linkname Fn3786 github.com/goccy/spidermonkeywasm2go/p47.Fn3786
func Fn3786(*base.Module, int32, int32) int32

//go:linkname Fn3791 github.com/goccy/spidermonkeywasm2go/p101.Fn3791
func Fn3791(*base.Module, int32, int32) int32

//go:linkname Fn3887 github.com/goccy/spidermonkeywasm2go/p108.Fn3887
func Fn3887(*base.Module, int32, int32, int32) int32

//go:linkname Fn3897 github.com/goccy/spidermonkeywasm2go/p129.Fn3897
func Fn3897(*base.Module, int32, int32)

//go:linkname Fn4207 github.com/goccy/spidermonkeywasm2go/p105.Fn4207
func Fn4207(*base.Module, int32, int32)

//go:linkname Fn4371 github.com/goccy/spidermonkeywasm2go/p100.Fn4371
func Fn4371(*base.Module, int32)

//go:linkname Fn4486 github.com/goccy/spidermonkeywasm2go/p105.Fn4486
func Fn4486(*base.Module, int32, int32)

//go:linkname Fn4907 github.com/goccy/spidermonkeywasm2go/p86.Fn4907
func Fn4907(*base.Module, int32, int32, int32)

//go:linkname Fn4913 github.com/goccy/spidermonkeywasm2go/p119.Fn4913
func Fn4913(*base.Module, int32)

//go:linkname Fn4917 github.com/goccy/spidermonkeywasm2go/p64.Fn4917
func Fn4917(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4921 github.com/goccy/spidermonkeywasm2go/p75.Fn4921
func Fn4921(*base.Module, int32, int32)

//go:linkname Fn4977 github.com/goccy/spidermonkeywasm2go/p111.Fn4977
func Fn4977(*base.Module, int32, int32, int32)

//go:linkname Fn5060 github.com/goccy/spidermonkeywasm2go/p103.Fn5060
func Fn5060(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5110 github.com/goccy/spidermonkeywasm2go/p93.Fn5110
func Fn5110(*base.Module, int32, int32, int32) int32

//go:linkname Fn5133 github.com/goccy/spidermonkeywasm2go/p125.Fn5133
func Fn5133(*base.Module, int32, int32) int32

//go:linkname Fn5171 github.com/goccy/spidermonkeywasm2go/p96.Fn5171
func Fn5171(*base.Module, int32, int32, int32) int32

//go:linkname Fn5282 github.com/goccy/spidermonkeywasm2go/p110.Fn5282
func Fn5282(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5350 github.com/goccy/spidermonkeywasm2go/p114.Fn5350
func Fn5350(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5417 github.com/goccy/spidermonkeywasm2go/p119.Fn5417
func Fn5417(*base.Module, int32, int32)

//go:linkname Fn5421 github.com/goccy/spidermonkeywasm2go/p116.Fn5421
func Fn5421(*base.Module, int32, int32, int32)

//go:linkname Fn5444 github.com/goccy/spidermonkeywasm2go/p104.Fn5444
func Fn5444(*base.Module, int32, int32, int32)

//go:linkname Fn5450 github.com/goccy/spidermonkeywasm2go/p119.Fn5450
func Fn5450(*base.Module, int32, int32, int32) int32

//go:linkname Fn5501 github.com/goccy/spidermonkeywasm2go/p37.Fn5501
func Fn5501(*base.Module, int32, int32, int32)

//go:linkname Fn5878 github.com/goccy/spidermonkeywasm2go/p93.Fn5878
func Fn5878(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5928 github.com/goccy/spidermonkeywasm2go/p101.Fn5928
func Fn5928(*base.Module, int32) int32

//go:linkname Fn5955 github.com/goccy/spidermonkeywasm2go/p29.Fn5955
func Fn5955(*base.Module, int32, int32) int32

//go:linkname Fn5977 github.com/goccy/spidermonkeywasm2go/p82.Fn5977
func Fn5977(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6031 github.com/goccy/spidermonkeywasm2go/p110.Fn6031
func Fn6031(*base.Module, int32, int32, int32) int32

//go:linkname Fn6046 github.com/goccy/spidermonkeywasm2go/p64.Fn6046
func Fn6046(*base.Module, int32, int32) int32

//go:linkname Fn6239 github.com/goccy/spidermonkeywasm2go/p27.Fn6239
func Fn6239(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6240 github.com/goccy/spidermonkeywasm2go/p102.Fn6240
func Fn6240(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6242 github.com/goccy/spidermonkeywasm2go/p52.Fn6242
func Fn6242(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6243 github.com/goccy/spidermonkeywasm2go/p102.Fn6243
func Fn6243(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6245 github.com/goccy/spidermonkeywasm2go/p52.Fn6245
func Fn6245(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6246 github.com/goccy/spidermonkeywasm2go/p102.Fn6246
func Fn6246(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6254 github.com/goccy/spidermonkeywasm2go/p107.Fn6254
func Fn6254(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6255 github.com/goccy/spidermonkeywasm2go/p109.Fn6255
func Fn6255(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6416 github.com/goccy/spidermonkeywasm2go/p46.Fn6416
func Fn6416(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6418 github.com/goccy/spidermonkeywasm2go/p117.Fn6418
func Fn6418(*base.Module, int32, int32, int32)

//go:linkname Fn6424 github.com/goccy/spidermonkeywasm2go/p125.Fn6424
func Fn6424(*base.Module, int32, int32, int32)

//go:linkname Fn6464 github.com/goccy/spidermonkeywasm2go/p113.Fn6464
func Fn6464(*base.Module, int32) int32

//go:linkname Fn6497 github.com/goccy/spidermonkeywasm2go/p104.Fn6497
func Fn6497(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6512 github.com/goccy/spidermonkeywasm2go/p83.Fn6512
func Fn6512(*base.Module, int32, int32)

//go:linkname Fn6525 github.com/goccy/spidermonkeywasm2go/p108.Fn6525
func Fn6525(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6542 github.com/goccy/spidermonkeywasm2go/p76.Fn6542
func Fn6542(*base.Module, int32, int32, int32) int32

//go:linkname Fn6544 github.com/goccy/spidermonkeywasm2go/p110.Fn6544
func Fn6544(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn6632 github.com/goccy/spidermonkeywasm2go/p77.Fn6632
func Fn6632(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6650 github.com/goccy/spidermonkeywasm2go/p121.Fn6650
func Fn6650(*base.Module, int32)

//go:linkname Fn6659 github.com/goccy/spidermonkeywasm2go/p118.Fn6659
func Fn6659(*base.Module, int32, int32) int32

//go:linkname Fn6684 github.com/goccy/spidermonkeywasm2go/p116.Fn6684
func Fn6684(*base.Module, int32)

//go:linkname Fn6687 github.com/goccy/spidermonkeywasm2go/p125.Fn6687
func Fn6687(*base.Module, int32)

//go:linkname Fn6720 github.com/goccy/spidermonkeywasm2go/p40.Fn6720
func Fn6720(*base.Module, int32, int32, int32) int32

//go:linkname Fn6721 github.com/goccy/spidermonkeywasm2go/p36.Fn6721
func Fn6721(*base.Module, int32, int32, int32) int32

//go:linkname Fn6732 github.com/goccy/spidermonkeywasm2go/p129.Fn6732
func Fn6732(*base.Module, int32)

//go:linkname Fn6744 github.com/goccy/spidermonkeywasm2go/p108.Fn6744
func Fn6744(*base.Module, int32, int32) int32

//go:linkname Fn6838 github.com/goccy/spidermonkeywasm2go/p121.Fn6838
func Fn6838(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6863 github.com/goccy/spidermonkeywasm2go/p57.Fn6863
func Fn6863(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6878 github.com/goccy/spidermonkeywasm2go/p97.Fn6878
func Fn6878(*base.Module, int32, int32) int32

//go:linkname Fn6951 github.com/goccy/spidermonkeywasm2go/p56.Fn6951
func Fn6951(*base.Module, int32, int32) int32

//go:linkname Fn6982 github.com/goccy/spidermonkeywasm2go/p108.Fn6982
func Fn6982(*base.Module, int32)

//go:linkname Fn6990 github.com/goccy/spidermonkeywasm2go/p101.Fn6990
func Fn6990(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7007 github.com/goccy/spidermonkeywasm2go/p108.Fn7007
func Fn7007(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7011 github.com/goccy/spidermonkeywasm2go/p81.Fn7011
func Fn7011(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7082 github.com/goccy/spidermonkeywasm2go/p129.Fn7082
func Fn7082(*base.Module, int32, int32) int32

//go:linkname Fn7124 github.com/goccy/spidermonkeywasm2go/p129.Fn7124
func Fn7124(*base.Module, int32, int32) int32

//go:linkname Fn7353 github.com/goccy/spidermonkeywasm2go/p121.Fn7353
func Fn7353(*base.Module, int32)

//go:linkname Fn7388 github.com/goccy/spidermonkeywasm2go/p103.Fn7388
func Fn7388(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7409 github.com/goccy/spidermonkeywasm2go/p93.Fn7409
func Fn7409(*base.Module, int32, int32, int32) int32

//go:linkname Fn7685 github.com/goccy/spidermonkeywasm2go/p102.Fn7685
func Fn7685(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7832 github.com/goccy/spidermonkeywasm2go/p84.Fn7832
func Fn7832(*base.Module, int32, int32) int32

//go:linkname Fn7833 github.com/goccy/spidermonkeywasm2go/p39.Fn7833
func Fn7833(*base.Module, int32, int32, int32) int32

//go:linkname Fn8475 github.com/goccy/spidermonkeywasm2go/p83.Fn8475
func Fn8475(*base.Module, int32) int32

//go:linkname Fn8478 github.com/goccy/spidermonkeywasm2go/p107.Fn8478
func Fn8478(*base.Module, int32, int32)

//go:linkname Fn8480 github.com/goccy/spidermonkeywasm2go/p124.Fn8480
func Fn8480(*base.Module, int32, int32, int32) int32

//go:linkname Fn8492 github.com/goccy/spidermonkeywasm2go/p33.Fn8492
func Fn8492(*base.Module) int32

//go:linkname Fn8533 github.com/goccy/spidermonkeywasm2go/p75.Fn8533
func Fn8533(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8561 github.com/goccy/spidermonkeywasm2go/p111.Fn8561
func Fn8561(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8591 github.com/goccy/spidermonkeywasm2go/p124.Fn8591
func Fn8591(*base.Module, int32)

//go:linkname Fn8614 github.com/goccy/spidermonkeywasm2go/p62.Fn8614
func Fn8614(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8670 github.com/goccy/spidermonkeywasm2go/p83.Fn8670
func Fn8670(*base.Module, int32, int32, int32) int32

//go:linkname Fn8674 github.com/goccy/spidermonkeywasm2go/p122.Fn8674
func Fn8674(*base.Module, int32) int32

//go:linkname Fn8702 github.com/goccy/spidermonkeywasm2go/p91.Fn8702
func Fn8702(*base.Module, int32, int32, int32) int32

//go:linkname Fn8749 github.com/goccy/spidermonkeywasm2go/p96.Fn8749
func Fn8749(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8750 github.com/goccy/spidermonkeywasm2go/p105.Fn8750
func Fn8750(*base.Module, int32, int32, int32) int32

//go:linkname Fn8754 github.com/goccy/spidermonkeywasm2go/p96.Fn8754
func Fn8754(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8756 github.com/goccy/spidermonkeywasm2go/p112.Fn8756
func Fn8756(*base.Module, int32, int32, int32) int32

//go:linkname Fn8759 github.com/goccy/spidermonkeywasm2go/p87.Fn8759
func Fn8759(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8777 github.com/goccy/spidermonkeywasm2go/p107.Fn8777
func Fn8777(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn8838 github.com/goccy/spidermonkeywasm2go/p126.Fn8838
func Fn8838(*base.Module, int32)

//go:linkname Fn8839 github.com/goccy/spidermonkeywasm2go/p115.Fn8839
func Fn8839(*base.Module, int32, int32, int32) int32

//go:linkname Fn8843 github.com/goccy/spidermonkeywasm2go/p104.Fn8843
func Fn8843(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8846 github.com/goccy/spidermonkeywasm2go/p83.Fn8846
func Fn8846(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8848 github.com/goccy/spidermonkeywasm2go/p69.Fn8848
func Fn8848(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8856 github.com/goccy/spidermonkeywasm2go/p117.Fn8856
func Fn8856(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8862 github.com/goccy/spidermonkeywasm2go/p72.Fn8862
func Fn8862(*base.Module, int32, int32, int32) int32

//go:linkname Fn8876 github.com/goccy/spidermonkeywasm2go/p121.Fn8876
func Fn8876(*base.Module, int32, int32, int32) int32

//go:linkname Fn8891 github.com/goccy/spidermonkeywasm2go/p103.Fn8891
func Fn8891(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8892 github.com/goccy/spidermonkeywasm2go/p114.Fn8892
func Fn8892(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8894 github.com/goccy/spidermonkeywasm2go/p126.Fn8894
func Fn8894(*base.Module, int32, int32, int32) int32

//go:linkname Fn8901 github.com/goccy/spidermonkeywasm2go/p77.Fn8901
func Fn8901(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8921 github.com/goccy/spidermonkeywasm2go/p117.Fn8921
func Fn8921(*base.Module, int32, int32)

//go:linkname Fn8936 github.com/goccy/spidermonkeywasm2go/p119.Fn8936
func Fn8936(*base.Module, int32, int32) int32

//go:linkname Fn8959 github.com/goccy/spidermonkeywasm2go/p123.Fn8959
func Fn8959(*base.Module, int32) int32

//go:linkname Fn8998 github.com/goccy/spidermonkeywasm2go/p117.Fn8998
func Fn8998(*base.Module, int32, int32, int32)

//go:linkname Fn9048 github.com/goccy/spidermonkeywasm2go/p89.Fn9048
func Fn9048(*base.Module, int32, int32, int32)

//go:linkname Fn9123 github.com/goccy/spidermonkeywasm2go/p86.Fn9123
func Fn9123(*base.Module, int32, int32) int32

//go:linkname Fn9135 github.com/goccy/spidermonkeywasm2go/p115.Fn9135
func Fn9135(*base.Module, int32, float64, int32, int32) int32

//go:linkname Fn9145 github.com/goccy/spidermonkeywasm2go/p114.Fn9145
func Fn9145(*base.Module, int32, int32, int32) int32

//go:linkname Fn9226 github.com/goccy/spidermonkeywasm2go/p104.Fn9226
func Fn9226(*base.Module, int32, float64, int32, int32)

//go:linkname Fn9228 github.com/goccy/spidermonkeywasm2go/p102.Fn9228
func Fn9228(*base.Module, int32, float64, int32, int32, int32) int32

//go:linkname Fn9332 github.com/goccy/spidermonkeywasm2go/p117.Fn9332
func Fn9332(*base.Module, int32)

//go:linkname Fn9347 github.com/goccy/spidermonkeywasm2go/p123.Fn9347
func Fn9347(*base.Module, int32, int32, int32) int32

//go:linkname Fn9358 github.com/goccy/spidermonkeywasm2go/p123.Fn9358
func Fn9358(*base.Module, int32, int32, int32)

//go:linkname Fn9424 github.com/goccy/spidermonkeywasm2go/p93.Fn9424
func Fn9424(*base.Module, int32, int32) int32

//go:linkname Fn9504 github.com/goccy/spidermonkeywasm2go/p110.Fn9504
func Fn9504(*base.Module, int32, int32) int32

//go:linkname Fn9520 github.com/goccy/spidermonkeywasm2go/p66.Fn9520
func Fn9520(*base.Module, int32, int32, int32)

//go:linkname Fn9522 github.com/goccy/spidermonkeywasm2go/p62.Fn9522
func Fn9522(*base.Module, int32, int32, int32)

//go:linkname Fn9542 github.com/goccy/spidermonkeywasm2go/p59.Fn9542
func Fn9542(*base.Module, int32, int32)

//go:linkname Fn9733 github.com/goccy/spidermonkeywasm2go/p98.Fn9733
func Fn9733(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9734 github.com/goccy/spidermonkeywasm2go/p113.Fn9734
func Fn9734(*base.Module, int32, int32, int32) int32

//go:linkname Fn9787 github.com/goccy/spidermonkeywasm2go/p105.Fn9787
func Fn9787(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9831 github.com/goccy/spidermonkeywasm2go/p91.Fn9831
func Fn9831(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn9841 github.com/goccy/spidermonkeywasm2go/p89.Fn9841
func Fn9841(*base.Module, int32, int32, int32)

//go:linkname Fn9906 github.com/goccy/spidermonkeywasm2go/p99.Fn9906
func Fn9906(*base.Module, int32, float64, float64, int32, int32)

//go:linkname Fn9974 github.com/goccy/spidermonkeywasm2go/p125.Fn9974
func Fn9974(*base.Module, int32, int32) int32

//go:linkname Fn9979 github.com/goccy/spidermonkeywasm2go/p106.Fn9979
func Fn9979(*base.Module, int32, int32, int32) int32

//go:linkname Fn10058 github.com/goccy/spidermonkeywasm2go/p115.Fn10058
func Fn10058(*base.Module, int32) int32

//go:linkname Fn10059 github.com/goccy/spidermonkeywasm2go/p30.Fn10059
func Fn10059(*base.Module, int32, int32)

//go:linkname Fn10066 github.com/goccy/spidermonkeywasm2go/p88.Fn10066
func Fn10066(*base.Module, int32, int32) int32

//go:linkname Fn10223 github.com/goccy/spidermonkeywasm2go/p81.Fn10223
func Fn10223(*base.Module, int32, int64, int32, int32, int32, int32)

//go:linkname Fn10224 github.com/goccy/spidermonkeywasm2go/p79.Fn10224
func Fn10224(*base.Module, int32, float64, int32, int32, int32, int32)

//go:linkname Fn10235 github.com/goccy/spidermonkeywasm2go/p96.Fn10235
func Fn10235(*base.Module, int32, int64, int32, int32, int32, int32)

//go:linkname Fn10236 github.com/goccy/spidermonkeywasm2go/p107.Fn10236
func Fn10236(*base.Module, int32, float64, int32, int32, int32, int32)

//go:linkname Fn10286 github.com/goccy/spidermonkeywasm2go/p74.Fn10286
func Fn10286(*base.Module, int32, int32, float64, int32, int32, int32) int32

//go:linkname Fn10473 github.com/goccy/spidermonkeywasm2go/p82.Fn10473
func Fn10473(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10578 github.com/goccy/spidermonkeywasm2go/p103.Fn10578
func Fn10578(*base.Module) int32

//go:linkname Fn10583 github.com/goccy/spidermonkeywasm2go/p55.Fn10583
func Fn10583(*base.Module, int32, int32) int32

//go:linkname Fn10585 github.com/goccy/spidermonkeywasm2go/p106.Fn10585
func Fn10585(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10586 github.com/goccy/spidermonkeywasm2go/p114.Fn10586
func Fn10586(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn10587 github.com/goccy/spidermonkeywasm2go/p94.Fn10587
func Fn10587(*base.Module) int32

//go:linkname Fn10597 github.com/goccy/spidermonkeywasm2go/p108.Fn10597
func Fn10597(*base.Module, int32, int32, int32) int32

//go:linkname Fn10609 github.com/goccy/spidermonkeywasm2go/p42.Fn10609
func Fn10609(*base.Module, int32, int32, int32) int32

//go:linkname Fn10797 github.com/goccy/spidermonkeywasm2go/p127.Fn10797
func Fn10797(*base.Module, int32)

//go:linkname Fn10799 github.com/goccy/spidermonkeywasm2go/p98.Fn10799
func Fn10799(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10801 github.com/goccy/spidermonkeywasm2go/p123.Fn10801
func Fn10801(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10802 github.com/goccy/spidermonkeywasm2go/p72.Fn10802
func Fn10802(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10868 github.com/goccy/spidermonkeywasm2go/p129.Fn10868
func Fn10868(*base.Module, int32, int32) int32

//go:linkname Fn10869 github.com/goccy/spidermonkeywasm2go/p129.Fn10869
func Fn10869(*base.Module, int32) int32

//go:linkname Fn10870 github.com/goccy/spidermonkeywasm2go/p126.Fn10870
func Fn10870(*base.Module, int32)

//go:linkname Fn10871 github.com/goccy/spidermonkeywasm2go/p87.Fn10871
func Fn10871(*base.Module, int32)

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

//go:linkname Fn11063 github.com/goccy/spidermonkeywasm2go/p129.Fn11063
func Fn11063(*base.Module, int32, int32)

//go:linkname Fn11080 github.com/goccy/spidermonkeywasm2go/p123.Fn11080
func Fn11080(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11114 github.com/goccy/spidermonkeywasm2go/p127.Fn11114
func Fn11114(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11122 github.com/goccy/spidermonkeywasm2go/p103.Fn11122
func Fn11122(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn11147 github.com/goccy/spidermonkeywasm2go/p123.Fn11147
func Fn11147(*base.Module, int32, int32, int32)

//go:linkname Fn11148 github.com/goccy/spidermonkeywasm2go/p124.Fn11148
func Fn11148(*base.Module, int32, int32, int32)

//go:linkname Fn11171 github.com/goccy/spidermonkeywasm2go/p123.Fn11171
func Fn11171(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11176 github.com/goccy/spidermonkeywasm2go/p125.Fn11176
func Fn11176(*base.Module, int32, int32, int32, int32, int32, int32)
