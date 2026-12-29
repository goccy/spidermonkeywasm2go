//go:build !arm64 && !amd64

package p100

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "unsafe"
)

//go:linkname Fn163 github.com/goccy/spidermonkeywasm2go/p128.Fn163
func Fn163(*base.Module, int32, int32) int32

//go:linkname Fn226 github.com/goccy/spidermonkeywasm2go/p48.Fn226
func Fn226(*base.Module, int32, int32, int32, int32)

//go:linkname Fn237 github.com/goccy/spidermonkeywasm2go/p128.Fn237
func Fn237(*base.Module, int32, int32, int32)

//go:linkname Fn311 github.com/goccy/spidermonkeywasm2go/p128.Fn311
func Fn311(*base.Module, int32) int32

//go:linkname Fn312 github.com/goccy/spidermonkeywasm2go/p122.Fn312
func Fn312(*base.Module, int32, int32)

//go:linkname Fn330 github.com/goccy/spidermonkeywasm2go/p113.Fn330
func Fn330(*base.Module, int32, int32) int32

//go:linkname Fn347 github.com/goccy/spidermonkeywasm2go/p106.Fn347
func Fn347(*base.Module, int32, int32, int32, int32)

//go:linkname Fn349 github.com/goccy/spidermonkeywasm2go/p125.Fn349
func Fn349(*base.Module, int32)

//go:linkname Fn578 github.com/goccy/spidermonkeywasm2go/p87.Fn578
func Fn578(*base.Module, float64, float64) float64

//go:linkname Fn622 github.com/goccy/spidermonkeywasm2go/p94.Fn622
func Fn622(*base.Module, int32, int32) int32

//go:linkname Fn624 github.com/goccy/spidermonkeywasm2go/p109.Fn624
func Fn624(*base.Module, int32, int32)

//go:linkname Fn658 github.com/goccy/spidermonkeywasm2go/p123.Fn658
func Fn658(*base.Module, int32, int32) int32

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

//go:linkname Fn927 github.com/goccy/spidermonkeywasm2go/p129.Fn927
func Fn927(*base.Module, int32) int32

//go:linkname Fn932 github.com/goccy/spidermonkeywasm2go/p129.Fn932
func Fn932(*base.Module, int32) int32

//go:linkname Fn943 github.com/goccy/spidermonkeywasm2go/p129.Fn943
func Fn943(*base.Module, int32)

//go:linkname Fn964 github.com/goccy/spidermonkeywasm2go/p127.Fn964
func Fn964(*base.Module, int32)

//go:linkname Fn973 github.com/goccy/spidermonkeywasm2go/p129.Fn973
func Fn973(*base.Module, int32, int32, int32)

//go:linkname Fn976 github.com/goccy/spidermonkeywasm2go/p123.Fn976
func Fn976(*base.Module, int32, int32)

