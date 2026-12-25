//go:build !arm64 && !amd64

package p13

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "unsafe"
)

//go:linkname Fn163 github.com/goccy/spidermonkeywasm2go/p128.Fn163
func Fn163(*base.Module, int32, int32) int32

//go:linkname Fn927 github.com/goccy/spidermonkeywasm2go/p129.Fn927
func Fn927(*base.Module, int32) int32

//go:linkname Fn973 github.com/goccy/spidermonkeywasm2go/p129.Fn973
func Fn973(*base.Module, int32, int32, int32)

//go:linkname Fn976 github.com/goccy/spidermonkeywasm2go/p123.Fn976
func Fn976(*base.Module, int32, int32)

//go:linkname Fn985 github.com/goccy/spidermonkeywasm2go/p122.Fn985
func Fn985(*base.Module, int32, int32, int32, int32) int32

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

//go:linkname Fn1126 github.com/goccy/spidermonkeywasm2go/p89.Fn1126
func Fn1126(*base.Module, int32, int32) int32

//go:linkname Fn1132 github.com/goccy/spidermonkeywasm2go/p128.Fn1132
func Fn1132(*base.Module, int32, int32)

//go:linkname Fn1135 github.com/goccy/spidermonkeywasm2go/p104.Fn1135
func Fn1135(*base.Module, int32, int32) int32

//go:linkname Fn1154 github.com/goccy/spidermonkeywasm2go/p111.Fn1154
func Fn1154(*base.Module, int32, int32, int32, int32, int32, int32)

//go:linkname Fn1413 github.com/goccy/spidermonkeywasm2go/p118.Fn1413
func Fn1413(*base.Module, int32, int32)

//go:linkname Fn1422 github.com/goccy/spidermonkeywasm2go/p124.Fn1422
func Fn1422(*base.Module, int32, int32, int32, int32)

//go:linkname Fn1423 github.com/goccy/spidermonkeywasm2go/p77.Fn1423
func Fn1423(*base.Module, int32, int32) int32

//go:linkname Fn1424 github.com/goccy/spidermonkeywasm2go/p116.Fn1424
func Fn1424(*base.Module, int32, int32) int32

//go:linkname Fn1535 github.com/goccy/spidermonkeywasm2go/p112.Fn1535
func Fn1535(*base.Module, int32, int32) int32

//go:linkname Fn1536 github.com/goccy/spidermonkeywasm2go/p108.Fn1536
func Fn1536(*base.Module, int32, int32, int32) int32

//go:linkname Fn1633 github.com/goccy/spidermonkeywasm2go/p95.Fn1633
func Fn1633(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn1990 github.com/goccy/spidermonkeywasm2go/p100.Fn1990
func Fn1990(*base.Module, int32)

//go:linkname Fn2477 github.com/goccy/spidermonkeywasm2go/p112.Fn2477
func Fn2477(*base.Module, int32, int32) int32

//go:linkname Fn2480 github.com/goccy/spidermonkeywasm2go/p109.Fn2480
func Fn2480(*base.Module, int32)

//go:linkname Fn2501 github.com/goccy/spidermonkeywasm2go/p50.Fn2501
func Fn2501(*base.Module, int32, int32, int32) int32

//go:linkname Fn3388 github.com/goccy/spidermonkeywasm2go/p125.Fn3388
func Fn3388(*base.Module, int32, int32)

//go:linkname Fn3485 github.com/goccy/spidermonkeywasm2go/p111.Fn3485
func Fn3485(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn3508 github.com/goccy/spidermonkeywasm2go/p60.Fn3508
func Fn3508(*base.Module, int32, int32, int32)

//go:linkname Fn3524 github.com/goccy/spidermonkeywasm2go/p62.Fn3524
func Fn3524(*base.Module, int32, int32)

//go:linkname Fn3551 github.com/goccy/spidermonkeywasm2go/p128.Fn3551
func Fn3551(*base.Module, int32)

//go:linkname Fn3593 github.com/goccy/spidermonkeywasm2go/p124.Fn3593
func Fn3593(*base.Module, int32)

//go:linkname Fn3720 github.com/goccy/spidermonkeywasm2go/p129.Fn3720
func Fn3720(*base.Module, int32, int32, int32)

//go:linkname Fn3834 github.com/goccy/spidermonkeywasm2go/p128.Fn3834
func Fn3834(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn5282 github.com/goccy/spidermonkeywasm2go/p110.Fn5282
func Fn5282(*base.Module, int32, int32, int32, int32)

//go:linkname Fn5303 github.com/goccy/spidermonkeywasm2go/p50.Fn5303
func Fn5303(*base.Module, int32, int32) int32

//go:linkname Fn5318 github.com/goccy/spidermonkeywasm2go/p114.Fn5318
func Fn5318(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5435 github.com/goccy/spidermonkeywasm2go/p118.Fn5435
func Fn5435(*base.Module, int32, int32) int32

//go:linkname Fn5450 github.com/goccy/spidermonkeywasm2go/p119.Fn5450
func Fn5450(*base.Module, int32, int32, int32) int32

//go:linkname Fn5496 github.com/goccy/spidermonkeywasm2go/p124.Fn5496
func Fn5496(*base.Module, int32)

//go:linkname Fn5501 github.com/goccy/spidermonkeywasm2go/p37.Fn5501
func Fn5501(*base.Module, int32, int32, int32)

//go:linkname Fn5610 github.com/goccy/spidermonkeywasm2go/p128.Fn5610
func Fn5610(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn5655 github.com/goccy/spidermonkeywasm2go/p96.Fn5655
func Fn5655(*base.Module, int32, int32) int32

//go:linkname Fn5881 github.com/goccy/spidermonkeywasm2go/p67.Fn5881
func Fn5881(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn5883 github.com/goccy/spidermonkeywasm2go/p70.Fn5883
func Fn5883(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn6081 github.com/goccy/spidermonkeywasm2go/p119.Fn6081
func Fn6081(*base.Module, int32, int32, int32) int32

//go:linkname Fn6082 github.com/goccy/spidermonkeywasm2go/p119.Fn6082
func Fn6082(*base.Module, int32, int32, int32) int32

//go:linkname Fn6083 github.com/goccy/spidermonkeywasm2go/p119.Fn6083
func Fn6083(*base.Module, int32, int32, int32) int32

//go:linkname Fn6084 github.com/goccy/spidermonkeywasm2go/p119.Fn6084
func Fn6084(*base.Module, int32, int32, int32) int32

//go:linkname Fn6085 github.com/goccy/spidermonkeywasm2go/p119.Fn6085
func Fn6085(*base.Module, int32, int32, int32) int32

//go:linkname Fn6086 github.com/goccy/spidermonkeywasm2go/p119.Fn6086
func Fn6086(*base.Module, int32, int32, int32) int32

//go:linkname Fn6087 github.com/goccy/spidermonkeywasm2go/p119.Fn6087
func Fn6087(*base.Module, int32, int32, int32) int32

//go:linkname Fn6088 github.com/goccy/spidermonkeywasm2go/p119.Fn6088
func Fn6088(*base.Module, int32, int32, int32) int32

//go:linkname Fn6089 github.com/goccy/spidermonkeywasm2go/p119.Fn6089
func Fn6089(*base.Module, int32, int32, int32) int32

//go:linkname Fn6090 github.com/goccy/spidermonkeywasm2go/p119.Fn6090
func Fn6090(*base.Module, int32, int32, int32) int32

//go:linkname Fn6091 github.com/goccy/spidermonkeywasm2go/p119.Fn6091
func Fn6091(*base.Module, int32, int32, int32) int32

//go:linkname Fn6092 github.com/goccy/spidermonkeywasm2go/p119.Fn6092
func Fn6092(*base.Module, int32, int32, int32) int32

//go:linkname Fn6547 github.com/goccy/spidermonkeywasm2go/p113.Fn6547
func Fn6547(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6632 github.com/goccy/spidermonkeywasm2go/p77.Fn6632
func Fn6632(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn6684 github.com/goccy/spidermonkeywasm2go/p116.Fn6684
func Fn6684(*base.Module, int32)

//go:linkname Fn6691 github.com/goccy/spidermonkeywasm2go/p128.Fn6691
func Fn6691(*base.Module, int32)

//go:linkname Fn6724 github.com/goccy/spidermonkeywasm2go/p31.Fn6724
func Fn6724(*base.Module, int32, int32, int32) int32

//go:linkname Fn6732 github.com/goccy/spidermonkeywasm2go/p129.Fn6732
func Fn6732(*base.Module, int32)

//go:linkname Fn6752 github.com/goccy/spidermonkeywasm2go/p119.Fn6752
func Fn6752(*base.Module, int32) int32

//go:linkname Fn6838 github.com/goccy/spidermonkeywasm2go/p121.Fn6838
func Fn6838(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn6845 github.com/goccy/spidermonkeywasm2go/p97.Fn6845
func Fn6845(*base.Module, int32, int32, int32) int32

//go:linkname Fn6850 github.com/goccy/spidermonkeywasm2go/p114.Fn6850
func Fn6850(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7096 github.com/goccy/spidermonkeywasm2go/p127.Fn7096
func Fn7096(*base.Module, int32, int32) int32

//go:linkname Fn7097 github.com/goccy/spidermonkeywasm2go/p91.Fn7097
func Fn7097(*base.Module, int32, int32, int32)

//go:linkname Fn7115 github.com/goccy/spidermonkeywasm2go/p85.Fn7115
func Fn7115(*base.Module, int32, int32, int32)

//go:linkname Fn7162 github.com/goccy/spidermonkeywasm2go/p28.Fn7162
func Fn7162(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn7166 github.com/goccy/spidermonkeywasm2go/p75.Fn7166
func Fn7166(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7172 github.com/goccy/spidermonkeywasm2go/p118.Fn7172
func Fn7172(*base.Module, int32) int32

//go:linkname Fn7174 github.com/goccy/spidermonkeywasm2go/p95.Fn7174
func Fn7174(*base.Module, int32, int32)

//go:linkname Fn7176 github.com/goccy/spidermonkeywasm2go/p42.Fn7176
func Fn7176(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn7178 github.com/goccy/spidermonkeywasm2go/p111.Fn7178
func Fn7178(*base.Module, int32, int32)

//go:linkname Fn7194 github.com/goccy/spidermonkeywasm2go/p127.Fn7194
func Fn7194(*base.Module, int32)

//go:linkname Fn7202 github.com/goccy/spidermonkeywasm2go/p86.Fn7202
func Fn7202(*base.Module, int32, int32, int32) int32

//go:linkname Fn7228 github.com/goccy/spidermonkeywasm2go/p102.Fn7228
func Fn7228(*base.Module, int32, int32, int32) int32

//go:linkname Fn7325 github.com/goccy/spidermonkeywasm2go/p121.Fn7325
func Fn7325(*base.Module, int32, int32) int32

//go:linkname Fn7353 github.com/goccy/spidermonkeywasm2go/p121.Fn7353
func Fn7353(*base.Module, int32)

//go:linkname Fn7358 github.com/goccy/spidermonkeywasm2go/p76.Fn7358
func Fn7358(*base.Module, int32) int32

//go:linkname Fn7364 github.com/goccy/spidermonkeywasm2go/p108.Fn7364
func Fn7364(*base.Module, int32) int32

//go:linkname Fn7366 github.com/goccy/spidermonkeywasm2go/p83.Fn7366
func Fn7366(*base.Module, int32, int32, int32, int32)

//go:linkname Fn7370 github.com/goccy/spidermonkeywasm2go/p117.Fn7370
func Fn7370(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn7371 github.com/goccy/spidermonkeywasm2go/p121.Fn7371
func Fn7371(*base.Module, int32, int32)

//go:linkname Fn7430 github.com/goccy/spidermonkeywasm2go/p104.Fn7430
func Fn7430(*base.Module, int32, int32)

//go:linkname Fn8438 github.com/goccy/spidermonkeywasm2go/p119.Fn8438
func Fn8438(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8440 github.com/goccy/spidermonkeywasm2go/p118.Fn8440
func Fn8440(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8478 github.com/goccy/spidermonkeywasm2go/p107.Fn8478
func Fn8478(*base.Module, int32, int32)

//go:linkname Fn8485 github.com/goccy/spidermonkeywasm2go/p99.Fn8485
func Fn8485(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8593 github.com/goccy/spidermonkeywasm2go/p121.Fn8593
func Fn8593(*base.Module, int32, int32) int32

//go:linkname Fn8595 github.com/goccy/spidermonkeywasm2go/p113.Fn8595
func Fn8595(*base.Module, int32, int32, int32)

//go:linkname Fn8750 github.com/goccy/spidermonkeywasm2go/p105.Fn8750
func Fn8750(*base.Module, int32, int32, int32) int32

//go:linkname Fn8754 github.com/goccy/spidermonkeywasm2go/p96.Fn8754
func Fn8754(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8756 github.com/goccy/spidermonkeywasm2go/p112.Fn8756
func Fn8756(*base.Module, int32, int32, int32) int32

//go:linkname Fn8757 github.com/goccy/spidermonkeywasm2go/p116.Fn8757
func Fn8757(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8759 github.com/goccy/spidermonkeywasm2go/p87.Fn8759
func Fn8759(*base.Module, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8839 github.com/goccy/spidermonkeywasm2go/p115.Fn8839
func Fn8839(*base.Module, int32, int32, int32) int32

//go:linkname Fn8846 github.com/goccy/spidermonkeywasm2go/p83.Fn8846
func Fn8846(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32

//go:linkname Fn8848 github.com/goccy/spidermonkeywasm2go/p69.Fn8848
func Fn8848(*base.Module, int32, int32, int32, int32, int32) int32

//go:linkname Fn8850 github.com/goccy/spidermonkeywasm2go/p87.Fn8850
func Fn8850(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8853 github.com/goccy/spidermonkeywasm2go/p105.Fn8853
func Fn8853(*base.Module, int32, int32, int32, int32)

//go:linkname Fn8856 github.com/goccy/spidermonkeywasm2go/p117.Fn8856
func Fn8856(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8857 github.com/goccy/spidermonkeywasm2go/p106.Fn8857
func Fn8857(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8891 github.com/goccy/spidermonkeywasm2go/p103.Fn8891
func Fn8891(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8892 github.com/goccy/spidermonkeywasm2go/p114.Fn8892
func Fn8892(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn8894 github.com/goccy/spidermonkeywasm2go/p126.Fn8894
func Fn8894(*base.Module, int32, int32, int32) int32

//go:linkname Fn9481 github.com/goccy/spidermonkeywasm2go/p60.Fn9481
func Fn9481(*base.Module, int32, int32, int32) int32

//go:linkname Fn9915 github.com/goccy/spidermonkeywasm2go/p80.Fn9915
func Fn9915(*base.Module, int32, int32) int32

//go:linkname Fn10406 github.com/goccy/spidermonkeywasm2go/p101.Fn10406
func Fn10406(*base.Module, int32, int32, int32, int32) int32

//go:linkname Fn10407 github.com/goccy/spidermonkeywasm2go/p73.Fn10407
func Fn10407(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32)

//go:linkname Fn10408 github.com/goccy/spidermonkeywasm2go/p114.Fn10408
func Fn10408(*base.Module, int32, int32, int32, int32)

//go:linkname Fn10409 github.com/goccy/spidermonkeywasm2go/p106.Fn10409
func Fn10409(*base.Module, int32, int32, int32, int32, int32)

//go:linkname Fn10410 github.com/goccy/spidermonkeywasm2go/p107.Fn10410
func Fn10410(*base.Module, int32) int32

//go:linkname Fn10871 github.com/goccy/spidermonkeywasm2go/p87.Fn10871
func Fn10871(*base.Module, int32)

//go:linkname Fn10872 github.com/goccy/spidermonkeywasm2go/p129.Fn10872
func Fn10872(*base.Module)

//go:linkname Fn10873 github.com/goccy/spidermonkeywasm2go/p44.Fn10873
func Fn10873(*base.Module, int32, int32) int32

//go:linkname Fn10874 github.com/goccy/spidermonkeywasm2go/p44.Fn10874
func Fn10874(*base.Module, int32, int32)

//go:linkname Fn11038 github.com/goccy/spidermonkeywasm2go/p129.Fn11038
func Fn11038(*base.Module, int32, int32, int32, int32)

//go:linkname Fn11080 github.com/goccy/spidermonkeywasm2go/p123.Fn11080
func Fn11080(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32