//go:linkname Fn985 github.com/goccy/spidermonkeywasm2go/p122.Fn985
func Fn985(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn990 github.com/goccy/spidermonkeywasm2go/p126.Fn990
func Fn990(*base.Module, int32)

//go:linkname Fn1002 github.com/goccy/spidermonkeywasm2go/p99.Fn1002
func Fn1002(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn1004 github.com/goccy/spidermonkeywasm2go/p129.Fn1004
func Fn1004(*base.Module, int32, int32, int32) int32

//go:linkname Fn1011 github.com/goccy/spidermonkeywasm2go/p128.Fn1011
func Fn1011(*base.Module, int32, int32, int32) int32

//go:linkname Fn1015 github.com/goccy/spidermonkeywasm2go/p128.Fn1015
func Fn1015(*base.Module, int32, int32) int32

//go:linkname Fn1018 github.com/goccy/spidermonkeywasm2go/p125.Fn1018
func Fn1018(*base.Module, int32) int32

//go:linkname Fn1027 github.com/goccy/spidermonkeywasm2go/p127.Fn1027
func Fn1027(*base.Module, int32) int32

//go:linkname Fn1028 github.com/goccy/spidermonkeywasm2go/p129.Fn1028
func Fn1028(*base.Module, int32)

//go:linkname Fn1044 github.com/goccy/spidermonkeywasm2go/p116.Fn1044
func Fn1044(*base.Module, int32) int32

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

//go:linkname Fn1070 github.com/goccy/spidermonkeywasm2go/p108.Fn1070
func Fn1070(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1119 github.com/goccy/spidermonkeywasm2go/p126.Fn1119
func Fn1119(*base.Module, int32) int32

//go:linkname Fn1126 github.com/goccy/spidermonkeywasm2go/p89.Fn1126
func Fn1126(*base.Module, int32, int32) int32

//go:linkname Fn1135 github.com/goccy/spidermonkeywasm2go/p104.Fn1135
func Fn1135(*base.Module, int32, int32) int32

//go:linkname Fn1165 github.com/goccy/spidermonkeywasm2go/p125.Fn1165
func Fn1165(*base.Module, int32, int32)

//go:linkname Fn1413 github.com/goccy/spidermonkeywasm2go/p118.Fn1413
func Fn1413(*base.Module, int32, int32)

//go:linkname Fn1422 github.com/goccy/spidermonkeywasm2go/p124.Fn1422
func Fn1422(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1423 github.com/goccy/spidermonkeywasm2go/p77.Fn1423
func Fn1423(*base.Module, int32, int32) int32

//go:linkname Fn1424 github.com/goccy/spidermonkeywasm2go/p116.Fn1424
func Fn1424(*base.Module, int32, int32) int32

//go:linkname Fn1627 github.com/goccy/spidermonkeywasm2go/p61.Fn1627
func Fn1627(*base.Module, int32, int32, int32) int32

//go:linkname Fn1633 github.com/goccy/spidermonkeywasm2go/p95.Fn1633
func Fn1633(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1672 github.com/goccy/spidermonkeywasm2go/p113.Fn1672
func Fn1672(*base.Module, int32, int32, int32) int32

//go:linkname Fn1755 github.com/goccy/spidermonkeywasm2go/p55.Fn1755
func Fn1755(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn1756 github.com/goccy/spidermonkeywasm2go/p74.Fn1756
func Fn1756(*base.Module, int32, int32, int32) int32

//go:linkname Fn1763 github.com/goccy/spidermonkeywasm2go/p104.Fn1763
func Fn1763(*base.Module, int32) int32

//go:linkname Fn1773 github.com/goccy/spidermonkeywasm2go/p129.Fn1773
func Fn1773(*base.Module, int32, int32) int32

//go:linkname Fn1806 github.com/goccy/spidermonkeywasm2go/p128.Fn1806
func Fn1806(*base.Module, int32, int32, int32) int32

//go:linkname Fn1950 github.com/goccy/spidermonkeywasm2go/p68.Fn1950
func Fn1950(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn2133 github.com/goccy/spidermonkeywasm2go/p32.Fn2133
func Fn2133(*base.Module, int32)

//go:linkname Fn2167 github.com/goccy/spidermonkeywasm2go/p113.Fn2167
func Fn2167(*base.Module, int32, int32) int32

//go:linkname Fn2366 github.com/goccy/spidermonkeywasm2go/p105.Fn2366
func Fn2366(*base.Module, int32, int32)

//go:linkname Fn2367 github.com/goccy/spidermonkeywasm2go/p88.Fn2367
func Fn2367(*base.Module, int32, int32) int32

//go:linkname Fn2442 github.com/goccy/spidermonkeywasm2go/p81.Fn2442
func Fn2442(*base.Module, int32)

//go:linkname Fn2513 github.com/goccy/spidermonkeywasm2go/p97.Fn2513
func Fn2513(*base.Module, int32, int32)

//go:linkname Fn2514 github.com/goccy/spidermonkeywasm2go/p106.Fn2514
func Fn2514(*base.Module, int32, int32)

//go:linkname Fn2515 github.com/goccy/spidermonkeywasm2go/p41.Fn2515
func Fn2515(*base.Module, int32, int32)

//go:linkname Fn2516 github.com/goccy/spidermonkeywasm2go/p113.Fn2516
func Fn2516(*base.Module, int32, int32)

//go:linkname Fn2517 github.com/goccy/spidermonkeywasm2go/p129.Fn2517
func Fn2517(*base.Module, int32, int32)

//go:linkname Fn2518 github.com/goccy/spidermonkeywasm2go/p113.Fn2518
func Fn2518(*base.Module, int32, int32)

//go:linkname Fn2611 github.com/goccy/spidermonkeywasm2go/p103.Fn2611
func Fn2611(*base.Module, int32, int32) int32

//go:linkname Fn2612 github.com/goccy/spidermonkeywasm2go/p124.Fn2612
func Fn2612(*base.Module, int32, int32) int32

//go:linkname Fn2613 github.com/goccy/spidermonkeywasm2go/p128.Fn2613
func Fn2613(*base.Module, int32, int32)

//go:linkname Fn2621 github.com/goccy/spidermonkeywasm2go/p123.Fn2621
func Fn2621(*base.Module, int32) int32

//go:linkname Fn2959 github.com/goccy/spidermonkeywasm2go/p129.Fn2959
func Fn2959(*base.Module, int32, int32) int32

//go:linkname Fn3011 github.com/goccy/spidermonkeywasm2go/p88.Fn3011
func Fn3011(*base.Module, int32, int32, int32) int32

//go:linkname Fn3154 github.com/goccy/spidermonkeywasm2go/p125.Fn3154
func Fn3154(*base.Module, int32, int32) int32

//go:linkname Fn3155 github.com/goccy/spidermonkeywasm2go/p129.Fn3155
func Fn3155(*base.Module, int32, int32) int32

//go:linkname Fn3157 github.com/goccy/spidermonkeywasm2go/p113.Fn3157
func Fn3157(*base.Module, int32, int32, int32, int32)

//go:linkname Fn3158 github.com/goccy/spidermonkeywasm2go/p105.Fn3158
func Fn3158(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3281 github.com/goccy/spidermonkeywasm2go/p47.Fn3281
func Fn3281(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn3388 github.com/goccy/spidermonkeywasm2go/p125.Fn3388
func Fn3388(*base.Module, int32, int32)

//go:linkname Fn3394 github.com/goccy/spidermonkeywasm2go/p70.Fn3394
func Fn3394(*base.Module, int32, int32, int32) int32

//go:linkname Fn3395 github.com/goccy/spidermonkeywasm2go/p117.Fn3395
func Fn3395(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn3396 github.com/goccy/spidermonkeywasm2go/p94.Fn3396
func Fn3396(*base.Module, int32, int32) int32

//go:linkname Fn3485 github.com/goccy/spidermonkeywasm2go/p111.Fn3485
func Fn3485(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn3508 github.com/goccy/spidermonkeywasm2go/p60.Fn3508
func Fn3508(*base.Module, int32, int32, int32)

//go:linkname Fn3511 github.com/goccy/spidermonkeywasm2go/p103.Fn3511
func Fn3511(*base.Module, int32)

//go:linkname Fn3515 github.com/goccy/spidermonkeywasm2go/p129.Fn3515
func Fn3515(*base.Module, int32, int32) int32

//go:linkname Fn3522 github.com/goccy/spidermonkeywasm2go/p74.Fn3522
func Fn3522(*base.Module, int32, int32, int32)

//go:linkname Fn3537 github.com/goccy/spidermonkeywasm2go/p128.Fn3537
func Fn3537(*base.Module, int32)

//go:linkname Fn3593 github.com/goccy/spidermonkeywasm2go/p124.Fn3593
func Fn3593(*base.Module, int32)

//go:linkname Fn3707 github.com/goccy/spidermonkeywasm2go/p129.Fn3707
func Fn3707(*base.Module, int32, int32, int32)

//go:linkname Fn3720 github.com/goccy/spidermonkeywasm2go/p129.Fn3720
func Fn3720(*base.Module, int32, int32, int32)

//go:linkname Fn3820 github.com/goccy/spidermonkeywasm2go/p76.Fn3820
func Fn3820(*base.Module, int32)

//go:linkname Fn3870 github.com/goccy/spidermonkeywasm2go/p127.Fn3870
func Fn3870(*base.Module, int32) int32

//go:linkname Fn3886 github.com/goccy/spidermonkeywasm2go/p129.Fn3886
func Fn3886(*base.Module, int32, int32, int32)

//go:linkname Fn3887 github.com/goccy/spidermonkeywasm2go/p108.Fn3887
func Fn3887(*base.Module, int32, int32, int32) int32

//go:linkname Fn3971 github.com/goccy/spidermonkeywasm2go/p88.Fn3971
func Fn3971(*base.Module, int32, int32, int32)

//go:linkname Fn3977 github.com/goccy/spidermonkeywasm2go/p108.Fn3977
func Fn3977(*base.Module, int32, int32)

//go:linkname Fn3989 github.com/goccy/spidermonkeywasm2go/p129.Fn3989
func Fn3989(*base.Module, int32, int32) int32

//go:linkname Fn4037 github.com/goccy/spidermonkeywasm2go/p129.Fn4037
func Fn4037(*base.Module, int32, int32) int32

//go:linkname Fn4079 github.com/goccy/spidermonkeywasm2go/p59.Fn4079
func Fn4079(*base.Module, int32, int32, int32, int32)

//go:linkname Fn4323 github.com/goccy/spidermonkeywasm2go/p0.Fn4323
func Fn4323(*base.Module, int32, int32, int32)

//go:linkname Fn4344 github.com/goccy/spidermonkeywasm2go/p36.Fn4344
func Fn4344(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn4706 github.com/goccy/spidermonkeywasm2go/p120.Fn4706
func Fn4706(*base.Module, int32, int32)

//go:linkname Fn4707 github.com/goccy/spidermonkeywasm2go/p109.Fn4707
func Fn4707(*base.Module, int32, int64, int32)

//go:linkname Fn4726 github.com/goccy/spidermonkeywasm2go/p101.Fn4726
func Fn4726(*base.Module, int32)

//go:linkname Fn4729 github.com/goccy/spidermonkeywasm2go/p21.Fn4729
func Fn4729(*base.Module, int32) int32

//go:linkname Fn4823 github.com/goccy/spidermonkeywasm2go/p77.Fn4823
func Fn4823(*base.Module, int32) int32

//go:linkname Fn4832 github.com/goccy/spidermonkeywasm2go/p105.Fn4832
func Fn4832(*base.Module, int32, int32) int32

//go:linkname Fn4907 github.com/goccy/spidermonkeywasm2go/p86.Fn4907
func Fn4907(*base.Module, int32, int32, int32)

//go:linkname Fn4921 github.com/goccy/spidermonkeywasm2go/p75.Fn4921
func Fn4921(*base.Module, int32, int32)

//go:linkname Fn4977 github.com/goccy/spidermonkeywasm2go/p111.Fn4977
func Fn4977(*base.Module, int32, int32, int32)

//go:linkname Fn4993 github.com/goccy/spidermonkeywasm2go/p113.Fn4993
func Fn4993(*base.Module, int32, int32) int32

//go:linkname Fn5002 github.com/goccy/spidermonkeywasm2go/p123.Fn5002
func Fn5002(*base.Module, int32, int32, int32) int32

//go:linkname Fn5133 github.com/goccy/spidermonkeywasm2go/p125.Fn5133
func Fn5133(*base.Module, int32, int32) int32

//go:linkname Fn5157 github.com/goccy/spidermonkeywasm2go/p121.Fn5157
func Fn5157(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5321 github.com/goccy/spidermonkeywasm2go/p104.Fn5321
func Fn5321(*base.Module, int32, int32) int32

//go:linkname Fn5350 github.com/goccy/spidermonkeywasm2go/p114.Fn5350
func Fn5350(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5450 github.com/goccy/spidermonkeywasm2go/p119.Fn5450
func Fn5450(*base.Module, int32, int32, int32) int32

//go:linkname Fn5461 github.com/goccy/spidermonkeywasm2go/p57.Fn5461
func Fn5461(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5464 github.com/goccy/spidermonkeywasm2go/p124.Fn5464
func Fn5464(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5615 github.com/goccy/spidermonkeywasm2go/p29.Fn5615
func Fn5615(*base.Module, int32) int32

//go:linkname Fn5863 github.com/goccy/spidermonkeywasm2go/p128.Fn5863
func Fn5863(*base.Module, float64) int32

//go:linkname Fn5864 github.com/goccy/spidermonkeywasm2go/p129.Fn5864
func Fn5864(*base.Module, float64) int32

//go:linkname Fn5865 github.com/goccy/spidermonkeywasm2go/p128.Fn5865
func Fn5865(*base.Module, float64) int32

//go:linkname Fn5866 github.com/goccy/spidermonkeywasm2go/p129.Fn5866
func Fn5866(*base.Module, float64) int32

//go:linkname Fn5867 github.com/goccy/spidermonkeywasm2go/p128.Fn5867
func Fn5867(*base.Module, float64) int32

//go:linkname Fn5879 github.com/goccy/spidermonkeywasm2go/p79.Fn5879
func Fn5879(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5880 github.com/goccy/spidermonkeywasm2go/p76.Fn5880
func Fn5880(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5881 github.com/goccy/spidermonkeywasm2go/p67.Fn5881
func Fn5881(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5900 github.com/goccy/spidermonkeywasm2go/p53.Fn5900
func Fn5900(*base.Module, int32, int32, int32) int32

//go:linkname Fn5955 github.com/goccy/spidermonkeywasm2go/p29.Fn5955
func Fn5955(*base.Module, int32, int32) int32

//go:linkname Fn5975 github.com/goccy/spidermonkeywasm2go/p80.Fn5975
func Fn5975(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5976 github.com/goccy/spidermonkeywasm2go/p81.Fn5976
func Fn5976(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5977 github.com/goccy/spidermonkeywasm2go/p82.Fn5977
func Fn5977(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5985 github.com/goccy/spidermonkeywasm2go/p60.Fn5985
func Fn5985(*base.Module, int32, int32, int32) int32

//go:linkname Fn5993 github.com/goccy/spidermonkeywasm2go/p124.Fn5993
func Fn5993(*base.Module, int32, int32) int32

//go:linkname Fn6029 github.com/goccy/spidermonkeywasm2go/p65.Fn6029
func Fn6029(*base.Module, int32, int32) int32

//go:linkname Fn6192 github.com/goccy/spidermonkeywasm2go/p82.Fn6192
func Fn6192(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6404 github.com/goccy/spidermonkeywasm2go/p129.Fn6404
func Fn6404(*base.Module, int32, int32, int32) int32

//go:linkname Fn6409 github.com/goccy/spidermonkeywasm2go/p60.Fn6409
func Fn6409(*base.Module, int32, int32, int32)

//go:linkname Fn6437 github.com/goccy/spidermonkeywasm2go/p88.Fn6437
func Fn6437(*base.Module, int32, int32, int32)

//go:linkname Fn6532 github.com/goccy/spidermonkeywasm2go/p65.Fn6532
func Fn6532(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6632 github.com/goccy/spidermonkeywasm2go/p77.Fn6632
func Fn6632(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6684 github.com/goccy/spidermonkeywasm2go/p116.Fn6684
func Fn6684(*base.Module, int32)

//go:linkname Fn6691 github.com/goccy/spidermonkeywasm2go/p128.Fn6691
func Fn6691(*base.Module, int32)

//go:linkname Fn6704 github.com/goccy/spidermonkeywasm2go/p119.Fn6704
func Fn6704(*base.Module, int32, int32, int32) int32

//go:linkname Fn6706 github.com/goccy/spidermonkeywasm2go/p16.Fn6706
func Fn6706(*base.Module, int32, int32) int32

//go:linkname Fn6727 github.com/goccy/spidermonkeywasm2go/p102.Fn6727
func Fn6727(*base.Module, int32, int32, int32) int32

//go:linkname Fn6732 github.com/goccy/spidermonkeywasm2go/p129.Fn6732
func Fn6732(*base.Module, int32)

//go:linkname Fn6741 github.com/goccy/spidermonkeywasm2go/p102.Fn6741
func Fn6741(*base.Module, int32, int32) int32

//go:linkname Fn6851 github.com/goccy/spidermonkeywasm2go/p104.Fn6851
func Fn6851(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6869 github.com/goccy/spidermonkeywasm2go/p80.Fn6869
func Fn6869(*base.Module, int32, int32, int32) int32

//go:linkname Fn6873 github.com/goccy/spidermonkeywasm2go/p108.Fn6873
func Fn6873(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6978 github.com/goccy/spidermonkeywasm2go/p67.Fn6978
func Fn6978(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6985 github.com/goccy/spidermonkeywasm2go/p103.Fn6985
func Fn6985(*base.Module, int32, int32, int32, int32)

//go:linkname Fn6986 github.com/goccy/spidermonkeywasm2go/p104.Fn6986
func Fn6986(*base.Module, int32, int32, int32)

//go:linkname Fn6997 github.com/goccy/spidermonkeywasm2go/p73.Fn6997
func Fn6997(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7018 github.com/goccy/spidermonkeywasm2go/p123.Fn7018
func Fn7018(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7020 github.com/goccy/spidermonkeywasm2go/p89.Fn7020
func Fn7020(*base.Module, int32, int32)

//go:linkname Fn7023 github.com/goccy/spidermonkeywasm2go/p119.Fn7023
func Fn7023(*base.Module, int32, int32, int32)

//go:linkname Fn7027 github.com/goccy/spidermonkeywasm2go/p101.Fn7027
func Fn7027(*base.Module, int32, int32, int32)

//go:linkname Fn7050 github.com/goccy/spidermonkeywasm2go/p128.Fn7050
func Fn7050(*base.Module, int32, int32, int32) int32

//go:linkname Fn7071 github.com/goccy/spidermonkeywasm2go/p106.Fn7071
func Fn7071(*base.Module, int32) int32

//go:linkname Fn7082 github.com/goccy/spidermonkeywasm2go/p129.Fn7082
func Fn7082(*base.Module, int32, int32) int32

//go:linkname Fn7090 github.com/goccy/spidermonkeywasm2go/p113.Fn7090
func Fn7090(*base.Module, int32, int32, int32, int32)

//go:linkname Fn7103 github.com/goccy/spidermonkeywasm2go/p87.Fn7103
func Fn7103(*base.Module, int32, int32, int32) int32

//go:linkname Fn7124 github.com/goccy/spidermonkeywasm2go/p129.Fn7124
func Fn7124(*base.Module, int32, int32) int32

//go:linkname Fn7170 github.com/goccy/spidermonkeywasm2go/p124.Fn7170
func Fn7170(*base.Module, int32) int32

//go:linkname Fn7336 github.com/goccy/spidermonkeywasm2go/p104.Fn7336
func Fn7336(*base.Module, int32)

//go:linkname Fn7352 github.com/goccy/spidermonkeywasm2go/p118.Fn7352
func Fn7352(*base.Module, int32, int32) int32

//go:linkname Fn7353 github.com/goccy/spidermonkeywasm2go/p121.Fn7353
func Fn7353(*base.Module, int32)

//go:linkname Fn7382 github.com/goccy/spidermonkeywasm2go/p104.Fn7382
func Fn7382(*base.Module, int32)

//go:linkname Fn7388 github.com/goccy/spidermonkeywasm2go/p103.Fn7388
func Fn7388(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7411 github.com/goccy/spidermonkeywasm2go/p110.Fn7411
func Fn7411(*base.Module, int32, int32, int32) int32

//go:linkname Fn7456 github.com/goccy/spidermonkeywasm2go/p91.Fn7456
func Fn7456(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7457 github.com/goccy/spidermonkeywasm2go/p54.Fn7457
func Fn7457(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7460 github.com/goccy/spidermonkeywasm2go/p38.Fn7460
func Fn7460(*base.Module, int32, int32, int32) int32

//go:linkname Fn7461 github.com/goccy/spidermonkeywasm2go/p108.Fn7461
func Fn7461(*base.Module, int32, int32, float64, int32) int32

//go:linkname Fn7463 github.com/goccy/spidermonkeywasm2go/p104.Fn7463
func Fn7463(*base.Module, int32, int32, int32) int32

//go:linkname Fn7464 github.com/goccy/spidermonkeywasm2go/p77.Fn7464
func Fn7464(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7612 github.com/goccy/spidermonkeywasm2go/p129.Fn7612
func Fn7612(*base.Module, int32, int32) int32

//go:linkname Fn7613 github.com/goccy/spidermonkeywasm2go/p92.Fn7613
func Fn7613(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7812 github.com/goccy/spidermonkeywasm2go/p102.Fn7812
func Fn7812(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn7817 github.com/goccy/spidermonkeywasm2go/p89.Fn7817
func Fn7817(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8046 github.com/goccy/spidermonkeywasm2go/p116.Fn8046
func Fn8046(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8251 github.com/goccy/spidermonkeywasm2go/p104.Fn8251
func Fn8251(*base.Module, int32, int32)

//go:linkname Fn8252 github.com/goccy/spidermonkeywasm2go/p116.Fn8252
func Fn8252(*base.Module, int32, int32)

//go:linkname Fn8277 github.com/goccy/spidermonkeywasm2go/p97.Fn8277
func Fn8277(*base.Module, int32, int32, int32)

//go:linkname Fn8278 github.com/goccy/spidermonkeywasm2go/p111.Fn8278
func Fn8278(*base.Module, int32, int32)

//go:linkname Fn8279 github.com/goccy/spidermonkeywasm2go/p98.Fn8279
func Fn8279(*base.Module, int32, int32)

//go:linkname Fn8320 github.com/goccy/spidermonkeywasm2go/p103.Fn8320
func Fn8320(*base.Module, int32, int32)

//go:linkname Fn8478 github.com/goccy/spidermonkeywasm2go/p107.Fn8478
func Fn8478(*base.Module, int32, int32)

//go:linkname Fn8485 github.com/goccy/spidermonkeywasm2go/p99.Fn8485
func Fn8485(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8515 github.com/goccy/spidermonkeywasm2go/p65.Fn8515
func Fn8515(*base.Module, int32, int32, int32)

//go:linkname Fn8594 github.com/goccy/spidermonkeywasm2go/p105.Fn8594
func Fn8594(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn8631 github.com/goccy/spidermonkeywasm2go/p56.Fn8631
func Fn8631(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn8750 github.com/goccy/spidermonkeywasm2go/p105.Fn8750
func Fn8750(*base.Module, int32, int32, int32) int32

//go:linkname Fn8759 github.com/goccy/spidermonkeywasm2go/p87.Fn8759
func Fn8759(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8838 github.com/goccy/spidermonkeywasm2go/p126.Fn8838
func Fn8838(*base.Module, int32)

//go:linkname Fn8843 github.com/goccy/spidermonkeywasm2go/p104.Fn8843
func Fn8843(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8846 github.com/goccy/spidermonkeywasm2go/p83.Fn8846
func Fn8846(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8848 github.com/goccy/spidermonkeywasm2go/p69.Fn8848
func Fn8848(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8849 github.com/goccy/spidermonkeywasm2go/p106.Fn8849
func Fn8849(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8855 github.com/goccy/spidermonkeywasm2go/p122.Fn8855
func Fn8855(*base.Module, int32, int32, int32, int32) int32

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

//go:linkname Fn8957 github.com/goccy/spidermonkeywasm2go/p121.Fn8957
func Fn8957(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8959 github.com/goccy/spidermonkeywasm2go/p123.Fn8959
func Fn8959(*base.Module, int32) int32

//go:linkname Fn8980 github.com/goccy/spidermonkeywasm2go/p76.Fn8980
func Fn8980(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9499 github.com/goccy/spidermonkeywasm2go/p104.Fn9499
func Fn9499(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn9549 github.com/goccy/spidermonkeywasm2go/p44.Fn9549
func Fn9549(*base.Module, int32, int32, int32, int32)

//go:linkname Fn9733 github.com/goccy/spidermonkeywasm2go/p98.Fn9733
func Fn9733(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10398 github.com/goccy/spidermonkeywasm2go/p38.Fn10398
func Fn10398(*base.Module, int32)

//go:linkname Fn10589 github.com/goccy/spidermonkeywasm2go/p117.Fn10589
func Fn10589(*base.Module, int32) int32

//go:linkname Fn10594 github.com/goccy/spidermonkeywasm2go/p71.Fn10594
func Fn10594(*base.Module, int32, int32, int32) int32

//go:linkname Fn10597 github.com/goccy/spidermonkeywasm2go/p108.Fn10597
func Fn10597(*base.Module, int32, int32, int32) int32

//go:linkname Fn10688 github.com/goccy/spidermonkeywasm2go/p125.Fn10688
func Fn10688(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10689 github.com/goccy/spidermonkeywasm2go/p84.Fn10689
func Fn10689(*base.Module, int32, int32)

//go:linkname Fn10690 github.com/goccy/spidermonkeywasm2go/p97.Fn10690
func Fn10690(*base.Module, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10777 github.com/goccy/spidermonkeywasm2go/p111.Fn10777
func Fn10777(*base.Module, int32, int32, int32) int32

//go:linkname Fn10790 github.com/goccy/spidermonkeywasm2go/p118.Fn10790
func Fn10790(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10791 github.com/goccy/spidermonkeywasm2go/p90.Fn10791
func Fn10791(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn10816 github.com/goccy/spidermonkeywasm2go/p78.Fn10816
func Fn10816(*base.Module, int32, int32) int32

//go:linkname Fn10870 github.com/goccy/spidermonkeywasm2go/p126.Fn10870
func Fn10870(*base.Module, int32)

//go:linkname Fn10871 github.com/goccy/spidermonkeywasm2go/p87.Fn10871
func Fn10871(*base.Module, int32)

//go:linkname Fn10873 github.com/goccy/spidermonkeywasm2go/p44.Fn10873
func Fn10873(*base.Module, int32, int32) int32

//go:linkname Fn10874 github.com/goccy/spidermonkeywasm2go/p44.Fn10874
func Fn10874(*base.Module, int32, int32)

//go:linkname Fn10886 github.com/goccy/spidermonkeywasm2go/p107.Fn10886
func Fn10886(*base.Module, float64, int32)

//go:linkname Fn11038 github.com/goccy/spidermonkeywasm2go/p129.Fn11038
func Fn11038(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11042 github.com/goccy/spidermonkeywasm2go/p114.Fn11042
func Fn11042(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11044 github.com/goccy/spidermonkeywasm2go/p118.Fn11044
func Fn11044(*base.Module, int32, int32, int32) int32

//go:linkname Fn11068 github.com/goccy/spidermonkeywasm2go/p122.Fn11068
func Fn11068(*base.Module, int32, int32, int32) int32

//go:linkname Fn11088 github.com/goccy/spidermonkeywasm2go/p124.Fn11088
func Fn11088(*base.Module, int32, int32, int32) int32

//go:linkname Fn11094 github.com/goccy/spidermonkeywasm2go/p126.Fn11094
func Fn11094(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn11124 github.com/goccy/spidermonkeywasm2go/p116.Fn11124
func Fn11124(*base.Module, int32, int32, int32) int32

//go:linkname Fn11149 github.com/goccy/spidermonkeywasm2go/p128.Fn11149
func Fn11149(*base.Module, int32, int32) int32

//go:linkname Fn11164 github.com/goccy/spidermonkeywasm2go/p127.Fn11164
func Fn11164(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11169 github.com/goccy/spidermonkeywasm2go/p125.Fn11169
func Fn11169(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn11171 github.com/goccy/spidermonkeywasm2go/p123.Fn11171
func Fn11171(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11172 github.com/goccy/spidermonkeywasm2go/p123.Fn11172
func Fn11172(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11175 github.com/goccy/spidermonkeywasm2go/p124.Fn11175
func Fn11175(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn11177 github.com/goccy/spidermonkeywasm2go/p125.Fn11177
func Fn11177(*base.Module, int32, int32, int32, int32) int32
